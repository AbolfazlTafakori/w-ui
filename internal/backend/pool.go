package backend

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// Pool is the set of drivers that are currently open, by interface id.
//
// It exists because the drivers used to be opened once, at startup, into a map
// that nothing could add to afterwards. An interface created from the panel
// therefore produced a database row and nothing else: no device, no peers, no
// configuration to hand a customer, and no indication that anything was wrong
// until somebody restarted the whole panel. Which is to say the first thing a
// new operator does did not work.
//
// Everything that needs a driver now asks the pool, and the reconciler brings
// it in line with the database on every tick — the same way it treats the
// kernel. A driver that failed to open is retried rather than written off,
// because the reasons drivers fail are mostly temporary: a port still held by
// something shutting down, a tool being installed, a module not yet loaded.
type Pool struct {
	log *slog.Logger

	mu   sync.RWMutex
	open map[uint]entry
	// destroyed is when each deleted interface was taken down. A pass that
	// read the interfaces just before a deletion would otherwise open the
	// tunnel again a moment after it was removed, and the device -- which a
	// close leaves standing, so a restart does not drop customers -- would
	// hold its port with nothing in the database to say so.
	destroyed map[uint]time.Time
	// turns is held, per interface, while its tunnel is brought up or taken
	// down. An operator making one and the pass that woke for it both opened it,
	// a few milliseconds apart: two OpenVPN servers were started, the panel kept
	// hold of the second, and the first had the device and the port for ever.
	turns map[uint]*sync.Mutex
}

// turn waits for whoever is bringing the interface up or down, and returns what
// lets the next one go.
func (p *Pool) turn(id uint) (done func()) {
	p.mu.Lock()
	if p.turns == nil {
		p.turns = map[uint]*sync.Mutex{}
	}
	m := p.turns[id]
	if m == nil {
		m = new(sync.Mutex)
		p.turns[id] = m
	}
	p.mu.Unlock()
	m.Lock()
	return m.Unlock
}

type entry struct {
	drv Backend
	// fingerprint of the interface as it was when opened, so a change to the
	// port or the key reopens it and an unchanged one is left alone. Reopening
	// a WireGuard device drops every customer on it.
	fp string
	// lastErr is why the most recent attempt failed, kept so the panel can say
	// so rather than showing an interface that looks configured and is not.
	lastErr error
	// failingSince is when the attempts began to fail, kept across the
	// attempts that fail after it; zero while it opens.
	failingSince time.Time
}

// NewPool builds an empty pool.
func NewPool(log *slog.Logger) *Pool {
	return &Pool{log: log, open: map[uint]entry{}, destroyed: map[uint]time.Time{}}
}

// Get returns the driver for an interface, if one is open.
func (p *Pool) Get(id uint) (Backend, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	e, ok := p.open[id]
	return e.drv, ok && e.drv != nil
}

// All returns a snapshot of the open drivers.
//
// A copy, because the reconciler iterates this while a request may be opening
// or closing one.
func (p *Pool) All() map[uint]Backend {
	p.mu.RLock()
	defer p.mu.RUnlock()

	out := make(map[uint]Backend, len(p.open))
	for id, e := range p.open {
		if e.drv != nil {
			out[id] = e.drv
		}
	}
	return out
}

// ErrorFor returns why an interface's driver is not open, or nil.
func (p *Pool) ErrorFor(id uint) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.open[id].lastErr
}

// Open builds and opens a driver for one interface, replacing any existing one.
//
// Used when an operator creates an interface or asks for one to be restarted,
// so neither has to wait for the next reconciler tick to see whether it worked.
func (p *Pool) Open(ctx context.Context, iface *model.Interface) error {
	defer p.turn(iface.ID)()
	if err := p.openLocked(ctx, iface, true); err != nil {
		return err
	}
	return nil
}

// Put registers an already-built and already-open driver.
//
// For tests, which supply a driver that needs no kernel. It takes the interface
// rather than only the id so the stored fingerprint is the real one -- with a
// made-up fingerprint, Sync would decide the driver was stale on the very next
// tick and try to reopen it through the registry.
//
// Production code goes through Open, which builds the driver and opens it.
func (p *Pool) Put(iface *model.Interface, drv Backend) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.open[iface.ID] = entry{drv: drv, fp: fingerprint(iface)}
}

