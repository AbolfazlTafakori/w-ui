// Package reconciler keeps the kernel matching the database.
//
// Nothing else in the panel calls the data plane. Services write what an
// operator wants to the database; this loop is the only thing that carries that
// down to WireGuard, OpenVPN and nftables. Everything here is written as
// reconciliation rather than as commands: on every tick it reads the desired
// state in full, reads what the kernel actually holds, and applies the
// difference.
//
// That shape buys three properties an imperative "add peer / remove peer"
// design cannot have. It is idempotent, so a tick that runs twice is harmless.
// It is self-healing, so a rebooted host rebuilds itself from the database
// rather than needing a resync. And it cannot drift, because no code path
// changes the kernel without going through the same comparison.
package reconciler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gorm.io/gorm"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/enforce"
	"github.com/abolfazl/w-ui/internal/fleet"
	"github.com/abolfazl/w-ui/internal/idset"
	"github.com/abolfazl/w-ui/internal/logger"
	"github.com/abolfazl/w-ui/internal/notify"
	"github.com/abolfazl/w-ui/internal/routing"
	"github.com/abolfazl/w-ui/internal/service"
	"github.com/abolfazl/w-ui/internal/shaper"
)

// Options configures the loop.
// PolicySource hands the reconciler the routing policy for this tick.
//
// A function rather than the service itself, so the reconciler does not have to
// import the service package that imports it back.
type PolicySource func(context.Context) (routing.Policy, error)

// HopSource lists the upstream tunnels that should be up.
type HopSource func(context.Context) ([]routing.HopSpec, error)

type Options struct {
	DB       *gorm.DB
	Enforcer enforce.Enforcer
	Shaper   shaper.Shaper

	// Router applies the policy. Nil disables routing entirely, which is what
	// a panel with no outbounds configured wants.
	Router   *routing.Applier
	Hops     *routing.HopManager
	Policy   PolicySource
	HopsOf   HopSource
	Notifier *notify.Notifier
	// Pool holds the open drivers. The reconciler brings it in line with the
	// database on every tick, so an interface created from the panel starts
	// working within one tick instead of at the next restart.
	Pool     *backend.Pool
	Interval time.Duration
	Log      *slog.Logger

	// LocalNodeID is the node this panel runs on.
	//
	// Tunnels belonging to another node are skipped entirely: their kernel is
	// on another machine, and programming their peers here would build an
	// interface nobody dials while leaving the one customers actually use
	// untouched. The panel that runs there is sent the same desired state and
	// applies it with its own reconciler.
	LocalNodeID uint

	// Changes is told when the reconciler ends or starts a plan on its own,
	// so an open subscription page shows it at once. Nil tells nobody.
	Changes *service.Changes

	// PanelCert is the panel's own certificate, which this server's
	// OpenConnect tunnels take when it covers their address.
	PanelCert service.PanelCert

	// DataDir is the panel's data directory, under which the ports the
	// tunnels need are written for the firewall helper; empty writes none.
	DataDir string

	// NodeReportEvery is how far apart a node's usage reports are (the
	// nodes package's SyncInterval); zero is the usual twenty seconds.
	NodeReportEvery time.Duration
}

// Stats is what the last tick did, for the settings page and the logs.
type Stats struct {
	Ticks        uint64    `json:"ticks"`
	LastRun      time.Time `json:"lastRun"`
	LastDuration string    `json:"lastDuration"`
	Clients      int       `json:"clients"`
	Accounts     int       `json:"accounts"`
	BytesCounted uint64    `json:"bytesCounted"`
	Exhausted    int64     `json:"exhausted"`
	Expired      int64     `json:"expired"`
	LastError    string    `json:"lastError,omitempty"`
}

// Reconciler is the loop.
type Reconciler struct {
	db       *gorm.DB
	enforcer enforce.Enforcer
	shaper   shaper.Shaper
	router   *routing.Applier
	hops     *routing.HopManager
	policyOf PolicySource
	hopsOf   HopSource
	notifier *notify.Notifier
	pool     *backend.Pool
	interval time.Duration
	log      *slog.Logger
	writer   *trafficWriter
	// localNodeID is the node this panel programs. Everything belonging to
	// another node is another panel's to apply.
	localNodeID uint

	// conc holds customers to the connections their plan allows.
	conc *concurrency
	// drain is which counters the next tick drains (drain.go). Touched by
	// collect alone, which runs on the loop's one goroutine.
	drain drainState
	// speed is each customer's speed right now, for the customer list.
	speed *speedTracker
	// fileSpeed is the same for each file -- one customer's credentials on
	// one tunnel -- so a tunnel's speed is what its own files move: a
	// customer on two tunnels is not counted on both.
	fileSpeed *speedTracker
	// OnHold carries a hold decided here to the node serving the device.
	// Set by the panel's node syncer; nil when there are no nodes.
	OnHold func(nodeID uint, hold fleet.NodeHold)

	// suspended is the last set of operators read as suspended, kept for a
	// tick on which it cannot be read. See lastSuspended.
	suspendedMu sync.Mutex
	suspended   map[uint]bool

	mu    sync.RWMutex
	stats Stats
	// lastRouteErr is the routing failure already reported, for the same reason
	// as lastShapeErr below.
	lastRouteErr string
	// lastShapeErr is the shaping failure already reported. A server whose
	// kernel cannot shape would otherwise log the same line every couple of
	// seconds for as long as it runs, which buries everything else.
	lastShapeErr string
	// firewallWritten is the ports file last written for the firewall
	// helper, so it is written only when the ports change.
	firewallWritten []byte
	// sessions is what has been laid on each session's own link.
	sessions sessionShapes
	// lastPrune is when stale connection addresses were last swept.
	lastPrune time.Time
	// lastHistory is when the sharing report was last written down.
	lastHistory time.Time
	// lastRenew is when plans that renew by the period were last looked at.
	lastRenew time.Time

	// changes is told when a plan ends or starts here.
	changes *service.Changes
	// panelCert is the panel's own certificate.
	panelCert service.PanelCert
	// dataDir is where the firewall helper reads the tunnels' ports.
	dataDir string
	// nodeEvery is how far apart a node's usage reports are.
	nodeEvery time.Duration
	// gws is the veil gateways in front of this server's tunnels.
	gws gateways
	// certWake has the certificate worker look at once (wakeCertificates).
	certWake chan struct{}
	// ticking is set while a pass runs, so a second cannot start beside it.
	ticking atomic.Bool

	// near is the customers close to their allowance as of the last pass:
	// their usage is written every tick (writeNearLimit).
	nearMu sync.Mutex
	near   map[uint]bool

	// problems is what is going wrong now, for the panel's pages.
	problems problems

	// pendingSM is self-metered usage drained from a driver but not yet charged
	// to a customer because the account->client read failed this tick. Driver
	// usage is read-and-zero, so these bytes are gone from the driver and would
	// be lost if dropped; they are carried here and charged on a later tick once
	// the read succeeds. Touched only by the single reconcile loop (collect), so
	// it needs no lock.
	pendingSM map[uint]usageDelta
}

// New builds a reconciler.
func New(o Options) *Reconciler {
	interval := o.Interval
	if interval < time.Second {
		interval = 2 * time.Second
	}
	// How far apart a node's usage reports are, which is the span its
	// numbers cover when they are turned into a speed.
	nodeEvery := o.NodeReportEvery
	if nodeEvery <= 0 {
		nodeEvery = defaultNodeReportEvery
	}
	return &Reconciler{
		nodeEvery: nodeEvery,
		dataDir:   o.DataDir,
		conc:      newConcurrency(),
		speed:     newSpeedTracker(interval, nodeEvery),
		fileSpeed: newSpeedTracker(interval, nodeEvery),
		db:        o.DB,
		enforcer:  o.Enforcer,
		shaper:    o.Shaper,
		router:    o.Router,
		hops:      o.Hops,
		policyOf:  o.Policy,
		hopsOf:    o.HopsOf,
		notifier:  o.Notifier,
		pool:      o.Pool,
		interval:  interval,
		log:       o.Log,
		writer:    newTrafficWriter(o.DB, o.Log),
		// Zero would silently match nothing and leave a panel programming an
		// empty kernel, so it falls back to the first node, which is this one on
		// every install that has never added a second.
		localNodeID: max64(o.LocalNodeID, 1),
		changes:     o.Changes,
		panelCert:   o.PanelCert,
		certWake:    make(chan struct{}, 1),
	}
}

