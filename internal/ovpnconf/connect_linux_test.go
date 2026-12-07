package ovpnconf

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// TestOpenVPNClientConnects proves the config the panel renders for an OpenVPN
// interface and its client actually carries traffic between a real openvpn
// server and a real openvpn client. It generates a PKI with NewPKI, materialises
// the server's files the way the driver does, renders the server config with
// RenderServer and the client profile with RenderClient (username/password,
// inline CA + tls-crypt), runs the server in one netns and the client in
// another over a veth underlay, and pulls 2MB through the tunnel.
//
// Needs root, the tun device and openvpn; skipped otherwise. Cross-compile with
// `go test -c`, copy to a Linux box, run as root:
//
//	go test -c ./internal/ovpnconf/ && sudo ./ovpnconf.test -test.run TestOpenVPNClientConnects -test.v
func TestOpenVPNClientConnects(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root for network namespaces and tun")
	}
	if _, err := exec.LookPath("openvpn"); err != nil {
		t.Skip("openvpn not installed")
	}
	if _, err := os.Stat("/dev/net/tun"); err != nil {
		t.Skip("/dev/net/tun unavailable")
	}

	const (
		srvUnder = "10.90.0.1"
		cliUnder = "10.90.0.2"
		srvTun   = "10.8.0.1"
		cliTun   = "10.8.0.2"
		httpPort = "8899"
		username = "tester1"
		secret   = "testpassword123"
	)

	pki, err := NewPKI("W-UI test CA")
	if err != nil {
		t.Fatal(err)
	}
	iface := &model.Interface{
		Name:         "ovpn0",
		Protocol:     model.ProtocolOpenVPN,
		ListenPort:   1194,
		Subnet:       "10.8.0.0/24",
		EndpointHost: srvUnder,
	}
	iface.OpenVPN.V = pki
	acc := &model.Account{Username: username, Secret: secret, IP: cliTun}

	root := t.TempDir()
	l := NewLayout(root, iface.Name)
	if err := os.MkdirAll(l.TempDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(l.ClientDir(), 0o700); err != nil {
		t.Fatal(err)
	}

	serverConf, err := RenderServer(iface, l)
	if err != nil {
		t.Fatal(err)
	}
	ccd, err := RenderClientConfig(Account{Username: username, Secret: secret, IP: cliTun}, iface.Subnet)
	if err != nil {
		t.Fatal(err)
	}
	files := []struct {
		path string
		body string
		mode os.FileMode
	}{
		{l.CACert(), pki.CACert + "\n", 0o644},
		{l.ServerCert(), pki.ServerCert + "\n", 0o644},
		{l.ServerKey(), pki.ServerKey + "\n", 0o600},
		{l.TLSCryptKey(), strings.TrimSpace(pki.TLSCryptKey) + "\n", 0o600},
		{l.AuthScript(), RenderAuthScript(l), 0o700},
		{l.Credentials(), RenderCredentials([]Account{{Username: username, Secret: secret, IP: cliTun}}), 0o600},
		{l.ServerConf(), serverConf, 0o600},
		{filepath.Join(l.ClientDir(), username), ccd, 0o600},
	}
	for _, f := range files {
		if err := os.WriteFile(f.path, []byte(f.body), f.mode); err != nil {
			t.Fatalf("write %s: %v", f.path, err)
		}
	}

	clientProfile := RenderClient(acc, iface)
	cliConf := filepath.Join(root, "client.ovpn")
	os.WriteFile(cliConf, []byte(clientProfile), 0o600)

	blob := filepath.Join(root, "blob")
	if err := os.WriteFile(blob, make([]byte, 2_000_000), 0o644); err != nil {
		t.Fatal(err)
	}

	run := func(t *testing.T, name string, args ...string) {
		t.Helper()
		out, err := exec.Command(name, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
		}
	}
	try := func(name string, args ...string) { _ = exec.Command(name, args...).Run() }

	try("ip", "netns", "del", "ovs")
	try("ip", "netns", "del", "ovc")
	defer func() {
		try("ip", "netns", "del", "ovs")
		try("ip", "netns", "del", "ovc")
	}()

	run(t, "ip", "netns", "add", "ovs")
	run(t, "ip", "netns", "add", "ovc")
	run(t, "ip", "link", "add", "vs", "type", "veth", "peer", "name", "vc")
	run(t, "ip", "link", "set", "vs", "netns", "ovs")
	run(t, "ip", "link", "set", "vc", "netns", "ovc")
	run(t, "ip", "-n", "ovs", "addr", "add", srvUnder+"/24", "dev", "vs")
	run(t, "ip", "-n", "ovc", "addr", "add", cliUnder+"/24", "dev", "vc")
	run(t, "ip", "-n", "ovs", "link", "set", "vs", "up")
	run(t, "ip", "-n", "ovc", "link", "set", "vc", "up")
	run(t, "ip", "-n", "ovs", "link", "set", "lo", "up")
	run(t, "ip", "-n", "ovc", "link", "set", "lo", "up")

	// Real openvpn server on the panel's rendered config, in the server netns.
	srv := exec.Command("ip", "netns", "exec", "ovs", "openvpn", "--config", l.ServerConf())
	srvLog := &strings.Builder{}
	srv.Stdout, srv.Stderr = srvLog, srvLog
	if err := srv.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer func() { srv.Process.Kill(); srv.Wait() }()

	// Real openvpn client on the rendered profile, in the client netns.
	cli := exec.Command("ip", "netns", "exec", "ovc", "openvpn", "--config", cliConf)
	cliLog := &strings.Builder{}
	cli.Stdout, cli.Stderr = cliLog, cliLog
	if err := cli.Start(); err != nil {
		t.Fatalf("start client: %v", err)
	}
	defer func() { cli.Process.Kill(); cli.Wait() }()

	// Wait for the client tun to come up (the TLS handshake and push take a few
	// seconds), by watching for its tunnel address inside the client netns.
	up := false
	for i := 0; i < 30; i++ {
		time.Sleep(time.Second)
		out, _ := exec.Command("ip", "netns", "exec", "ovc", "ip", "-4", "addr").CombinedOutput()
		if strings.Contains(string(out), cliTun) {
			up = true
			break
		}
	}
	if !up {
		t.Fatalf("client tunnel never came up\n--- server ---\n%s\n--- client ---\n%s", srvLog, cliLog)
	}

	origin := exec.Command("ip", "netns", "exec", "ovs",
		"python3", "-m", "http.server", httpPort, "--bind", srvTun, "--directory", root)
	if err := origin.Start(); err != nil {
		t.Fatalf("start origin: %v", err)
	}
	defer func() { origin.Process.Kill(); origin.Wait() }()
	time.Sleep(2 * time.Second)

	out, err := exec.Command("ip", "netns", "exec", "ovc", "curl", "--max-time", "25",
		"-s", "-o", "/dev/null", "-w", "%{size_download}", "http://"+srvTun+":"+httpPort+"/blob").CombinedOutput()
	if err != nil {
		t.Fatalf("fetch through tunnel: %v\n%s\n--- server ---\n%s", err, out, srvLog)
	}
	if got := strings.TrimSpace(string(out)); got != "2000000" {
		t.Fatalf("got %q bytes through the tunnel, want 2000000\n--- server ---\n%s\n--- client ---\n%s", got, srvLog, cliLog)
	}
	t.Logf("pulled 2000000 bytes through a real OpenVPN tunnel on the panel's rendered config")
}
