package occonf

import (
	"context"
	"io"
	"log/slog"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/radiusd"
)

// TestOpenConnectClientConnects proves the ocserv configuration the panel
// renders is one a real openconnect client signs in to and carries traffic
// through, with the agent's own RADIUS server (internal/radiusd) answering the
// logins exactly as in production. It renders the server files with Files,
// installs them in ConfDir, starts radiusd in-process on loopback, runs a real
// ocserv in the root namespace and a real openconnect client in another
// namespace over a veth underlay, and pulls 2MB through the tunnel.
//
// Needs root, ocserv, openconnect and tun; skipped otherwise. Cross-compile with
// `go test -c`, copy to a Linux box, run as root:
//
//	go test -c ./internal/occonf/ && sudo ./occonf.test -test.run TestOpenConnectClientConnects -test.v
func TestOpenConnectClientConnects(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root for network namespaces and tun")
	}
	for _, b := range []string{"ocserv", "openconnect"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skipf("%s not installed", b)
		}
	}
	if _, err := os.Stat("/dev/net/tun"); err != nil {
		t.Skip("/dev/net/tun unavailable")
	}

	const (
		srvUnder = "10.90.0.1"
		cliUnder = "10.90.0.2"
		gateway  = "10.60.0.1"
		port     = 4443
		username = "ocuser"
		password = "ocpass"
		httpPort = "8899"
	)

	cert, key, err := NewServerCert([]string{"vpn.example"})
	if err != nil {
		t.Fatal(err)
	}
	state := &State{Interface: Iface{
		ID: 1, Name: "oc0", Port: port,
		Subnet:  "10.60.0.0/24",
		Gateway: gateway,
		MTU:     1400,
		Cert:    cert,
		Key:     key,
	}}
	const radiusSecret = "radtestsecret"

	if err := os.MkdirAll(ConfDir, 0o700); err != nil {
		t.Fatal(err)
	}
	var written []string
	defer func() {
		for _, p := range written {
			os.Remove(p)
		}
	}()
	for _, f := range Files(state, radiusSecret) {
		p := filepath.Join(ConfDir, f.Name)
		if err := os.WriteFile(p, []byte(f.Body), 0o600); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
		written = append(written, p)
	}

	// The agent's own RADIUS server, on the loopback address ocserv's rendered
	// radiusclient.conf points at, answering this one account.
	lookup := func(u string) (radiusd.User, bool) {
		if u != username {
			return radiusd.User{}, false
		}
		return radiusd.User{Password: password, IP: netip.MustParseAddr("10.60.0.2")}, true
	}
	rs, err := radiusd.Listen("127.0.0.1:"+itoa(RadiusPort), []byte(radiusSecret), lookup,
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

	try("ip", "link", "del", "ocs")
	try("ip", "netns", "del", "occ")
	defer func() {
		try("ip", "link", "del", "ocs")
		try("ip", "netns", "del", "occ")
	}()

	// Underlay: server end in the root namespace (so ocserv reaches radiusd on
	// loopback), client end in its own namespace.
	run(t, "ip", "netns", "add", "occ")
	run(t, "ip", "link", "add", "ocs", "type", "veth", "peer", "name", "occ", "netns", "occ")
	run(t, "ip", "addr", "add", srvUnder+"/24", "dev", "ocs")
	run(t, "ip", "link", "set", "ocs", "up")
	run(t, "ip", "-n", "occ", "addr", "add", cliUnder+"/24", "dev", "occ")
	run(t, "ip", "-n", "occ", "link", "set", "occ", "up")
	run(t, "ip", "-n", "occ", "link", "set", "lo", "up")
	// The origin behind the server, on the gateway address, reachable through
	// the tunnel; add a route back to the client's assigned address via vpns.
	run(t, "ip", "addr", "add", gateway+"/32", "dev", "lo")
	defer try("ip", "addr", "del", gateway+"/32", "dev", "lo")

	blob := filepath.Join(t.TempDir(), "blob")
	if err := os.WriteFile(blob, make([]byte, 2_000_000), 0o644); err != nil {
		t.Fatal(err)
	}
	origin := exec.Command("python3", "-m", "http.server", httpPort, "--bind", gateway, "--directory", filepath.Dir(blob))
	if err := origin.Start(); err != nil {
		t.Fatalf("start origin: %v", err)
	}
	defer func() { origin.Process.Kill(); origin.Wait() }()

	// Real ocserv on the panel's rendered config, in the root namespace.
	oc := exec.Command("ocserv", "-f", "-c", filepath.Join(ConfDir, ConfFile))
	ocLog := &strings.Builder{}
	oc.Stdout, oc.Stderr = ocLog, ocLog
	if err := oc.Start(); err != nil {
		t.Fatalf("start ocserv: %v", err)
	}
	defer func() { oc.Process.Kill(); oc.Wait() }()
	time.Sleep(2 * time.Second)

	// Real openconnect client in the client namespace, password on stdin.
	pin := Pin(cert)
	cli := exec.Command("ip", "netns", "exec", "occ", "openconnect",
		"--servercert", pin, "--user", username, "--passwd-on-stdin", "--non-inter",
		"--interface", "vpn0", "https://"+srvUnder+":"+itoa(port))
	cli.Stdin = strings.NewReader(password + "\n")
	cliLog := &strings.Builder{}
	cli.Stdout, cli.Stderr = cliLog, cliLog
	if err := cli.Start(); err != nil {
		t.Fatalf("start openconnect: %v", err)
	}
	defer func() { cli.Process.Kill(); cli.Wait() }()

	// Wait for the client tun to get its tunnel address.
	up := false
	for i := 0; i < 30; i++ {
		time.Sleep(time.Second)
		out, _ := exec.Command("ip", "netns", "exec", "occ", "ip", "-4", "addr", "show", "dev", "vpn0").CombinedOutput()
		if strings.Contains(string(out), "10.60.0.2") {
			up = true
			break
		}
	}
	if !up {
		t.Fatalf("client tunnel never came up\n--- ocserv ---\n%s\n--- openconnect ---\n%s", ocLog, cliLog)
	}

	out, err := exec.Command("ip", "netns", "exec", "occ", "curl", "--max-time", "25",
		"-s", "-o", "/dev/null", "-w", "%{size_download}", "http://"+gateway+":"+httpPort+"/blob").CombinedOutput()
	if err != nil {
		t.Fatalf("fetch through tunnel: %v\n%s\n--- ocserv ---\n%s", err, out, ocLog)
	}
	if got := strings.TrimSpace(string(out)); got != "2000000" {
		t.Fatalf("got %q bytes through the tunnel, want 2000000\n--- ocserv ---\n%s\n--- openconnect ---\n%s", got, ocLog, cliLog)
	}
	t.Logf("pulled 2000000 bytes through a real OpenConnect tunnel on the panel's rendered config, authed by the agent's RADIUS server")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