// Start runs the loop until ctx is done.
func (r *Reconciler) Start(ctx context.Context) {
	r.recoverKernelUsage(ctx)
	r.writer.start(ctx)
	go r.issueCertificates(ctx)

	go func() {
		t := time.NewTicker(r.interval)
		defer t.Stop()

		// An immediate first pass so a restarted panel rebuilds kernel state
		// straight away instead of leaving customers unmetered for a tick.
		r.Tick(ctx)

		for {
			select {
			case <-ctx.Done():
				r.StopGateways()
				return
			case <-t.C:
				r.Tick(ctx)
			}
		}
	}()
}

// IKEv2 device certificates are made beside the reconciler, never on its
// pass. A device without one is looked for every certNewEvery, which is one
// indexed question, and at once when a pass finds one waiting
// (wakeCertificates); every device's certificate is read for its expiry and
// its name every certFullEvery. A device whose certificate arrives is
// described to its tunnel on the next pass.
const (
	certNewEvery  = 5 * time.Second
	certFullEvery = time.Minute
)

// wakeCertificates has the certificate worker look now rather than at its
// next tick: a device just made waits for its key, not for the clock. It
// never blocks a pass; a wake already pending covers this one.
func (r *Reconciler) wakeCertificates() {
	select {
	case r.certWake <- struct{}{}:
	default:
	}
}

func (r *Reconciler) issueCertificates(ctx context.Context) {
	t := time.NewTicker(certNewEvery)
	defer t.Stop()
	var lastFull time.Time
	for {
		now := time.Now()
		full := now.Sub(lastFull) >= certFullEvery
		// Every server this panel makes certificates for: its own, and the
		// nodes it manages.
		var nodes []uint
		if err := r.db.WithContext(ctx).Model(&model.Node{}).Order("id").Pluck("id", &nodes).Error; err != nil && ctx.Err() == nil {
			r.log.Error("IKEv2 certificates: read the servers", "error", err)
		}
		if len(nodes) == 0 {
			nodes = []uint{r.localNodeID}
		}
		for _, id := range nodes {
			if err := service.EnsureIKEv2Certs(ctx, r.db, id, now, full); err != nil && ctx.Err() == nil {
				r.log.Error("IKEv2 certificates", "node", id, "error", err)
			}
		}
		if full {
			lastFull = now
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-r.certWake:
		}
	}
}

// AddNodeReport folds what a remote node counted into the customers' totals
// and their files' rows.
//
// The same totals the local kernel feeds, through the same batching writer, so a
// customer's allowance is one number spent across every server they reach. That
// is the whole point of the shared plan: a node counting its own share and
// enforcing against it would cut somebody off at a third of what they bought.
//
// One report is handed to the writer in one call, so a customer's usage and
// what their files carried on that node are written in the same flush and the
// per-user table never shows one without the other.
//
// Takes the service package's plain rows rather than the node package's
// types. This package is the only thing that talks to the data plane and
// imports nothing that imports it back; the node package's types here would
// be the first strand of a cycle.
func (r *Reconciler) AddNodeReport(usage []fleet.NodeUsage, devices []fleet.NodeDeviceUsage) {
	now := time.Now().UTC()
	batch := make([]trafficUpdate, 0, len(usage)+len(devices))
	for _, u := range usage {
		if u.OriginID == 0 || u.Bytes == 0 {
			continue
		}
		// A node reports what moved since its last report, one sync apart.
		r.speed.fromNode(u.OriginID, u.Up, u.Down, r.nodeEvery, now)
		batch = append(batch, trafficUpdate{Key: keyFromClientID(u.OriginID), Bytes: u.Bytes, Up: u.Up, Down: u.Down, At: now})
	}
	for _, d := range devices {
		if d.OriginID == 0 || d.Up+d.Down == 0 {
			continue
		}
		r.fileSpeed.fromNode(d.OriginID, d.Up, d.Down, r.nodeEvery, now)
		batch = append(batch,
			trafficUpdate{AccountID: d.OriginID, DevUp: d.Up, DevDown: d.Down, At: now},
			// A file that moved traffic on a node was used: what starts a
			// plan that starts on first use (activation.go) and shows a
			// customer as last online. The node's handshakes, or a 3x-ui's,
			// do not come here; its traffic does.
			trafficUpdate{AccountID: d.OriginID, Handshake: now, At: now})
	}
	r.writer.submit(batch...)
}

// Stats returns what the last tick did.
func (r *Reconciler) Stats() Stats {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.stats
}

// Health is what monitoring is told about the loop.
type Health struct {
	// Every is how often a pass runs; LastRun when the last one started,
	// and LastError what stopped it, if anything did.
	Every     time.Duration
	LastRun   time.Time
	LastError string
	Ticks     uint64
	// UsageFailing is the last write of usage failing; what it carried is
	// kept and written by the next. UsageFailures counts every failed
	// write since start, UsageHeld the customers whose usage is waiting.
	UsageFailing  bool
	UsageFailures uint64
	UsageHeld     int
}

// Health says how the loop is doing.
func (r *Reconciler) Health() Health {
	r.mu.RLock()
	h := Health{Every: r.interval, LastRun: r.stats.LastRun, LastError: r.stats.LastError, Ticks: r.stats.Ticks}
	r.mu.RUnlock()
	h.UsageFailing, h.UsageFailures, h.UsageHeld = r.writer.health()
	return h
}

// Tick runs one full reconciliation. Exported so tests can drive it directly
// rather than waiting on wall-clock time.
func (r *Reconciler) Tick(ctx context.Context) {
	// One pass at a time. The loop's own timer and a pass an operator's button
	// asks for (tickNow) both land here; two at once would race over the same
	// kernel, pool and counters, and a pass that is already running is about
	// to do exactly what the second one would. Skipped rather than queued: the
	// next tick reads the database afresh anyway.
	if !r.ticking.CompareAndSwap(false, true) {
		return
	}
	defer r.ticking.Store(false)

	started := time.Now()
	err := r.safeReconcile(ctx)

	r.mu.Lock()
	r.stats.Ticks++
	r.stats.LastRun = started
	r.stats.LastDuration = time.Since(started).Round(time.Millisecond).String()
	if err != nil {
		r.stats.LastError = err.Error()
	} else {
		r.stats.LastError = ""
	}
	r.mu.Unlock()
	if err != nil {
		r.problems.set(ProblemLoopFailed, Problem{Code: ProblemLoopFailed, Detail: err.Error()})
	} else {
		r.problems.clear(ProblemLoopFailed)
	}

	if err != nil {
		r.log.Error("reconcile failed", "error", err)
	}
}

// safeReconcile runs one pass and turns a panic into an error instead of
// letting it take the whole panel down. A panic anywhere in the pass used to
// kill the process; under Restart=always that reads as the panel crashing every
// few minutes and dropping every customer's tunnel with it. Here the pass is
// contained: the panic becomes the tick's error (so it shows on the health
// page and in the problems list), and the full stack is logged so it can still
// be found and fixed rather than silently swallowed.
func (r *Reconciler) safeReconcile(ctx context.Context) (err error) {
	defer func() {
		if p := recover(); p != nil {
			r.log.Error("reconcile panicked; the panel kept running and will retry next tick",
				"panic", p, "stack", string(debug.Stack()))
			err = fmt.Errorf("reconcile panicked: %v", p)
		}
	}()
	return r.reconcile(ctx)
}

