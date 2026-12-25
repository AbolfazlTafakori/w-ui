package singboxagent

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/abolfazl/w-ui/internal/sbconf"
)

// fakeEngine records what the agent asks of sing-box and returns canned stats.
type fakeEngine struct {
	installs int
	restarts int
	stops    int
	lastCfg  []byte
	stats    map[string]int64
	statsErr error
	refuse   string // a config with this in it is refused
	held     map[int]string
	noStart  string // and one with this does not stay up
}

func (e *fakeEngine) Check(_ context.Context, cfg []byte) error {
	if e.refuse != "" && strings.Contains(string(cfg), e.refuse) {
		return errors.New("refused")
	}
	return nil
}
func (e *fakeEngine) Current() []byte                      { return e.lastCfg }
func (e *fakeEngine) PortHeld(port int, _ []string) string { return e.held[port] }

func (e *fakeEngine) EnsureInstalled(context.Context) error { e.installs++; return nil }
func (e *fakeEngine) Restart(_ context.Context, cfg []byte) error {
	e.restarts++
	if e.noStart != "" && strings.Contains(string(cfg), e.noStart) {
		return errors.New("did not stay up")
	}
	e.lastCfg = cfg
	return nil
}
func (e *fakeEngine) Stop(context.Context) error { e.stops++; return nil }
func (e *fakeEngine) Running() bool              { return true }
func (e *fakeEngine) Stats(context.Context) (map[string]int64, error) {
	return e.stats, e.statsErr
}

// fakeFiles holds the state in memory and captures the report.
type fakeFiles struct {
	state      []byte
	have       bool
	report     *sbconf.Report
	reportGone bool
}

func (f *fakeFiles) ReadState() ([]byte, bool, error) { return f.state, f.have, nil }
func (f *fakeFiles) WriteReport(r *sbconf.Report) error {
	f.report = r
	f.reportGone = false
	return nil
}
func (f *fakeFiles) RemoveReport() error { f.reportGone = true; return nil }

// Ack is a panel that has taken every batch it was shown.
func (f *fakeFiles) Ack() string {
	if f.report == nil {
		return ""
	}
	return f.report.Batch
}
func (f *fakeFiles) LastReport() *sbconf.Report { return nil }

func hy2StateRaw(t *testing.T, accounts ...sbconf.Account) []byte {
	t.Helper()
	st := &sbconf.State{Interfaces: []sbconf.Iface{{
		ID: 7, Name: "hy", Protocol: "hysteria2", Port: 8443,
		Inbound:  json.RawMessage(`{"tls":{"certMode":"inline","cert":"C","key":"K"}}`),
		Accounts: accounts,
	}}}
	raw, err := sbconf.EncodeState(st)
	if err != nil {
		t.Fatal(err)
	}
	return raw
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
		t.Errorf("stops = %d, want 1 (took sing-box down)", sys.stops)
	}
}

func TestStepFirstStateInstallsAndStarts(t *testing.T) {
	sys := &fakeEngine{}
	files := &fakeFiles{state: hy2StateRaw(t, sbconf.Account{ID: 1, Name: "acct-1", Secret: "pw1"}), have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sys.installs != 1 || sys.restarts != 1 {
		t.Errorf("installs=%d restarts=%d, want 1/1", sys.installs, sys.restarts)
	}
	if files.report == nil || files.report.State != sbconf.StateRunning {
		t.Fatalf("report = %+v, want running", files.report)
	}
	// The generated config was handed to the engine.
	var cfg map[string]any
	if err := json.Unmarshal(sys.lastCfg, &cfg); err != nil {
		t.Fatalf("config not JSON: %v", err)
	}
}

func TestStepUnchangedStateDoesNotReload(t *testing.T) {
	sys := &fakeEngine{}
	raw := hy2StateRaw(t, sbconf.Account{ID: 1, Name: "acct-1", Secret: "pw1"})
	files := &fakeFiles{state: raw, have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sys.restarts != 1 {
		t.Errorf("restarts = %d, want 1 (unchanged state must not reload)", sys.restarts)
	}
}

func TestStepChangedStateReloads(t *testing.T) {
	sys := &fakeEngine{}
	files := &fakeFiles{state: hy2StateRaw(t, sbconf.Account{ID: 1, Name: "acct-1", Secret: "pw1"}), have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	// A new device: the config must be regenerated and reloaded.
	files.state = hy2StateRaw(t,
		sbconf.Account{ID: 1, Name: "acct-1", Secret: "pw1"},
		sbconf.Account{ID: 2, Name: "acct-2", Secret: "pw2"})
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sys.restarts != 2 {
		t.Errorf("restarts = %d, want 2 (a device change reloads sing-box)", sys.restarts)
	}
}

func TestStepBillsPerUserStats(t *testing.T) {
	sys := &fakeEngine{stats: map[string]int64{
		"user>>>acct-1>>>traffic>>>uplink":   100,
		"user>>>acct-1>>>traffic>>>downlink": 900,
		"user>>>acct-2>>>traffic>>>uplink":   5,
		"inbound>>>in-7>>>traffic>>>uplink":  9999, // not per-user: ignored
	}}
	files := &fakeFiles{state: hy2StateRaw(t,
		sbconf.Account{ID: 1, Name: "acct-1", Secret: "pw1"},
		sbconf.Account{ID: 2, Name: "acct-2", Secret: "pw2"}), have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	usage := map[uint]sbconf.ReportAccount{}
	for _, r := range perAccount(files.report) {
		usage[r.Account] = r
	}
	if usage[1].Up != 100 || usage[1].Down != 900 {
		t.Errorf("acct 1 usage = %+v, want up 100 down 900", usage[1])
	}
	if usage[2].Up != 5 {
		t.Errorf("acct 2 up = %d, want 5", usage[2].Up)
	}
}

func TestStepStatsErrorStillReportsRunning(t *testing.T) {
	sys := &fakeEngine{statsErr: errors.New("stats down")}
	files := &fakeFiles{state: hy2StateRaw(t, sbconf.Account{ID: 1, Name: "acct-1", Secret: "pw1"}), have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatalf("a stats failure must not fail the pass: %v", err)
	}
	if files.report.State != sbconf.StateRunning {
		t.Errorf("state = %q, want running", files.report.State)
	}
}

func TestStepNotesUnservedProtocol(t *testing.T) {
	st := &sbconf.State{Interfaces: []sbconf.Iface{
		{ID: 1, Name: "m", Protocol: "masque", Port: 443, Inbound: json.RawMessage(`{}`)},
		{ID: 2, Name: "h", Protocol: "hysteria2", Port: 8443, Inbound: json.RawMessage(`{"tls":{"certMode":"inline","cert":"C","key":"K"}}`)},
	}}
	raw, err := sbconf.EncodeState(st)
	if err != nil {
		t.Fatal(err)
	}
	sys := &fakeEngine{}
	files := &fakeFiles{state: raw, have: true}
	a := newAgent(sys, files)
	if err := a.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if files.report.Notice == "" {
		t.Error("an unserved protocol should leave a notice")
	}
}

// perAccount is a report as a device's one line: who is online, and what is to be
// charged.
func perAccount(r *sbconf.Report) []sbconf.ReportAccount {
	out := append([]sbconf.ReportAccount(nil), r.Accounts...)
	at := map[uint]int{}
	for i, a := range out {
		at[a.Account] = i
	}
	for _, c := range r.Carried {
		i, ok := at[c.Account]
		if !ok {
			i = len(out)
			out = append(out, sbconf.ReportAccount{Account: c.Account})
		}
		out[i].Up, out[i].Down = c.Up, c.Down
	}
	return out
}
