// Package masquedriver is the panel's side of the MASQUE engine's inbounds:
// CONNECT-IP tunnels over HTTP/3.
//
// The inbounds are run by the agent (compare singboxdriver): the panel describes
// each one and its devices in a shared state file, and one MASQUE engine carries
// them all. A device change rewrites the state and the agent admits exactly the
// devices named. MASQUE is overlay-addressed -- each device gets an address from
// the inbound's subnet, the way WireGuard addresses a peer -- yet the QUIC
// session terminates in the engine, so the kernel cannot count it: the driver
// reports its own bytes through backend.SelfMetered, read from the agent's
// report, exactly as the sing-box driver does.
package masquedriver

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/backend/agentkit"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/masqueconf"
	"github.com/abolfazl/w-ui/internal/masquelink"

	"github.com/abolfazl/w-ui/internal/enginekit"
)

// ErrNoAgent is the agent not writing its report.
var ErrNoAgent = fmt.Errorf("masquedriver: the MASQUE engine service is not answering")

// The driver keeps the full backend contract, meters itself (MASQUE terminates
// in userspace), and can be torn down for good.
var (
	_ backend.Backend     = (*Driver)(nil)
	_ backend.SelfMetered = (*Driver)(nil)
	_ backend.Destroyer   = (*Driver)(nil)
)

// Register makes the MASQUE driver available.
func Register() {
	backend.Register(model.ProtocolMASQUE, func() backend.Backend { return New() })
	backend.RegisterRemover(model.ProtocolMASQUE, Remove)
}

// Driver is one MASQUE inbound. A server may carry several, all served by the
// one MASQUE engine the coordinator describes.
type Driver struct {
	log *slog.Logger

	mu         sync.Mutex
	iface      *model.Interface
	paths      masqueconf.Paths
	written    time.Time
	accountIDs map[uint]bool
}

// New builds an unopened MASQUE driver.
func New() *Driver {
	return &Driver{log: slog.Default(), accountIDs: map[uint]bool{}}
}

// SetLogger attaches the panel's logger.
func (d *Driver) SetLogger(l *slog.Logger) { d.log = l }

func (d *Driver) Protocol() model.Protocol { return model.ProtocolMASQUE }

// Open describes the inbound to the agent through the shared state and reports
// whether the agent is carrying it. The devices already described are kept.
func (d *Driver) Open(ctx context.Context, iface *model.Interface) error {
	if iface.Protocol != model.ProtocolMASQUE {
		return fmt.Errorf("%w: %s is %s", backend.ErrWrongProtocol, iface.Name, iface.Protocol)
	}
	raw, err := json.Marshal(iface.MASQUE.V)
	if err != nil {
		return fmt.Errorf("masquedriver: %w", err)
	}
	paths := masqueconf.NewPaths(backend.DataDir)
	d.mu.Lock()
	d.iface = iface
	d.paths = paths
	for _, a := range coord.accountsOf(iface.ID) {
		d.accountIDs[a.ID] = true
	}
	d.mu.Unlock()

	starts := !fileExists(paths.Report())
	started, err := coord.open(masqueconf.Iface{
		ID:      iface.ID,
		Name:    iface.Name,
		Port:    iface.ListenPort,
		Subnet:  iface.Subnet,
		MTU:     iface.MTU,
		DNS:     iface.DNS,
		NAT:     iface.NATInterface,
		Inbound: raw,
	})
	if err != nil {
		return err
	}
	d.mu.Lock()
	if d.written.IsZero() {
		d.written = time.Now()
	}
	d.mu.Unlock()
	// Not on the reconciler's retry: no operator is waiting there, and a tunnel
	// whose agent never answers must not cost the pass its report wait every
	// tick (backend.WithNoReportWait, set by the pool for that path).
	if (starts || started) && !backend.ReportWaitDisabled(ctx) {
		awaitReport(ctx, paths.Report(), agentkit.OpenWait)
	}
	// The state is written; the engine answering is a readiness question, not an
	// open failure. Wrapped so the pool keeps this driver and keeps its accounts
	// in sync rather than dropping it and leaving the server with no users.
	return backend.EngineStarting(d.agentError(true))
}

// Sync describes exactly the given accounts to the agent.
func (d *Driver) Sync(_ context.Context, desired []backend.DesiredAccount) (backend.SyncReport, error) {
	d.mu.Lock()
	iface := d.iface
	d.mu.Unlock()
	if iface == nil {
		return backend.SyncReport{}, backend.ErrNotOpen
	}

	var want []masqueconf.Account
	seen := map[uint]bool{}
	for _, a := range desired {
		acc, ok := accountFor(a)
		if !ok {
			d.log.Warn("a MASQUE device was left out: it has no identity or address", "account", a.ID)
			continue
		}
		if seen[acc.ID] {
			continue
		}
		seen[acc.ID] = true
		want = append(want, acc)
	}
	sort.Slice(want, func(i, j int) bool { return want[i].ID < want[j].ID })

	before, err := coord.sync(iface.ID, want)
	if err != nil {
		return backend.SyncReport{}, err
	}
	d.mu.Lock()
	d.accountIDs = map[uint]bool{}
	for _, a := range want {
		d.accountIDs[a.ID] = true
	}
	d.mu.Unlock()
	return diffReport(before, want), nil
}

