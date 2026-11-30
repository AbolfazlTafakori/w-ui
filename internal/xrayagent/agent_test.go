package xrayagent

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/abolfazl/w-ui/internal/xrayconf"
)

type fakeEngine struct {
	running    bool
	restarts   int
	lastConfig []byte
	added      []User
	removed    []string
	stopped    int
	stats      []byte
	online     []string
	addErr     error
}

func (e *fakeEngine) EnsureInstalled(context.Context) error { return nil }
func (e *fakeEngine) Restart(_ context.Context, cfg []byte) error {
	e.restarts++
	e.running = true
	e.lastConfig = cfg
	return nil
}
func (e *fakeEngine) Stop(context.Context) error { e.stopped++; e.running = false; return nil }
func (e *fakeEngine) Running() bool              { return e.running }
func (e *fakeEngine) AddUser(_ context.Context, _ string, u User) error {
	if e.addErr != nil {
		err := e.addErr
		e.addErr = nil // fails once, then recovers
		return err
	}
	e.added = append(e.added, u)
	return nil
}
func (e *fakeEngine) RemoveUser(_ context.Context, _, email string) error {
	e.removed = append(e.removed, email)
	return nil
}
func (e *fakeEngine) StatsQuery(context.Context) ([]byte, error) {
	if e.stats == nil {
		return []byte(`{"stat":[]}`), nil
	}
	return e.stats, nil
}
func (e *fakeEngine) OnlineEmails(context.Context) ([]string, error) { return e.online, nil }

type fakeFiles struct {
	state    []byte
	hasState bool
	report   *xrayconf.Report
	removed  bool
}

func (f *fakeFiles) ReadState() ([]byte, bool, error) { return f.state, f.hasState, nil }
func (f *fakeFiles) WriteReport(r *xrayconf.Report) error {
	f.report = r
	f.removed = false
	return nil
}
func (f *fakeFiles) RemoveReport() error { f.removed = true; f.report = nil; return nil }

func (f *fakeFiles) set(t *testing.T, s *xrayconf.State) {
	t.Helper()
	body, err := xrayconf.EncodeState(s)
	if err != nil {
		t.Fatal(err)
	}
	f.state, f.hasState = body, true
}