func (r *Reconciler) reconcile(ctx context.Context) error {
	// The three steps run in order -- collect, evaluate, apply -- but are
	// decoupled on failure: a transient collect or evaluate error must not
	// skip apply. apply is the only step that enforces expiry, suspension and
	// account changes down into the data plane (quota alone is held by the
	// kernel counter), so returning early on an upstream error is exactly how
	// enforcement "dies silently" -- an expired customer whose status was
	// flipped on an earlier tick would keep their peer and keep connecting
	// until collect and evaluate both recover.
	//
	// What apply cannot recover on its own is a *new* expiry or quota
	// crossing: flipping a client to expired/exhausted is evaluate's database
	// write, so while evaluate fails nobody is newly cut off. But apply still
	// enforces every cutoff already recorded, fresh reseller suspension (which
	// readDesired computes itself, not from evaluate) and every account and
	// interface change -- most of enforcement, instead of none.
	var errs []error

	// Collect first. Usage decides who is still allowed to be online, so
	// counting before evaluating means a client who ran out during this
	// interval is cut off in the same tick rather than the next one.
	counted, err := r.collect(ctx)
	if err != nil {
		errs = append(errs, fmt.Errorf("collect: %w", err))
	} else {
		// What this machine itself carried, against its own host's allowance.
		// Nodes are accounted for by the syncer as their usage arrives; this
		// is the same thing for the panel's own server, which is a server like
		// any other. Skipped when collect failed: counted is then zero and
		// nothing crossed the meter to record.
		if err := fleet.RecordNodeTraffic(ctx, r.db, r.localNodeID, counted, time.Now().UTC()); err != nil {
			r.log.Warn("could not record what this server carried", "error", err)
		}
	}

	// Evaluate limits in one statement rather than looping in Go. With ten
	// thousand clients this is the difference between a query and a stampede
	// of round trips.
	exhausted, expired, evalErr := r.evaluate(ctx)
	if evalErr != nil {
		errs = append(errs, fmt.Errorf("evaluate: %w", evalErr))
	}

	// Push the resulting desired state down -- always, even if collect or
	// evaluate failed above.
	clients, accounts, applyErr := r.apply(ctx)
	if applyErr != nil {
		errs = append(errs, fmt.Errorf("apply: %w", applyErr))
	}

	r.mu.Lock()
	r.stats.BytesCounted += counted
	if evalErr == nil {
		r.stats.Exhausted = exhausted
		r.stats.Expired = expired
	}
	if applyErr == nil {
		r.stats.Clients = clients
		r.stats.Accounts = accounts
	}
	r.mu.Unlock()
	return errors.Join(errs...)
}

// collect drains the kernel counters and folds them into stored usage.
//
// Draining is a read-and-zero in one operation, so there is no delta arithmetic
// and no reset detection: whatever comes back is exactly what flowed since the
// last tick. That is what makes the accounting correct across an interface
// restart, which is where counter-polling designs lose bytes.
//
// What each file carried comes from the same drain: the kernel counts every
// file on its own, and a customer's usage is the sum of those counts. A file's
// row in the per-user table is therefore measured, never worked out from the
// customer's total, and the rows add up to the total to the byte.
func (r *Reconciler) collect(ctx context.Context) (uint64, error) {
	// What each driver says of its files comes first: it is also what says
	// which files moved traffic, and so which counters are worth draining.
	type ifaceStats struct {
		id    uint
		stats []backend.Stat
	}
	var read []ifaceStats
	statsFailed := false
	for ifaceID, b := range r.pool.All() {
		stats, err := b.Stats(ctx)
		if err != nil {
			r.log.Warn("driver stats unavailable", "interface", ifaceID, "error", err)
			statsFailed = true
			continue
		}
		read = append(read, ifaceStats{ifaceID, stats})
	}

	var all []backend.Stat
	for _, is := range read {
		all = append(all, is.stats...)
	}
	var drained []enforce.Usage
	var err error
	if files, full := r.drainPlan(all, statsFailed); full {
		drained, err = r.enforcer.DrainCounters(ctx)
	} else {
		drained, err = r.enforcer.DrainFiles(ctx, files)
	}
	if err != nil {
		return 0, err
	}

	now := time.Now().UTC()
	total, billed, files := r.charge(drained, now)
	r.writeNearLimit(ctx, billed)
	r.speed.local(billed, now)
	r.fileSpeed.local(files, now)

	// Handshakes and endpoints come from the drivers, not from nftables, and
	// are what the online indicator and the sharing detector read.
	seen := map[uint]string{}
	for _, is := range read {
		ifaceID, stats := is.id, is.stats
		for i := range stats {
			stats[i].Endpoint = r.realEndpoint(ifaceID, stats[i].Endpoint)
		}
		r.conc.observe(stats, now)
		for _, s := range stats {
			if s.LastHandshake.IsZero() {
				continue
			}
			r.writer.submit(trafficUpdate{
				AccountID: s.AccountID,
				Handshake: s.LastHandshake,
				Endpoint:  s.Endpoint,
				At:        now,
			})
			// Only a live session marks its address as in use: a peer that
			// stopped hours ago still reports the address it last had, and
			// refreshing that would count a switched-off phone as connected.
			if s.Endpoint != "" && now.Sub(s.LastHandshake) < liveWindow() {
				seen[s.AccountID] = s.Endpoint
			}
		}
	}

	// Written straight through rather than held for the traffic writer's
	// next flush: this is an upsert of at most one row per connected account,
	// and the sharing report reads it as it happens.
	if err := recordEndpoints(ctx, r.db, seen, r.conc.clients(), now); err != nil {
		r.log.Warn("could not record connection addresses", "error", err)
	}
	r.maybePrune(ctx, now)
	r.maybeRecordSharing(ctx, now)

	// The userspace drivers (xray) have no kernel counter in the drain above;
	// they report their own usage, folded into the same billing path. Added to
	// the total so the throughput figure counts them too.
	total += r.collectSelfMetered(ctx, now)

	return total, nil
}

// closeToLimit is how near its allowance a customer's usage must be for
// what they used each tick to be written at once rather than with the
// next flush: within this share of the allowance, or nearLimitBytes,
// whichever is more.
const (
	closeToLimitShare = 20 // 1/20: five percent
	nearLimitBytes    = 64 << 20
)

// nearAllowance reports whether a customer is close enough to their
// allowance to be written every tick.
func nearAllowance(quota, used uint64) bool {
	if quota == 0 {
		return false
	}
	left := uint64(0)
	if quota > used {
		left = quota - used
	}
	return left < max(quota/closeToLimitShare, nearLimitBytes)
}

// writeNearLimit writes at once what the customers near their allowance
// used this tick. Everyone's usage is written every flushInterval; a
// reboot or a power cut loses what was not, and the kernel's quota, rebuilt
// from the stored figure, would then let those bytes through again. For a
// customer far from their limit that is a little usage unbilled; for one
// near it, it is going past it. Writing everyone every tick costs 42ms a
// write with 1,000 customers moving traffic and 248ms with 5,000
// (BenchmarkAUsageWrite); the few near their limit cost a couple.
func (r *Reconciler) writeNearLimit(ctx context.Context, moved map[uint]usageDelta) {
	r.nearMu.Lock()
	near := r.near
	r.nearMu.Unlock()
	if len(near) == 0 || len(moved) == 0 {
		return
	}
	var ids []uint
	for id := range moved {
		if near[id] {
			ids = append(ids, id)
		}
	}
	if len(ids) > 0 {
		r.writer.flushClients(ctx, ids)
	}
}

// charge hands what the kernel's counters drained to the traffic writer:
// each customer's usage and what each of their files carried, in one call
// so they are written in one flush. It says the total, and what each
// customer and each file moved, for their speeds.
func (r *Reconciler) charge(drained []enforce.Usage, now time.Time) (uint64, map[uint]usageDelta, map[uint]usageDelta) {
	var total uint64
	billed := map[uint]usageDelta{} // client -> what it used this tick, for its speed
	files := map[uint]usageDelta{}  // account -> what it carried this tick, for its speed
	for _, d := range drained {
		id, ok := clientIDFromKey(d.Key)
		if !ok || d.Bytes == 0 {
			continue // idle clients are not worth a write
		}
		total += d.Bytes
		billed[id] = usageDelta{Bytes: d.Bytes, Up: d.Up, Down: d.Down}
		batch := make([]trafficUpdate, 0, 1+len(d.Files))
		batch = append(batch, trafficUpdate{Key: d.Key, Bytes: d.Bytes, Up: d.Up, Down: d.Down, At: now})
		for _, f := range d.Files {
			if f.Account == 0 || f.Up+f.Down == 0 {
				continue
			}
			files[f.Account] = usageDelta{Bytes: f.Up + f.Down, Up: f.Up, Down: f.Down}
			batch = append(batch, trafficUpdate{AccountID: f.Account, DevUp: f.Up, DevDown: f.Down, At: now})
		}
		r.writer.submit(batch...)
	}
	return total, billed, files
}