func diffReport(before, after []masqueconf.Account) backend.SyncReport {
	old := make(map[uint]masqueconf.Account, len(before))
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

// Stats is the agent's report of who is online among this inbound's devices.
func (d *Driver) Stats(context.Context) ([]backend.Stat, error) {
	r, open, err := d.report()
	if err != nil || !open {
		if !open {
			return nil, backend.ErrNotOpen
		}
		return nil, err
	}
	at := time.Unix(r.At, 0)
	var out []backend.Stat
	for _, a := range r.Accounts {
		if !d.mine(a.Account) || !a.Online {
			continue
		}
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

// Usage is each of this inbound's devices' bytes since the last report: the
// self-metered bytes the reconciler bills.
func (d *Driver) Usage(context.Context) ([]backend.AccountUsage, error) {
	r, open, err := d.report()
	if err != nil || !open {
		if !open {
			return nil, backend.ErrNotOpen
		}
		return nil, err
	}
	d.mu.Lock()
	dir := d.paths.Dir
	d.mu.Unlock()
	// One report covers every inbound the engine serves, and its batch is given
	// out once: to whichever of their drivers asks first, for all of them.
	carried, err := ledger.Take(dir, r.Batch, r.Carried)
	if err != nil {
		return nil, err
	}
	out := make([]backend.AccountUsage, 0, len(carried))
	for _, u := range carried {
		out = append(out, backend.AccountUsage{Account: u.Account, Up: u.Up, Down: u.Down})
	}
	return out, nil
}

// ledger is which of the engine's batches of usage the panel has charged.
var ledger enginekit.Ledger

// mine reports whether an account belongs to this driver's inbound.
func (d *Driver) mine(id uint) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.accountIDs[id]
}

// report reads the agent's latest report, and whether the driver is open.
func (d *Driver) report() (*masqueconf.Report, bool, error) {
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
	r, err := masqueconf.DecodeReport(raw)
	if err != nil {
		return nil, true, err
	}
	return r, true, nil
}

// Kick has no cheaper form than removing the device: the engine ends a session
// when its user is gone, which a Sync without the customer brings about. There
// is no per-session drop to ask for.
func (d *Driver) Kick(context.Context, uint) error { return backend.ErrNotSupported }

// Render is the device's client profile, built the same way the served inbound
// is. MASQUE has no single-line share URI, so the device gets a small JSON
// profile a MASQUE client imports.
func (d *Driver) Render(_ context.Context, acc *model.Account, iface *model.Interface) (backend.ClientProfile, error) {
	body, ok := masquelink.Profile(iface, acc)
	if !ok {
		return backend.ClientProfile{}, backend.ErrNotSupported
	}
	return backend.ClientProfile{
		Filename: acc.DeviceName + "-masque.json",
		MIMEType: "application/json; charset=utf-8",
		Body:     body,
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
func (d *Driver) agentError(opening bool) error {
	d.mu.Lock()
	paths := d.paths
	written := d.written
	var id uint
	if d.iface != nil {
		id = d.iface.ID
	}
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
		return fmt.Errorf("%w: check the MASQUE engine service", ErrNoAgent)
	}
	r, err := masqueconf.DecodeReport(raw)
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
	case masqueconf.StateFailed:
		return fmt.Errorf("masquedriver: %s", r.Error)
	case masqueconf.StateInstalling:
		if opening {
			return fmt.Errorf("masquedriver: installing the MASQUE engine")
		}
	default:
		// The engine is up, and this inbound is not on it.
		if why := r.Refused[id]; why != "" {
			return fmt.Errorf("masquedriver: %s", why)
		}
		if r.Notice != "" {
			d.log.Warn("masque", "notice", r.Notice)
		}
	}
	return nil
}

// Close releases the driver. The inbound keeps running: the coordinator keeps
// its entry, so a panel restart does not take anyone down.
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

// Remove takes an inbound out of the shared state by its record; the agent,
// seeing it gone, reloads without it (or stops the engine when it was the last).
func Remove(_ context.Context, iface *model.Interface) error {
	return coord.remove(iface.ID)
}

// accountFor builds the MASQUE account for one device, or ok false when the
// device has no usable identity or overlay address.
func accountFor(a backend.DesiredAccount) (masqueconf.Account, bool) {
	if a.Secret == "" || !a.IP.IsValid() {
		return masqueconf.Account{}, false
	}
	// Signed in to by the name in the customer's file, which the panel that owns
	// them wrote with its own id for the device. On a node the two differ.
	owner := a.ID
	if a.OriginID != 0 {
		owner = a.OriginID
	}
	return masqueconf.Account{
		ID:      a.ID,
		Name:    model.MasqueName(owner),
		Secret:  a.Secret,
		Address: a.IP.String(),
	}, true
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// awaitReport waits, up to max, for the agent to write its first report after a
// state file starts it.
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
