package xrayagent

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/xrayconf"
)

func inboundOn(id uint, port int, path string) xrayconf.Iface {
	raw, _ := json.Marshal(map[string]any{"variant": "vless", "transport": "ws", "security": "none", "path": path})
	return xrayconf.Iface{ID: id, Name: "x" + path, Port: port, Inbound: raw,
		Accounts: []xrayconf.Account{{ID: id, Secret: "s" + path, Email: "acct-" + path + "@wui"}}}
}

func agentWith(t *testing.T, e *fakeEngine, in ...xrayconf.Iface) (*Agent, *fakeFiles) {
	t.Helper()
	f := &fakeFiles{}
	f.set(t, &xrayconf.State{Interfaces: in})
	return New(e, f, slog.New(slog.NewTextHandler(io.Discard, nil))), f
}

func refuse(what string) func(string) error {
	return func(cfg string) error {
		if strings.Contains(cfg, what) {
			return errors.New("refused " + what)
		}
		return nil
	}
}

// An inbound xray will not read is left out and named, and the others served;
// it is tried again later, and put back once xray takes it.
func TestARefusedInboundLeavesTheOthersServed(t *testing.T) {
	e := &fakeEngine{checkErr: refuse("/bad")}
	a, f := agentWith(t, e, inboundOn(1, 1001, "/good"), inboundOn(2, 1002, "/bad"))
	now := time.Now()
	a.now = func() time.Time { return now }
	for range 3 {
		if err := a.Step(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if e.restarts != 1 || strings.Contains(string(e.lastConfig), "/bad") || !strings.Contains(string(e.lastConfig), "/good") {
		t.Fatalf("%d restarts, on %s", e.restarts, e.lastConfig)
	}
	if f.report.State != xrayconf.StateRunning || !strings.Contains(f.report.Refused[2], "refused") || f.report.Refused[1] != "" {
		t.Fatalf("report: %+v", f.report)
	}

	now = now.Add(2 * refusedRetry)
	if _ = a.Step(context.Background()); e.restarts != 1 {
		t.Fatal("restarted for an inbound still refused")
	}
	e.checkErr = nil
	now = now.Add(2 * refusedRetry)
	if err := a.Step(context.Background()); err != nil || e.restarts != 2 || len(f.report.Refused) != 0 {
		t.Fatalf("not put back: %v, %d restarts, %+v", err, e.restarts, f.report)
	}
}

// A port another program holds is found once xray does not stay up, and costs
// the one inbound.
func TestAHeldPortCostsOneInbound(t *testing.T) {
	e := &fakeEngine{restartErr: refuse("1002"), held: map[int]string{1002: "tcp port 1002 cannot be taken"}}
	a, f := agentWith(t, e, inboundOn(1, 1001, "/a"), inboundOn(2, 1002, "/b"))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !e.running || f.report.Refused[2] == "" {
		t.Fatalf("running=%v report=%+v", e.running, f.report)
	}
}

// Not up, and nobody to blame: back to what was served, and not tried again at
// once, since each try ends every session.
func TestAnUnexplainedFailureGoesBack(t *testing.T) {
	e := &fakeEngine{}
	a, f := agentWith(t, e, inboundOn(1, 1001, "/a"))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.restartErr = refuse("/b")
	f.set(t, &xrayconf.State{Interfaces: []xrayconf.Iface{inboundOn(1, 1001, "/a"), inboundOn(2, 1002, "/b")}})
	for range 4 {
		if err := a.Step(context.Background()); err == nil {
			t.Fatal("no error for a xray that did not stay up")
		}
	}
	if !e.running || strings.Contains(string(e.lastConfig), "/b") || e.restarts != 3 {
		t.Fatalf("running=%v after %d restarts on %s", e.running, e.restarts, e.lastConfig)
	}
	if f.report.State != xrayconf.StateFailed {
		t.Fatalf("report: %+v", f.report)
	}
}

// xray gone after it was up is said, and started again.
func TestAStoppedXrayIsStartedAgain(t *testing.T) {
	e := &fakeEngine{}
	a, f := agentWith(t, e, inboundOn(1, 1001, "/a"))
	_ = a.Step(context.Background())
	e.running = false
	_ = a.Step(context.Background())
	if err := a.Step(context.Background()); err == nil || f.report.State != xrayconf.StateFailed {
		t.Fatalf("a stopped xray was reported as %q", f.report.State)
	}
	if err := a.Step(context.Background()); err != nil || !e.running {
		t.Fatalf("not started again: %v", err)
	}
}

// An agent started again finds xray on the same config and leaves it alone, the
// devices added since xray started included.
func TestAnAgentStartedAgainAdoptsXray(t *testing.T) {
	e := &fakeEngine{}
	a, f := agentWith(t, e, inboundOn(1, 1001, "/a"))
	_ = a.Step(context.Background())
	more := inboundOn(1, 1001, "/a")
	more.Accounts = append(more.Accounts, xrayconf.Account{ID: 9, Secret: "n", Email: "acct-9@wui"})
	f.set(t, &xrayconf.State{Interfaces: []xrayconf.Iface{more}})
	_ = a.Step(context.Background())
	if e.restarts != 1 || !strings.Contains(string(e.saved), "acct-9@wui") {
		t.Fatalf("%d restarts; saved %s", e.restarts, e.saved)
	}
	again := New(e, f, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := again.Step(context.Background()); err != nil || e.restarts != 1 {
		t.Fatalf("an agent's restart restarted xray: %v, %d", err, e.restarts)
	}
}

// What the devices carried up to a restart is reported.
func TestARestartKeepsTheCount(t *testing.T) {
	e := &fakeEngine{}
	a, f := agentWith(t, e, inboundOn(1, 1001, "/a"))
	_ = a.Step(context.Background())
	e.stats = []byte(`{"stat":[{"name":"user>>>acct-/a@wui>>>traffic>>>uplink","value":"70"}]}`)
	f.set(t, &xrayconf.State{Interfaces: []xrayconf.Iface{inboundOn(1, 1003, "/a")}})
	_ = a.Step(context.Background())
	// The fake does not zero what it is asked for: once before, once after.
	if got := perAccount(f.report); len(got) != 1 || got[0].Up != 140 {
		t.Fatalf("report: %+v", got)
	}
}