// recoverKernelUsage charges, once at start and before anything is applied,
// what the kernel counted while this panel was not writing it down.
//
// The kernel's table outlives the panel: a panel that stops -- cleanly, or
// killed mid-flight -- leaves its counters and its quotas counting. Two
// things were lost on the way back. The bytes drained before the stop but
// not yet written (the writer holds them up to flushInterval) were never
// charged. And the first apply rewrites the table, seeding each quota from
// the stored usage -- which did not have those bytes, nor the ones the
// counters still held -- so whatever was missing was given away free.
//
// So, before the first pass: the counters are drained and charged; each
// quota's own tally, which counted every byte up to now, is read; and
// where it is more than what is stored and what was just drained, the
// difference is charged too. Then it is all written, synchronously, so the
// first apply seeds every quota from complete figures. The quota's tally
// trails usage on other servers (it is reseeded from the stored figure,
// which has theirs), so what it adds is never more than this server
// carried. A table that is not there -- a reboot, a first start -- has
// nothing to recover.
func (r *Reconciler) recoverKernelUsage(ctx context.Context) {
	drained, err := r.drainAllAtStart(ctx)
	if err != nil {
		r.log.Warn("could not read the kernel's counters at start; usage counted while the panel was down may be missing",
			"error", err)
		return
	}
	quotas, err := r.enforcer.Usage(ctx)
	if err != nil {
		r.log.Warn("could not read the kernel's quotas at start; usage counted while the panel was down may be missing",
			"error", err)
	}
	now := time.Now().UTC()
	r.charge(drained, now)

	justDrained := make(map[uint]uint64, len(drained))
	for _, d := range drained {
		if id, ok := clientIDFromKey(d.Key); ok {
			justDrained[id] += d.Bytes
		}
	}
	tally := map[uint]uint64{}
	ids := make([]uint, 0, len(quotas))
	for _, q := range quotas {
		if id, ok := clientIDFromKey(q.Key); ok && q.Bytes > 0 {
			tally[id] = q.Bytes
			ids = append(ids, id)
		}
	}
	var missing []trafficUpdate
	var lost uint64
	if len(ids) > 0 {
		var rows []struct {
			ID        uint
			UsedBytes uint64
		}
		for start := 0; start < len(ids); start += 900 {
			var part []struct {
				ID        uint
				UsedBytes uint64
			}
			if err := r.db.WithContext(ctx).Model(&model.Client{}).Select("id, used_bytes").
				Where("id IN ?", ids[start:min(start+900, len(ids))]).Scan(&part).Error; err != nil {
				r.log.Warn("could not read stored usage at start; usage counted while the panel was down may be missing",
					"error", err)
				part = nil
			}
			rows = append(rows, part...)
		}
		for _, row := range rows {
			known := row.UsedBytes + justDrained[row.ID]
			if t := tally[row.ID]; t > known {
				missing = append(missing, trafficUpdate{Key: keyFromClientID(row.ID), Bytes: t - known, At: now})
				lost += t - known
			}
		}
	}
	r.writer.submit(missing...)
	r.writer.flush(ctx)
	if len(drained) > 0 || lost > 0 {
		r.log.Info("usage the kernel counted while the panel was down charged",
			"customers", len(justDrained), "unwrittenBytes", lost)
	}
}

// maybePrune sweeps stale addresses on a slow schedule of its own.
func (r *Reconciler) maybePrune(ctx context.Context, now time.Time) {
	r.mu.Lock()
	due := now.Sub(r.lastPrune) >= pruneEvery
	if due {
		r.lastPrune = now
	}
	r.mu.Unlock()

	if !due {
		return
	}
	if err := pruneEndpoints(ctx, r.db, now); err != nil {
		r.log.Warn("could not prune connection addresses", "error", err)
	}
}

// evaluate moves clients out of active when they run out of allowance or time.
func (r *Reconciler) evaluate(ctx context.Context) (exhausted, expired int64, err error) {
	now := time.Now().UTC()
	db := r.db.WithContext(ctx)

	// Plans that start on first use are turned into real dates before expiry
	// is evaluated, so a client cannot be expired in the same tick that starts
	// their clock.
	if _, err := r.activate(ctx, now); err != nil {
		r.log.Warn("could not start pending plans", "error", err)
	}
	// Renewed before the sweep below, so a customer whose period has just
	// begun is not cut off for the traffic of the one that ended.
	r.maybeRenew(ctx, now)

	// A customer the kernel has cut off is out too, though their stored
	// usage is a packet short of the limit: the packet that crossed it was
	// dropped before any counter saw it, so stored usage never reaches the
	// limit, and they would show as active while nothing of theirs passed.
	spent := r.spentInKernel(ctx)
	// As one list, however many the kernel reports (database.InIDs).
	spentIn, spentArgs := database.InIDs(db, "id", spent)
	outOfTraffic := "status = ? AND quota_bytes > 0 AND (used_bytes >= quota_bytes OR " + spentIn + ")"
	outArgs := append([]any{model.StatusActive}, spentArgs...)

	// Who is about to be cut off is read before the sweep. Afterwards the rows
	// no longer match the condition, so there would be no way to say whose
	// service just stopped — and "someone was cut off" is not a useful message.
	exhaustedNames := r.namesMatching(ctx, outOfTraffic, outArgs...)

	// Ended in the same transaction as their seats are given back: a
	// customer out of traffic holds no seat of an open account.
	res, err := endClients(ctx, db, model.StatusExhausted, outOfTraffic, outArgs...)
	if err != nil {
		return 0, 0, err
	}
	if res.RowsAffected > 0 {
		r.log.Info("clients cut off for reaching their allowance", "count", res.RowsAffected, "clients", strings.Join(exhaustedNames, ", "))
		r.changes.Notify()
		r.announce(notify.KindExhausted, "Allowance used up", exhaustedNames,
			"stopped: their data allowance is gone")
	}

	// Passed as plain strings: a slice of a named string type is not expanded
	// into an IN list, and the sweep silently matches nothing.
	expiredNames := r.namesMatching(ctx,
		"status IN (?) AND expires_at IS NOT NULL AND expires_at <= ?",
		[]string{string(model.StatusActive), string(model.StatusExhausted)}, now)

	res2, err := endClients(ctx, db, model.StatusExpired,
		"status IN (?) AND expires_at IS NOT NULL AND expires_at <= ?",
		[]string{string(model.StatusActive), string(model.StatusExhausted)}, now)
	if err != nil {
		return 0, 0, err
	}
	if res2.RowsAffected > 0 {
		r.log.Info("clients expired", "count", res2.RowsAffected, "clients", strings.Join(expiredNames, ", "))
		r.changes.Notify()
		r.announce(notify.KindExpired, "Access expired", expiredNames,
			"stopped: their time is up")
	}

	return res.RowsAffected, res2.RowsAffected, nil
}

// ended is how many customers a sweep ended.
type ended struct{ RowsAffected int64 }

// endClients sets the customers a condition selects to status, and gives
// back the seats they held, in one transaction (service.SettleChange). Only
// the ids the condition matches are read: a sweep that ends nobody costs one
// indexed read.
func endClients(ctx context.Context, db *gorm.DB, status model.ClientStatus, where string, args ...any) (ended, error) {
	var ids []uint
	if err := db.Model(&model.Client{}).Where(where, args...).Pluck("id", &ids).Error; err != nil {
		return ended{}, err
	}
	if len(ids) == 0 {
		return ended{}, nil
	}
	var n int64
	err := service.SettleChange(ctx, db, ids, service.ByPanel, func(tx *gorm.DB) ([]uint, error) {
		// A batch at a time: a month's end, or the first sweep after a long
		// stop, can end more customers than one statement may name.
		for _, part := range idset.Chunks(ids, idset.Batch) {
			res := tx.Model(&model.Client{}).Where("id IN ?", part).Where(where, args...).Update("status", status)
			if res.Error != nil {
				return nil, res.Error
			}
			n += res.RowsAffected
		}
		return nil, nil
	})
	return ended{RowsAffected: n}, err
}