func stateOf(accounts ...xrayconf.Account) *xrayconf.State {
	return &xrayconf.State{Interface: xrayconf.Iface{
		ID: 7, Name: "xr0", Port: 443,
		Inbound:  json.RawMessage(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`),
		Accounts: accounts,
	}}
}

func acct(id uint, secret string) xrayconf.Account {
	return xrayconf.Account{ID: id, Secret: secret, Email: emailOf(id), Flow: "xtls-rprx-vision"}
}

func emailOf(id uint) string {
	switch id {
	case 1:
		return "acct-1@wui"
	case 2:
		return "acct-2@wui"
	default:
		return "acct-x@wui"
	}
}

func newAgent() (*Agent, *fakeEngine, *fakeFiles) {
	e, f := &fakeEngine{}, &fakeFiles{}
	return New(e, f, slog.New(slog.NewTextHandler(io.Discard, nil))), e, f
}

func TestParseStatsSumsPerEmailAndIgnoresTheRest(t *testing.T) {
	raw := []byte(`{"stat":[
		{"name":"user>>>acct-1@wui>>>traffic>>>uplink","value":"300"},
		{"name":"user>>>acct-1@wui>>>traffic>>>downlink","value":"700"},
		{"name":"inbound>>>inbound-7>>>traffic>>>uplink","value":"9999"},
		{"name":"user>>>acct-2@wui>>>traffic>>>downlink","value":"50"}
	]}`)
	got, err := parseStats(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got["acct-1@wui"].up != 300 || got["acct-1@wui"].down != 700 {
		t.Fatalf("acct-1: %+v", got["acct-1@wui"])
	}
	if got["acct-2@wui"].down != 50 {
		t.Fatalf("acct-2: %+v", got["acct-2@wui"])
	}
	if _, leaked := got["inbound-7"]; leaked {
		t.Error("an inbound total was counted as a user's")
	}
}

// The first pass writes the config and starts xray; it does not touch the api,
// since the config seeded every device.
func TestFirstPassStartsXrayAndSeedsDevices(t *testing.T) {
	a, e, f := newAgent()
	f.set(t, stateOf(acct(1, "uuid-1"), acct(2, "uuid-2")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if e.restarts != 1 {
		t.Fatalf("restarts = %d, want 1", e.restarts)
	}
	if len(e.added) != 0 || len(e.removed) != 0 {
		t.Fatalf("the first pass used the api: added %v removed %v", e.added, e.removed)
	}
	if f.report == nil || f.report.State != xrayconf.StateRunning {
		t.Fatalf("report: %+v", f.report)
	}
}

// A device added while the inbound is unchanged is added through the api, with
// no restart; a removed one is removed the same way.
func TestDeviceChangesGoThroughTheApiWithoutRestart(t *testing.T) {
	a, e, f := newAgent()
	f.set(t, stateOf(acct(1, "uuid-1")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Add device 2.
	f.set(t, stateOf(acct(1, "uuid-1"), acct(2, "uuid-2")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if e.restarts != 1 {
		t.Fatalf("a device change restarted xray: restarts = %d", e.restarts)
	}
	if len(e.added) != 1 || e.added[0].Email != "acct-2@wui" {
		t.Fatalf("added %v, want just acct-2", e.added)
	}
	// Remove device 1.
	f.set(t, stateOf(acct(2, "uuid-2")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(e.removed) != 1 || e.removed[0] != "acct-1@wui" {
		t.Fatalf("removed %v, want just acct-1", e.removed)
	}
}

// A device whose identity changes is removed and re-added, so the old UUID
// stops working.
func TestChangedIdentityIsReplaced(t *testing.T) {
	a, e, f := newAgent()
	f.set(t, stateOf(acct(1, "uuid-1")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.set(t, stateOf(acct(1, "uuid-1-new")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(e.removed) != 1 || e.removed[0] != "acct-1@wui" || len(e.added) != 1 || e.added[0].Secret != "uuid-1-new" {
		t.Fatalf("replace wrong: removed %v added %v", e.removed, e.added)
	}
}

// A change to the inbound's own settings rewrites the config and restarts.
func TestInboundChangeRestarts(t *testing.T) {
	a, e, f := newAgent()
	f.set(t, stateOf(acct(1, "uuid-1")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	changed := stateOf(acct(1, "uuid-1"))
	changed.Interface.Port = 8443 // a different listener
	f.set(t, changed)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if e.restarts != 2 {
		t.Fatalf("an inbound change should restart: restarts = %d", e.restarts)
	}
}

// The report carries each device's bytes mapped back from its email, and who
// is online.
func TestReportMapsUsageAndOnlineBackToAccounts(t *testing.T) {
	a, e, f := newAgent()
	e.stats = []byte(`{"stat":[
		{"name":"user>>>acct-1@wui>>>traffic>>>uplink","value":"300"},
		{"name":"user>>>acct-1@wui>>>traffic>>>downlink","value":"700"}
	]}`)
	e.online = []string{"acct-2@wui"}
	f.set(t, stateOf(acct(1, "uuid-1"), acct(2, "uuid-2")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	byAcc := map[uint]xrayconf.ReportAccount{}
	for _, r := range f.report.Accounts {
		byAcc[r.Account] = r
	}
	if byAcc[1].Up != 300 || byAcc[1].Down != 700 {
		t.Fatalf("account 1 usage: %+v", byAcc[1])
	}
	if !byAcc[2].Online {
		t.Fatalf("account 2 should be online: %+v", byAcc[2])
	}
}

// A live add xray refuses is recovered: the agent forgets the applied inbound,
// so the next pass rewrites the config and restarts, seeding every device.
func TestARefusedApiAddRecoversByRestart(t *testing.T) {
	a, e, f := newAgent()
	f.set(t, stateOf(acct(1, "uuid-1")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if e.restarts != 1 {
		t.Fatalf("restarts = %d", e.restarts)
	}
	// Add device 2, but the api refuses the add this once.
	e.addErr = errors.New("duplicate")
	f.set(t, stateOf(acct(1, "uuid-1"), acct(2, "uuid-2")))
	if err := a.Step(context.Background()); err == nil {
		t.Fatal("expected the refused add to surface")
	}
	// The next pass restarts and seeds, no api needed.
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if e.restarts != 2 {
		t.Fatalf("a refused add should have forced a restart: restarts = %d", e.restarts)
	}
}

// The inbound's variant reaches the engine with each added device, so xray is
// told the right shape -- a vmess user, not a vless one.
func TestVariantReachesTheEngine(t *testing.T) {
	a, e, f := newAgent()
	vmess := stateOf(acct(1, "uuid-1"))
	vmess.Interface.Inbound = json.RawMessage(`{"variant":"vmess","transport":"tcp","security":"tls"}`)
	f.set(t, vmess)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Add a device so the api is used, carrying the variant.
	vmess2 := stateOf(acct(1, "uuid-1"), acct(2, "uuid-2"))
	vmess2.Interface.Inbound = vmess.Interface.Inbound
	f.set(t, vmess2)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(e.added) != 1 || e.added[0].Variant != "vmess" {
		t.Fatalf("the engine was not told the variant: %+v", e.added)
	}
}

// No state means the inbound is gone: xray is stopped and the report removed.
func TestNoStateStopsXray(t *testing.T) {
	a, e, f := newAgent()
	f.set(t, stateOf(acct(1, "uuid-1")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.hasState = false
	if err := a.Step(context.Background()); err != ErrNoInbound {
		t.Fatalf("want ErrNoInbound, got %v", err)
	}
	if e.stopped != 1 || !f.removed {
		t.Fatalf("xray stopped %d times, report removed %v", e.stopped, f.removed)
	}
}
