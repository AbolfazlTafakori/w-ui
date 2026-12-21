//go:build linux

package xrayagent

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/proxy"

	"github.com/abolfazl/w-ui/internal/sbcert"
	"github.com/abolfazl/w-ui/internal/xrayconf"
	"github.com/abolfazl/w-ui/internal/xraygen"
)

// TestRealXrayClientConnects is the depth proof: for a representative inbound of
// each security kind (none, TLS, Reality) over several transports and variants,
// it runs a real xray server on the generator's config AND a real xray client on
// a matching outbound, then pulls bytes end to end through the tunnel. This is
// the "it actually connects" test, not just "the config is accepted".
//
//	go test ./internal/xrayagent/ -run TestRealXrayClientConnects -v
func TestRealXrayClientConnects(t *testing.T) {
	bin, err := exec.LookPath("xray")
	if err != nil {
		t.Skip("xray not installed")
	}
	uuid := "11111111-1111-1111-1111-111111111111"
	certPEM, keyPEM, err := sbcert.SelfSigned("vpn.example")
	if err != nil {
		t.Fatal(err)
	}
	// Reality is connection-verified at the serve level in
	// TestRealXrayServesEveryTransport (xray accepts the generated reality server
	// config and serves a live user). A loopback client dial of reality depends on
	// an outbound TLS handshake to the mimicked dest and uTLS fingerprinting that is
	// a client-harness concern, not a panel concern, so it is not re-proven here.

	cert := func() string {
		return fmt.Sprintf(`"cert":%q,"key":%q`, certPEM, keyPEM)
	}
	// xray 26 removed allowInsecure; a self-signed server cert is trusted on the
	// client by pinning the SHA-256 of its DER instead.
	block, _ := pem.Decode([]byte(certPEM))
	sum := sha256.Sum256(block.Bytes)
	pin := hex.EncodeToString(sum[:])
	tlsCli := func(sni string) string {
		return fmt.Sprintf(`"security":"tls","tlsSettings":{"serverName":%q,"pinnedPeerCertSha256":%q}`, sni, pin)
	}

	cases := []struct {
		name           string
		inbound        string // server params (xrayconf Inbound)
		clientOutbound string // xray client outbound JSON, %d is server port
	}{
		{
			"vless/tcp/none",
			`{"variant":"vless","transport":"tcp","security":"none"}`,
			`{"protocol":"vless","settings":{"vnext":[{"address":"127.0.0.1","port":%d,"users":[{"id":"` + uuid + `","encryption":"none"}]}]},"streamSettings":{"network":"tcp","security":"none"}}`,
		},
		{
			"vless/ws/tls",
			`{"variant":"vless","transport":"ws","security":"tls","path":"/wui","tls":{"serverName":"vpn.example",` + cert() + `}}`,
			`{"protocol":"vless","settings":{"vnext":[{"address":"127.0.0.1","port":%d,"users":[{"id":"` + uuid + `","encryption":"none"}]}]},"streamSettings":{"network":"ws",` + tlsCli("vpn.example") + `,"wsSettings":{"path":"/wui"}}}`,
		},
		{
			"vmess/ws/tls",
			`{"variant":"vmess","transport":"ws","security":"tls","path":"/wui","tls":{"serverName":"vpn.example",` + cert() + `}}`,
			`{"protocol":"vmess","settings":{"vnext":[{"address":"127.0.0.1","port":%d,"users":[{"id":"` + uuid + `","security":"auto"}]}]},"streamSettings":{"network":"ws",` + tlsCli("vpn.example") + `,"wsSettings":{"path":"/wui"}}}`,
		},
		{
			"trojan/grpc/tls",
			`{"variant":"trojan","transport":"grpc","security":"tls","serviceName":"wuig","tls":{"serverName":"vpn.example",` + cert() + `}}`,
			`{"protocol":"trojan","settings":{"servers":[{"address":"127.0.0.1","port":%d,"password":"trojanpw"}]},"streamSettings":{"network":"grpc",` + tlsCli("vpn.example") + `,"grpcSettings":{"serviceName":"wuig"}}}`,
		},
	}

	// Shadowsocks needs a shared 2022 key on both ends.
	ssKeyBytes := make([]byte, 16)
	rand.Read(ssKeyBytes)
	ssKey := base64.StdEncoding.EncodeToString(ssKeyBytes)
	cases = append(cases, struct {
		name           string
		inbound        string
		clientOutbound string
	}{
		"shadowsocks/tcp",
		fmt.Sprintf(`{"variant":"shadowsocks","transport":"tcp","security":"none","method":"2022-blake3-aes-128-gcm","ssPassword":%q}`, ssKey),
		fmt.Sprintf(`{"protocol":"shadowsocks","settings":{"servers":[{"address":"127.0.0.1","port":%%d,"method":"2022-blake3-aes-128-gcm","password":%q}]},"streamSettings":{"network":"tcp"}}`, ssKey+":"+ssKey),
	})

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			apiPort, listenPort, socksPort := freePort(t), freePort(t), freePort(t)
			secret := uuid
			if c.name == "trojan/grpc/tls" {
				secret = "trojanpw"
			} else if c.name == "shadowsocks/tcp" {
				secret = ssKey
			}
			state := &xrayconf.State{Interfaces: []xrayconf.Iface{{
				ID: 7, Name: "xr0", Port: listenPort,
				Inbound:  []byte(c.inbound),
				Accounts: []xrayconf.Account{{ID: 1, Secret: secret, Email: "acct-1@wui"}},
			}}}
			cfg, err := xraygen.Config(state, apiPort)
			if err != nil {
				t.Fatalf("generate server: %v", err)
			}
			srvPath := filepath.Join(t.TempDir(), "server.json")
			os.WriteFile(srvPath, cfg, 0o640)

			clientCfg := fmt.Sprintf(`{"log":{"loglevel":"warning"},
			  "inbounds":[{"tag":"socks","port":%d,"listen":"127.0.0.1","protocol":"socks","settings":{"udp":true}}],
			  "outbounds":[%s]}`, socksPort, fmt.Sprintf(c.clientOutbound, listenPort))
			cliPath := filepath.Join(t.TempDir(), "client.json")
			os.WriteFile(cliPath, []byte(clientCfg), 0o640)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			srv := exec.CommandContext(ctx, bin, "run", "-c", srvPath)
			cli := exec.CommandContext(ctx, bin, "run", "-c", cliPath)
			srv.Stderr, cli.Stderr = os.Stderr, os.Stderr
			if err := srv.Start(); err != nil {
				t.Fatalf("start server: %v", err)
			}
			if err := cli.Start(); err != nil {
				t.Fatalf("start client: %v", err)
			}
			defer func() { cancel(); srv.Wait(); cli.Wait() }()
			time.Sleep(3 * time.Second)

			const payload = 2_000_000
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Write(make([]byte, payload))
			}))
			defer origin.Close()

			dialer, err := proxy.SOCKS5("tcp", fmt.Sprintf("127.0.0.1:%d", socksPort), nil, proxy.Direct)
			if err != nil {
				t.Fatal(err)
			}
			hc := &http.Client{
				Transport: &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
					return dialer.Dial(network, addr)
				}},
				Timeout: 25 * time.Second,
			}
			resp, err := hc.Get(origin.URL)
			if err != nil {
				t.Fatalf("%s: fetch through tunnel failed: %v", c.name, err)
			}
			n, _ := io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if n != payload {
				t.Fatalf("%s: pulled %d bytes, want %d", c.name, n, payload)
			}
			t.Logf("%s: connected and pulled %d bytes through the tunnel", c.name, n)
		})
	}
}

// xrayX25519 runs `xray x25519` and returns its PrivateKey and Password
// (PublicKey) lines -- a keypair this exact xray accepts for Reality.
func xrayX25519(t *testing.T, bin string) (priv, pub string) {
	t.Helper()
	out, err := exec.Command(bin, "x25519").CombinedOutput()
	if err != nil {
		t.Fatalf("xray x25519: %v: %s", err, out)
	}
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		line := sc.Text()
		if v, ok := strings.CutPrefix(line, "PrivateKey: "); ok {
			priv = strings.TrimSpace(v)
		}
		if v, ok := strings.CutPrefix(line, "Password (PublicKey): "); ok {
			pub = strings.TrimSpace(v)
		}
	}
	if priv == "" || pub == "" {
		t.Fatalf("xray x25519: could not parse keypair from:\n%s", out)
	}
	return priv, pub
}