// namesMatching reads the client names a condition selects, capped so a mass
// expiry does not build a message nobody can read.
func (r *Reconciler) namesMatching(ctx context.Context, where string, args ...any) []string {
	if r.notifier == nil {
		return nil // nobody is listening; do not pay for the query
	}
	var names []string
	err := r.db.WithContext(ctx).Model(&model.Client{}).
		Where(where, args...).
		Order("id").Limit(20).Pluck("name", &names).Error
	if err != nil {
		r.log.Debug("could not read client names for a notification", "error", err)
		return nil
	}
	return names
}

// announce sends one message about a group of clients.
func (r *Reconciler) announce(kind notify.Kind, title string, names []string, what string) {
	if r.notifier == nil || len(names) == 0 {
		return
	}
	body := strings.Join(names, ", ") + " — " + what
	if len(names) == 20 {
		body += " (and possibly more)"
	}
	r.notifier.Send(notify.Event{Kind: kind, Title: title, Body: body, At: time.Now().UTC()})
}

// desired is the state the database says should exist.
type desired struct {
	// interfaces is what the pool is brought in line with.
	interfaces []model.Interface
	// disabled is the interfaces on this node switched off in the database,
	// whose devices are taken down rather than left standing.
	disabled []model.Interface
	rules    []enforce.Rule
	shaping  []shaper.Client
	devices  []string
	// sessionRate is the class of each device whose customer has a rate,
	// for tunnels that carry each session on a link of its own.
	sessionRate map[uint]shaper.Client
	perIface    map[uint][]backend.DesiredAccount
	clients     int
	accounts    int
	// certsWanted is set when a device here waits for its IKEv2 certificate.
	certsWanted bool
}

// apply reads the desired state and pushes it to the enforcer and the drivers.
func (r *Reconciler) apply(ctx context.Context) (int, int, error) {
	d, err := r.readDesired(ctx)
	if err != nil {
		return 0, 0, err
	}
	if d.certsWanted {
		r.wakeCertificates()
	}

	// Drivers first, and from the database rather than from whatever was open
	// at startup. An interface added since then has no driver yet, and one that
	// failed to open gets another attempt: the reasons they fail are mostly
	// temporary, and the alternative is an interface that looks configured and
	// silently carries nothing until the panel is restarted.
	if r.pool != nil {
		// Switched-off interfaces are taken down first, while their drivers are
		// still open, so a driver that has its own teardown (an OpenVPN or IKEv2
		// agent to stop) runs it rather than leaving the device for the by-name
		// pass alone. Then the rest are brought in line.
		for i := range d.disabled {
			r.pool.Down(ctx, &d.disabled[i])
		}
		r.pool.Sync(ctx, d.interfaces)
	}

	// The enforcer goes first. If a client just ran out, the kernel should stop
	// their traffic before the driver gets round to removing the peer, not
	// after.
	//
	// A failure here is recorded but not fatal to the rest of the tick. The
	// kernel drop is the fast cutoff, but the drivers remove an expired
	// customer's peer themselves -- the thorough cutoff for address-based
	// protocols, independent of the kernel ruleset. Returning here would skip
	// that driver sync and leave an expired customer connected at exactly the
	// moment the kernel drop also failed. So press on and return the error at
	// the end of the tick instead.
	var enforceErr error
	if err := r.enforcer.Apply(ctx, d.rules); err != nil {
		r.problems.set(ProblemEnforceFailed, Problem{Code: ProblemEnforceFailed, Detail: err.Error()})
		enforceErr = fmt.Errorf("enforcer: %w", err)
	} else {
		r.problems.clear(ProblemEnforceFailed)
	}

	// Shaping comes after the ruleset, because the nftables chain is what
	// stamps a packet with the class the hierarchy below is built from. A class
	// that exists before anything is stamped with it is merely idle; a stamp
	// pointing at a class that does not exist yet would fall through to the
	// default and leave the customer briefly unshaped.
	if r.shaper != nil && len(d.devices) > 0 {
		err := r.shaper.Apply(ctx, d.devices, d.shaping)
		switch {
		case err != nil && err.Error() != r.shapeErr():
			// A shaping failure is not a reason to stop enforcing quotas, which
			// is the guarantee customers are actually sold.
			r.log.Warn("rate limits are not being applied", "error", err)
			r.setShapeErr(err.Error())
		case err == nil && r.shapeErr() != "":
			r.log.Info("rate limits are being applied again")
			r.setShapeErr("")
		}
	}

	r.shapeSessions(ctx, d)
	r.keepFirewall(d.interfaces)

	// Routing comes after enforcement and before the drivers.
	//
	// After enforcement, because a customer who has just run out should be
	// stopped rather than re-routed. Before the drivers, because a peer that is
	// about to be added should find its exit already in place — the reverse
	// order gives the customer a working tunnel that briefly leaves through the
	// wrong address, which is the one thing a foreign exit is bought to avoid.
	r.applyRouting(ctx)

	for ifaceID, b := range r.pool.All() {
		want := d.perIface[ifaceID]
		if want == nil {
			want = []backend.DesiredAccount{}
		}
		rep, err := b.Sync(ctx, want)
		if err != nil {
			// A cancelled context is the panel shutting down, not a fault.
			// Logged as an error it made every restart look like something
			// broke, which is how a real failure gets read past.
			if ctx.Err() != nil {
				r.log.Debug("driver sync stopped by shutdown",
					"interface", ifaceID, "error", err)
				continue
			}
			// One broken interface must not stop the others from being
			// reconciled, so this is logged and the loop continues.
			r.log.Error("driver sync failed", "interface", ifaceID, "error", err)
			continue
		}
		if rep.Changed() {
			r.log.Info("driver state changed",
				"interface", ifaceID,
				"added", rep.Added, "removed", rep.Removed, "updated", rep.Updated)
		}
	}
	// The gateways last: they stand beside tunnels that are up by now, and
	// carry the devices the tunnels were just given.
	r.keepStealth(d)
	return d.clients, d.accounts, enforceErr
}

// ApplyRouting does the routing part of a tick now, for the Save button on
// the outbounds page, and reports how it went.
func (r *Reconciler) ApplyRouting(ctx context.Context) error {
	r.applyRouting(ctx)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.lastRouteErr != "" {
		return fmt.Errorf("routing: %s", r.lastRouteErr)
	}
	return nil
}

// applyRouting brings the hops up and pushes the policy to the kernel.
//
// Failures here are logged once and never fatal. A panel that stopped enforcing
// quotas because an upstream hop was unreachable would turn one operator's
// misconfiguration into free traffic for everybody.
func (r *Reconciler) applyRouting(ctx context.Context) {
	if r.router == nil || r.policyOf == nil {
		return
	}

	// Hops first: the policy that follows references their devices, and a
	// routing rule pointing at an interface that does not exist yet would drop
	// traffic into a table with no route.
	if r.hops != nil && r.hopsOf != nil {
		if specs, err := r.hopsOf(ctx); err != nil {
			r.noteRouteErr(err)
			return
		} else if err := r.hops.Sync(ctx, specs); err != nil {
			r.noteRouteErr(err)
			// Carrying on deliberately: the hops that did come up should still
			// get their rules, and the ones that did not will simply have no
			// traffic steered at them.
		}
	}

	policy, err := r.policyOf(ctx)
	if err != nil {
		r.noteRouteErr(err)
		return
	}
	if err := r.router.Apply(ctx, policy); err != nil {
		r.noteRouteErr(err)
		return
	}
	r.clearRouteErr()
}

func (r *Reconciler) noteRouteErr(err error) {
	msg := err.Error()
	r.mu.Lock()
	repeat := r.lastRouteErr == msg
	r.lastRouteErr = msg
	r.mu.Unlock()
	if !repeat {
		// Said once. A server whose kernel cannot do this would otherwise log
		// the same line every two seconds and bury everything else.
		r.log.Warn("traffic routing is not being applied", "error", msg)
	}
}

func (r *Reconciler) clearRouteErr() {
	r.mu.Lock()
	had := r.lastRouteErr != ""
	r.lastRouteErr = ""
	r.mu.Unlock()
	if had {
		r.log.Info("traffic routing is being applied again")
	}
}

