package singboxagent

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/abolfazl/w-ui/internal/sbconf"
)

func anytls(id uint, port int) sbconf.Iface {
	return sbconf.Iface{ID: id, Name: "a", Protocol: "anytls", Port: port,
		Inbound:  json.RawMessage(`{"tls":{"certMode":"self","cert":"C","key":"K"}}`),
		Accounts: []sbconf.Account{{ID: id, Name: "acct", Secret: "s"}}}
}

func singAgent(t *testing.T, e *fakeEngine, in ...sbconf.Iface) (*Agent, *fakeFiles) {
	t.Helper()
	raw, err := sbconf.EncodeState(&sbconf.State{Interfaces: in})
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeFiles{state: raw, have: true}
	return New(e, f, slog.New(slog.NewTextHandler(io.Discard, nil))), f
}

// An inbound sing-box refuses, or whose port another program holds, costs that
// inbound and no other.
func TestOneBadInboundCostsOnlyItself(t *testing.T) {
	for name, e := range map[string]*fakeEngine{
		"refused":   {refuse: "2002"},
		"port held": {noStart: "2002", held: map[int]string{2002: "tcp port 2002 cannot be taken"}},
	} {
		a, f := singAgent(t, e, anytls(1, 2001), anytls(2, 2002))
		if err := a.Step(context.Background()); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.Contains(string(e.lastCfg), "2001") || strings.Contains(string(e.lastCfg), "2002") {
			t.Fatalf("%s: serving %s", name, e.lastCfg)
		}
		if f.report.State != sbconf.StateRunning || f.report.Refused[2] == "" || f.report.Refused[1] != "" {
			t.Fatalf("%s: %+v", name, f.report)
		}
		before := e.restarts
		_ = a.Step(context.Background())
		if e.restarts != before {
			t.Fatalf("%s: restarted again with nothing changed", name)
		}
	}
}

// An agent started again on what sing-box already serves restarts nothing.
func TestAnAgentStartedAgainAdoptsSingbox(t *testing.T) {
	e := &fakeEngine{}
	a, f := singAgent(t, e, anytls(1, 2001))
	_ = a.Step(context.Background())
	again := New(e, f, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := again.Step(context.Background()); err != nil || e.restarts != 1 {
		t.Fatalf("%v, %d restarts", err, e.restarts)
	}
}
