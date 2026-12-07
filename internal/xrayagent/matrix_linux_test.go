//go:build linux

package xrayagent

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/xrayconf"
	"github.com/abolfazl/w-ui/internal/xraygen"
)

// TestRealXrayServesEveryTransport generates, through the production generator,
// an inbound for every xray variant over every transport (security "none", which
// needs no drawn keys and whose user lifecycle is the same for TLS and Reality)
// and proves a real xray accepts the config, comes up, and serves a live user on
// it. It is the breadth proof across the transport matrix; the TLS/Reality
// handshake and a real client tunnel are the depth proof (connect test).
//
//	go test ./internal/xrayagent/ -run TestRealXrayServesEveryTransport -v
func TestRealXrayServesEveryTransport(t *testing.T) {
	bin, err := exec.LookPath("xray")
	if err != nil {
		t.Skip("xray not installed; skipping the real-engine matrix")
	}

	ssKey := func() string {
		b := make([]byte, 16)
		rand.Read(b)
		return base64.StdEncoding.EncodeToString(b)
	}

	type combo struct {
		variant, transport string
		inbound            string
		secret             string
	}
	uuid := "11111111-1111-1111-1111-111111111111"
	var combos []combo
	for _, tr := range []string{"tcp", "ws", "grpc", "httpupgrade", "xhttp"} {
		stream := ""
		switch tr {
		case "ws", "httpupgrade", "xhttp":
			stream = `,"path":"/wui"`
		case "grpc":
			stream = `,"serviceName":"wuigrpc"`
		}
		for _, v := range []string{"vless", "vmess", "trojan"} {
			combos = append(combos, combo{v, tr,
				fmt.Sprintf(`{"variant":%q,"transport":%q,"security":"none"%s}`, v, tr, stream),
				map[string]string{"vless": uuid, "vmess": uuid, "trojan": "trojanpw"}[v]})
		}
	}
	// Shadowsocks rides tcp with a 2022 AEAD; its key, not a UUID, is the secret.
	combos = append(combos, combo{"shadowsocks", "tcp",
		fmt.Sprintf(`{"variant":"shadowsocks","transport":"tcp","security":"none","method":"2022-blake3-aes-128-gcm","ssPassword":%q}`, ssKey()),
		ssKey()})

	// Reality (vless over tcp/grpc, with and without the vision flow) proves the
	// generator's Reality server config is one xray accepts and serves users on.
	// The private key is xray's own, so it is a key this xray derives correctly.
	realityPriv, _ := xrayX25519(t, bin)
	for _, tr := range []string{"tcp", "grpc"} {
		stream := ""
		if tr == "grpc" {
			stream = `,"serviceName":"wuire"`
		}
		flow := ""
		if tr == "tcp" {
			flow = `,"flow":"xtls-rprx-vision"`
		}
		combos = append(combos, combo{"vless", tr + "/reality",
			fmt.Sprintf(`{"variant":"vless","transport":%q,"security":"reality"%s%s,"reality":{"dest":"www.microsoft.com:443","serverNames":["www.microsoft.com"],"privateKey":%q,"shortIds":["0123456789abcdef"]}}`, tr, flow, stream, realityPriv),
			uuid})
	}

	for _, c := range combos {
		name := c.variant + "/" + c.transport
		t.Run(name, func(t *testing.T) {
			apiPort, listenPort := freePort(t), freePort(t)
			state := &xrayconf.State{Interface: xrayconf.Iface{
				ID: 7, Name: "xr0", Port: listenPort,
				Inbound:  []byte(c.inbound),
				Accounts: []xrayconf.Account{{ID: 1, Secret: c.secret, Email: "acct-1@wui"}},
			}}
			cfg, err := xraygen.Config(state, apiPort)
			if err != nil {
				t.Fatalf("generate %s: %v", name, err)
			}
			confPath := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(confPath, cfg, 0o640); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			xray := exec.CommandContext(ctx, bin, "run", "-c", confPath)
			xray.Stderr = os.Stderr
			if err := xray.Start(); err != nil {
				t.Fatalf("%s: real xray refused the config: %v", name, err)
			}
			defer func() { _ = xray.Process.Kill(); _ = xray.Wait() }()

			server := fmt.Sprintf("127.0.0.1:%d", apiPort)
			api := func(args ...string) ([]byte, error) {
				return exec.CommandContext(ctx, bin, append([]string{"api"}, args...)...).CombinedOutput()
			}
			up := false
			for i := 0; i < 50; i++ {
				if _, err := api("statsquery", "--server="+server); err == nil {
					up = true
					break
				}
				time.Sleep(200 * time.Millisecond)
			}
			if !up {
				t.Fatalf("%s: xray's api never answered; config or routing wrong", name)
			}
			// Add and remove a live user, proving the inbound actually serves.
			addState := &xrayconf.State{Interface: xrayconf.Iface{
				ID: 7, Name: "xr0", Port: listenPort, Inbound: []byte(c.inbound),
				Accounts: []xrayconf.Account{{ID: 2, Secret: secondSecret(c.variant, ssKey), Email: "acct-2@wui"}},
			}}
			doc, err := xraygen.AddUserDoc(addState)
			if err != nil {
				t.Fatalf("%s: add-user doc: %v", name, err)
			}
			addFile := filepath.Join(t.TempDir(), "adu.json")
			os.WriteFile(addFile, doc, 0o640)
			if out, err := api("adu", "--server="+server, addFile); err != nil {
				t.Fatalf("%s: adu refused a live user add: %v: %s", name, err, out)
			}
			if out, err := api("rmu", "--server="+server, "-tag=inbound-7", "acct-2@wui"); err != nil {
				t.Fatalf("%s: rmu refused a live user remove: %v: %s", name, err, out)
			}
			t.Logf("%s: xray accepted the config, came up, and served a live user", name)
		})
	}
}

func secondSecret(variant string, ssKey func() string) string {
	switch variant {
	case "trojan":
		return "trojanpw2"
	case "shadowsocks":
		return ssKey()
	default:
		return "22222222-2222-2222-2222-222222222222"
	}
}
