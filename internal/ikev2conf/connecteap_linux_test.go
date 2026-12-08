package ikev2conf

import (
	"context"
	"io"
	"log/slog"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/radiusd"
)

// TestIKEv2EAPClientConnects proves the IKEv2 EAP-MSCHAPv2 configuration the
// panel renders is one a real IKE client signs in to, with the agent's own
// RADIUS server (internal/radiusd) answering the MSCHAPv2 exchange. It renders
// the server's files with Files (radius settings, CA, server cert/key, the
// eap-radius connection), installs them, starts radiusd in-process, runs a real
// charon server in the root namespace and a real charon-cmd client in another
// namespace over a veth underlay, and pulls 2MB through the tunnel.
//
// Needs root, strongSwan (charon, charon-cmd, swanctl); skipped otherwise.
//
//	go test -c ./internal/ikev2conf/ && sudo ./ikev2conf.test -test.run TestIKEv2EAPClientConnects -test.v
func TestIKEv2EAPClientConnects(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root for network namespaces and charon")
	}
	charon := "/usr/lib/ipsec/charon"
	if _, err := os.Stat(charon); err != nil {
		t.Skip("strongSwan charon not installed")
	}
	for _, b := range []string{"swanctl", "charon-cmd"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skipf("%s not installed", b)
		}
	}

	const (
		srvUnder     = "10.90.0.1"
		cliUnder     = "10.90.0.2"
		originIP     = "10.70.0.1"
		httpPort     = "8899"
		serverID     = "server.wui"
		username     = "user1"
		password     = "eappassword"
		radiusSecret = "radtestsecret"
	)

	ca, err := NewAuthority("wui-test")
	if err != nil {
		t.Fatal(err)
	}
	srvCert, err := ca.IssueServer([]string{serverID, srvUnder})
	if err != nil {
		t.Fatal(err)
	}
	state := &State{Interface: Iface{
		Name:       "ike0",
		Subnet:     "10.80.0.0/24",
		Gateway:    "10.80.0.1",
		Modes:      []string{ModeMSCHAPv2},
		ServerID:   serverID,
		CACert:     ca.Cert,
		ServerCert: srvCert.Cert,
		ServerKey:  srvCert.Key,
		Accounts:   []Account{{ID: 1, Username: username, Secret: password, IP: "10.80.0.2"}},
	}}

	// Install the panel's rendered files into the stock strongSwan/swanctl tree.
	swanDir := "/etc/swanctl"
	ssDir := "/etc/strongswan.d"
	var written []string
	defer func() {
		for _, p := range written {
			os.Remove(p)
		}
	}()
	place := func(dir, name, body string) string {
		d := filepath.Join(swanDir, dir)
		if dir == SettingsDir {
			d = ssDir
		}
		os.MkdirAll(d, 0o700)
		p := filepath.Join(d, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
		written = append(written, p)
		return p
	}
	var caPath string
	for _, f := range Files(state, radiusSecret) {
		p := place(f.Dir, f.Name, f.Body)
		if f.Dir == "x509ca" {
			caPath = p
		}
	}
	if caPath == "" {
		t.Fatal("no CA file emitted")
	}

	// The agent's RADIUS server answering the MSCHAPv2 login on loopback.
	lookup := func(u string) (radiusd.User, bool) {
		if u != username {
			return radiusd.User{}, false
		}
		return radiusd.User{Password: password, IP: netip.MustParseAddr("10.80.0.2")}, true
	}
	rs, err := radiusd.Listen("127.0.0.1:"+strconv.Itoa(RadiusPort), []byte(radiusSecret), lookup,
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("radiusd listen: %v", err)
	}
	defer rs.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go rs.Serve(ctx)

	run := func(t *testing.T, name string, args ...string) {
		t.Helper()
		if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
		}
	}
	try := func(name string, args ...string) { _ = exec.Command(name, args...).Run() }

	try("systemctl", "stop", "strongswan")
	try("pkill", "-f", charon)
	time.Sleep(time.Second)
	try("ip", "link", "del", "iks")
	try("ip", "netns", "del", "ikc")
	defer func() {
		try("pkill", "-f", charon)
		try("ip", "link", "del", "iks")
		try("ip", "netns", "del", "ikc")
	}()

	// Underlay: server end in root ns (to reach radiusd on loopback), client in
	// its own namespace.
	run(t, "ip", "netns", "add", "ikc")
	run(t, "ip", "link", "add", "iks", "type", "veth", "peer", "name", "ikc", "netns", "ikc")
	run(t, "ip", "addr", "add", srvUnder+"/24", "dev", "iks")
	run(t, "ip", "link", "set", "iks", "up")
	run(t, "ip", "-n", "ikc", "addr", "add", cliUnder+"/24", "dev", "ikc")
	run(t, "ip", "-n", "ikc", "link", "set", "ikc", "up")
	run(t, "ip", "-n", "ikc", "link", "set", "lo", "up")
	run(t, "ip", "addr", "add", originIP+"/32", "dev", "lo")
	defer try("ip", "addr", "del", originIP+"/32", "dev", "lo")

	blob := filepath.Join(t.TempDir(), "blob")
	if err := os.WriteFile(blob, make([]byte, 2_000_000), 0o644); err != nil {
		t.Fatal(err)
	}
	origin := exec.Command("python3", "-m", "http.server", httpPort, "--bind", originIP, "--directory", filepath.Dir(blob))
	if err := origin.Start(); err != nil {
		t.Fatalf("start origin: %v", err)
	}
	defer func() { origin.Process.Kill(); origin.Wait() }()

	// The client's EAP initiator connection and its password, loaded by the
	// client charon alongside the shared CA (both charons read /etc/swanctl).
	// charon-cmd reads the EAP password from the TTY, which a test has none of,
	// so the client is a full charon with the password in a swanctl secret.
	clientConf := `connections {
    cli {
        version = 2
        remote_addrs = ` + srvUnder + `
        vips = 0.0.0.0
        local {
            auth = eap
            eap_id = ` + username + `
        }
        remote {
            auth = pubkey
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
secrets {
    eap-` + username + ` {
        id = ` + username + `
        secret = "` + password + `"
    }
}
`
	written = append(written, place("conf.d", "zz-eap-client.conf", clientConf))
	_ = caPath

	// Server charon in the root namespace, stock config (picks up the radius
	// drop-in), loading the panel's connection and certs.
	srv := exec.Command(charon)
	srvLog := &strings.Builder{}
	srv.Stdout, srv.Stderr = srvLog, srvLog
	if err := srv.Start(); err != nil {
		t.Fatalf("start server charon: %v", err)
	}
	defer func() { srv.Process.Kill(); srv.Wait() }()
	time.Sleep(3 * time.Second)
	run(t, "swanctl", "--load-all")

	// Client charon in its own namespace + mount namespace with a private /run
	// (separate vici socket), initiating the EAP connection and pulling 2MB.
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
		t.Fatalf("client side: %v\n%s\n--- init ---\n%s\n--- server ---\n%s", err, out, init, srvLog)
	}
	if !strings.Contains(string(out), "BYTES=2000000") {
		init, _ := os.ReadFile("/tmp/ikc.init")
		t.Fatalf("tunnel did not carry 2MB: %q\n--- init ---\n%s", string(out), init)
	}
	t.Logf("pulled 2000000 bytes through a real IKEv2 EAP-MSCHAPv2 tunnel on the panel's rendered config, authed by the agent's RADIUS server")
}
