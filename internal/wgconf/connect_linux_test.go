package wgconf

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/wgkey"
)

// TestWireGuardClientConnects proves the config the panel renders for a
// WireGuard interface and its client actually carries traffic between a real
// kernel WireGuard server and a real kernel WireGuard client. It builds the
// server and client configs through the production renderers (RenderServerPlain,
// RenderClient), stands the server up in one network namespace and the client in
// another over a veth underlay, and pulls 2MB through the tunnel.
//
// It needs root and the wireguard kernel module, so it is skipped unless run as
// root on Linux with `wg` present (cross-compile with `go test -c`, copy to a
// Linux box, run as root):
//
//	go test -c ./internal/wgconf/ && sudo ./wgconf.test -test.run TestWireGuardClientConnects -test.v
func TestWireGuardClientConnects(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root for network namespaces and wireguard")
	}
	if _, err := exec.LookPath("wg"); err != nil {
		t.Skip("wg not installed")
	}
	if out, err := exec.Command("modprobe", "wireguard").CombinedOutput(); err != nil {
		t.Skipf("wireguard module unavailable: %v: %s", err, out)
	}

	srv, err := wgkey.NewPair()
	if err != nil {
		t.Fatal(err)
	}
	cli, err := wgkey.NewPair()
	if err != nil {
		t.Fatal(err)
	}
	psk, err := wgkey.GeneratePresharedKey()
	if err != nil {
		t.Fatal(err)
	}

	const (
		wgPort   = "51899"
		httpPort = "8899"
		srvUnder = "10.90.0.1"
		cliUnder = "10.90.0.2"
		srvTun   = "10.99.0.1"
		cliTun   = "10.99.0.2"
	)
	iface := &model.Interface{
		Name:         "wg0",
		Protocol:     model.ProtocolWireGuard,
		Mode:         model.ModeStandard,
		ListenPort:   51899,
		Subnet:       "10.99.0.0/24",
		EndpointHost: srvUnder,
		PrivateKey:   srv.Private.String(),
		PublicKey:    srv.Public.String(),
	}
	acc := &model.Account{
		DeviceName:   "phone",
		IP:           cliTun,
		PrivateKey:   cli.Private.String(),
		PublicKey:    cli.Public.String(),
		PresharedKey: psk.String(),
	}

	serverConf := RenderServerPlain(iface, []Peer{{
		PublicKey:    acc.PublicKey,
		PresharedKey: acc.PresharedKey,
		AllowedIP:    acc.IP + "/32",
	}})
	clientConf := RenderClient(acc, iface)

	dir := t.TempDir()
	// A 2MB blob the client fetches over the tunnel.
	blob := filepath.Join(dir, "blob")
	if err := os.WriteFile(blob, make([]byte, 2_000_000), 0o644); err != nil {
		t.Fatal(err)
	}
	// The wg/wg-quick AppArmor profile only lets these tools read configs from
	// /etc/wireguard, so the rendered configs live there (cleaned up at the end),
	// not in the temp dir.
	if err := os.MkdirAll("/etc/wireguard", 0o700); err != nil {
		t.Fatal(err)
	}
	srvConfPath := "/etc/wireguard/wgs0.conf"
	cliConfPath := "/etc/wireguard/wgc0.conf" // wg-quick names the iface from this
	if err := os.WriteFile(srvConfPath, []byte(serverConf), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cliConfPath, []byte(clientConf), 0o600); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(srvConfPath)
	defer os.Remove(cliConfPath)

	run := func(t *testing.T, name string, args ...string) {
		t.Helper()
		out, err := exec.Command(name, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
		}
	}
	try := func(name string, args ...string) {
		_ = exec.Command(name, args...).Run()
	}

	// Clean slate, then full teardown at the end.
	try("ip", "netns", "del", "wgs")
	try("ip", "netns", "del", "wgc")
	defer func() {
		try("ip", "netns", "exec", "wgc", "wg-quick", "down", cliConfPath)
		try("ip", "netns", "del", "wgs")
		try("ip", "netns", "del", "wgc")
	}()

	// Namespaces and the veth underlay between them.
	run(t, "ip", "netns", "add", "wgs")
	run(t, "ip", "netns", "add", "wgc")
	run(t, "ip", "link", "add", "vs", "type", "veth", "peer", "name", "vc")
	run(t, "ip", "link", "set", "vs", "netns", "wgs")
	run(t, "ip", "link", "set", "vc", "netns", "wgc")
	run(t, "ip", "-n", "wgs", "addr", "add", srvUnder+"/24", "dev", "vs")
	run(t, "ip", "-n", "wgc", "addr", "add", cliUnder+"/24", "dev", "vc")
	run(t, "ip", "-n", "wgs", "link", "set", "vs", "up")
	run(t, "ip", "-n", "wgc", "link", "set", "vc", "up")
	run(t, "ip", "-n", "wgs", "link", "set", "lo", "up")
	run(t, "ip", "-n", "wgc", "link", "set", "lo", "up")

	// Server WireGuard from the panel's RenderServerPlain, configured with
	// `wg setconf` the way the agent does; the address is wg-quick's job, added
	// here by hand since this side is raw.
	run(t, "ip", "-n", "wgs", "link", "add", "wg0", "type", "wireguard")
	run(t, "ip", "netns", "exec", "wgs", "wg", "setconf", "wg0", srvConfPath)
	run(t, "ip", "-n", "wgs", "addr", "add", srvTun+"/24", "dev", "wg0")
	run(t, "ip", "-n", "wgs", "link", "set", "wg0", "up")

	// Client from the panel's RenderClient, brought up by wg-quick exactly as a
	// customer's device would (it reads Address, Endpoint, AllowedIPs, keepalive).
	run(t, "ip", "netns", "exec", "wgc", "wg-quick", "up", cliConfPath)

	// Origin bound to the server's tunnel address, inside the server namespace.
	origin := exec.Command("ip", "netns", "exec", "wgs",
		"python3", "-m", "http.server", httpPort, "--bind", srvTun, "--directory", dir)
	if err := origin.Start(); err != nil {
		t.Fatalf("start origin: %v", err)
	}
	defer func() { origin.Process.Kill(); origin.Wait() }()
	time.Sleep(2 * time.Second)

	// Pull the blob through the tunnel from the client namespace.
	out, err := exec.Command("ip", "netns", "exec", "wgc", "curl", "--max-time", "20",
		"-s", "-o", "/dev/null", "-w", "%{size_download}", "http://"+srvTun+":"+httpPort+"/blob").CombinedOutput()
	if err != nil {
		hs, _ := exec.Command("ip", "netns", "exec", "wgs", "wg", "show", "wg0").CombinedOutput()
		t.Fatalf("fetch through tunnel: %v\n%s\n--- wg show ---\n%s", err, out, hs)
	}
	if got := strings.TrimSpace(string(out)); got != "2000000" {
		hs, _ := exec.Command("ip", "netns", "exec", "wgs", "wg", "show", "wg0").CombinedOutput()
		t.Fatalf("got %q bytes through the tunnel, want 2000000\n--- wg show ---\n%s", got, hs)
	}

	// The handshake must have happened for the transfer to count.
	hs, _ := exec.Command("ip", "netns", "exec", "wgs", "wg", "show", "wg0", "latest-handshakes").CombinedOutput()
	if strings.Contains(string(hs), "\t0") || strings.TrimSpace(string(hs)) == "" {
		t.Errorf("no completed handshake on the server: %s", hs)
	}
	t.Logf("pulled 2000000 bytes through a real WireGuard tunnel on the panel's rendered config")
}