// lastSuspended remembers the suspended operators between ticks and stands
// in for them on a tick where they could not be read.
//
// Failing that read open -- treating every operator as in good standing --
// would put the customers of a reseller who was switched off back on the
// tunnels for as long as the database stayed unreachable: peers re-added,
// drop rules lifted, and sessions opened that the next good tick would have
// to cut again. The last answer read is the right one to keep until a new one
// can be.
func (r *Reconciler) lastSuspended(read map[uint]bool, err error) map[uint]bool {
	r.suspendedMu.Lock()
	defer r.suspendedMu.Unlock()
	if err != nil {
		r.log.Warn("could not read which operators are suspended; keeping the last known",
			"error", err, "suspended", len(r.suspended))
		return r.suspended
	}
	for id := range read {
		if !r.suspended[id] {
			r.log.Info("an operator is paused: every customer of theirs, and of their resellers, is off until they are back",
				"operator", id)
		}
	}
	for id := range r.suspended {
		if !read[id] {
			r.log.Info("an operator is back: their customers are served as they were", "operator", id)
		}
	}
	r.suspended = read
	return read
}

// serviceableFor reports whether this customer's devices belong on the
// tunnels right now: their own plan says so, and every operator above them
// is still in good standing.
//
// Above them is their direct owner -- a reseller or an admin -- and, for a
// reseller's customer, the admin over that reseller: AdminID is the top of
// the chain, zero when there is none. Suspending the admin thus stops their
// resellers' customers too, without a row on any of them being touched.
// passClientColumns is what of a customer the pass reads: who they are,
// whether they are served (status and the operators above), and what the
// kernel holds them to (allowance, usage, rate, connections).
var passClientColumns = []string{"id", "name", "status", "owner_id", "admin_id", "origin_id",
	"device_limit", "quota_bytes", "used_bytes", "rate_bits_per_sec"}

func serviceableFor(c *model.Client, suspended map[uint]bool) bool {
	return service.ServesNow(c, suspended)
}

// readDesired builds the target state from the database: what the kernel is
// to hold for every customer, and which files every tunnel is to carry.
//
// In order: the credentials a tunnel needs made, the rows a pass decides
// with, the sessions noted, which tunnels are this server's, then each
// customer decided on its own (desireClient).
func (r *Reconciler) readDesired(ctx context.Context) (*desired, error) {
	r.ensureCredentials(ctx)
	rows, err := r.loadPassRows(ctx)
	if err != nil {
		return nil, err
	}
	clients, accounts, interfaces := rows.clients, rows.accounts, rows.interfaces

	// Accounts on another node's tunnel are that node's to program. Kept out of
	// the desired state here so this kernel is never asked for a peer on an
	// interface it does not have.
	local, byCert := localTunnels(interfaces)

	// They are still counted: the connections limit is the customer's, and
	// a device on another node is one of their connections. So every
	// account is grouped by customer for the limit, and only the local ones
	// go on to the desired set.
	r.noteSessions(clients, accounts)
	allByClient := make(map[uint][]model.Account, len(clients))
	for _, a := range accounts {
		allByClient[a.ClientID] = append(allByClient[a.ClientID], a)
	}
	kept := accounts[:0]
	for _, a := range accounts {
		if local[a.InterfaceID] {
			kept = append(kept, a)
		}
	}
	accounts = kept

	byClient := make(map[uint][]model.Account, len(clients))
	for _, a := range accounts {
		byClient[a.ClientID] = append(byClient[a.ClientID], a)
	}

	now := time.Now().UTC()
	// On a node, the panel that owns a customer decides for them, seeing
	// every server at once; this server decides only for its own customers,
	// and for managed ones only while that panel has gone quiet.
	panelSilent := r.conc.panelSilent(now)

	// A reseller switched off, out of time or out of allowance takes their
	// customers off the tunnels with them.
	//
	// Applied here, where service is decided, rather than by writing
	// anything onto those customers. Their own switches are left exactly as
	// they are, so restoring the reseller restores the service they had
	// rather than reviving plans that were stopped on purpose -- and the
	// customer rows never have to be written back when it happens.
	suspended := r.lastSuspended(service.SuspendedOwners(ctx, r.db, now))

	d := &desired{
		rules:       make([]enforce.Rule, 0, len(clients)),
		shaping:     make([]shaper.Client, 0, len(clients)),
		sessionRate: map[uint]shaper.Client{},
		perIface:    map[uint][]backend.DesiredAccount{},
		clients:     len(clients),
		accounts:    len(accounts),
		interfaces:  interfaces,
		disabled:    rows.disabled,
		devices:     shapedDevices(interfaces),
	}

	near := map[uint]bool{}
	for _, c := range clients {
		if nearAllowance(c.QuotaBytes, c.UsedBytes) {
			near[c.ID] = true
		}
	}
	r.nearMu.Lock()
	r.near = near
	r.nearMu.Unlock()

	for i := range clients {
		c := &clients[i]
		// A customer with every device on other nodes still has a limit to
		// be held to, so the limit runs before the local check below.
		if serviceableFor(c, suspended) && (c.OriginID == 0 || panelSilent) {
			r.holdOver(ctx, c, allByClient[c.ID], now)
		}
		r.desireClient(d, c, byClient[c.ID], serviceableFor(c, suspended), byCert, now)
	}
	return d, nil
}

// ensureCredentials makes what a tunnel needs before it can carry anyone:
// OpenConnect certificates, the stealth transports' secrets, keys and
// certificates. A failure is logged and the pass goes on with what exists.
func (r *Reconciler) ensureCredentials(ctx context.Context) {
	if err := service.EnsureOpenConnectCerts(ctx, r.db, r.localNodeID, r.panelCert, time.Now()); err != nil {
		r.log.Error("OpenConnect certificates", "error", err)
	}
	if err := service.EnsureStealthSecrets(ctx, r.db); err != nil {
		r.log.Error("transport secrets", "error", err)
	}
	if err := service.EnsureStealthKeys(ctx, r.db, time.Now()); err != nil {
		r.log.Error("transport keys", "error", err)
	}
	if err := service.EnsureStealthCerts(ctx, r.db, r.localNodeID, r.panelCert, time.Now()); err != nil {
		r.log.Error("anchor certificates", "error", err)
	}
}

// passRows is what a pass reads from the database.
type passRows struct {
	clients    []model.Client
	accounts   []model.Account
	interfaces []model.Interface // this server's, switched on
	disabled   []model.Interface // this server's, switched off
}

