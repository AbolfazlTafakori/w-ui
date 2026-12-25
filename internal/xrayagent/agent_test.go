package xrayagent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/xrayconf"
)

type fakeEngine struct {
	running    bool
	restarts   int
	lastConfig []byte
	added      [][]byte // each an adu document
	removed    []string
	removedTag []string // the tag of each removal, parallel to removed
	stopped    int
	stats      []byte
	removeErr  error
	dropped    []string // "port address"
	calls      int      // to add or remove devices, however many each
	online     map[string][]string
	addErr     error

	geoCalls  int
	geoNeed   bool
	geoMode   string
	geoNotice string
	geoErr    error

	checkErr   func(cfg string) error // what xray says of a config it reads
	restartErr func(cfg string) error // and of one it is started on
	held       map[int]string         // ports another program is on
	saved      []byte
}

func (e *fakeEngine) Check(_ context.Context, cfg []byte) error {
	if e.checkErr != nil {
		return e.checkErr(string(cfg))
	}
	return nil
}
func (e *fakeEngine) Save(cfg []byte) error { e.saved = cfg; return nil }
func (e *fakeEngine) Current() []byte {
	if e.saved != nil {
		return e.saved
	}
	return e.lastConfig
}
func (e *fakeEngine) PortHeld(_ string, port int, _ []string) string { return e.held[port] }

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
	if e.restartErr != nil {
		if err := e.restartErr(string(cfg)); err != nil {
			e.running = false
			return err
		}
	}
	e.running = true
	e.lastConfig, e.saved = cfg, nil
	return nil
}
func (e *fakeEngine) Stop(context.Context) error { e.stopped++; e.running = false; return nil }
func (e *fakeEngine) Running() bool              { return e.running }
func (e *fakeEngine) AddUsers(_ context.Context, doc []byte) error {
	e.calls++
	if e.addErr != nil {
		err := e.addErr
		e.addErr = nil // fails once, then recovers
		return err
	}
	// Recorded a device at a time, whatever they came in.
	var all map[string][]map[string]any
	if err := json.Unmarshal(doc, &all); err != nil {
		return err
	}
	in := all["inbounds"][0]
	settings := in["settings"].(map[string]any)
	for _, c := range settings["clients"].([]any) {
		settings["clients"] = []any{c}
		one, _ := json.Marshal(all)
		e.added = append(e.added, one)
	}
	return nil
}
func (e *fakeEngine) RemoveUsers(_ context.Context, tag string, emails []string) error {
	e.calls++
	if e.removeErr != nil {
		err := e.removeErr
		e.removeErr = nil
		return err
	}
	for _, email := range emails {
		e.removed = append(e.removed, email)
		e.removedTag = append(e.removedTag, tag)
	}
	return nil
}
func (e *fakeEngine) Drop(_ context.Context, port int, ips []string) error {
	for _, ip := range ips {
		e.dropped = append(e.dropped, fmt.Sprint(port, " ", ip))
	}
	return nil
}
func (e *fakeEngine) Stats(context.Context) (map[string]int64, error) {
	var doc struct {
		Stat []struct {
			Name  string
			Value int64 `json:",string"`
		}
	}
	if e.stats != nil {
		if err := json.Unmarshal(e.stats, &doc); err != nil {
			return nil, err
		}
	}
	out := map[string]int64{}
	for _, s := range doc.Stat {
		out[s.Name] = s.Value
	}
	return out, nil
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

// Ack is a panel that has taken every batch it was shown.
func (f *fakeFiles) Ack() string {
	if f.report == nil {
		return ""
	}
	return f.report.Batch
}
func (f *fakeFiles) LastReport() *xrayconf.Report { return nil }

func (f *fakeFiles) set(t *testing.T, s *xrayconf.State) {
	t.Helper()
	body, err := xrayconf.EncodeState(s)
	if err != nil {
		t.Fatal(err)
	}
	f.state, f.hasState = body, true
}

func stateOf(accounts ...xrayconf.Account) *xrayconf.State {
	return &xrayconf.State{Interfaces: []xrayconf.Iface{{
		ID: 7, Name: "xr0", Port: 443,
		Inbound:  json.RawMessage(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`),
		Accounts: accounts,
	}}}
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

func TestUsageIsSummedPerEmailAndTheRestIgnored(t *testing.T) {
	got := perUser(map[string]int64{
		"user>>>acct-1@wui>>>traffic>>>uplink":   300,
		"user>>>acct-1@wui>>>traffic>>>downlink": 700,
		"inbound>>>inbound-7>>>traffic>>>uplink": 9999,
		"user>>>acct-2@wui>>>traffic>>>downlink": 50,
		"user>>>acct-3@wui>>>traffic>>>uplink":   -1,
	})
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
	changed.Interfaces[0].Port = 8443 // a different listener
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
	for _, r := range perAccount(f.report) {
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

// A few hundred customers added at once, or run out at once, are one command
// and not one each; and a cut-off xray refused is not taken for done.
func TestDevicesChangeTogetherAndARefusedCutOffIsNotForgotten(t *testing.T) {
	a, e, f := newAgent()
	many := func(n int) []xrayconf.Account {
		var out []xrayconf.Account
		for i := 1; i <= n; i++ {
			out = append(out, xrayconf.Account{ID: uint(i), Secret: fmt.Sprintf("s%d", i), Email: fmt.Sprintf("acct-%d@wui", i)})
		}
		return out
	}
	pass := func(n int) error {
		f.set(t, stateOf(many(n)...))
		return a.Step(t.Context())
	}
	if err := pass(1); err != nil {
		t.Fatal(err)
	}
	if err := pass(300); err != nil || len(e.added) != 299 || e.calls != 1 {
		t.Fatalf("299 more devices: %v, %d added in %d calls; want one call", err, len(e.added), e.calls)
	}
	e.removeErr = errors.New("xray refused")
	before := e.restarts
	if err := pass(1); err == nil {
		t.Fatal("a refused cut-off passed for done")
	}
	if err := pass(1); err != nil || e.restarts != before+1 {
		t.Fatalf("after a refused cut-off: %v, %d restarts; want one, on a config without them", err, e.restarts-before)
	}
	if strings.Contains(string(e.lastConfig), "acct-200@wui") {
		t.Error("a device cut off is still in xray's config")
	}
}

// The inbound's variant reaches the engine with each added device, so xray is
// told the right shape -- a vmess user, not a vless one.
func TestVariantReachesTheEngine(t *testing.T) {
	a, e, f := newAgent()
	vmess := stateOf(acct(1, "uuid-1"))
	vmess.Interfaces[0].Inbound = json.RawMessage(`{"variant":"vmess","transport":"tcp","security":"tls"}`)
	f.set(t, vmess)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Add a device so the api is used, carrying the variant.
	vmess2 := stateOf(acct(1, "uuid-1"), acct(2, "uuid-2"))
	vmess2.Interfaces[0].Inbound = vmess.Interfaces[0].Inbound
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
	return &xrayconf.State{Interfaces: []xrayconf.Iface{{
		ID: 7, Name: "xr0", Port: 443,
		Inbound:  json.RawMessage(inbound),
		Accounts: accounts,
	}}}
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

// vlessIface and vmessIface are two native inbounds for the multi-inbound tests.
func vlessIface(accounts ...xrayconf.Account) xrayconf.Iface {
	return stateOf(accounts...).Interfaces[0]
}

func vmessIface(accounts ...xrayconf.Account) xrayconf.Iface {
	return xrayconf.Iface{
		ID: 8, Name: "xr1", Port: 8443,
		Inbound:  json.RawMessage(`{"variant":"vmess","transport":"tcp","security":"tls"}`),
		Accounts: accounts,
	}
}

func stateOfIfaces(ifaces ...xrayconf.Iface) *xrayconf.State {
	return &xrayconf.State{Interfaces: ifaces}
}

// addedTag is the inbound tag the nth adu document was built for.
func (e *fakeEngine) addedTag(n int) string {
	var doc struct {
		Inbounds []struct {
			Tag string `json:"tag"`
		} `json:"inbounds"`
	}
	_ = json.Unmarshal(e.added[n], &doc)
	return doc.Inbounds[0].Tag
}

func step(t *testing.T, a *Agent, f *fakeFiles, s *xrayconf.State) {
	t.Helper()
	f.set(t, s)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// A second inbound appearing is one restart of the single xray, not a per-user
// api path: the new config carries both inbounds and all their devices.
func TestAddingAnInterfaceRestartsOnce(t *testing.T) {
	a, e, f := newAgent()
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1"))))
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1")), vmessIface(acct(2, "uuid-2"))))
	if e.restarts != 2 {
		t.Fatalf("restarts = %d, want the first start plus one for the new inbound", e.restarts)
	}
	if len(e.added) != 0 || len(e.removed) != 0 {
		t.Fatalf("a new inbound went through the user api: added %d removed %v", len(e.added), e.removed)
	}
	if !strings.Contains(string(e.lastConfig), `"inbound-8"`) || !strings.Contains(string(e.lastConfig), `"inbound-7"`) {
		t.Fatalf("the restart config misses an inbound: %s", e.lastConfig)
	}
	// Nothing changed since: the next pass is quiet.
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1")), vmessIface(acct(2, "uuid-2"))))
	if e.restarts != 2 {
		t.Fatalf("an unchanged state restarted xray: restarts = %d", e.restarts)
	}
}

// A device added to an inbound that did not change is a live add on that
// inbound's tag, never a restart -- the live users on every inbound stay up.
func TestUserOnUnchangedInboundIsAddedLive(t *testing.T) {
	a, e, f := newAgent()
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1")), vmessIface(acct(2, "uuid-2"))))
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1")), vmessIface(acct(2, "uuid-2"), acct(3, "uuid-3"))))
	if e.restarts != 1 {
		t.Fatalf("a device change restarted xray: restarts = %d", e.restarts)
	}
	if len(e.added) != 1 {
		t.Fatalf("added %d docs, want one", len(e.added))
	}
	if tag := e.addedTag(0); tag != "inbound-8" {
		t.Fatalf("the device went to %q, want inbound-8", tag)
	}
}

// Removing an inbound restarts xray, and the one that stays keeps its devices:
// they are seeded by the new config, with no api call.
func TestRemovingAnInterfaceRestartsAndKeepsTheRest(t *testing.T) {
	a, e, f := newAgent()
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1")), vmessIface(acct(2, "uuid-2"))))
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1"))))
	if e.restarts != 2 {
		t.Fatalf("restarts = %d, want one more for the removal", e.restarts)
	}
	if strings.Contains(string(e.lastConfig), `"inbound-8"`) || !strings.Contains(string(e.lastConfig), "uuid-1") {
		t.Fatalf("the config should keep only inbound-7 with its device: %s", e.lastConfig)
	}
	// The forgotten inbound is gone from the applied state, and the survivor
	// still diffs live afterwards.
	if _, ok := a.appliedInbound[8]; ok {
		t.Error("the removed inbound is still tracked as applied")
	}
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1"), acct(3, "uuid-3"))))
	if e.restarts != 2 || len(e.added) != 1 || e.addedTag(0) != "inbound-7" {
		t.Fatalf("a later device add should be live on inbound-7: restarts %d added %d", e.restarts, len(e.added))
	}
}

// Devices added to two different inbounds in one pass each reach their own tag,
// and a removal is addressed to its own inbound.
func TestDevicesOnDifferentInboundsGoToTheirOwnTags(t *testing.T) {
	a, e, f := newAgent()
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1")), vmessIface(acct(2, "uuid-2"))))
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1"), acct(3, "uuid-3")), vmessIface(acct(4, "uuid-4"))))
	if e.restarts != 1 {
		t.Fatalf("restarts = %d, want 1", e.restarts)
	}
	tags := map[string]int{}
	for i := range e.added {
		tags[e.addedTag(i)]++
	}
	if len(e.added) != 2 || tags["inbound-7"] != 1 || tags["inbound-8"] != 1 {
		t.Fatalf("adds by tag: %v", tags)
	}
	if len(e.removed) != 1 || e.removed[0] != "acct-2@wui" || e.removedTag[0] != "inbound-8" {
		t.Fatalf("removed %v on %v, want acct-2 on inbound-8", e.removed, e.removedTag)
	}
}

// The report covers every inbound's devices, and a state with no inbound left
// takes xray down like no state at all.
func TestReportAndIdleAcrossInterfaces(t *testing.T) {
	a, e, f := newAgent()
	e.stats = []byte(`{"stat":[
		{"name":"user>>>acct-1@wui>>>traffic>>>uplink","value":"10"},
		{"name":"user>>>acct-2@wui>>>traffic>>>downlink","value":"20"}
	]}`)
	step(t, a, f, stateOfIfaces(vlessIface(acct(1, "uuid-1")), vmessIface(acct(2, "uuid-2"))))
	byAcc := map[uint]xrayconf.ReportAccount{}
	for _, r := range perAccount(f.report) {
		byAcc[r.Account] = r
	}
	if byAcc[1].Up != 10 || byAcc[2].Down != 20 {
		t.Fatalf("report should cover both inbounds: %+v", f.report.Accounts)
	}

	f.set(t, stateOfIfaces())
	if err := a.Step(context.Background()); err != ErrNoInbound {
		t.Fatalf("want ErrNoInbound for a state with no inbound, got %v", err)
	}
	if e.stopped != 1 || !f.removed {
		t.Fatalf("xray stopped %d times, report removed %v", e.stopped, f.removed)
	}
}

// perAccount is a report as a device's one line: who is online, and what is to be
// charged.
func perAccount(r *xrayconf.Report) []xrayconf.ReportAccount {
	out := append([]xrayconf.ReportAccount(nil), r.Accounts...)
	at := map[uint]int{}
	for i, a := range out {
		at[a.Account] = i
	}
	for _, c := range r.Carried {
		i, ok := at[c.Account]
		if !ok {
			i = len(out)
			out = append(out, xrayconf.ReportAccount{Account: c.Account})
		}
		out[i].Up, out[i].Down = c.Up, c.Down
	}
	return out
}

// Cut off means cut off: what the device had open is ended with it, and one that
// goes on carrying bytes all the same has xray restarted, once, and not again
// for the next.
func TestADeviceCutOffDoesNotStayConnected(t *testing.T) {
	a, e, f := newAgent()
	now := time.Now()
	a.now = func() time.Time { return now }
	step := func(accs ...xrayconf.Account) {
		t.Helper()
		f.set(t, stateOf(accs...))
		if err := a.Step(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	step(acct(1, "u1"), acct(2, "u2"), acct(3, "u3"))
	e.online = map[string][]string{acct(2, "").Email: {"203.0.113.9", "2001:db8::1"}, acct(1, "").Email: {"198.51.100.1"}}
	step(acct(1, "u1"), acct(3, "u3"))
	if len(e.dropped) != 2 || !strings.HasSuffix(e.dropped[0], "2001:db8::1") || !strings.HasSuffix(e.dropped[1], "203.0.113.9") {
		t.Fatalf("connections ended = %v, want the cut-off device's two and nobody else's", e.dropped)
	}

	// It carries on: over UDP, say.
	e.stats = fmt.Appendf(nil, `{"stat":[{"name":"user>>>%s>>>traffic>>>uplink","value":"9"}]}`, acct(2, "").Email)
	before := e.restarts
	for range overrunPasses + 5 {
		step(acct(1, "u1"), acct(3, "u3"))
	}
	if e.restarts != before+1 {
		t.Fatalf("%d restarts over a device that stayed, want one", e.restarts-before)
	}
	for range overrunPasses + 5 {
		step(acct(1, "u1"), acct(3, "u3"))
	}
	if e.restarts != before+1 {
		t.Fatal("restarted again at once")
	}
	now = now.Add(overrunEvery)
	step(acct(1, "u1"), acct(3, "u3"))
	step(acct(1, "u1"), acct(3, "u3"))
	if e.restarts != before+2 {
		t.Fatal("never tried again")
	}

	// Switched on again, what it carries is no overrun.
	for range overrunPasses + 5 {
		step(acct(1, "u1"), acct(2, "u2"), acct(3, "u3"))
	}
	if len(a.overrun) != 0 {
		t.Errorf("a device that is back is counted as cut off: %v", a.overrun)
	}
}