// Close shuts one driver down and forgets it.
func (p *Pool) Close(id uint) {
	p.mu.Lock()
	e, ok := p.open[id]
	delete(p.open, id)
	p.mu.Unlock()

	if ok && e.drv != nil {
		if err := e.drv.Close(); err != nil {
			p.log.Warn("closing a driver failed", "interface", id, "error", err)
		}
	}
}

// CloseAll shuts everything down, for panel shutdown.
func (p *Pool) CloseAll() {
	p.mu.Lock()
	all := p.open
	p.open = map[uint]entry{}
	p.mu.Unlock()

	for id, e := range all {
		if e.drv == nil {
			continue
		}
		if err := e.drv.Close(); err != nil {
			p.log.Warn("closing a driver failed", "interface", id, "error", err)
		}
	}
}

// Sync makes the pool match the interfaces it is given.
//
// Opens what is missing, reopens what has changed, closes what is gone or has
// been switched off. Called on every reconciler tick, so an interface created
// from the panel starts working within one tick and a driver that failed to
// open is retried until it does.
//
// Errors are not returned: one interface that will not come up must not stop
// the others from being brought in line. They are recorded per interface and
// reported through ErrorFor.
// Destroy takes an interface's tunnel down for good and forgets its driver.
// The next reconcile brings it up again from the database, if it is still
// there -- as a fresh device with whatever name, port and range it now has.
func (p *Pool) Destroy(ctx context.Context, iface *model.Interface) {
	p.takeDown(ctx, iface, true)
}

// Down takes a disabled interface's device off this machine.
//
// Dropping an interface from the desired set only closes its driver, and Close
// deliberately leaves the kernel device up so a panel restart keeps customers
// connected. A disable is the opposite intent -- an operator asking for the
// tunnel to stop -- so here the device really goes, and its customers with it.
// Nothing else does this: a disable writes only the database row, and the
// reconciler on every node reads that row, which is why this belongs here
// rather than on the panel's delete path alone.
//
// Unlike Destroy it leaves no "destroyed" mark: the row is still there to be
// switched back on, and re-enabling it must bring the tunnel up on the very
// next tick rather than wait out the window that stops a just-deleted interface
// from being reopened by a pass that read it a moment too early. Called every
// tick for each disabled interface, so it is idempotent -- the device may
// already be gone.
func (p *Pool) Down(ctx context.Context, iface *model.Interface) {
	p.takeDown(ctx, iface, false)
}

// takeDown closes the driver if one is open, has it tear its own device down
// when it can, and removes the device by name regardless -- the by-name pass
// covering a driver that failed to open and a panel that came back to a device
// it did not create this run, or its port stays taken. Shared by Destroy and
// Down; forGood is what tells a deletion, which must not be reopened, from a
// disable, which is brought back the moment it is enabled again.
func (p *Pool) takeDown(ctx context.Context, iface *model.Interface, forGood bool) {
	defer p.turn(iface.ID)()
	p.mu.Lock()
	e, ok := p.open[iface.ID]
	delete(p.open, iface.ID)
	if forGood {
		p.destroyed[iface.ID] = time.Now()
	}
	p.mu.Unlock()
	if ok && e.drv != nil {
		if d, can := e.drv.(Destroyer); can {
			if err := d.Destroy(ctx); err != nil {
				p.log.Warn("could not take a tunnel down", "interface", iface.Name, "error", err)
			}
		}
		// Cleanup on the way out: nothing is left to do if it fails, and the error that brought us here is the one reported.
		_ = e.drv.Close()
	}
	if err := Remove(ctx, iface); err != nil {
		p.log.Warn("could not remove a tunnel's device", "interface", iface.Name, "error", err)
	}
}

