// Package xraydriver is the panel's side of a native xray inbound.
//
// The inbound is run by the agent (compare occdriver, which runs ocserv): the
// panel cannot, and must not, link xray-core or its gRPC into its own lean
// binary. This driver describes the inbound and its devices to the agent in a
// state file, reads back the agent's report of what each device carried and
// who is online, and keeps the backend.Backend contract so the reconciler, the
// quotas, the expiry and the device limit treat an xray device like any other.
//
// Unlike every other protocol, billing IS the driver's here: an xray device
// has no address inside the tunnel subnet for the kernel to count, so the
// driver reports its own bytes through backend.SelfMetered, read from the
// agent's report. Cutoff needs no code of its own -- the reported bytes raise
// the customer's usage to meet the quota, the exhausted sweep marks them, and
// Sync then leaves them out, the same as a suspended customer.
package xraydriver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/backend/agentkit"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/xrayconf"
	"github.com/abolfazl/w-ui/internal/xraylink"
)

// ErrNoAgent is the agent not writing its report.
var ErrNoAgent = errors.New("xraydriver: the xray engine service is not answering")

// The driver keeps the full backend contract, meters itself (xray has no
// tunnel address the kernel can count), and can be torn down for good.
var (
	_ backend.Backend     = (*Driver)(nil)
	_ backend.SelfMetered = (*Driver)(nil)
	_ backend.Destroyer   = (*Driver)(nil)
)

// Register makes the driver available to the backend registry.
func Register() {
	backend.Register(model.ProtocolXrayNative, func() backend.Backend { return New() })
	backend.RegisterRemover(model.ProtocolXrayNative, Remove)
}

// globalRouting projects the panel's own routing into the shape a native
// inbound set to RoutingMode "global" is generated from. It is set once at
// start by SetGlobalRouting; nil (as in tests, or before it is wired) means an
// inbound asking for global routing is simply given none, never an error.
var globalRouting func(ctx context.Context) (model.XrayRouting, error)

// SetGlobalRouting wires the panel's routing projector, so a native inbound on
// RoutingMode "global" follows the same policy as the rest of the panel. Called
// once at start, after the routing service exists; one panel, one projector,
// so it is shared by every driver the registry builds.
func SetGlobalRouting(f func(ctx context.Context) (model.XrayRouting, error)) { globalRouting = f }

// Driver is one native xray inbound. A server may carry several.
type Driver struct {
	log *slog.Logger

	mu      sync.Mutex
	iface   *model.Interface
	paths   xrayconf.Paths
	written time.Time
}

// New builds an unopened driver.
func New() *Driver { return &Driver{log: slog.Default()} }

// SetLogger attaches the panel's logger.
func (d *Driver) SetLogger(l *slog.Logger) { d.log = l }

func (d *Driver) Protocol() model.Protocol { return model.ProtocolXrayNative }

// Open describes the inbound to the agent and reports whether the agent is
// carrying it. The devices already described are kept: a state written with
// nobody on it before the first Sync would cut off every device.
func (d *Driver) Open(ctx context.Context, iface *model.Interface) error {
	if iface.Protocol != model.ProtocolXrayNative {
		return fmt.Errorf("%w: %s is %s", backend.ErrWrongProtocol, iface.Name, iface.Protocol)
	}
	paths := xrayconf.NewPaths(backend.DataDir)
	if err := os.MkdirAll(paths.Dir, 0o750); err != nil {
		return fmt.Errorf("xraydriver: %w", err)
	}
	d.mu.Lock()
	d.iface = iface
	d.paths = paths
	d.mu.Unlock()

	// Read before the state is written: the first state starts the agent.
	starts := !fileExists(paths.Report())
	var kept []xrayconf.Account
	if prev, err := readState(paths); err == nil && prev.Interface.ID == iface.ID {
		kept = prev.Interface.Accounts
	}
	if _, err := d.write(ctx, iface, kept); err != nil {
		return err
	}
	// Not on the reconciler's retry: nobody is watching, and an agent that never
	// reports would cost the whole wait on every tick.
	if starts && !backend.ReportWaitDisabled(ctx) {
		awaitReport(ctx, paths.Report(), agentkit.OpenWait)
	}
	// The state is written; the engine answering is a readiness question, not an
	// open failure. Wrapped so the pool keeps this driver and keeps its accounts
	// in sync rather than dropping it and leaving the server with no users.
	return backend.EngineStarting(d.agentError(true))
}

// state builds what the agent is told. params is the inbound as it should be
// served -- iface.Xray.V, with the panel's own routing overlaid when the
// inbound follows it.
func state(iface *model.Interface, params model.XrayParams, accounts []xrayconf.Account) (*xrayconf.State, error) {
	inbound, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("xraydriver: encode inbound: %w", err)
	}
	return &xrayconf.State{
		Version: xrayconf.SchemaVersion,
		Interface: xrayconf.Iface{
			ID:       iface.ID,
			Name:     iface.Name,
			Port:     iface.ListenPort,
			Inbound:  inbound,
			Accounts: accounts,
		},
	}, nil
}

