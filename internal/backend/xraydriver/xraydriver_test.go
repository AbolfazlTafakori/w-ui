package xraydriver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/backend/agentkit"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/enginekit"
	"github.com/abolfazl/w-ui/internal/xrayconf"
)

// errTest is a stand-in projector failure.
var errTest = errors.New("test: projector unavailable")

func inbound() *model.Interface {
	return &model.Interface{
		ID: 7, Name: "xr0", Protocol: model.ProtocolXrayNative, ListenPort: 443,
		Xray: model.JSON(model.XrayParams{
			Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityReality,
			Flow: "xtls-rprx-vision",
			Reality: model.XrayReality{
				Dest: "www.cloudflare.com:443", ServerNames: []string{"www.cloudflare.com"},
				PrivateKey: "priv", PublicKey: "pub", ShortIDs: []string{"0123abcd"},
			},
		}),
	}
}

// reset points the coordinator and the data directory at a fresh temp dir, so
// tests do not share the package's one state file. The coordinator writes to
// backend.DataDir, so the driver's paths are taken from there too.
func reset(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	backend.DataDir = dir
	coord = &coordinator{ifaces: map[uint]xrayconf.Iface{}}
}

// An inbound on the panel's certificate is served with it, takes a renewed one,
// and keeps the last while the files cannot be read; the stored row never
// holds it.
func TestThePanelsCertificateReachesTheInbound(t *testing.T) {
	d := opened(t)
	defer SetPanelCert(nil)
	iface := inbound()
	iface.EndpointHost = "vpn.example.com"
	iface.Xray.V.Security = model.XraySecurityTLS
	iface.Xray.V.TLS = model.XrayTLS{UsePanelCert: true}

	cert, ok := "ONE", true
	SetPanelCert(func(name string) (string, string, bool) {
		if name != "vpn.example.com" {
			t.Fatalf("asked for %q", name)
		}
		return cert, "KEY", ok
	})
	if p := d.effectiveParams(context.Background(), iface); p.TLS.Cert != "ONE" || p.TLS.Key != "KEY" {
		t.Fatalf("no certificate on the inbound: %+v", p.TLS)
	}
	cert = "TWO"
	if p := d.effectiveParams(context.Background(), iface); p.TLS.Cert != "TWO" {
		t.Fatalf("the renewed certificate was not taken: %+v", p.TLS)
	}
	cert, ok = "", false
	if p := d.effectiveParams(context.Background(), iface); p.TLS.Cert != "TWO" {
		t.Fatalf("the certificate was dropped with its files unreadable: %+v", p.TLS)
	}
	if iface.Xray.V.TLS.Cert != "" {
		t.Fatal("the certificate leaked into the stored inbound")
	}
}

// opened is a driver as Open leaves it, its files in a directory of the test's
// own, with no agent behind it.
func opened(t *testing.T) *Driver {
	t.Helper()
	reset(t)
	d := New()
	d.SetLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))
	d.iface = inbound()
	d.paths = xrayconf.NewPaths(backend.DataDir)
	if err := os.MkdirAll(d.paths.Dir, 0o750); err != nil {
		t.Fatal(err)
	}
	return d
}

// stateOf reads the shared state the coordinator wrote.
func stateOf(t *testing.T, d *Driver) *xrayconf.State {
	t.Helper()
	raw, err := os.ReadFile(d.paths.State())
	if err != nil {
		t.Fatal(err)
	}
	st, err := xrayconf.DecodeState(raw)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func writtenAccounts(t *testing.T, d *Driver) []xrayconf.Account {
	t.Helper()
	st := stateOf(t, d)
	if len(st.Interfaces) == 0 {
		t.Fatal("no inbound in the shared state")
	}
	return st.Interfaces[0].Accounts
}

// writeReport puts what the agent says on disk, as it says it.
func writeReport(t *testing.T, d *Driver, r xrayconf.Report) {
	t.Helper()
	body, err := xrayconf.EncodeReport(&r)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.paths.Report(), body, 0o640); err != nil {
		t.Fatal(err)
	}
}

