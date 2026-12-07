package singboxagent

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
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

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/sbcert"
	"github.com/abolfazl/w-ui/internal/sbconf"
	"github.com/abolfazl/w-ui/internal/singboxgen"
	"golang.org/x/net/proxy"
)

// TestRealSingboxClientConnects proves that the config the panel's generator
// emits for each sing-box protocol is one a real sing-box client actually
// connects through: for every protocol it builds a State, runs the production
// singboxgen.Config to produce the server config, runs a real sing-box server on
// it plus a matching real sing-box client, and pulls 2MB through the tunnel's
// SOCKS inbound. Gated on WUI_SB_BIN (a sing-box built with with_v2ray_api);
// otherwise skipped so CI without the engine stays green.
//
// ShadowTLS relays a real site's TLS handshake, so its case reaches out to
// www.microsoft.com:443 and needs outbound network on the test host.
//
//	WUI_SB_BIN=/usr/local/bin/sing-box go test ./internal/singboxagent/ -run TestRealSingboxClientConnects -v
func TestRealSingboxClientConnects(t *testing.T) {
	bin := os.Getenv("WUI_SB_BIN")
	if bin == "" {
		t.Skip("set WUI_SB_BIN to a sing-box built with with_v2ray_api")
	}

	certPEM, keyPEM, err := sbcert.SelfSigned("vpn.example")
	if err != nil {
		t.Fatal(err)
	}
	tls := model.SingboxTLS{
		ServerName: "vpn.example",
		CertMode:   model.SingboxCertSelf,
		Cert:       certPEM,
		Key:        keyPEM,
	}
	raw := func(v any) json.RawMessage {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	key16 := func() string {
		b := make([]byte, 16)
		rand.Read(b)
		return base64.StdEncoding.EncodeToString(b)
	}

	// Per-protocol: the inbound params the panel stores, the account(s), and a
	// function from server listen port to the client's outbound chain JSON.
	stlsKey := key16()
	stlsUser := key16()
	cases := []struct {
		name     string
		iface    sbconf.Iface
		outbound func(port int) string
	}{
		{
			name: "hysteria2",
			iface: sbconf.Iface{
				ID: 71, Name: "hy2", Protocol: "hysteria2", Port: freePort(t),
				Inbound: raw(model.Hysteria2Params{
					TLS:  tls,
					Obfs: model.Hysteria2Obfs{Type: model.Hysteria2ObfsSalamander, Password: "obfspw"},
				}),
				Accounts: []sbconf.Account{{ID: 1, Name: "acct-1", Secret: "pw1"}},
			},
			outbound: func(port int) string {
				return fmt.Sprintf(`{"type":"hysteria2","tag":"out","server":"127.0.0.1","server_port":%d,"password":"pw1","obfs":{"type":"salamander","password":"obfspw"},"tls":{"enabled":true,"server_name":"vpn.example","alpn":["h3"],"insecure":true}}`, port)
			},
		},
		{
			name: "tuic",
			iface: sbconf.Iface{
				ID: 72, Name: "tuic", Protocol: "tuic", Port: freePort(t),
				Inbound: raw(model.TUICParams{
					TLS:                tls,
					CongestionControl:  "bbr",
				}),
				Accounts: []sbconf.Account{{ID: 1, Name: "acct-1",
					Secret:  "11111111-1111-1111-1111-111111111111",
					Secret2: "tuicpw"}},
			},
			outbound: func(port int) string {
				return fmt.Sprintf(`{"type":"tuic","tag":"out","server":"127.0.0.1","server_port":%d,"uuid":"11111111-1111-1111-1111-111111111111","password":"tuicpw","congestion_control":"bbr","tls":{"enabled":true,"server_name":"vpn.example","alpn":["h3"],"insecure":true}}`, port)
			},
		},
		{
			name: "anytls",
			iface: sbconf.Iface{
				ID: 73, Name: "anytls", Protocol: "anytls", Port: freePort(t),
				Inbound: raw(model.AnyTLSParams{TLS: tls}),
				Accounts: []sbconf.Account{{ID: 1, Name: "acct-1", Secret: "anytlspw"}},
			},
			outbound: func(port int) string {
				return fmt.Sprintf(`{"type":"anytls","tag":"out","server":"127.0.0.1","server_port":%d,"password":"anytlspw","tls":{"enabled":true,"server_name":"vpn.example","insecure":true}}`, port)
			},
		},
		{
			name: "shadowtls",
			iface: sbconf.Iface{
				ID: 74, Name: "stls", Protocol: "shadowtls", Port: freePort(t),
				Inbound: raw(model.ShadowTLSParams{
					Handshake:     model.ShadowTLSHandshake{Server: "www.microsoft.com", Port: 443},
					CoverPassword: "coverpw",
					Method:        "2022-blake3-aes-128-gcm",
					ServerKey:     stlsKey,
				}),
				Accounts: []sbconf.Account{{ID: 1, Name: "acct-1", Secret: stlsUser}},
			},
			outbound: func(port int) string {
				// The shadowsocks outbound carries the real traffic and tunnels
				// through the shadowtls outbound by detour; the shadowtls layer
				// mimics the real handshake site, so its cert is genuine (no
				// insecure). 2022 client key is serverKey:userPassword.
				return fmt.Sprintf(`{"type":"shadowsocks","tag":"out","method":"2022-blake3-aes-128-gcm","password":%q,"detour":"stls-out","server":"127.0.0.1","server_port":%d},
				  {"type":"shadowtls","tag":"stls-out","server":"127.0.0.1","server_port":%d,"version":3,"password":"coverpw","tls":{"enabled":true,"server_name":"www.microsoft.com"}}`,
					stlsKey+":"+stlsUser, port, port)
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := &sbconf.State{Version: 1, Interfaces: []sbconf.Iface{c.iface}}
			cfg, notes, err := singboxgen.Config(st)
			if err != nil {
				t.Fatalf("generate server: %v", err)
			}
			for _, n := range notes {
				t.Logf("note: %s", n)
			}

			dir := t.TempDir()
			srvPath := filepath.Join(dir, "server.json")
			if err := os.WriteFile(srvPath, cfg, 0o600); err != nil {
				t.Fatal(err)
			}

			socksPort := freePort(t)
			clientCfg := fmt.Sprintf(`{"log":{"level":"error"},
			  "inbounds":[{"type":"socks","tag":"socks","listen":"127.0.0.1","listen_port":%d}],
			  "outbounds":[%s]}`, socksPort, c.outbound(c.iface.Port))
			cliPath := filepath.Join(dir, "client.json")
			if err := os.WriteFile(cliPath, []byte(clientCfg), 0o600); err != nil {
				t.Fatal(err)
			}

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
				Timeout: 30 * time.Second,
			}
			resp, err := hc.Get(origin.URL)
			if err != nil {
				t.Fatalf("%s: fetch through tunnel: %v", c.name, err)
			}
			n, _ := io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if n != payload {
				t.Fatalf("%s: got %d bytes through the tunnel, want %d", c.name, n, payload)
			}
			t.Logf("%s: pulled %d bytes through a real client on the panel's generated config", c.name, n)
		})
	}
}