// write puts the state on disk if it differs, and returns the accounts it
// carried before.
func (d *Driver) write(ctx context.Context, iface *model.Interface, accounts []xrayconf.Account) ([]xrayconf.Account, error) {
	d.mu.Lock()
	paths := d.paths
	d.mu.Unlock()
	st, err := state(iface, d.effectiveParams(ctx, iface), accounts)
	if err != nil {
		return nil, err
	}
	body, err := xrayconf.EncodeState(st)
	if err != nil {
		return nil, err
	}
	var before []xrayconf.Account
	if existing, err := os.ReadFile(paths.State()); err == nil {
		if prev, err := xrayconf.DecodeState(existing); err == nil {
			before = prev.Interface.Accounts
		}
		if string(existing) == string(body) {
			return before, nil
		}
	}
	if err := agentkit.WriteAtomic(paths.State(), body, 0o640); err != nil {
		return nil, err
	}
	d.mu.Lock()
	if d.written.IsZero() {
		d.written = time.Now()
	}
	d.mu.Unlock()
	return before, nil
}

// emailFor is a device's stable stats key in xray, derived from its account
// id so it never collides and never has to be stored. It is not an address.
func emailFor(accountID uint) string { return model.XrayEmail(accountID) }

// effectiveParams is the inbound to serve: the stored XrayParams, with the
// panel's own routing overlaid when the inbound follows it ("global"). The
// stored interface is never mutated -- the overlay is on a copy -- so a value
// read from the panel's routing never leaks back into the database row. A
// projector error leaves the inbound's own routing in place rather than
// dropping the whole inbound.
func (d *Driver) effectiveParams(ctx context.Context, iface *model.Interface) model.XrayParams {
	p := iface.Xray.V
	if p.RoutingMode == model.XrayRoutingGlobal && globalRouting != nil {
		if rt, err := globalRouting(ctx); err != nil {
			d.log.Warn("could not read the panel's routing for native xray; this inbound keeps its own", "interface", iface.Name, "error", err)
		} else {
			p.Routing = rt
		}
	}
	return p
}

// Sync describes exactly the given accounts to the agent.
func (d *Driver) Sync(ctx context.Context, desired []backend.DesiredAccount) (backend.SyncReport, error) {
	d.mu.Lock()
	iface := d.iface
	d.mu.Unlock()
	if iface == nil {
		return backend.SyncReport{}, backend.ErrNotOpen
	}
	// The flow is the inbound's, the same for every device on it.
	flow := iface.Xray.V.Flow

	var want []xrayconf.Account
	seen := map[string]bool{}
	for _, a := range desired {
		if a.Secret == "" {
			d.log.Warn("an xray device was left out: it has no identity", "account", a.ID)
			continue
		}
		email := emailFor(a.ID)
		if seen[a.Secret] {
			d.log.Warn("an xray device was left out: its identity is not unique", "account", a.ID)
			continue
		}
		seen[a.Secret] = true
		want = append(want, xrayconf.Account{ID: a.ID, Secret: a.Secret, Email: email, Flow: flow})
	}
	sort.Slice(want, func(i, j int) bool { return want[i].ID < want[j].ID })
	before, err := d.write(ctx, iface, want)
	if err != nil {
		return backend.SyncReport{}, err
	}
	return diffReport(before, want), nil
}

func diffReport(before, after []xrayconf.Account) backend.SyncReport {
	old := make(map[uint]xrayconf.Account, len(before))
	for _, a := range before {
		old[a.ID] = a
	}
	var r backend.SyncReport
	for _, a := range after {
		prev, ok := old[a.ID]
		switch {
		case !ok:
			r.Added++
		case prev != a:
			r.Updated++
		default:
			r.Unchanged++
		}
		delete(old, a.ID)
	}
	r.Removed = len(old)
	return r
}

// Stats is the agent's report of who is online: a device marked online in it
// has a live session now.
func (d *Driver) Stats(context.Context) ([]backend.Stat, error) {
	r, open, err := d.report()
	if err != nil || !open {
		if !open {
			return nil, backend.ErrNotOpen
		}
		return nil, err
	}
	at := time.Unix(r.At, 0)
	out := make([]backend.Stat, 0, len(r.Accounts))
	for _, a := range r.Accounts {
		if a.Account == 0 || !a.Online {
			continue
		}
		// One reading per source address the device is live from, so the
		// panel's sharing detector counts a device used from several at once
		// exactly as it counts a WireGuard peer that hops between addresses.
		if len(a.IPs) == 0 {
			out = append(out, backend.Stat{AccountID: a.Account, LastHandshake: at})
			continue
		}
		for _, ip := range a.IPs {
			out = append(out, backend.Stat{AccountID: a.Account, LastHandshake: at, Endpoint: ip})
		}
	}
	return out, nil
}

