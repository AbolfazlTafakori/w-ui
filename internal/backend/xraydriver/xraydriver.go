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

	"github.com/abolfazl/w-ui/internal/enginekit"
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

// panelCert is the panel's own certificate for a name, wired in from main as
// globalRouting is, and nil in a build that does not wire it.
var panelCert func(name string) (cert, key string, ok bool)

// SetPanelCert wires the panel's certificate, for the TLS inbounds that carry
// it. It is asked on every pass, so a renewed certificate reaches xray.
func SetPanelCert(f func(name string) (cert, key string, ok bool)) { panelCert = f }

// Driver is one native xray inbound. A server may carry several, all served by
// the one xray the coordinator describes in a shared state file.
type Driver struct {
	log *slog.Logger

	mu      sync.Mutex
	iface   *model.Interface
	paths   xrayconf.Paths
	written time.Time
	// accountIDs is which accounts are this inbound's, so Stats and Usage can
	// pick this inbound's devices out of the one report that covers them all.
	accountIDs map[uint]bool
	// cert and key are the panel's certificate as last put on the inbound,
	// for certName; certMissing is that its absence was already logged.
	cert, key, certName string
	certMissing         bool
}

// New builds an unopened driver.
func New() *Driver { return &Driver{log: slog.Default(), accountIDs: map[uint]bool{}} }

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
	inbound, err := json.Marshal(d.effectiveParams(ctx, iface))
	if err != nil {
		return fmt.Errorf("xraydriver: encode inbound: %w", err)
	}
	paths := xrayconf.NewPaths(backend.DataDir)
	d.mu.Lock()
	d.iface = iface
	d.paths = paths
	// Seed what this inbound already bills from the shared state, so a reopen
	// keeps counting its devices before the first Sync refreshes them.
	for _, a := range coord.accountsOf(iface.ID) {
		d.accountIDs[a.ID] = true
	}
	d.mu.Unlock()

	// Whether a state file is there yet: the first one starts the agent.
	starts := !fileExists(paths.Report())
	// The coordinator keeps this inbound's accounts; the first Sync replaces
	// them. Passing none here never cuts anyone off, since open keeps the set.
	started, err := coord.open(xrayconf.Iface{
		ID:      iface.ID,
		Name:    iface.Name,
		Port:    iface.ListenPort,
		Inbound: inbound,
	})
	if err != nil {
		return err
	}
	d.mu.Lock()
	if d.written.IsZero() {
		d.written = time.Now()
	}
	d.mu.Unlock()
	// Not on the reconciler's retry: nobody is watching, and an agent that never
	// reports would cost the whole wait on every tick.
	if (starts || started) && !backend.ReportWaitDisabled(ctx) {
		awaitReport(ctx, paths.Report(), agentkit.OpenWait)
	}
	// The state is written; the engine answering is a readiness question, not an
	// open failure. Wrapped so the pool keeps this driver and keeps its accounts
	// in sync rather than dropping it and leaving the server with no users.
	return backend.EngineStarting(d.agentError(true))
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
	d.usePanelCert(iface, &p)
	return p
}

// usePanelCert puts the panel's certificate on an inbound that asks for it.
// One that cannot be read this moment -- a renewal replacing its files -- leaves
// the last one in place: an inbound without a certificate fails every handshake.
func (d *Driver) usePanelCert(iface *model.Interface, p *model.XrayParams) {
	if !p.WantsPanelCert() || panelCert == nil {
		return
	}
	name := p.TLSName(iface.EndpointHost)
	cert, key, ok := panelCert(name)
	d.mu.Lock()
	defer d.mu.Unlock()
	if ok {
		d.cert, d.key, d.certName, d.certMissing = cert, key, name, false
	} else if !d.certMissing {
		d.certMissing = true
		d.log.Warn("the panel has no certificate in date for a TLS xray inbound; issue one, or give the inbound its own",
			"interface", iface.Name, "name", name)
	}
	if d.certName == name && d.cert != "" {
		p.TLS.Cert, p.TLS.Key = d.cert, d.key
		p.TLS.CertFile, p.TLS.KeyFile = "", ""
	}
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
	// Refresh the inbound too, not just the accounts: a native inbound on global
	// routing carries the panel's own routing, which can change under it.
	inbound, err := json.Marshal(d.effectiveParams(ctx, iface))
	if err != nil {
		return backend.SyncReport{}, fmt.Errorf("xraydriver: encode inbound: %w", err)
	}
	before, err := coord.sync(xrayconf.Iface{
		ID:       iface.ID,
		Name:     iface.Name,
		Port:     iface.ListenPort,
		Inbound:  inbound,
		Accounts: want,
	})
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
		if a.Account == 0 || !a.Online || !d.mine(a.Account) {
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

// mine reports whether an account belongs to this driver's inbound, so Stats
// and Usage pick this inbound's devices out of the one report that covers every
// native xray inbound on the server.
func (d *Driver) mine(id uint) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.accountIDs[id]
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
		// The engine is up, and this inbound is not on it.
		if why := r.Refused[id]; why != "" {
			return fmt.Errorf("xraydriver: %s", why)
		}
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

// Remove takes one inbound out of the shared state by its record. The agent,
// seeing it gone, reloads xray without it -- or stops xray when it was the last
// native inbound on the server.
func Remove(_ context.Context, iface *model.Interface) error {
	return coord.remove(iface.ID)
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
