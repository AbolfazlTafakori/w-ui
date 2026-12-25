package singboxdriver

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/backend/agentkit"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/enginekit"
	"github.com/abolfazl/w-ui/internal/sbconf"
)

// reset points the coordinator and the data directory at a fresh temp dir, so
// tests do not share state.
func reset(t *testing.T) sbconf.Paths {
	t.Helper()
	dir := t.TempDir()
	backend.DataDir = dir
	coord = &coordinator{ifaces: map[uint]sbconf.Iface{}}
	return sbconf.NewPaths(dir)
}

func hy2Iface() *model.Interface {
	iface := &model.Interface{Protocol: model.ProtocolHysteria2, ListenPort: 8443, EndpointHost: "vpn.example"}
	iface.Name = "hy0"
	iface.ID = 7
	iface.Hysteria2 = model.JSON(model.Hysteria2Params{
		TLS: model.SingboxTLS{CertMode: model.SingboxCertInline, Cert: "C", Key: "K", ServerName: "vpn.example"},
	})
	return iface
}

func writeReport(t *testing.T, paths sbconf.Paths, r *sbconf.Report) {
	t.Helper()
	body, err := sbconf.EncodeReport(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.Dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.Report(), body, 0o640); err != nil {
		t.Fatal(err)
	}
}

func TestOpenWritesSharedState(t *testing.T) {
	paths := reset(t)
	d := New(model.ProtocolHysteria2)
	// Report present so Open does not wait for an agent.
	writeReport(t, paths, &sbconf.Report{At: 1 << 40, State: sbconf.StateRunning})

	if err := d.Open(context.Background(), hy2Iface()); err != nil {
		t.Fatalf("Open: %v", err)
	}
	raw, err := os.ReadFile(paths.State())
	if err != nil {
		t.Fatalf("no state written: %v", err)
	}
	st, err := sbconf.DecodeState(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Interfaces) != 1 || st.Interfaces[0].Protocol != "hysteria2" || st.Interfaces[0].Port != 8443 {
		t.Fatalf("state wrong: %+v", st.Interfaces)
	}
}

