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
	added      [][]byte // each an adu document
	removed    []string
	stopped    int
	stats      []byte
	online     map[string][]string
	addErr     error

	geoCalls  int
	geoNeed   bool
	geoMode   string
	geoNotice string
	geoErr    error
}

// addedUser pulls the one device out of the nth adu document the engine was
// given, as the fields a test checks.
func (e *fakeEngine) addedUser(n int) (email, id, password, flow, protocol string) {
	var doc struct {
		Inbounds []struct {
			Protocol string `json:"protocol"`
			Settings struct {
				Clients []struct {
					Email, ID, Password, Flow string
				} `json:"clients"`
			} `json:"settings"`
		} `json:"inbounds"`
	}
	_ = json.Unmarshal(e.added[n], &doc)
	in := doc.Inbounds[0]
	c := in.Settings.Clients[0]
	return c.Email, c.ID, c.Password, c.Flow, in.Protocol
}

func (e *fakeEngine) EnsureInstalled(context.Context) error { return nil }
func (e *fakeEngine) EnsureGeo(_ context.Context, mode, _ string, need bool) (string, error) {
	e.geoCalls++
	e.geoMode = mode
	e.geoNeed = need
	return e.geoNotice, e.geoErr
}
func (e *fakeEngine) Restart(_ context.Context, cfg []byte) error {
	e.restarts++
	e.running = true
	e.lastConfig = cfg
	return nil
}
func (e *fakeEngine) Stop(context.Context) error { e.stopped++; e.running = false; return nil }
func (e *fakeEngine) Running() bool              { return e.running }
func (e *fakeEngine) AddUser(_ context.Context, doc []byte) error {
	if e.addErr != nil {
		err := e.addErr
		e.addErr = nil // fails once, then recovers
		return err
	}
	e.added = append(e.added, doc)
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
func (e *fakeEngine) OnlineIPs(context.Context) (map[string][]string, error) { return e.online, nil }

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
	if email, _, _, _, _ := e.addedUser(0); len(e.added) != 1 || email != "acct-2@wui" {
		t.Fatalf("added %d docs, first email %q, want just acct-2", len(e.added), email)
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
	_, id, _, _, _ := e.addedUser(0)
	if len(e.removed) != 1 || e.removed[0] != "acct-1@wui" || len(e.added) != 1 || id != "uuid-1-new" {
		t.Fatalf("replace wrong: removed %v, added id %q", e.removed, id)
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
	// Account 2 is live from two addresses at once -- the sharing case.
	e.online = map[string][]string{"acct-2@wui": {"203.0.113.7", "198.51.100.4"}}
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
	if !byAcc[2].Online || len(byAcc[2].IPs) != 2 {
		t.Fatalf("account 2 should be online from two addresses: %+v", byAcc[2])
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

// The two online-api outputs parse: statsgetallonlineusers names the online
// devices, statsonlineiplist gives one's addresses. (Formats captured from a
// real xray.)
func TestParseOnlineUsersAndIPs(t *testing.T) {
	users := parseOnlineUsers([]byte(`{"users":["user>>>a1@wui>>>online","user>>>a2@wui>>>online","inbound>>>x>>>whatever"]}`))
	if len(users) != 2 || users[0] != "a1@wui" || users[1] != "a2@wui" {
		t.Fatalf("online users: %v", users)
	}
	ips := parseOnlineIPs([]byte(`{"ips":{"65.109.191.144":1796100264,"203.0.113.7":1796100300},"name":"user>>>a1@wui>>>online"}`))
	if len(ips) != 2 || ips[0] != "203.0.113.7" || ips[1] != "65.109.191.144" {
		t.Fatalf("online ips: %v", ips)
	}
	if len(parseOnlineUsers([]byte(`{}`))) != 0 || len(parseOnlineIPs([]byte(`{"name":"x"}`))) != 0 {
		t.Fatal("empty should yield no entries")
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
	if _, _, _, _, protocol := e.addedUser(0); len(e.added) != 1 || protocol != "vmess" {
		t.Fatalf("the adu doc did not carry the vmess inbound: protocol %q", protocol)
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

// geoState is a state whose inbound JSON a geo test sets in full.
func geoState(inbound string, accounts ...xrayconf.Account) *xrayconf.State {
	return &xrayconf.State{Interface: xrayconf.Iface{
		ID: 7, Name: "xr0", Port: 443,
		Inbound:  json.RawMessage(inbound),
		Accounts: accounts,
	}}
}

// The geo files are ensured before the (re)start, the engine is told the rule
// needs them and in which mode, and a notice is carried into the report.
func TestGeoIsEnsuredBeforeRestart(t *testing.T) {
	a, e, f := newAgent()
	e.geoNotice = "geoip.dat is old"
	f.set(t, geoState(`{"variant":"vless","transport":"tcp","security":"tls","tls":{"serverName":"a","cert":"c","key":"k"},"geo":{"mode":"auto"},"routing":{"rules":[{"outboundTag":"block","domain":["geosite:category-ads-all"]}]}}`, acct(1, "u1")))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if e.geoCalls != 1 || e.geoMode != "auto" || !e.geoNeed {
		t.Fatalf("geo not ensured right: calls=%d mode=%q need=%v", e.geoCalls, e.geoMode, e.geoNeed)
	}
	if e.restarts != 1 {
		t.Fatalf("want one restart after geo ok, got %d", e.restarts)
	}
	if f.report.Notice != "geoip.dat is old" {
		t.Errorf("geo notice not surfaced: %q", f.report.Notice)
	}
}

// A geo failure fails the pass and must NOT restart xray, so a config xray
// would reject never takes down the running inbound.
func TestGeoErrorPreventsRestart(t *testing.T) {
	a, e, f := newAgent()
	e.geoErr = errors.New("missing geoip.dat")
	f.set(t, geoState(`{"variant":"vless","transport":"tcp","security":"tls","tls":{"serverName":"a","cert":"c","key":"k"},"routing":{"rules":[{"outboundTag":"block","ip":["geoip:ir"]}]}}`, acct(1, "u1")))
	if err := a.Step(context.Background()); err == nil {
		t.Fatal("a geo failure must fail the pass")
	}
	if e.restarts != 0 {
		t.Errorf("xray must not be restarted when geo failed, got %d restarts", e.restarts)
	}
	if f.report == nil || f.report.State != xrayconf.StateFailed {
		t.Errorf("report should be failed, got %+v", f.report)
	}
}
