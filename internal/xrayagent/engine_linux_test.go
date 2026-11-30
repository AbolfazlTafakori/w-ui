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
	state := &xrayconf.State{Interface: xrayconf.Iface{
		ID: 7, Name: "xr0", Port: listenPort,
		// security "none" keeps the test free of key generation; the user
		// lifecycle it proves is the same for reality.
		Inbound:  json.RawMessage(`{"variant":"vless","transport":"tcp","security":"none"}`),
		Accounts: []xrayconf.Account{{ID: 1, Secret: "11111111-1111-1111-1111-111111111111", Email: "acct-1@wui"}},
	}}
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
	api := func(stdin string, args ...string) ([]byte, error) {
		c := exec.CommandContext(ctx, bin, append([]string{"api"}, args...)...)
		if stdin != "" {
			c.Stdin = strings.NewReader(stdin)
		}
		return c.CombinedOutput()
	}

	// Wait for the api inbound to answer, which is also xray being up on the
	// generated config.
	var up bool
	for i := 0; i < 50; i++ {
		if _, err := api("", "statsquery", "--server="+server); err == nil {
			up = true
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !up {
		t.Fatal("xray's api never answered; the config may be wrong")
	}

	tag := "inbound-7"
	// Add a second user live, through the same document the engine sends.
	add := userDoc(tag, "vless", map[string]any{"id": "22222222-2222-2222-2222-222222222222", "email": "acct-2@wui"})
	if out, err := api(add, "adu", "--server="+server); err != nil {
		t.Fatalf("adu refused a live user add: %v: %s", err, out)
	}
	// Remove it again.
	rm := userDoc(tag, "vless", map[string]any{"email": "acct-2@wui"})
	if out, err := api(rm, "rmu", "--server="+server); err != nil {
		t.Fatalf("rmu refused a live user remove: %v: %s", err, out)
	}
	// statsquery returns something parseable.
	out, err := api("", "statsquery", "--server="+server, "-reset")
	if err != nil {
		t.Fatalf("statsquery: %v: %s", err, out)
	}
	if _, err := parseStats(out); err != nil {
		t.Fatalf("statsquery output did not parse: %v: %s", err, out)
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
