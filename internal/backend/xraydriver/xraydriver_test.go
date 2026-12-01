package xraydriver

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/xrayconf"
)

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

// opened is a driver as Open leaves it, its files in a directory of the test's
// own, with no agent behind it.
func opened(t *testing.T) *Driver {
	t.Helper()
	d := New()
	d.SetLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))
	d.iface = inbound()
	d.paths = xrayconf.NewPaths(t.TempDir())
	if err := os.MkdirAll(d.paths.Dir, 0o750); err != nil {
		t.Fatal(err)
	}
	return d
}

func writtenAccounts(t *testing.T, d *Driver) []xrayconf.Account {
	t.Helper()
	st, err := readState(d.paths)
	if err != nil {
		t.Fatal(err)
	}
	return st.Interface.Accounts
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

// Usage is what the agent reported each device carried since the last report:
// the self-metered bytes, with the idle ones left out.
func TestUsageReadsTheReport(t *testing.T) {
	d := opened(t)
	writeReport(t, d, xrayconf.Report{
		At: time.Now().Unix(), State: xrayconf.StateRunning,
		Accounts: []xrayconf.ReportAccount{
			{Account: 1, Up: 300, Down: 700},
			{Account: 2, Up: 0, Down: 0}, // idle: left out
		},
	})
	u, err := d.Usage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(u) != 1 || u[0].Account != 1 || u[0].Up != 300 || u[0].Down != 700 {
		t.Fatalf("usage %+v", u)
	}
}

// Stats is who the agent says is online, with their endpoint for the sharing
// detector; an offline device is not reported as connected.
func TestStatsReadsWhoIsOnline(t *testing.T) {
	d := opened(t)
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
