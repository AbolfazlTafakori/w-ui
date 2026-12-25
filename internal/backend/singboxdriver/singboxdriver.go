// Package singboxdriver is the panel's side of the sing-box engine's inbounds:
// Hysteria2 and, as they land, TUIC, AnyTLS and ShadowTLS.
//
// The inbounds are run by the agent (compare xraydriver): the panel describes
// each one and its devices in a shared state file, and one sing-box carries them
// all. Unlike xray, sing-box has no live user API, so a device change rewrites
// the config and reloads -- the agent's doing; the driver only states the
// desired set. Billing is the driver's, as for xray: a sing-box device has no
// address inside a tunnel subnet for the kernel to count, so the driver reports
// its own bytes through backend.SelfMetered, read from the agent's report.
package singboxdriver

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
	"github.com/abolfazl/w-ui/internal/sbconf"
	"github.com/abolfazl/w-ui/internal/sblink"

	"github.com/abolfazl/w-ui/internal/enginekit"
)

// ErrNoAgent is the agent not writing its report.
var ErrNoAgent = fmt.Errorf("singboxdriver: the sing-box engine service is not answering")

// The driver keeps the full backend contract, meters itself (sing-box has no
// tunnel address the kernel can count), and can be torn down for good.
var (
	_ backend.Backend     = (*Driver)(nil)
	_ backend.SelfMetered = (*Driver)(nil)
	_ backend.Destroyer   = (*Driver)(nil)
)

// Register makes the sing-box drivers available. Only the protocols with a
// working generator are registered, so the panel never offers one it cannot
// serve. Hysteria2 is the first; the rest are added as they land.
func Register() {
	for _, p := range []model.Protocol{model.ProtocolHysteria2, model.ProtocolTUIC, model.ProtocolAnyTLS, model.ProtocolShadowTLS} {
		proto := p
		backend.Register(proto, func() backend.Backend { return New(proto) })
		backend.RegisterRemover(proto, Remove)
	}
}

// Driver is one sing-box inbound. A server may carry several, all served by the
// one sing-box the coordinator describes.
type Driver struct {
	log   *slog.Logger
	proto model.Protocol

	mu         sync.Mutex
	iface      *model.Interface
	paths      sbconf.Paths
	written    time.Time
	accountIDs map[uint]bool
}

// New builds an unopened driver for one sing-box protocol.
func New(proto model.Protocol) *Driver {
	return &Driver{log: slog.Default(), proto: proto, accountIDs: map[uint]bool{}}
}

// SetLogger attaches the panel's logger.
func (d *Driver) SetLogger(l *slog.Logger) { d.log = l }

func (d *Driver) Protocol() model.Protocol { return d.proto }

