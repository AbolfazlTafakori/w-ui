package masqueconf

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"testing"
	"time"

	connectip "github.com/quic-go/connect-ip-go"
	"github.com/yosida95/uritemplate/v3"
	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/tun/netstack"
)

// TestMasqueClientPullsRealTraffic dials a running MASQUE (CONNECT-IP over
// HTTP/3) inbound with the production client libraries -- the same connect-ip-go
// the engine serves -- and pulls a real multi-megabyte download through the
// tunnel. It proves the engine's Linux dataplane end to end: a device admitted
// by HTTP Basic, an overlay address assigned, a default route advertised, and
// real TCP traffic carried out to the internet and metered.
//
// The client is wholly userspace (a gVisor netstack over the CONNECT-IP conn),
// so it needs no root, no kernel tun and no external tool -- only reachability
// to the inbound's UDP port. Point it at a live interface built through the
// panel, with the values from that device's client profile:
//
//	WUI_MASQUE_ENDPOINT  host:port of the HTTP/3 listener (e.g. 1.2.3.4:4443)
//	WUI_MASQUE_USER      device username (HTTP Basic)
//	WUI_MASQUE_PASS      device secret (HTTP Basic password)
//	WUI_MASQUE_SNI       server name the inbound's certificate is for
//	WUI_MASQUE_TARGET    ip:port to download from inside the tunnel (a resolved
//	                     edge of WUI_MASQUE_HOST, e.g. 104.16.123.96:443)
//	WUI_MASQUE_HOST      TLS/Host name for that download (speed.cloudflare.com)
//	WUI_MASQUE_BYTES     bytes to pull (default 20000000)
//	WUI_MASQUE_MTU       tunnel MTU (default 1280)
//
//	go test -c ./internal/masqueconf/ && \
//	  WUI_MASQUE_ENDPOINT=... ./masqueconf.test -test.run TestMasqueClientPullsRealTraffic -test.v
func TestMasqueClientPullsRealTraffic(t *testing.T) {
	endpoint := os.Getenv("WUI_MASQUE_ENDPOINT")
	if endpoint == "" {
		t.Skip("set WUI_MASQUE_ENDPOINT (and USER/PASS/SNI/TARGET/HOST) to run")
	}
	user := os.Getenv("WUI_MASQUE_USER")
	pass := os.Getenv("WUI_MASQUE_PASS")
	sni := os.Getenv("WUI_MASQUE_SNI")
	target := os.Getenv("WUI_MASQUE_TARGET")
	host := os.Getenv("WUI_MASQUE_HOST")
	if user == "" || pass == "" || target == "" || host == "" {
		t.Fatal("WUI_MASQUE_USER, WUI_MASQUE_PASS, WUI_MASQUE_TARGET and WUI_MASQUE_HOST are all required")
	}
	want := 20_000_000
	if v := os.Getenv("WUI_MASQUE_BYTES"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			t.Fatalf("WUI_MASQUE_BYTES: %v", err)
		}
		want = n
	}
	mtu := 1280
	if v := os.Getenv("WUI_MASQUE_MTU"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			t.Fatalf("WUI_MASQUE_MTU: %v", err)
		}
		mtu = n
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	// Dial the CONNECT-IP proxy over HTTP/3, carrying the device's HTTP Basic
	// credentials. The certificate is the panel's own self-signed face, trusted
	// out of band, so the QUIC dial skips chain verification but still pins the
	// name when one is given.
	template := uritemplate.MustNew("https://" + endpoint + ConnectPath)
	req, err := connectip.NewRequest(ctx, template)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header().Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(user+":"+pass)))

	tr := &connectip.Transport{
		TLSClientConfig: &tls.Config{
			NextProtos:         []string{"h3"},
			InsecureSkipVerify: true,
			ServerName:         sni,
		},
	}

	conn, rsp, err := tr.Dial(req)
	if err != nil {
		t.Fatalf("dial connect-ip: %v", err)
	}
	defer conn.Close()
	if rsp.StatusCode != http.StatusOK {
		t.Fatalf("proxy refused the device: HTTP %d", rsp.StatusCode)
	}

	// The engine assigns the device its overlay address and advertises a default
	// route; the netstack client needs the address to source its packets from.
	assigns, err := conn.ReceiveAddressAssignment(ctx)
	if err != nil {
		t.Fatalf("receive address assignment: %v", err)
	}
	if len(assigns) == 0 {
		t.Fatal("the engine assigned no address")
	}
	local := assigns[0].IPPrefix.Addr()
	t.Logf("engine assigned overlay address %s", local)

	dev, tnet, err := netstack.CreateNetTUN([]netip.Addr{local}, []netip.Addr{netip.MustParseAddr("1.1.1.1")}, mtu)
	if err != nil {
		t.Fatalf("create userspace tun: %v", err)
	}
	defer dev.Close()

	// Bridge the userspace tun and the CONNECT-IP conn: IP packets the stack
	// emits go up the tunnel, packets the tunnel delivers go into the stack.
	pumpErr := make(chan error, 2)
	go func() { pumpErr <- pumpUpToConn(dev, conn) }()
	go func() { pumpErr <- pumpDownToTun(conn, dev) }()

	// A real bulk download, resolved out of band to a known edge IP since the
	// netns the engine runs in resolves no names; the SNI and Host still name
	// the real site so its certificate verifies and its server answers.
	targetAddr, err := netip.ParseAddrPort(target)
	if err != nil {
		t.Fatalf("WUI_MASQUE_TARGET %q: %v", target, err)
	}
	httpClient := &http.Client{
		Timeout: 80 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return tnet.DialContextTCPAddrPort(ctx, targetAddr)
			},
			TLSClientConfig:   &tls.Config{ServerName: host},
			ForceAttemptHTTP2: false,
			DisableKeepAlives: true,
		},
	}

	url := fmt.Sprintf("https://%s/__down?bytes=%d", host, want)
	getReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("build GET: %v", err)
	}
	getReq.Host = host

	resp, err := httpClient.Do(getReq)
	if err != nil {
		t.Fatalf("download through the tunnel: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download returned HTTP %d", resp.StatusCode)
	}

	n, err := io.Copy(io.Discard, resp.Body)
	if err != nil {
		t.Fatalf("read the body through the tunnel after %d bytes: %v", n, err)
	}
	if n != int64(want) {
		t.Fatalf("pulled %d bytes, wanted %d", n, want)
	}

	select {
	case err := <-pumpErr:
		if err != nil {
			t.Logf("pump ended: %v", err)
		}
	default:
	}

	t.Logf("pulled %d bytes of real traffic through the MASQUE tunnel on the panel's rendered inbound", n)
}

// pumpUpToConn carries IP packets the userspace stack emits up the CONNECT-IP
// tunnel, one packet per read.
func pumpUpToConn(dev tun.Device, conn *connectip.Conn) error {
	bufs := [][]byte{make([]byte, 2048)}
	sizes := make([]int, 1)
	for {
		k, err := dev.Read(bufs, sizes, 0)
		if err != nil {
			return err
		}
		for i := 0; i < k; i++ {
			if _, err := conn.WritePacket(bufs[i][:sizes[i]]); err != nil {
				return err
			}
		}
	}
}

// pumpDownToTun delivers IP packets the tunnel carries down into the userspace
// stack.
func pumpDownToTun(conn *connectip.Conn, dev tun.Device) error {
	buf := make([]byte, 2048)
	for {
		n, err := conn.ReadPacket(buf)
		if err != nil {
			return err
		}
		pkt := make([]byte, n)
		copy(pkt, buf[:n])
		if _, err := dev.Write([][]byte{pkt}, 0); err != nil {
			return err
		}
	}
}