// Two native inbounds share one state file: the coordinator merges them, so a
// second inbound never wipes the first -- the clobbering that left a server's
// other xray inbounds with no users, rejecting every client.
func TestTwoInboundsShareTheStateWithoutClobbering(t *testing.T) {
	reset(t)
	openSync := func(id uint, port int, secret string, acctID uint) *Driver {
		iface := inbound()
		iface.ID = id
		iface.ListenPort = port
		d := New()
		d.SetLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))
		d.iface = iface
		d.paths = xrayconf.NewPaths(backend.DataDir)
		_ = d.Open(backend.WithNoReportWait(context.Background()), iface) // no agent behind it
		if _, err := d.Sync(context.Background(), []backend.DesiredAccount{{ID: acctID, Secret: secret}}); err != nil {
			t.Fatal(err)
		}
		return d
	}
	d1 := openSync(7, 443, "uuid-7", 1)
	openSync(9, 8443, "uuid-9", 2)

	st := stateOf(t, d1)
	if len(st.Interfaces) != 2 {
		t.Fatalf("both inbounds should be in the shared state, got %d", len(st.Interfaces))
	}
	byID := map[uint]xrayconf.Iface{}
	for _, i := range st.Interfaces {
		byID[i.ID] = i
	}
	if byID[7].Port != 443 || len(byID[7].Accounts) != 1 || byID[7].Accounts[0].ID != 1 {
		t.Fatalf("first inbound lost its account: %+v", byID[7])
	}
	if byID[9].Port != 8443 || len(byID[9].Accounts) != 1 || byID[9].Accounts[0].ID != 2 {
		t.Fatalf("second inbound wrong: %+v", byID[9])
	}
}

func TestAnUnopenedDriverRefusesToSync(t *testing.T) {
	if _, err := New().Sync(context.Background(), nil); err != backend.ErrNotOpen {
		t.Fatalf("want ErrNotOpen, got %v", err)
	}
}

