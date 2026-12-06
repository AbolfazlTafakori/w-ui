package masqueagent

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"

	"github.com/abolfazl/w-ui/internal/masqueconf"
)

// fakeEngine records what the agent asks of the MASQUE server and returns canned
// usage.
type fakeEngine struct {
	installs   int
	reconciles int
	stops      int
	lastWant   *masqueconf.State
	usage      []masqueconf.ReportAccount
	usageErr   error
}

func (e *fakeEngine) EnsureInstalled(context.Context) error { e.installs++; return nil }
func (e *fakeEngine) Reconcile(_ context.Context, want *masqueconf.State) error {
	e.reconciles++
	e.lastWant = want
	return nil
}
func (e *fakeEngine) Stop(context.Context) error { e.stops++; return nil }
func (e *fakeEngine) Running() bool              { return true }
func (e *fakeEngine) Usage(context.Context) ([]masqueconf.ReportAccount, error) {
	return e.usage, e.usageErr
}

// fakeFiles holds the state in memory and captures the report.
type fakeFiles struct {
	state      []byte
	have       bool
	report     *masqueconf.Report
	reportGone bool
}

func (f *fakeFiles) ReadState() ([]byte, bool, error) { return f.state, f.have, nil }
func (f *fakeFiles) WriteReport(r *masqueconf.Report) error {
	f.report = r
	f.reportGone = false
	return nil
}
func (f *fakeFiles) RemoveReport() error { f.reportGone = true; return nil }

func stateRaw(t *testing.T, accounts ...masqueconf.Account) []byte {
	t.Helper()
	st := &masqueconf.State{Interfaces: []masqueconf.Iface{{
		ID: 7, Name: "m", Port: 8443, Subnet: "10.9.0.0/24", MTU: 1280,
		Inbound:  json.RawMessage(`{"tls":{"certMode":"inline","cert":"C","key":"K"}}`),
		Accounts: accounts,
	}}}
	raw, err := masqueconf.EncodeState(st)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func acct(id uint, name, secret, addr string) masqueconf.Account {
	return masqueconf.Account{ID: id, Name: name, Secret: secret, Address: addr}
}

func newAgent(sys Engine, files Files) *Agent {
	return New(sys, files, slog.New(slog.DiscardHandler))
}

func TestStepNoStateStopsAndReportsNoInbound(t *testing.T) {
	sys := &fakeEngine{}
	files := &fakeFiles{have: false}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); !errors.Is(err, ErrNoInbound) {
		t.Fatalf("err = %v, want ErrNoInbound", err)
	}
	if sys.stops != 1 {
		t.Errorf("stops = %d, want 1 (took the server down)", sys.stops)
	}
}

func TestStepFirstStateInstallsAndReconciles(t *testing.T) {
	sys := &fakeEngine{}
	files := &fakeFiles{state: stateRaw(t, acct(1, "acct-1", "pw1", "10.9.0.2")), have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sys.installs != 1 || sys.reconciles != 1 {
		t.Errorf("installs=%d reconciles=%d, want 1/1", sys.installs, sys.reconciles)
	}
	if files.report == nil || files.report.State != masqueconf.StateRunning {
		t.Fatalf("report = %+v, want running", files.report)
	}
	if sys.lastWant == nil || len(sys.lastWant.Interfaces) != 1 {
		t.Fatalf("engine was not handed the wanted state: %+v", sys.lastWant)
	}
}

func TestStepUnchangedStateDoesNotReconcile(t *testing.T) {
	sys := &fakeEngine{}
	raw := stateRaw(t, acct(1, "acct-1", "pw1", "10.9.0.2"))
	files := &fakeFiles{state: raw, have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sys.reconciles != 1 {
		t.Errorf("reconciles = %d, want 1 (unchanged state must not reconcile)", sys.reconciles)
	}
}

func TestStepChangedStateReconciles(t *testing.T) {
	sys := &fakeEngine{}
	files := &fakeFiles{state: stateRaw(t, acct(1, "acct-1", "pw1", "10.9.0.2")), have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	files.state = stateRaw(t,
		acct(1, "acct-1", "pw1", "10.9.0.2"),
		acct(2, "acct-2", "pw2", "10.9.0.3"))
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sys.reconciles != 2 {
		t.Errorf("reconciles = %d, want 2 (a device change reconciles the server)", sys.reconciles)
	}
}

func TestStepBillsPerUserUsage(t *testing.T) {
	sys := &fakeEngine{usage: []masqueconf.ReportAccount{
		{Account: 1, Up: 100, Down: 900, Online: true, IPs: []string{"1.2.3.4"}},
		{Account: 2, Up: 5},
	}}
	files := &fakeFiles{state: stateRaw(t,
		acct(1, "acct-1", "pw1", "10.9.0.2"),
		acct(2, "acct-2", "pw2", "10.9.0.3")), have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	usage := map[uint]masqueconf.ReportAccount{}
	for _, r := range files.report.Accounts {
		usage[r.Account] = r
	}
	if usage[1].Up != 100 || usage[1].Down != 900 || !usage[1].Online {
		t.Errorf("acct 1 usage = %+v, want up 100 down 900 online", usage[1])
	}
	if usage[2].Up != 5 {
		t.Errorf("acct 2 up = %d, want 5", usage[2].Up)
	}
}

func TestStepUsageErrorStillReportsRunning(t *testing.T) {
	sys := &fakeEngine{usageErr: errors.New("usage down")}
	files := &fakeFiles{state: stateRaw(t, acct(1, "acct-1", "pw1", "10.9.0.2")), have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatalf("a usage failure must not fail the pass: %v", err)
	}
	if files.report.State != masqueconf.StateRunning {
		t.Errorf("state = %q, want running", files.report.State)
	}
}