// loadPassRows reads what a pass decides with.
func (r *Reconciler) loadPassRows(ctx context.Context) (passRows, error) {
	var rows passRows
	db := r.db.WithContext(ctx)

	// The columns this pass decides with, and no others: read every two
	// seconds for every customer, the rest of a customer's row (notes,
	// links, settings) is most of what a full read would scan.
	if err := db.Select(passClientColumns).Find(&rows.clients).Error; err != nil {
		return rows, fmt.Errorf("load clients: %w", err)
	}
	if err := db.Find(&rows.accounts).Error; err != nil {
		return rows, fmt.Errorf("load accounts: %w", err)
	}
	if err := db.Where("enabled = ? AND node_id = ?", true, r.localNodeID).
		Find(&rows.interfaces).Error; err != nil {
		return rows, fmt.Errorf("load interfaces: %w", err)
	}

	// Interfaces switched off on this machine. They keep their database row --
	// unlike a deleted one, which the panel's delete path takes down directly --
	// so the reconciler can still see them, and must: dropping an interface from
	// the desired set only closes its driver, and a close leaves the kernel
	// device up (so a restart keeps customers connected). Without taking these
	// down here, a disabled tunnel would keep carrying its customers while the
	// panel showed it down -- and on a node, which learns of the switch only
	// through this row, there is no other path that would ever stop it.
	if err := db.Where("enabled = ? AND node_id = ?", false, r.localNodeID).
		Find(&rows.disabled).Error; err != nil {
		return rows, fmt.Errorf("load disabled interfaces: %w", err)
	}

	// An interface's other addresses -- a relay in front of this server, a
	// spare name for when the first is blocked -- are what an L2TP or IKEv2
	// tunnel has to answer on as well: xl2tpd listens for them and the
	// IKEv2 certificate names them. Only a profile used to be given them.
	var hosts []model.Host
	if err := db.Where("enabled = ?", true).Order("priority, id").Find(&hosts).Error; err != nil {
		return rows, fmt.Errorf("load hosts: %w", err)
	}
	for i := range rows.interfaces {
		for _, h := range hosts {
			if h.InterfaceID == rows.interfaces[i].ID {
				rows.interfaces[i].Hosts = append(rows.interfaces[i].Hosts, h)
			}
		}
	}

	// A tunnel that has used its whole allowance this period, or whose lifetime
	// has ended, is taken down the way a switched-off one is: moved out of the
	// serving set into the disabled set, so apply's pool.Down tears it down and
	// a reset, a raised cap or a later expiry brings it back on the next pass.
	// Only a tunnel that set a cap or an expiry is ever looked at, so one that
	// set neither carries on exactly as before.
	now := time.Now().UTC()
	kept := rows.interfaces[:0]
	for _, iface := range rows.interfaces {
		switch {
		case iface.OverCap():
			r.log.Warn("tunnel has used its whole allowance; it is off until the allowance resets",
				"tunnel", iface.Name, "used", iface.UsedBytes, "allowance", iface.DataLimitBytes,
				"fix", "raise the allowance or clear the counter on the Interfaces page")
			rows.disabled = append(rows.disabled, iface)
		case iface.InboundExpired(now):
			r.log.Warn("tunnel has reached its expiry; it is off",
				"tunnel", iface.Name, "expiry", iface.ExpiresAt)
			rows.disabled = append(rows.disabled, iface)
		default:
			kept = append(kept, iface)
		}
	}
	rows.interfaces = kept

	// A machine past the transfer allowance its host gives it carries nobody,
	// the same as any node. The interfaces stay up and configured; what stops
	// is the peers on them, so the month rolling over puts everyone back
	// without rebuilding a thing.
	if r.overAllowance(ctx) {
		rows.interfaces = nil
	}
	return rows, nil
}

// localTunnels is which tunnels are this server's to program, and which of
// them are IKEv2 signing devices in by certificate: a device on one with
// none yet sets the certificate worker going at once.
func localTunnels(interfaces []model.Interface) (local, byCert map[uint]bool) {
	local = make(map[uint]bool, len(interfaces))
	byCert = map[uint]bool{}
	for _, iface := range interfaces {
		local[iface.ID] = true
		if iface.Protocol == model.ProtocolIKEv2 && iface.IKEv2.V.ByCertificate() {
			byCert[iface.ID] = true
		}
	}
	return local, byCert
}

// noteSessions tells the connection limit every file there is, local or
// not, and logs what the tunnels saw since the last tick: a device that
// came on, one that went quiet, one line each, the way a session log reads.
func (r *Reconciler) noteSessions(clients []model.Client, accounts []model.Account) {
	clientNames := make(map[uint]string, len(clients))
	for _, c := range clients {
		clientNames[c.ID] = c.Name
	}
	r.conc.remember(accounts, clientNames, r.localNodeID, time.Now().UTC())
	for _, ev := range r.conc.Events() {
		switch ev.Kind {
		case "connected":
			r.log.Info("device connected", "device", ev.Name, "from", ev.Addr)
		case "disconnected":
			r.log.Info("device disconnected", "device", ev.Name, "last", ev.Addr, "after", ev.For.Round(time.Second).String())
		}
	}
}

// desireClient adds one customer to the target state: their kernel rule,
// their shaping, and the files on this server's tunnels they are served
// on. accs is their files on this server; serviceable, whether they are
// served at all.
func (r *Reconciler) desireClient(d *desired, c *model.Client, accs []model.Account, serviceable bool,
	byCert map[uint]bool, now time.Time) {
	if len(accs) == 0 {
		return
	}

	files := make([]enforce.File, 0, len(accs))
	for _, a := range accs {
		if ip, err := netip.ParseAddr(a.IP); err == nil {
			files = append(files, enforce.File{Account: a.ID, Addr: ip})
		}
	}

	if !serviceable && c.Status.Serviceable() {
		cutoffDebug.Debug("kept off: an operator above is paused", "client", c.ID, "name", c.Name,
			"owner", c.OwnerID, "admin", c.AdminID)
	}

	// Every client gets a rule, including the cut-off ones. A rule that
	// drops is how the kernel refuses their traffic in the instant between
	// the cut-off and the driver removing their peer.
	d.rules = append(d.rules, enforce.Rule{
		Key:            enforce.Key(c.ID),
		Files:          files,
		QuotaBytes:     c.QuotaBytes,
		UsedBytes:      c.UsedBytes,
		RateBitsPerSec: c.RateBitsPerSec,
		Blocked:        !serviceable,
	})

	// A cut-off client is dropped outright, so a class for them would only
	// shape traffic that never leaves.
	if serviceable && c.RateBitsPerSec > 0 {
		d.shaping = append(d.shaping, shaper.Client{
			Key:            enforce.Key(c.ID),
			RateBitsPerSec: c.RateBitsPerSec,
		})
	}

	// Accounts of a non-serviceable client are simply left out of the
	// desired set, and Sync removes whatever it finds that is not listed.
	if !serviceable {
		return
	}
	r.desireLocalDevices(d, c, accs, byCert, now)
}

// desireLocalDevices adds a serviceable customer's devices on this server to
// the per-interface desired set, with their per-session rate. A device held
// off -- by this server or by the panel that owns the customer -- is left out:
// a WireGuard peer is removed by Sync, an OpenVPN session was ended when the
// hold began.
func (r *Reconciler) desireLocalDevices(d *desired, c *model.Client, accs []model.Account,
	byCert map[uint]bool, now time.Time) {
	for _, a := range accs {
		if !a.Enabled || r.conc.heldOff(a.ID, now) {
			continue
		}
		ip, err := netip.ParseAddr(a.IP)
		if err != nil {
			r.log.Warn("account has an unparseable address",
				"account", a.ID, "ip", a.IP)
			continue
		}
		if byCert[a.InterfaceID] && a.CertPEM == "" {
			d.certsWanted = true
		}
		if c.RateBitsPerSec > 0 {
			d.sessionRate[a.ID] = shaper.Client{Key: enforce.Key(c.ID), RateBitsPerSec: c.RateBitsPerSec}
		}
		d.perIface[a.InterfaceID] = append(d.perIface[a.InterfaceID], backend.DesiredAccount{
			ID:            a.ID,
			OriginID:      a.OriginID,
			DeviceName:    a.DeviceName,
			IP:            ip,
			PublicKey:     a.PublicKey,
			PresharedKey:  a.PresharedKey,
			StealthSecret: a.StealthSecret,
			Username:      a.Username,
			Secret:        a.Secret,
			Cert:          a.CertPEM,
		})
	}
}

// shapedDevices lists the devices a customer's traffic leaves by.
//
// The tunnel device carries what is sent to them, which is the direction a
// customer experiences as their speed. The egress interface carries what they
// send outward, already decapsulated, so the same class applies there. Both are
// egress paths, which is the only side a queue can be scheduled on.
//
// Anything not stamped with a class — the panel's own traffic, unlimited
// customers, and the encrypted tunnel packets themselves — falls into the
// default class, which is deliberately wider than any real link.
func shapedDevices(interfaces []model.Interface) []string {
	seen := map[string]bool{}
	var out []string

	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}

	for _, iface := range interfaces {
		// An L2TP or PPTP tunnel's own device is a placeholder that carries
		// nothing; its customers' traffic leaves by each session's link,
		// which is shaped on its own (see shapeSessions). OpenConnect's
		// likewise. IKEv2's is an xfrm device every session is tied to, so
		// what its customers are sent leaves by it, as by WireGuard's.
		if iface.Protocol.ByAgent() && iface.Protocol != model.ProtocolIKEv2 {
			continue
		}
		// Only the tunnel devices, which this panel created and nothing else
		// uses. The egress interface is deliberately left alone: it is the
		// machine's main network card, and replacing its root qdisc would throw
		// away whatever the distribution, the host, or another program running
		// on this server had configured there, and would put our hierarchy in
		// front of all of that traffic rather than only the tunnel's.
		//
		// The cost is that shaping applies to what a customer is sent. What
		// they send is not shaped.
		add(iface.Name)
	}
	sort.Strings(out)
	return out
}

