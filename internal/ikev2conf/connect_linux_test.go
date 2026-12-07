package ikev2conf

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestIKEv2PSKClientConnects proves the swanctl configuration the panel renders
// for an IKEv2 PSK interface is one a real strongSwan client establishes a
// tunnel on and carries traffic through. It renders the server's connection,
// pool and secret with Files (the production path), installs them in the stock
// swanctl config dir, and runs two real charon daemons -- a responder shaped by
// the panel's config and an initiator -- each in its own network namespace over
// a veth underlay, then pulls 2MB through the tunnel.
//
// A custom STRONGSWAN_CONF aborts on this strongSwan build, so each side runs
// the stock /etc/strongswan.conf but in its own mount namespace with a private
// tmpfs /run, which gives each charon its own vici socket.
//
// Needs root, strongSwan (charon + swanctl) and the netlink/tun stack; skipped
// otherwise. Cross-compile with `go test -c`, copy to a Linux box, run as root:
//
//	go test -c ./internal/ikev2conf/ && sudo ./ikev2conf.test -test.run TestIKEv2PSKClientConnects -test.v
func TestIKEv2PSKClientConnects(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root for network namespaces and charon")
	}
	charon := "/usr/lib/ipsec/charon"
	if _, err := os.Stat(charon); err != nil {
		t.Skip("strongSwan charon not installed")
	}
	if _, err := exec.LookPath("swanctl"); err != nil {
		t.Skip("swanctl not installed")
	}
	confDir := "/etc/swanctl/conf.d"
	if _, err := os.Stat(confDir); err != nil {
		t.Skip("stock swanctl conf.d missing")
	}

	const (
		srvUnder = "10.90.0.1"
		cliUnder = "10.90.0.2"
		originIP = "10.70.0.1"
		httpPort = "8899"
		serverID = "server.wui"
		username = "user1"
		secret   = "testpsk123"
	)

	// The server's connection, pool and secret, rendered by the production
	// path, shaped exactly as the agent writes them.
	state := &State{Interface: Iface{
		Name:     "ike0",
		Subnet:   "10.80.0.0/24",
		Gateway:  "10.80.0.1",
		Modes:    []string{ModePSK},
		ServerID: serverID,
		Accounts: []Account{{ID: 1, Username: username, Secret: secret, IP: "10.80.0.2"}},
	}}
	panelFiles := Files(state, "")

	// The client initiator connection is the test's own; its PSK is the same
	// account secret the panel's secret holds (both charons read this dir).
	clientConf := `connections {
    cli {
        version = 2
        remote_addrs = ` + srvUnder + `
        vips = 0.0.0.0
        local {
            auth = psk
            id = ` + username + `
        }
        remote {
            auth = psk
            id = ` + serverID + `
        }
        children {
            cc {
                remote_ts = ` + originIP + `/32
                esp_proposals = aes256gcm16,default
                start_action = none
            }
        }
    }
}
`

	// Install the rendered files and the client conn, all cleaned up after.
	var written []string
	cleanupFiles := func() {
		for _, p := range written {
			os.Remove(p)
		}
	}
	defer cleanupFiles()
	writeConf := func(name, body string) {
		p := filepath.Join(confDir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
		written = append(written, p)
	}
	for _, f := range panelFiles {
		// Only the swanctl conf.d files matter for PSK (no certs); install those.
		if f.Dir == "conf.d" {
			writeConf("zz-wui-"+f.Name, f.Body)
		}
	}
	writeConf("zz-wui-client.conf", clientConf)

	run := func(t *testing.T, name string, args ...string) {
		t.Helper()
		if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
		}
	}
	try := func(name string, args ...string) { _ = exec.Command(name, args...).Run() }

	// No stray system charon on the default socket.
	try("systemctl", "stop", "strongswan")
	try("pkill", "-f", charon)
	time.Sleep(time.Second)

	try("ip", "netns", "del", "iks")
	try("ip", "netns", "del", "ikc")
	defer func() {
		try("pkill", "-f", charon)
		try("ip", "netns", "del", "iks")
		try("ip", "netns", "del", "ikc")
	}()

	run(t, "ip", "netns", "add", "iks")
	run(t, "ip", "netns", "add", "ikc")
	run(t, "ip", "link", "add", "vs", "type", "veth", "peer", "name", "vc")
	run(t, "ip", "link", "set", "vs", "netns", "iks")
	run(t, "ip", "link", "set", "vc", "netns", "ikc")
	run(t, "ip", "-n", "iks", "addr", "add", srvUnder+"/24", "dev", "vs")
	run(t, "ip", "-n", "ikc", "addr", "add", cliUnder+"/24", "dev", "vc")
	run(t, "ip", "-n", "iks", "link", "set", "vs", "up")
	run(t, "ip", "-n", "ikc", "link", "set", "vc", "up")
	run(t, "ip", "-n", "iks", "link", "set", "lo", "up")
	run(t, "ip", "-n", "ikc", "link", "set", "lo", "up")
	// The origin lives behind the server, reachable only through the tunnel.
	run(t, "ip", "-n", "iks", "addr", "add", originIP+"/32", "dev", "lo")

	blob := filepath.Join(t.TempDir(), "blob")
	if err := os.WriteFile(blob, make([]byte, 2_000_000), 0o644); err != nil {
		t.Fatal(err)
	}
	blobDir := filepath.Dir(blob)

	// Server side: own mount ns + private /run, stock charon, load the panel's
	// config, serve the blob behind the tunnel.
	serverScript := `set -e
mount -t tmpfs none /run
` + charon + ` >/tmp/iks.log 2>&1 &
sleep 3
swanctl --load-all >/tmp/iks.load 2>&1
python3 -m http.server ` + httpPort + ` --bind ` + originIP + ` --directory ` + blobDir + ` >/dev/null 2>&1 &
sleep 120
`
	srv := exec.Command("ip", "netns", "exec", "iks", "unshare", "--mount", "--propagation", "private", "bash", "-c", serverScript)
	if err := srv.Start(); err != nil {
		t.Fatalf("start server side: %v", err)
	}
	defer func() { srv.Process.Kill(); srv.Wait() }()

	// Client side: own mount ns + private /run, stock charon, initiate, pull.
	clientScript := `set -e
mount -t tmpfs none /run
` + charon + ` >/tmp/ikc.log 2>&1 &
sleep 4
swanctl --load-all >/tmp/ikc.load 2>&1
swanctl --initiate --child cc >/tmp/ikc.init 2>&1
sleep 2
curl --max-time 20 -s -o /dev/null -w "BYTES=%{size_download}" http://` + originIP + `:` + httpPort + `/blob
`
	out, err := exec.Command("ip", "netns", "exec", "ikc", "unshare", "--mount", "--propagation", "private", "bash", "-c", clientScript).CombinedOutput()
	if err != nil {
		init, _ := os.ReadFile("/tmp/ikc.init")
		t.Fatalf("client side: %v\n%s\n--- init ---\n%s", err, out, init)
	}
	if !strings.Contains(string(out), "BYTES=2000000") {
		init, _ := os.ReadFile("/tmp/ikc.init")
		t.Fatalf("tunnel did not carry 2MB: %q\n--- init ---\n%s", string(out), init)
	}
	t.Logf("pulled 2000000 bytes through a real IKEv2 PSK tunnel on the panel's rendered config")
}