func (p *Pool) Sync(ctx context.Context, ifaces []model.Interface) {
	want := make(map[uint]bool, len(ifaces))

	for i := range ifaces {
		iface := ifaces[i]
		if !iface.Enabled {
			continue
		}

		p.mu.RLock()
		e, have := p.open[iface.ID]
		gone, wasDestroyed := p.destroyed[iface.ID]
		p.mu.RUnlock()
		if wasDestroyed && !iface.CreatedAt.After(gone) {
			continue // deleted since this list was read
		}
		want[iface.ID] = true

		if have && e.drv != nil && e.fp == fingerprint(&iface) {
			// Unchanged -- but "unchanged" is not the same as "working". An
			// engine the panel launched can die without the panel: the
			// interface would then be shaped and billed every tick while no
			// customer could connect, and nothing would ever bring it back.
			err := e.drv.Health(ctx)
			if err == nil {
				if e.lastErr != nil {
					p.setErr(iface.ID, nil) // it has come up; clear the starting status
				}
				continue // leave its customers alone
			}
			if errors.Is(e.lastErr, ErrEngineStarting) {
				// A report engine that is configured but still not confirmed:
				// reopening only rewrites the same state and does not start it,
				// so keep it -- its accounts stay in sync through the apply pass
				// -- and just refresh its status rather than thrash and log every
				// tick.
				p.setErr(iface.ID, EngineStarting(err))
				continue
			}
			p.log.Warn("an open tunnel reports itself unhealthy; reopening",
				"interface", iface.Name, "error", err)
		}
		// Its failure is kept on the tunnel (ErrorFor) and shown with it;
		// the next pass tries again.
		p.reopen(ctx, &iface, e.drv)
	}

	// Anything no longer wanted.
	p.mu.Lock()
	for id, at := range p.destroyed {
		if time.Since(at) > time.Minute {
			delete(p.destroyed, id) // no pass is that far behind
		}
	}
	p.mu.Unlock()
	p.mu.RLock()
	var stale []uint
	for id := range p.open {
		if !want[id] {
			stale = append(stale, id)
		}
	}
	p.mu.RUnlock()

	for _, id := range stale {
		p.log.Info("closing a driver for an interface that is gone or switched off",
			"interface", id)
		p.Close(id)
	}
}

// reopen opens an interface for a pass that saw it carried by saw, unless that
// was settled while the pass waited its turn: opened by the operator who made
// or changed it, or deleted.
func (p *Pool) reopen(ctx context.Context, iface *model.Interface, saw Backend) {
	defer p.turn(iface.ID)()
	p.mu.RLock()
	now := p.open[iface.ID]
	gone, wasDestroyed := p.destroyed[iface.ID]
	p.mu.RUnlock()
	if wasDestroyed && !iface.CreatedAt.After(gone) {
		return
	}
	if now.drv != nil && now.drv != saw {
		return // the next pass sees to anything still amiss
	}
	_ = p.openLocked(ctx, iface, false)
}

// openLocked does the work. `loud` reports a failure to the caller as well as
// recording it, for the paths where an operator is waiting on an answer.
func (p *Pool) openLocked(ctx context.Context, iface *model.Interface, loud bool) error {
	drv, err := New(iface.Protocol)
	if err != nil {
		err = fmt.Errorf("no driver for %s", iface.Protocol)
		p.record(iface.ID, nil, "", err)
		return err
	}
	if withLogger, ok := drv.(interface{ SetLogger(*slog.Logger) }); ok {
		withLogger.SetLogger(p.log)
	}

	if !loud {
		// No operator is waiting on the reconciler's retry: a driver must not
		// spend its report wait on every broken interface every tick.
		ctx = WithNoReportWait(ctx)
	}
	if err := drv.Open(ctx, iface); err != nil {
		if errors.Is(err, ErrEngineStarting) {
			// Configured, but the engine has not confirmed it is up. Keep the
			// driver rather than dropping it: the reconciler only syncs accounts
			// to the drivers the pool holds, so dropping this one would leave the
			// engine's config with no users and reject every client. Its status
			// still shows through ErrorFor, and the old driver, if any, is closed.
			p.mu.Lock()
			old := p.open[iface.ID]
			fs := old.failingSince
			if fs.IsZero() {
				fs = time.Now().UTC()
			}
			p.open[iface.ID] = entry{drv: drv, fp: fingerprint(iface), lastErr: err, failingSince: fs}
			p.mu.Unlock()
			if old.drv != nil && old.drv != drv {
				_ = old.drv.Close()
			}
			if !loud {
				p.logOnce(iface, err)
			}
			return err
		}
		p.record(iface.ID, nil, "", err)
		if !loud {
			// The reconciler retries every tick; saying so each time would bury
			// the log. The state is readable through ErrorFor.
			p.logOnce(iface, err)
		}
		return err
	}

	// The previous driver for this interface, if any, is closed after the new
	// one is open: a gap with neither would drop traffic that the reopen was
	// meant to preserve.
	p.mu.Lock()
	old := p.open[iface.ID]
	p.open[iface.ID] = entry{drv: drv, fp: fingerprint(iface)}
	p.mu.Unlock()

	if old.drv != nil {
		// Cleanup on the way out: nothing is left to do if it fails, and the error that brought us here is the one reported.
		_ = old.drv.Close()
	}

	p.log.Info("interface driver open", "interface", iface.Name, "protocol", iface.Protocol)
	return nil
}

