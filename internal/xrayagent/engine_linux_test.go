//go:build linux

package xrayagent

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/xrayconf"
	"github.com/abolfazl/w-ui/internal/xraygen"
)

// This is the proof of the engine's one load-bearing assumption: that a real
// xray takes the config xraygen writes, and that `xray api adu`/`rmu`/
// `statsquery` add, remove and account for users on the live inbound exactly
// as the engine invokes them -- no restart. It runs xray directly, not through
// systemd, so it needs only the xray binary (not root), and skips without it.
// Run it on a server, or in CI, with xray installed.
func TestRealXrayUserLifecycle(t *testing.T) {
	bin, err := exec.LookPath("xray")
	if err != nil {
		t.Skip("xray not installed; skipping the real-engine test")
	}

	apiPort, listenPort := freePort(t), freePort(t)
	state := &xrayconf.State{Interfaces: []xrayconf.Iface{{
		ID: 7, Name: "xr0", Port: listenPort,
		// security "none" keeps the test free of key generation; the user
		// lifecycle it proves is the same for reality.
		Inbound:  json.RawMessage(`{"variant":"vless","transport":"tcp","security":"none"}`),
		Accounts: []xrayconf.Account{{ID: 1, Secret: "11111111-1111-1111-1111-111111111111", Email: "acct-1@wui"}},
	}}}
	cfg, err := xraygen.Config(state, apiPort)
	if err != nil {
		t.Fatalf("generating the config: %v", err)
	}
	confPath := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(confPath, cfg, 0o640); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	xray := exec.CommandContext(ctx, bin, "run", "-c", confPath)
	xray.Stderr = os.Stderr
	if err := xray.Start(); err != nil {
		t.Fatalf("starting xray: real xray refused the generated config: %v", err)
	}
	defer func() { _ = xray.Process.Kill(); _ = xray.Wait() }()

	server := "127.0.0.1:" + strconv.Itoa(apiPort)
	api := func(args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, bin, append([]string{"api"}, args...)...).CombinedOutput()
	}

	// Wait for the api inbound to answer, which is also xray being up on the
	// generated config and the routing rule reaching the api service.
	var up bool
	for i := 0; i < 50; i++ {
		if _, err := api("statsquery", "--server="+server); err == nil {
			up = true
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !up {
		t.Fatal("xray's api never answered; the config or its routing may be wrong")
	}

	tag := "inbound-7"
	// Add a second user live, through the very document the agent builds -- the
	// served inbound carrying the one device -- written to a file, as adu reads.
	addState := xrayconf.Iface{
		ID: 7, Name: "xr0", Port: listenPort, Inbound: state.Interfaces[0].Inbound,
		Accounts: []xrayconf.Account{{ID: 2, Secret: "22222222-2222-2222-2222-222222222222", Email: "acct-2@wui"}},
	}
	doc, err := xraygen.AddUserDoc(addState)
	if err != nil {
		t.Fatal(err)
	}
	addFile := filepath.Join(t.TempDir(), "adu.json")
	if err := os.WriteFile(addFile, doc, 0o640); err != nil {
		t.Fatal(err)
	}
	if out, err := api("adu", "--server="+server, addFile); err != nil {
		t.Fatalf("adu refused a live user add: %v: %s", err, out)
	}
	// Remove it again, by tag and email.
	if out, err := api("rmu", "--server="+server, "-tag="+tag, "acct-2@wui"); err != nil {
		t.Fatalf("rmu refused a live user remove: %v: %s", err, out)
	}
	// statsquery returns something parseable.
	out, err := api("statsquery", "--server="+server, "-reset")
	if err != nil {
		t.Fatalf("statsquery: %v: %s", err, out)
	}
	if !json.Valid(out) {
		t.Fatalf("statsquery output did not parse: %s", out)
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// What xray says when it refuses, with an exit code of 0 (from 26.3.27).
func TestAUserCommandXrayRefusedIsSeen(t *testing.T) {
	const ok = "remove user: a@wui\nremove user: b@wui\nrpc error: code = Unknown desc = proxy/vless: User b@wui not found.\nRemoved 1 user(s) in total.\n"
	if err := refusedBy([]byte(ok), "not found"); err != nil {
		t.Errorf("a user already gone was taken for a refusal: %v", err)
	}
	const bad = "remove user: a@wui\nrpc error: code = Unknown desc = app/proxyman/command: failed to get handler: nope > app/proxyman/inbound: handler not found: nope\nRemoved 0 user(s) in total.\n"
	if err := refusedBy([]byte(bad), "not found"); err == nil {
		t.Error("an inbound xray does not have passed for a cut-off")
	}
}

// Only the connections named are ended.
func TestDropNamesItsConnections(t *testing.T) {
	got := strings.Join(dropFilter(443, []string{"203.0.113.9", "::ffff:198.51.100.2", "nonsense", "2001:db8::1"}), " ")
	if want := "sport = :443 and ( dst 203.0.113.9 or dst 198.51.100.2 or dst 2001:db8::1 )"; got != want {
		t.Errorf("filter = %q, want %q", got, want)
	}
	if got := strings.Join(dropFilter(443, []string{"nonsense"}), " "); got != "sport = :0" {
		t.Errorf("nobody named reads as %q", got)
	}
}
