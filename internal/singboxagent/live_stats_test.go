package singboxagent

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/enginekit"
	"github.com/abolfazl/w-ui/internal/sbcert"
	"github.com/abolfazl/w-ui/internal/singboxgen"
	"golang.org/x/net/proxy"
)

// TestLiveStatsAgainstRealSingbox proves the V2Ray-stats client reads per-user
// bytes from a real sing-box built with with_v2ray_api. It runs only when
// WUI_SB_BIN points at such a binary; otherwise it is skipped, so CI without
// sing-box stays green.
//
//	WUI_SB_BIN=/path/to/sing-box go test ./internal/singboxagent/ -run TestLiveStats -v
func TestLiveStatsAgainstRealSingbox(t *testing.T) {
	bin := os.Getenv("WUI_SB_BIN")
	if bin == "" {
		t.Skip("set WUI_SB_BIN to a sing-box built with with_v2ray_api")
	}

	dir := t.TempDir()
	// A self-signed certificate for the inbound's TLS face.
	certPEM, keyPEM, err := sbcert.SelfSigned("vpn.example")
	if err != nil {
		t.Fatal(err)
	}
	certPath := filepath.Join(dir, "cert.pem")
	keyPath := filepath.Join(dir, "key.pem")
	os.WriteFile(certPath, []byte(certPEM), 0o600)
	os.WriteFile(keyPath, []byte(keyPEM), 0o600)

	hyPort := freePort(t)
	socksPort := freePort(t)

	serverCfg := fmt.Sprintf(`{
	  "log":{"level":"error"},
	  "inbounds":[{"type":"hysteria2","tag":"in-7","listen":"127.0.0.1","listen_port":%d,
	    "users":[{"name":"acct-1","password":"pw1"}],
	    "tls":{"enabled":true,"server_name":"vpn.example","alpn":["h3"],"certificate_path":%q,"key_path":%q}}],
	  "outbounds":[{"type":"direct","tag":"direct"}],
	  "experimental":{"v2ray_api":{"listen":%q,"stats":{"enabled":true,"inbounds":["in-7"],"users":["acct-1"]}}}
	}`, hyPort, certPath, keyPath, singboxgen.StatsAddr)

	clientCfg := fmt.Sprintf(`{
	  "log":{"level":"error"},
	  "inbounds":[{"type":"socks","tag":"socks","listen":"127.0.0.1","listen_port":%d}],
	  "outbounds":[{"type":"hysteria2","server":"127.0.0.1","server_port":%d,"password":"pw1",
	    "tls":{"enabled":true,"server_name":"vpn.example","alpn":["h3"],"insecure":true}}]
	}`, socksPort, hyPort)

	serverPath := filepath.Join(dir, "server.json")
	clientPath := filepath.Join(dir, "client.json")
	os.WriteFile(serverPath, []byte(serverCfg), 0o600)
	os.WriteFile(clientPath, []byte(clientCfg), 0o600)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv := exec.CommandContext(ctx, bin, "run", "-c", serverPath)
	cli := exec.CommandContext(ctx, bin, "run", "-c", clientPath)
	srv.Stderr, cli.Stderr = os.Stderr, os.Stderr
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	if err := cli.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); srv.Wait(); cli.Wait() }()
	time.Sleep(3 * time.Second)

	// An in-process origin server the tunnel fetches from, by IP, so no DNS is
	// needed on the sing-box side.
	const payload = 4_000_000
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write(make([]byte, payload))
	}))
	defer origin.Close()

	// Fetch it through the tunnel's SOCKS inbound.
	dialer, err := proxy.SOCKS5("tcp", fmt.Sprintf("127.0.0.1:%d", socksPort), nil, proxy.Direct)
	if err != nil {
		t.Fatal(err)
	}
	hc := &http.Client{
		Transport: &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.Dial(network, addr)
		}},
		Timeout: 30 * time.Second,
	}
	resp, err := hc.Get(origin.URL)
	if err != nil {
		t.Fatalf("fetch through tunnel: %v", err)
	}
	n, _ := io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if n != payload {
		t.Fatalf("got %d bytes through the tunnel, want %d", n, payload)
	}
	t.Logf("pulled %d bytes through the hysteria2 tunnel", n)

	// Read per-user stats with the agent's own client.
	time.Sleep(1 * time.Second)
	counters := enginekit.NewStats(singboxgen.StatsAddr, "v2ray.core.app.stats.command.StatsService")
	stats, err := counters.Take(context.Background())
	if err != nil {
		t.Fatalf("reading the counters: %v", err)
	}
	t.Logf("stats: %+v", stats)
	up := stats["user>>>acct-1>>>traffic>>>uplink"]
	down := stats["user>>>acct-1>>>traffic>>>downlink"]
	if down < payload*9/10 {
		t.Errorf("downlink = %d, want ~%d (per-user metering not working)", down, payload)
	}
	if up <= 0 {
		t.Errorf("uplink = %d, want > 0", up)
	}
	// Read-and-zero: a second query right after should be ~0.
	stats2, err := counters.Take(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats2["user>>>acct-1>>>traffic>>>downlink"] > payload/10 {
		t.Errorf("second query not reset: %d", stats2["user>>>acct-1>>>traffic>>>downlink"])
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}