// Usage is the agent's report of what each device carried since the last
// report: the self-metered bytes the reconciler bills, since the kernel counts
// nothing for an xray device.
func (d *Driver) Usage(context.Context) ([]backend.AccountUsage, error) {
	r, open, err := d.report()
	if err != nil || !open {
		if !open {
			return nil, backend.ErrNotOpen
		}
		return nil, err
	}
	out := make([]backend.AccountUsage, 0, len(r.Accounts))
	for _, a := range r.Accounts {
		if a.Account == 0 || (a.Up == 0 && a.Down == 0) {
			continue
		}
		out = append(out, backend.AccountUsage{Account: a.Account, Up: a.Up, Down: a.Down})
	}
	return out, nil
}

// report reads the agent's latest report, and whether the driver is open.
func (d *Driver) report() (*xrayconf.Report, bool, error) {
	d.mu.Lock()
	paths := d.paths
	open := d.iface != nil
	d.mu.Unlock()
	if !open {
		return nil, false, nil
	}
	raw, err := os.ReadFile(paths.Report())
	if err != nil {
		return nil, true, fmt.Errorf("%w: %v", ErrNoAgent, err)
	}
	r, err := xrayconf.DecodeReport(raw)
	if err != nil {
		return nil, true, err
	}
	return r, true, nil
}

// Kick has no cheaper form than removing the device: xray ends a VLESS or
// VMess session when its user is removed, which Sync does when the customer is
// cut off. There is no per-session drop to ask for.
func (d *Driver) Kick(context.Context, uint) error { return backend.ErrNotSupported }

// Render is the device's vless:// link, built the same way the served inbound
// is so the two cannot disagree. The subscription renders its own through the
// service; this keeps the backend contract whole for anything that asks the
// driver directly.
func (d *Driver) Render(_ context.Context, acc *model.Account, iface *model.Interface) (backend.ClientProfile, error) {
	return backend.ClientProfile{
		Filename: acc.DeviceName + "-vless.txt",
		MIMEType: "text/plain; charset=utf-8",
		Body:     []byte(strings.Join(xraylink.Links(iface, acc, iface.Name), "\n")),
	}, nil
}

// Health reports whether the agent is carrying the inbound.
func (d *Driver) Health(context.Context) error {
	d.mu.Lock()
	open := d.iface != nil
	d.mu.Unlock()
	if !open {
		return backend.ErrNotOpen
	}
	return d.agentError(false)
}

// agentError is what the report says is wrong, or that it is stale or absent.
// An inbound just written is given the start grace before its silence is an
// error, so a fresh engine installing xray is not reported as broken.
func (d *Driver) agentError(opening bool) error {
	d.mu.Lock()
	paths := d.paths
	written := d.written
	d.mu.Unlock()

	starting := !written.IsZero() && time.Since(written) < agentkit.StartGrace
	raw, err := os.ReadFile(paths.Report())
	if err != nil {
		if starting && !opening {
			return nil
		}
		if starting {
			return fmt.Errorf("%w yet; it is starting", ErrNoAgent)
		}
		return fmt.Errorf("%w: check the xray engine service", ErrNoAgent)
	}
	r, err := xrayconf.DecodeReport(raw)
	if err != nil {
		return err
	}
	if time.Since(time.Unix(r.At, 0)) > agentkit.ReportStale {
		if starting && !opening {
			return nil
		}
		return fmt.Errorf("%w: its report is stale", ErrNoAgent)
	}
	switch r.State {
	case xrayconf.StateFailed:
		return fmt.Errorf("xraydriver: %s", r.Error)
	case xrayconf.StateInstalling:
		if opening {
			return errors.New("xraydriver: installing xray")
		}
	default:
		if r.Notice != "" {
			d.log.Warn("xray", "notice", r.Notice)
		}
	}
	return nil
}

// Close releases the driver. The inbound keeps running.
func (d *Driver) Close() error {
	d.mu.Lock()
	d.iface = nil
	d.mu.Unlock()
	return nil
}

// Destroy takes the inbound down for good.
func (d *Driver) Destroy(ctx context.Context) error {
	d.mu.Lock()
	iface := d.iface
	d.mu.Unlock()
	if iface == nil {
		return nil
	}
	return Remove(ctx, iface)
}

// Remove takes the inbound down by its record: the state goes, and the agent,
// seeing none, stops serving it.
func Remove(_ context.Context, _ *model.Interface) error {
	paths := xrayconf.NewPaths(backend.DataDir)
	if err := os.Remove(paths.State()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("xraydriver: %w", err)
	}
	return nil
}

func readState(p xrayconf.Paths) (*xrayconf.State, error) {
	raw, err := os.ReadFile(p.State())
	if err != nil {
		return nil, err
	}
	return xrayconf.DecodeState(raw)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// awaitReport waits, up to max, for the agent to write its first report after
// a state file starts it, so Open can reflect whether the engine came up
// rather than always reporting it as starting.
func awaitReport(ctx context.Context, reportPath string, max time.Duration) {
	deadline := time.Now().Add(max)
	for time.Now().Before(deadline) {
		if fileExists(reportPath) {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(200 * time.Millisecond):
		}
	}
}