func (p *Pool) record(id uint, drv Backend, fp string, err error) {
	p.mu.Lock()
	prev := p.open[id]
	e := entry{drv: drv, fp: fp, lastErr: err}
	if err != nil {
		e.failingSince = prev.failingSince
		if e.failingSince.IsZero() {
			e.failingSince = time.Now().UTC()
		}
	}
	p.open[id] = e
	p.mu.Unlock()

	// A failed reopen replaces an open driver with a nil one. The old driver is
	// finished with -- nothing reads the entry again -- so close it rather than
	// drop it on the floor: for a driver that holds a device or a socket (not
	// the file-based engine drivers) that would leak one every time an unhealthy
	// tunnel fails to come back. Closed outside the lock, since Close can block.
	if prev.drv != nil && prev.drv != drv {
		_ = prev.drv.Close()
	}
}

// setErr updates just the status of an already-open driver: a configuring
// engine that has now come up (err nil), or one still not confirmed. The driver
// itself is left in place so its accounts stay in sync.
func (p *Pool) setErr(id uint, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.open[id]
	if !ok {
		return
	}
	e.lastErr = err
	if err == nil {
		e.failingSince = time.Time{}
	} else if e.failingSince.IsZero() {
		e.failingSince = time.Now().UTC()
	}
	p.open[id] = e
}

// FailingSince is when an interface began to fail to open, zero while it
// opens: the time its problem is shown from.
func (p *Pool) FailingSince(id uint) time.Time {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.open[id].failingSince
}

// logOnce keeps a repeatedly failing interface from filling the log.
func (p *Pool) logOnce(iface *model.Interface, err error) {
	p.mu.RLock()
	prev := p.open[iface.ID].lastErr
	p.mu.RUnlock()

	if prev == nil || prev.Error() != err.Error() {
		p.log.Error("interface driver would not open",
			"interface", iface.Name, "error", err)
	}
}

// proxyDigest stands for a proxy inbound's settings: a digest, since they hold
// its keys.
func proxyDigest(i *model.Interface) string {
	raw, err := json.Marshal(model.ProxySettingsOf(*i))
	if err != nil {
		return err.Error()
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// fingerprint is what has to change for a driver to be worth reopening.
//
// Deliberately narrow. A rename or a note should not tear down a live tunnel,
// but a key, a port or a subnet means the device is no longer the one the
// database describes.
//
// An L2TP or PPTP tunnel's resolvers -- and L2TP's pre-shared key -- are read
// by the agent from the state the driver writes when it opens, so a change to
// any has to reopen it to reach the customers.
func fingerprint(i *model.Interface) string {
	fp := fmt.Sprintf("%s|%s|%d|%s|%s|%d|%s",
		i.Name, i.Protocol, i.ListenPort, i.Subnet, i.PublicKey, i.MTU, i.Mode)
	if i.Protocol.IsPPP() {
		fp += fmt.Sprintf("|%s|%s|%t", i.L2TP.V.PSK, i.DNS, i.L2TP.V.AllowPlain)
	}
	if i.Protocol == model.ProtocolL2TP || i.Protocol == model.ProtocolIKEv2 {
		// Where devices dial it: xl2tpd's address and the certificate's names.
		for _, h := range i.Hosts {
			fp += "|" + h.Address
		}
	}
	if i.Mode == model.ModeAmnezia {
		// A new profile is set on the device by opening it again.
		fp += fmt.Sprintf("|%+v", i.AWG.V)
	}
	if i.Protocol == model.ProtocolOpenConnect {
		p := i.OpenConnect.V
		fp += fmt.Sprintf("|%s|%s|%t|%t|%s|%s", i.DNS, i.EndpointHost, p.DTLS, p.Camouflage, p.CamouflageSecret, p.Cert)
	}
	if i.Protocol == model.ProtocolIKEv2 {
		p := i.IKEv2.V
		fp += fmt.Sprintf("|%s|%s|%t%t%t%t|%s|%s", i.DNS, i.EndpointHost, p.MSCHAPv2, p.PSK, p.RSA, p.EAPTLS, p.ServerCert, p.CACert)
	}
	if i.Protocol.SelfMetered() {
		// A proxy inbound is its settings: its engine serves what the driver
		// was opened with, so an edit that did not reopen it was saved, shown,
		// written into the customers' links, and never served.
		fp += "|" + i.DNS + "|" + proxyDigest(i)
	}
	return fp
}