// Sync describes exactly the devices given, with a stable email and the
// inbound's flow, and the diff report says what changed. The inbound itself is
// carried opaque, to be handed to the agent.
func TestSyncDescribesDevicesWithStableEmailAndFlow(t *testing.T) {
	d := opened(t)
	rep, err := d.Sync(context.Background(), []backend.DesiredAccount{
		{ID: 1, Secret: "uuid-1"},
		{ID: 8, Secret: "uuid-8"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := writtenAccounts(t, d)
	if len(got) != 2 || got[0].ID != 1 || got[1].ID != 8 || rep.Added != 2 {
		t.Fatalf("described %+v, report %+v", got, rep)
	}
	if got[0].Email != "acct-1@wui" || got[0].Flow != "xtls-rprx-vision" {
		t.Fatalf("email/flow wrong: %+v", got[0])
	}

	// Again with one changed and one gone: the report says so.
	rep, err = d.Sync(context.Background(), []backend.DesiredAccount{{ID: 1, Secret: "uuid-1-new"}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Updated != 1 || rep.Removed != 1 || rep.Added != 0 {
		t.Fatalf("report %+v", rep)
	}
}

// A device with no identity, or one whose identity repeats, is left out rather
// than written as a broken client.
func TestSyncLeavesOutEmptyAndDuplicateIdentities(t *testing.T) {
	d := opened(t)
	if _, err := d.Sync(context.Background(), []backend.DesiredAccount{
		{ID: 1, Secret: "dup"},
		{ID: 2, Secret: ""},
		{ID: 3, Secret: "dup"},
	}); err != nil {
		t.Fatal(err)
	}
	if got := writtenAccounts(t, d); len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("described %+v, want only account 1", got)
	}
}

// Usage is the report's batch, given out once however often it is read: the
// panel asks every two seconds, and an agent that has stopped leaves the same
// report there.
func TestUsageReadsTheReport(t *testing.T) {
	d := opened(t)
	writeReport(t, d, xrayconf.Report{
		At: time.Now().Unix(), State: xrayconf.StateRunning,
		Batch: "a-1", Carried: []enginekit.Carried{{Account: 1, Up: 300, Down: 700}},
	})
	u, err := d.Usage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(u) != 1 || u[0].Account != 1 || u[0].Up != 300 || u[0].Down != 700 {
		t.Fatalf("usage %+v", u)
	}
	if again, err := d.Usage(context.Background()); err != nil || len(again) != 0 {
		t.Fatalf("charged twice: %+v %v", again, err)
	}
}

// Stats is who the agent says is online, with their endpoint for the sharing
// detector; an offline device is not reported as connected.
func TestStatsReadsWhoIsOnline(t *testing.T) {
	d := opened(t)
	// The report covers every native inbound; this driver reports only its own.
	d.accountIDs = map[uint]bool{1: true, 2: true}
	writeReport(t, d, xrayconf.Report{
		At: time.Now().Unix(), State: xrayconf.StateRunning,
		Accounts: []xrayconf.ReportAccount{
			{Account: 1, Online: true, IPs: []string{"203.0.113.7", "198.51.100.4"}},
			{Account: 2, Online: false},
		},
	})
	s, err := d.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// One reading per online address, so the sharing detector counts both.
	if len(s) != 2 || s[0].AccountID != 1 || s[1].AccountID != 1 {
		t.Fatalf("stats %+v", s)
	}
	seen := map[string]bool{s[0].Endpoint: true, s[1].Endpoint: true}
	if !seen["203.0.113.7"] || !seen["198.51.100.4"] {
		t.Fatalf("both addresses should be reported: %+v", s)
	}
}

// Health is the agent's report, fresh: a stale report is no agent.
func TestHealthFollowsTheReport(t *testing.T) {
	d := opened(t)
	writeReport(t, d, xrayconf.Report{At: time.Now().Unix(), State: xrayconf.StateRunning})
	if err := d.Health(context.Background()); err != nil {
		t.Fatalf("a fresh running report should be healthy: %v", err)
	}
	// An hour-old report means the agent is not running.
	writeReport(t, d, xrayconf.Report{At: time.Now().Add(-time.Hour).Unix(), State: xrayconf.StateRunning})
	if d.Health(context.Background()) == nil {
		t.Fatal("an hour-old report was taken as the agent running")
	}
	// A failed report surfaces the agent's reason.
	writeReport(t, d, xrayconf.Report{At: time.Now().Unix(), State: xrayconf.StateFailed, Error: "boom"})
	if err := d.Health(context.Background()); err == nil {
		t.Fatal("a failed report should be an error")
	}
}

func TestAnUnopenedDriverIsNotHealthy(t *testing.T) {
	if err := New().Health(context.Background()); err != backend.ErrNotOpen {
		t.Fatalf("want ErrNotOpen, got %v", err)
	}
}

// readInboundParams decodes the XrayParams the driver wrote into the state.
func readInboundParams(t *testing.T, d *Driver) model.XrayParams {
	t.Helper()
	st := stateOf(t, d)
	if len(st.Interfaces) == 0 {
		t.Fatal("no inbound in the shared state")
	}
	var p model.XrayParams
	if err := json.Unmarshal(st.Interfaces[0].Inbound, &p); err != nil {
		t.Fatalf("inbound not readable: %v", err)
	}
	return p
}

// On "global" the panel's routing is overlaid, and never leaks back into the
// stored interface (the overlay is on a copy).
func TestGlobalRoutingOverlaid(t *testing.T) {
	prev := globalRouting
	t.Cleanup(func() { globalRouting = prev })

	d := opened(t)
	d.iface.Xray.V.RoutingMode = model.XrayRoutingGlobal
	globalRouting = func(context.Context) (model.XrayRouting, error) {
		return model.XrayRouting{Rules: []model.XrayRoutingRule{{OutboundTag: "block", Domain: []string{"ads.example"}}}}, nil
	}
	if _, err := d.Sync(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	p := readInboundParams(t, d)
	if len(p.Routing.Rules) != 1 || p.Routing.Rules[0].OutboundTag != "block" {
		t.Fatalf("global routing not overlaid: %+v", p.Routing)
	}
	if len(d.iface.Xray.V.Routing.Rules) != 0 {
		t.Error("the overlay leaked into the stored interface")
	}
}

// A projector error leaves the inbound's own routing in place rather than
// dropping it (or the inbound).
func TestGlobalRoutingErrorKeepsOwn(t *testing.T) {
	prev := globalRouting
	t.Cleanup(func() { globalRouting = prev })

	d := opened(t)
	d.iface.Xray.V.RoutingMode = model.XrayRoutingGlobal
	d.iface.Xray.V.Routing = model.XrayRouting{Rules: []model.XrayRoutingRule{{OutboundTag: "direct", Domain: []string{"keep.me"}}}}
	globalRouting = func(context.Context) (model.XrayRouting, error) {
		return model.XrayRouting{}, errTest
	}
	if _, err := d.Sync(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	p := readInboundParams(t, d)
	if len(p.Routing.Rules) != 1 || p.Routing.Rules[0].Domain[0] != "keep.me" {
		t.Fatalf("on projector error the inbound should keep its own routing: %+v", p.Routing)
	}
}

// "custom" uses the inbound's own routing even when a global projector is set.
func TestCustomModeIgnoresGlobal(t *testing.T) {
	prev := globalRouting
	t.Cleanup(func() { globalRouting = prev })

	globalRouting = func(context.Context) (model.XrayRouting, error) {
		return model.XrayRouting{Rules: []model.XrayRoutingRule{{OutboundTag: "block"}}}, nil
	}
	d := opened(t)
	d.iface.Xray.V.RoutingMode = model.XrayRoutingCustom
	d.iface.Xray.V.Routing = model.XrayRouting{Rules: []model.XrayRoutingRule{{OutboundTag: "direct", Domain: []string{"mine.only"}}}}
	if _, err := d.Sync(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	p := readInboundParams(t, d)
	if len(p.Routing.Rules) != 1 || p.Routing.Rules[0].Domain[0] != "mine.only" {
		t.Fatalf("custom mode must use the inbound's own routing: %+v", p.Routing)
	}
}

// An agent that never writes its report costs an operator's open the wait it
// is given, and costs the reconciler's retry nothing -- the state is written
// either way, since that is what starts the agent. Run with the real OpenWait:
// the bug was ten seconds a tick.
func TestOpenOnTheReconcilersRetryDoesNotWaitForAReport(t *testing.T) {
	reset(t)
	if agentkit.OpenWait < 5*time.Second {
		t.Fatalf("OpenWait = %v; this test is about the real one", agentkit.OpenWait)
	}

	d := New()
	d.SetLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))
	start := time.Now()
	err := d.Open(backend.WithNoReportWait(context.Background()), inbound())
	if took := time.Since(start); took > time.Second {
		t.Fatalf("a no-wait Open took %v", took)
	}
	if !errors.Is(err, ErrNoAgent) {
		t.Fatalf("Open = %v, want ErrNoAgent", err)
	}
	if !fileExists(d.paths.State()) {
		t.Fatal("the state was not written, so the agent was never started")
	}
}

// The first open of a new interface, with an operator waiting, still waits for
// the agent -- up to what its context allows.
func TestOpenWaitsForAReportWhenAnOperatorIsWaiting(t *testing.T) {
	reset(t)
	d := New()
	d.SetLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))

	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := d.Open(ctx, inbound())
	if took := time.Since(start); took < 500*time.Millisecond || took > 3*time.Second {
		t.Fatalf("an operator's Open took %v, want about the 600ms its context allows", took)
	}
	if !errors.Is(err, ErrNoAgent) {
		t.Fatalf("Open = %v, want ErrNoAgent", err)
	}
}