// Open describes the inbound to the agent through the shared state and reports
// whether the agent is carrying it. The devices already described are kept.
func (d *Driver) Open(ctx context.Context, iface *model.Interface) error {
	if iface.Protocol != d.proto {
		return fmt.Errorf("%w: %s is %s", backend.ErrWrongProtocol, iface.Name, iface.Protocol)
	}
	raw, err := inboundRaw(iface)
	if err != nil {
		return err
	}
	paths := sbconf.NewPaths(backend.DataDir)
	d.mu.Lock()
	d.iface = iface
	d.paths = paths
	for _, a := range coord.accountsOf(iface.ID) {
		d.accountIDs[a.ID] = true
	}
	d.mu.Unlock()

	starts := !fileExists(paths.Report())
	started, err := coord.open(sbconf.Iface{
		ID:       iface.ID,
		Name:     iface.Name,
		Protocol: string(d.proto),
		Port:     iface.ListenPort,
		Inbound:  raw,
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

// Sync describes exactly the given accounts to the agent.
func (d *Driver) Sync(_ context.Context, desired []backend.DesiredAccount) (backend.SyncReport, error) {
	d.mu.Lock()
	iface := d.iface
	d.mu.Unlock()
	if iface == nil {
		return backend.SyncReport{}, backend.ErrNotOpen
	}

	var want []sbconf.Account
	seen := map[uint]bool{}
	for _, a := range desired {
		acc, ok := accountFor(d.proto, a)
		if !ok {
			d.log.Warn("a sing-box device was left out: it has no identity", "account", a.ID, "protocol", d.proto)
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

func diffReport(before, after []sbconf.Account) backend.SyncReport {
	old := make(map[uint]sbconf.Account, len(before))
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
func (d *Driver) report() (*sbconf.Report, bool, error) {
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
	r, err := sbconf.DecodeReport(raw)
	if err != nil {
		return nil, true, err
	}
	return r, true, nil
}

// Kick has no cheaper form than removing the device: sing-box ends a session
// when its user is gone, which a Sync without the customer brings about on the
// next reload. There is no per-session drop to ask for.
func (d *Driver) Kick(context.Context, uint) error { return backend.ErrNotSupported }

// Render is the device's share link, built the same way the served inbound is.
func (d *Driver) Render(_ context.Context, acc *model.Account, iface *model.Interface) (backend.ClientProfile, error) {
	// ShadowTLS is a cover layer over an inner Shadowsocks: no single-line URI
	// carries the pair, so the client gets a sing-box outbound snippet, which
	// every sing-box-based app imports.
	if iface.Protocol == model.ProtocolShadowTLS {
		body, ok := sblink.ShadowTLSOutbounds(iface, acc, iface.Name)
		if !ok {
			return backend.ClientProfile{}, backend.ErrNotSupported
		}
		return backend.ClientProfile{
			Filename: acc.DeviceName + "-shadowtls.json",
			MIMEType: "application/json; charset=utf-8",
			Body:     body,
		}, nil
	}
	link := sblink.Link(iface, acc, iface.Name)
	if link == "" {
		return backend.ClientProfile{}, backend.ErrNotSupported
	}
	return backend.ClientProfile{
		Filename: acc.DeviceName + "-" + string(d.proto) + ".txt",
		MIMEType: "text/plain; charset=utf-8",
		Body:     []byte(link),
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
		return fmt.Errorf("%w: check the sing-box engine service", ErrNoAgent)
	}
	r, err := sbconf.DecodeReport(raw)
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
	case sbconf.StateFailed:
		return fmt.Errorf("singboxdriver: %s", r.Error)
	case sbconf.StateInstalling:
		if opening {
			return fmt.Errorf("singboxdriver: installing the sing-box engine")
		}
	default:
		// The engine is up, and this inbound is not on it.
		if why := r.Refused[id]; why != "" {
			return fmt.Errorf("singboxdriver: %s", why)
		}
		if r.Notice != "" {
			d.log.Warn("sing-box", "notice", r.Notice)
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
// seeing it gone, reloads sing-box without it (or stops sing-box when it was the
// last).
func Remove(_ context.Context, iface *model.Interface) error {
	return coord.remove(iface.ID)
}

// accountFor builds the sing-box account for one device on the given protocol,
// or ok false when the device has no usable identity.
func accountFor(proto model.Protocol, a backend.DesiredAccount) (sbconf.Account, bool) {
	switch proto {
	case model.ProtocolHysteria2:
		if a.Secret == "" {
			return sbconf.Account{}, false
		}
		return sbconf.Account{ID: a.ID, Name: model.SingboxName(a.ID), Secret: a.Secret}, true
	case model.ProtocolTUIC:
		// A TUIC device is a UUID (its Secret) and a password derived from it.
		if a.Secret == "" {
			return sbconf.Account{}, false
		}
		return sbconf.Account{ID: a.ID, Name: model.SingboxName(a.ID), Secret: a.Secret, Secret2: model.TUICPassword(a.Secret)}, true
	case model.ProtocolAnyTLS:
		if a.Secret == "" {
			return sbconf.Account{}, false
		}
		return sbconf.Account{ID: a.ID, Name: model.SingboxName(a.ID), Secret: a.Secret}, true
	case model.ProtocolShadowTLS:
		// A ShadowTLS device is its inner Shadowsocks per-user key; the cover
		// password is shared and lives on the inbound.
		if a.Secret == "" {
			return sbconf.Account{}, false
		}
		return sbconf.Account{ID: a.ID, Name: model.SingboxName(a.ID), Secret: a.Secret}, true
	default:
		return sbconf.Account{}, false
	}
}

// inboundRaw marshals the interface's protocol params for the state file.
func inboundRaw(iface *model.Interface) (json.RawMessage, error) {
	switch iface.Protocol {
	case model.ProtocolHysteria2:
		return json.Marshal(iface.Hysteria2.V)
	case model.ProtocolTUIC:
		return json.Marshal(iface.TUIC.V)
	case model.ProtocolAnyTLS:
		return json.Marshal(iface.AnyTLS.V)
	case model.ProtocolShadowTLS:
		return json.Marshal(iface.ShadowTLS.V)
	default:
		return nil, fmt.Errorf("singboxdriver: %s is not a sing-box protocol", iface.Protocol)
	}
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
