package singboxagent

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/sbcert"
	"github.com/abolfazl/w-ui/internal/sbconf"
	"github.com/abolfazl/w-ui/internal/singboxgen"
)

// TestRealSingboxAcceptsCapabilities runs the production generator over inbounds
// that exercise the newly added capability surface (Hysteria2 gecko obfs with
// packet sizes, bbr_profile, masquerade response headers; ShadowTLS relaxed mode
// and per-SNI handshakes) and feeds the result to a real sing-box's own config
// parser via `sing-box check`. It is the authoritative proof that the schema the
// panel emits is one sing-box 1.14 actually accepts. Runs only when WUI_SB_BIN
// points at the engine binary; otherwise skipped.
//
//	WUI_SB_BIN=/usr/local/bin/sing-box go test ./internal/singboxagent/ -run TestRealSingboxAcceptsCapabilities -v
func TestRealSingboxAcceptsCapabilities(t *testing.T) {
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
	key16 := func() string {
		b := make([]byte, 16)
		rand.Read(b)
		return base64.StdEncoding.EncodeToString(b)
	}

	raw := func(v any) json.RawMessage {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}

	cases := []struct {
		name  string
		iface sbconf.Iface
	}{
		{
			name: "hy2-gecko-bbr-masq-headers",
			iface: sbconf.Iface{
				ID: 7, Name: "hy2", Protocol: "hysteria2", Port: 20701,
				Inbound: raw(model.Hysteria2Params{
					TLS: tls,
					Obfs: model.Hysteria2Obfs{
						Type: model.Hysteria2ObfsGecko, Password: "obfspw",
						MinPacketSize: 600, MaxPacketSize: 1100,
					},
					Masquerade: model.Hysteria2Masquerade{
						Type: model.Hysteria2MasqString, Status: 200, Content: "ok",
						Headers: map[string]string{"Server": "nginx", "X-Frame-Options": "DENY"},
					},
					IgnoreClientBandwidth: true,
					BBRProfile:            "aggressive",
				}),
				Accounts: []sbconf.Account{{ID: 1, Name: "acct-1", Secret: "pw1"}},
			},
		},
		{
			name: "hy2-salamander",
			iface: sbconf.Iface{
				ID: 8, Name: "hy2s", Protocol: "hysteria2", Port: 20801,
				Inbound: raw(model.Hysteria2Params{
					TLS:  tls,
					Obfs: model.Hysteria2Obfs{Type: model.Hysteria2ObfsSalamander, Password: "s"},
				}),
				Accounts: []sbconf.Account{{ID: 1, Name: "acct-1", Secret: "pw1"}},
			},
		},
		{
			name: "shadowtls-relaxed-per-sni",
			iface: sbconf.Iface{
				ID: 9, Name: "stls", Protocol: "shadowtls", Port: 20901,
				Inbound: raw(model.ShadowTLSParams{
					Handshake:     model.ShadowTLSHandshake{Server: "www.microsoft.com", Port: 443},
					CoverPassword: "cover",
					Method:        "2022-blake3-aes-128-gcm",
					ServerKey:     key16(),
					RelaxedMode:   true,
					HandshakeForServerName: []model.ShadowTLSSNIHandshake{
						{ServerName: "cdn.example", Server: "www.apple.com", Port: 443},
						{ServerName: "img.example", Server: "www.bing.com", Port: 443},
					},
				}),
				Accounts: []sbconf.Account{{ID: 1, Name: "acct-1", Secret: key16()}},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := &sbconf.State{Version: 1, Interfaces: []sbconf.Iface{c.iface}}
			cfg, notes, err := singboxgen.Config(st)
			if err != nil {
				t.Fatalf("generate: %v", err)
			}
			for _, n := range notes {
				t.Logf("note: %s", n)
			}
			dir := t.TempDir()
			path := filepath.Join(dir, "config.json")
			if err := os.WriteFile(path, cfg, 0o600); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(bin, "check", "-c", path).CombinedOutput()
			if err != nil {
				t.Fatalf("sing-box rejected the config: %v\n--- config ---\n%s\n--- sing-box ---\n%s", err, cfg, out)
			}
			t.Logf("sing-box check passed for %s", c.name)
		})
	}
}