func TestSyncDescribesAccounts(t *testing.T) {
	paths := reset(t)
	writeReport(t, paths, &sbconf.Report{At: 1 << 40, State: sbconf.StateRunning})
	d := New(model.ProtocolHysteria2)
	if err := d.Open(context.Background(), hy2Iface()); err != nil {
		t.Fatal(err)
	}
	rep, err := d.Sync(context.Background(), []backend.DesiredAccount{
		{ID: 1, Secret: "pw1"},
		{ID: 2, Secret: "pw2"},
		{ID: 3, Secret: ""}, // no identity: left out
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Added != 2 {
		t.Errorf("added = %d, want 2", rep.Added)
	}
	raw, _ := os.ReadFile(paths.State())
	st, _ := sbconf.DecodeState(raw)
	accts := st.Interfaces[0].Accounts
	if len(accts) != 2 || accts[0].Name != model.SingboxName(1) || accts[0].Secret != "pw1" {
		t.Fatalf("accounts wrong: %+v", accts)
	}
}

// The batch covers every inbound of the engine, and is given out whole to the
// first of their drivers to ask, so none of it waits on an inbound that is gone.
func TestUsageIsTheWholeBatchOnce(t *testing.T) {
	paths := reset(t)
	writeReport(t, paths, &sbconf.Report{At: 1 << 40, State: sbconf.StateRunning})
	d := New(model.ProtocolHysteria2)
	if err := d.Open(context.Background(), hy2Iface()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Sync(context.Background(), []backend.DesiredAccount{{ID: 1, Secret: "pw1"}}); err != nil {
		t.Fatal(err)
	}
	// Report carries this interface's account and a stranger from another one.
	writeReport(t, paths, &sbconf.Report{At: 1 << 40, State: sbconf.StateRunning, Batch: "a-1", Carried: []enginekit.Carried{
		{Account: 1, Up: 10, Down: 20},
		{Account: 99, Up: 500, Down: 500},
	}})
	usage, err := d.Usage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(usage) != 2 || usage[0].Up != 10 || usage[1].Account != 99 {
		t.Fatalf("usage = %+v, want the whole batch", usage)
	}
	other := New(model.ProtocolTUIC)
	other.paths, other.iface = paths, &model.Interface{ID: 50, Protocol: model.ProtocolTUIC}
	if again, err := other.Usage(context.Background()); err != nil || len(again) != 0 {
		t.Fatalf("a second driver was given it again: %+v %v", again, err)
	}
}

func TestDestroyRemovesFromSharedState(t *testing.T) {
	paths := reset(t)
	writeReport(t, paths, &sbconf.Report{At: 1 << 40, State: sbconf.StateRunning})
	d := New(model.ProtocolHysteria2)
	if err := d.Open(context.Background(), hy2Iface()); err != nil {
		t.Fatal(err)
	}
	if err := d.Destroy(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(paths.State()); !os.IsNotExist(err) {
		t.Errorf("state should be gone after the last inbound is destroyed, err = %v", err)
	}
}

// Two inbounds share one state file; removing one leaves the other.
func TestTwoInboundsShareState(t *testing.T) {
	paths := reset(t)
	writeReport(t, paths, &sbconf.Report{At: 1 << 40, State: sbconf.StateRunning})

	a := New(model.ProtocolHysteria2)
	ifA := hy2Iface()
	if err := a.Open(context.Background(), ifA); err != nil {
		t.Fatal(err)
	}
	b := New(model.ProtocolHysteria2)
	ifB := hy2Iface()
	ifB.ID = 8
	ifB.Name = "hy1"
	ifB.ListenPort = 8444
	if err := b.Open(context.Background(), ifB); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(paths.State())
	st, _ := sbconf.DecodeState(raw)
	if len(st.Interfaces) != 2 {
		t.Fatalf("want two inbounds in the shared state, got %d", len(st.Interfaces))
	}
	if err := a.Destroy(context.Background()); err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(paths.State())
	st, _ = sbconf.DecodeState(raw)
	if len(st.Interfaces) != 1 || st.Interfaces[0].ID != 8 {
		t.Fatalf("want only inbound 8 left, got %+v", st.Interfaces)
	}
}

func TestRenderHysteria2Link(t *testing.T) {
	reset(t)
	d := New(model.ProtocolHysteria2)
	acc := &model.Account{Secret: "pw1", DeviceName: "phone"}
	prof, err := d.Render(context.Background(), acc, hy2Iface())
	if err != nil {
		t.Fatal(err)
	}
	link := string(prof.Body)
	if !strings.HasPrefix(link, "hysteria2://pw1@vpn.example:8443") {
		t.Errorf("link = %q", link)
	}
	if !strings.Contains(link, "insecure=1") || !strings.Contains(link, "sni=vpn.example") {
		t.Errorf("link missing sni/insecure: %q", link)
	}
}

// An agent that never writes its report costs an operator's open the wait it
// is given and the reconciler's retry nothing; the state is written either way.
// With the real OpenWait: the bug was ten seconds a tick.
func TestOpenOnTheReconcilersRetryDoesNotWaitForAReport(t *testing.T) {
	paths := reset(t)
	if agentkit.OpenWait < 5*time.Second {
		t.Fatalf("OpenWait = %v; this test is about the real one", agentkit.OpenWait)
	}
	d := New(model.ProtocolHysteria2)
	start := time.Now()
	err := d.Open(backend.WithNoReportWait(context.Background()), hy2Iface())
	if took := time.Since(start); took > time.Second {
		t.Fatalf("a no-wait Open took %v", took)
	}
	if err == nil {
		t.Fatal("Open succeeded with no agent")
	}
	if _, serr := os.Stat(paths.State()); serr != nil {
		t.Fatalf("the state was not written, so the agent was never started: %v", serr)
	}
}

func TestOpenWaitsForAReportWhenAnOperatorIsWaiting(t *testing.T) {
	reset(t)
	d := New(model.ProtocolHysteria2)
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := d.Open(ctx, hy2Iface())
	if took := time.Since(start); took < 500*time.Millisecond || took > 3*time.Second {
		t.Fatalf("an operator's Open took %v, want about the 600ms its context allows", took)
	}
	if err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("Open = %v, want the agent error", err)
	}
}