func (r *Reconciler) shapeErr() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.lastShapeErr
}

func (r *Reconciler) setShapeErr(msg string) {
	r.mu.Lock()
	r.lastShapeErr = msg
	r.mu.Unlock()
}

// max64 keeps a node id usable when the caller left it unset.
func max64(v, floor uint) uint {
	if v < floor {
		return floor
	}
	return v
}

// overAllowance reports whether this machine has carried more this period than
// its host allows.
//
// Read every tick rather than cached: an operator raising the cap, or clearing
// the counter, should put customers back on within a tick and not after a
// restart.
func (r *Reconciler) overAllowance(ctx context.Context) bool {
	var node model.Node
	if err := r.db.WithContext(ctx).First(&node, r.localNodeID).Error; err != nil {
		return false // no row to read a limit from is no limit
	}
	if !node.OverAllowance {
		return false
	}
	r.log.Warn("this server has used its whole transfer allowance; customers are off it",
		"used", node.UsedBytes, "allowance", node.DataLimitBytes,
		"fix", "raise the allowance on the Servers page, or clear the counter")
	return true
}

// liveWindow is how recent a handshake has to be for a session to count as
// connected -- the panel's online window.
func liveWindow() time.Duration { return service.OnlineWindow() }

// holdOver holds a customer to the connections their plan allows, across
// every server they reach. What is over the limit is held off: a session on
// this server is ended here, one on a node is carried to it.
func (r *Reconciler) holdOver(ctx context.Context, c *model.Client, accs []model.Account, now time.Time) {
	for _, h := range r.conc.enforce(c, accs, now) {
		where := "here"
		if h.Node != 0 {
			where = fmt.Sprintf("node %d", h.Node)
		}
		r.log.Info("connection limit reached; device held off",
			"client", c.Name, "device", h.Account.DeviceName, "on", where,
			"limit", c.DeviceLimit, "until", h.Until.Format(time.Kitchen))
		r.recordHeld(ctx, c, h, where, now)
		if h.Node != 0 {
			if r.OnHold != nil {
				r.OnHold(h.Node, fleet.NodeHold{OriginID: h.Account.ID, Until: h.Until})
			}
			continue
		}
		r.kick(ctx, h.Account.InterfaceID, h.Account.ID, h.Account.DeviceName)
	}
}

// kick ends a session on this server, for the protocols that have one.
func (r *Reconciler) kick(ctx context.Context, ifaceID, accountID uint, device string) {
	if r.pool == nil {
		return
	}
	if b, ok := r.pool.Get(ifaceID); ok {
		key := fmt.Sprintf("%s/%d", ProblemDisconnectFailed, accountID)
		if err := b.Kick(ctx, accountID); err != nil && !errors.Is(err, backend.ErrNotSupported) {
			r.log.Warn("could not end a held-off session", "device", device, "error", err)
			r.problems.set(key, Problem{Code: ProblemDisconnectFailed, Detail: err.Error(),
				ClientID: r.conc.clients()[accountID], Device: device})
			return
		}
		r.problems.clear(key)
	}
}

// Hold applies a hold the panel that owns the customer decided: the account
// is off until then. Its session is ended now; a WireGuard peer goes at the
// next tick.
func (r *Reconciler) Hold(ctx context.Context, accountID uint, until time.Time) {
	r.conc.hold(accountID, until)
	r.conc.panelSpoke(time.Now().UTC())
	var a model.Account
	if err := r.db.WithContext(ctx).First(&a, accountID).Error; err != nil {
		return
	}
	r.log.Info("device held off by the panel", "device", a.DeviceName, "until", until.Format(time.Kitchen))
	r.kick(ctx, a.InterfaceID, a.ID, a.DeviceName)
}

// Sessions is what this server reports to the panel that manages it: every
// managed credential live here, by its id there.
func (r *Reconciler) Sessions() []fleet.NodeSession {
	now := time.Now().UTC()
	r.conc.panelSpoke(now)
	return r.conc.sessions(now)
}

// PanelSpoke notes that the managing panel is in touch, for the fallback.
func (r *Reconciler) PanelSpoke() { r.conc.panelSpoke(time.Now().UTC()) }

// SetRemoteSessions stores what one node just reported live on it.
func (r *Reconciler) SetRemoteSessions(nodeID uint, sessions []fleet.NodeSession) {
	r.conc.setRemote(nodeID, sessions, time.Now().UTC())
}

// Holds is every hold in force, by account id, for the syncer to carry to
// the nodes with each push.
func (r *Reconciler) Holds() map[uint]time.Time { return r.conc.holds(time.Now().UTC()) }

// ConnectionsNow is how many connections each customer has right now,
// across every server, for the list.
func (r *Reconciler) ConnectionsNow(clientIDs []uint) map[uint]int {
	return r.conc.connectionsNow(clientIDs, time.Now().UTC())
}

// FilesNow is which of these files -- accounts -- have a connection in
// use right now, on this server or a node, for one customer's page.
func (r *Reconciler) FilesNow(accountIDs []uint) map[uint]bool {
	return r.conc.filesNow(accountIDs, time.Now().UTC())
}

// Speeds is what each of these customers is moving right now; one moving
// nothing is absent.
func (r *Reconciler) Speeds(clientIDs []uint) map[uint]model.Speed {
	return r.speed.speeds(clientIDs, time.Now().UTC())
}

// FileSpeeds is what each file -- a customer's credentials on one tunnel --
// is moving right now, keyed by account id; one moving nothing is absent.
func (r *Reconciler) FileSpeeds() map[uint]model.Speed {
	return r.fileSpeed.moving(time.Now().UTC())
}

// defaultNodeReportEvery is how far apart a node's usage reports are when
// nobody said.
const defaultNodeReportEvery = 20 * time.Second

// LiveClients is every customer connected right now, for the counters.
func (r *Reconciler) LiveClients() []uint { return r.conc.liveClients(time.Now().UTC()) }

// nearLimit is how close to their limit a customer's stored usage has to be
// for the kernel to be asked whether it has cut them off: more than the
// biggest packet the kernel counts at once, a 64 KiB offloaded one.
const nearLimit = 64 << 10

// spentInKernel is the active customers close to their limit whose quota
// the kernel holds spent. Never nil, so it can stand in an IN list.
//
// Only where the kernel's tally agrees with the stored usage: a renewal or
// a reset zeroes the stored usage a tick before the kernel's quota is
// written again, and in between the kernel still holds the old period
// spent. Taken at its word then, it would cut the customer off again the
// moment they were let back in, and nothing would let them in after.
func (r *Reconciler) spentInKernel(ctx context.Context) []uint {
	out := []uint{0}
	var near []struct {
		ID         uint
		UsedBytes  uint64
		QuotaBytes uint64
	}
	if err := r.db.WithContext(ctx).Model(&model.Client{}).Select("id, used_bytes, quota_bytes").
		Where("status = ? AND quota_bytes > 0 AND used_bytes < quota_bytes AND used_bytes + ? >= quota_bytes",
			model.StatusActive, nearLimit).
		Scan(&near).Error; err != nil || len(near) == 0 {
		return out
	}
	keys := make([]string, 0, len(near))
	for _, c := range near {
		keys = append(keys, keyFromClientID(c.ID))
	}
	spent, err := r.enforcer.QuotaSpent(ctx, keys)
	if err != nil {
		r.log.Debug("could not ask the kernel which quotas are spent", "error", err)
		return out
	}
	for _, c := range near {
		// Agreeing is within one packet -- the one dropped uncounted -- and
		// never more than half the plan, so a plan smaller than a packet's
		// margin still tells a fresh period from a spent one.
		agree := min(uint64(nearLimit), c.QuotaBytes/2)
		if used, ok := spent[keyFromClientID(c.ID)]; ok && used <= c.UsedBytes+agree {
			out = append(out, c.ID)
		}
	}
	return out
}

// cutoffDebug is the cutoff area's debug lines (WUI_DEBUG=cutoff).
var cutoffDebug = logger.Area(nil, logger.AreaCutoff)
