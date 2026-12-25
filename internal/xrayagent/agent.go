// Package xrayagent is the root half of the native xray engine.
//
// It runs as `wui xray-agent <data dir>`, started by a systemd path unit the
// moment the panel writes the inbound's state file and stopping when none is
// left: nothing runs, and no xray, on a server with no native xray inbound.
//
// The panel runs unprivileged and cannot run xray, so it describes the inbound
// and its devices in a state file and this carries it out: it writes xray's
// config, runs xray against it, and from then on adds and removes devices and
// reads their usage through xray's own `xray api` subcommands -- so the one wui
// binary links neither xray-core nor gRPC. It writes back a report of what each
// device carried and who is online, which the panel bills from.
//
// The data directory belongs to the panel's user, so the state read from it is
// untrusted and is decoded and bounded again here before any of it reaches a
// file or a command.
package xrayagent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/abolfazl/w-ui/internal/enginekit"
	"github.com/abolfazl/w-ui/internal/xrayconf"
	"github.com/abolfazl/w-ui/internal/xraygen"
)

// APIPort is where xray's control inbound listens on the loopback, for
// `xray api` to reach. Fixed: a server carries one xray engine.
const APIPort = 10085

// Engine is what the agent does to the machine: everything that touches xray.
// The Linux implementation runs the real `xray` binary; tests give it a
// recording stand-in, so the agent's logic is checked with no xray present.
type Engine interface {
	// EnsureInstalled installs xray if it is missing. Called once a run.
	EnsureInstalled(ctx context.Context) error
	// EnsureGeo makes the geoip.dat/geosite.dat files available to xray before a
	// config that needs them is loaded. mode is "auto" (fetch and keep) or
	// "manual"/"" (the operator provides them). need says whether a routing rule
	// actually references geo data. It returns a notice the operator should see
	// (empty when all is well) and an error only when the inbound must not be
	// started -- a needed file is missing and could not be fetched -- so the
	// running config is left untouched rather than restarted into one xray would
	// reject.
	EnsureGeo(ctx context.Context, mode, source string, need bool) (notice string, err error)
	// Restart writes the config and (re)starts xray on it. Used for the first
	// start and whenever the inbound itself changes; a device change does not
	// restart.
	// It returns once xray answers, or with why it does not.
	Restart(ctx context.Context, config []byte) error
	// Check has xray read a config without serving it.
	Check(ctx context.Context, config []byte) error
	// Save writes the config without a restart: what a live change of the
	// devices made of it, for xray to come back with if it goes down.
	Save(config []byte) error
	// Current is the config last written.
	Current() []byte
	// PortHeld says why an inbound cannot take its port, "" when it can. Asked
	// with xray down.
	PortHeld(listen string, port int, networks []string) string
	// Stop ends xray and every session on it.
	Stop(ctx context.Context) error
	// Running reports whether xray is up.
	Running() bool

	// AddUsers adds devices to a live inbound with no restart, through
	// `xray api adu`, which reads them out of doc -- the served inbound carrying
	// those devices, built by the agent. RemoveUsers removes devices by their
	// emails through `xray api rmu -tag`; one that is not there is no error.
	AddUsers(ctx context.Context, doc []byte) error
	RemoveUsers(ctx context.Context, tag string, emails []string) error

	// Drop ends the connections to a port that come from these addresses. xray
	// lets go of a user it was told to remove only for connections to come.
	Drop(ctx context.Context, port int, ips []string) error

	// Stats is every counter, read-and-zeroed. OnlineIPs maps each online
	// device's email to the source addresses it is live from, for the sharing
	// detector.
	Stats(ctx context.Context) (map[string]int64, error)
	OnlineIPs(ctx context.Context) (map[string][]string, error)
}

// Files is the agent's view of the panel's directory.
type Files interface {
	ReadState() (raw []byte, ok bool, err error)
	WriteReport(r *xrayconf.Report) error
	RemoveReport() error
	// Ack is the batch of usage the panel took last, and LastReport what the
	// agent before this one left behind.
	Ack() string
	LastReport() *xrayconf.Report
}

// Agent carries out the panel's state for the native xray inbound.
type Agent struct {
	sys   Engine
	files Files
	log   *slog.Logger
	now   func() time.Time

	// meter holds what the devices carried until the panel has charged it.
	meter    enginekit.Batches
	restored bool

	installed bool
	// appliedInbound is, per inbound id, the fingerprint of that inbound's own
	// settings (everything but the devices): a change there, or an inbound
	// appearing or going, rewrites the config and restarts xray; a change in the
	// devices alone does not. An id missing here is one xray is not known to
	// carry, which also forces the restart.
	appliedInbound map[uint]string
	// applied is, per inbound id, the device set xray is carrying by account id,
	// so a pass can tell what to add to and remove from which inbound.
	applied map[uint]map[uint]xrayconf.Account
	// notice is something the operator should see about an inbound that is
	// otherwise running -- geo files set to manual but missing, say -- carried
	// into the report. Set when the inbound is (re)started.
	notice string
	// refused is the inbounds xray will not take, by id, with why. They are left
	// out so the others are served, and tried again after retryAt: what was
	// wrong may be put right on the server, with no change here to say so.
	refused map[uint]string
	retryAt time.Time
	// served is the state xray was last started on.
	served *xrayconf.State
	// broken is the inbounds xray read, was started on and did not stay up with,
	// for no reason that could be laid on one of them; brokenErr is what it
	// said. It went back to what it served before, and they are not tried again
	// before retryAt: each try ends every session.
	broken    string
	brokenErr error
	// overrun is, by email, how many passes a device that was cut off has gone
	// on carrying bytes for; forced is when xray was last restarted over one.
	overrun map[string]int
	forced  time.Time
	// down is how many passes in a row found xray not running.
	down int
	// idle is whether the last pass found no inbound and took xray down.
	idle bool
}

// New builds the agent.
func New(sys Engine, files Files, log *slog.Logger) *Agent {
	return &Agent{sys: sys, files: files, log: log.With("engine", "xray"), now: time.Now}
}

// ErrNoInbound is returned by Step when the panel has no native xray inbound
// here: the agent has taken xray down.
var ErrNoInbound = errors.New("xrayagent: no native xray inbound is configured")

// Step does one pass: reads the state, brings xray to it, reads what each
// device carried, and writes the report.
func (a *Agent) Step(ctx context.Context) error {
	if !a.restored {
		a.restored = true
		if r := a.files.LastReport(); r != nil {
			a.meter.Restore(r.Batch, r.Carried, r.Waiting)
		}
	}
	raw, ok, err := a.files.ReadState()
	if err != nil {
		return a.fail(fmt.Errorf("reading the panel's state: %w", err))
	}
	if !ok {
		return a.goIdle(ctx)
	}

	want, err := xrayconf.DecodeState(raw)
	if err != nil {
		// What is running stays: a state that cannot be read is no reason to
		// take down one that works.
		return a.fail(fmt.Errorf("the panel's state was refused: %w", err))
	}
	if len(want.Interfaces) == 0 {
		// A state with no inbound left is the same as none: nothing to serve.
		return a.goIdle(ctx)
	}
	a.idle = false

	if !a.installed {
		a.report(xrayconf.StateInstalling, "", nil)
		if err := a.sys.EnsureInstalled(ctx); err != nil {
			return a.fail(fmt.Errorf("installing xray: %w", err))
		}
		a.installed = true
	}

	if err := a.apply(ctx, want); err != nil {
		return a.fail(err)
	}

	// Up a moment ago is not up now. systemd starts a xray that fell over, so it
	// is given a pass; one it gave up on is started again from here, and said to
	// be down until it is up.
	if !a.sys.Running() {
		if a.down++; a.down > 1 {
			a.down = 0
			a.appliedInbound = nil
			return a.fail(errors.New("xray stopped; starting it again"))
		}
	} else {
		a.down = 0
	}

	usage, err := a.collect(ctx, want)
	if err != nil {
		a.log.Warn("could not read xray's usage", "error", err)
	}
	a.endOverruns()
	a.report(xrayconf.StateRunning, "", usage)
	return nil
}

// goIdle takes xray down once when no native inbound is left, and marks the
// agent idle so a repeat pass does not stop it again.
func (a *Agent) goIdle(ctx context.Context) error {
	if !a.idle {
		a.teardown(ctx)
	}
	a.idle = true
	return ErrNoInbound
}

// apply brings xray to want: xray restarted when an inbound's own settings
// change or an inbound is added or removed, the devices added and removed in
// place when only they do.
func (a *Agent) apply(ctx context.Context, want *xrayconf.State) error {
	if a.needsRestart(want) || a.refusalLifted(ctx, want) {
		return a.restart(ctx, want)
	}

	// Every inbound is present and unchanged: bring only each one's device set in
	// line, through the api, with no restart.
	changed := false
	for _, iface := range want.Interfaces {
		if _, out := a.refused[iface.ID]; out {
			continue
		}
		did, err := a.diffUsers(ctx, iface)
		if err != nil {
			// A live add or remove that xray refused -- a version that will not, a
			// duplicate it rejects -- is recovered by forgetting that applied
			// inbound, so the next pass rewrites the config and restarts, which
			// seeds every device correctly. The api is the fast path, the restart
			// the fallback, as the community tooling does it.
			delete(a.appliedInbound, iface.ID)
			return err
		}
		changed = changed || did
	}
	if changed {
		// On disk as well, or a xray that fell over came back without the
		// devices added since it started.
		if cfg, err := xraygen.Config(a.without(want, a.refused), APIPort); err != nil {
			a.log.Warn("could not rebuild xray's config after a device change", "error", err)
		} else if err := a.sys.Save(cfg); err != nil {
			a.log.Warn("could not write xray's config after a device change", "error", err)
		}
	}
	return nil
}

// restart serves want from a xray started on it, leaving out the inbounds it
// will not take. What is running is touched only once xray has read the new
// config and found it good.
func (a *Agent) restart(ctx context.Context, want *xrayconf.State) error {
	shape := ""
	for _, iface := range want.Interfaces {
		shape += ifaceFingerprint(iface) + "\n"
	}
	if shape == a.broken && a.now().Before(a.retryAt) {
		return a.brokenErr
	}
	var notice string
	try := func(in []xrayconf.Iface) error {
		st := &xrayconf.State{Interfaces: in}
		cfg, err := xraygen.Config(st, APIPort)
		if err != nil {
			return err
		}
		// The geo files must be in place before xray reads a config that names
		// them.
		mode, source := xraygen.GeoPolicy(st)
		n, err := a.sys.EnsureGeo(ctx, mode, source, xraygen.NeedsGeo(st))
		if err != nil {
			return fmt.Errorf("preparing geo data: %w", err)
		}
		notice = n
		return a.sys.Check(ctx, cfg)
	}
	keep, refused, err := enginekit.Split(want.Interfaces, func(i xrayconf.Iface) uint { return i.ID }, try)
	if err != nil {
		return fmt.Errorf("starting xray: %w", err)
	}
	cfg, err := xraygen.Config(&xrayconf.State{Interfaces: keep}, APIPort)
	if err != nil {
		return err
	}

	// An agent started again -- by an update -- finds xray serving exactly this,
	// and leaves its sessions alone.
	if a.served == nil && a.sys.Running() && bytes.Equal(a.sys.Current(), cfg) {
		a.adopt(want, keep, refused, notice)
		return nil
	}

	if a.served != nil {
		// The counters go with the process.
		if left, err := a.collect(ctx, a.served); err == nil {
			for _, u := range left {
				a.meter.Add(u.Account, u.Up, u.Down)
			}
		}
	}
	before := a.sys.Current()
	giveUp := func(err error) error {
		a.broken, a.brokenErr, a.retryAt = shape, fmt.Errorf("starting xray: %w", err), a.now().Add(refusedRetry)
		if a.served != nil && len(before) > 0 && !bytes.Equal(before, cfg) {
			if err := a.sys.Restart(ctx, before); err != nil {
				a.log.Error("xray did not come back on what it served before", "error", err)
			}
		}
		return a.brokenErr
	}
	if err := a.sys.Restart(ctx, cfg); err != nil {
		// Read and found good, and still not up: a port somebody else holds ends
		// xray at its start. It is down, so what is held is not held by it.
		held := map[uint]string{}
		for _, iface := range keep {
			listen, networks := xraygen.Listens(iface.Inbound)
			if why := a.sys.PortHeld(listen, iface.Port, networks); why != "" {
				held[iface.ID] = why
			}
		}
		if len(held) == 0 || len(held) == len(keep) {
			return giveUp(err)
		}
		keep = a.without(&xrayconf.State{Interfaces: keep}, held).Interfaces
		if cfg, err = xraygen.Config(&xrayconf.State{Interfaces: keep}, APIPort); err != nil {
			return err
		}
		if err := a.sys.Restart(ctx, cfg); err != nil {
			return giveUp(err)
		}
		if refused == nil {
			refused = map[uint]string{}
		}
		maps.Copy(refused, held)
	}
	a.adopt(want, keep, refused, notice)
	return nil
}

// adopt records what xray is carrying: keep, of want, with the rest refused. The
// config seeded every device, so the applied sets are the desired ones. Rebuilt
// from scratch, so an inbound that went away is forgotten.
func (a *Agent) adopt(want *xrayconf.State, keep []xrayconf.Iface, refused map[uint]string, notice string) {
	a.broken, a.brokenErr = "", nil
	a.notice, a.refused, a.retryAt = notice, refused, a.now().Add(refusedRetry)
	a.served = &xrayconf.State{Interfaces: keep}
	a.appliedInbound = make(map[uint]string, len(want.Interfaces))
	a.applied = make(map[uint]map[uint]xrayconf.Account, len(keep))
	for _, iface := range want.Interfaces {
		a.appliedInbound[iface.ID] = ifaceFingerprint(iface)
		if why, out := refused[iface.ID]; out {
			a.log.Warn("xray will not serve an inbound; the others are served without it", "interface", iface.Name, "reason", why)
		}
	}
	for _, iface := range keep {
		a.applied[iface.ID] = byID(iface.Accounts)
	}
}

// refusedRetry is how long an inbound left out waits to be tried again.
const refusedRetry = time.Minute

// refusalLifted reports whether an inbound left out would be taken now: a port
// let go, a certificate or geo file put in place. Tried without touching what is
// running, and only then worth the restart.
func (a *Agent) refusalLifted(ctx context.Context, want *xrayconf.State) bool {
	if len(a.refused) == 0 || a.now().Before(a.retryAt) {
		return false
	}
	a.retryAt = a.now().Add(refusedRetry)
	for _, iface := range want.Interfaces {
		if _, out := a.refused[iface.ID]; !out {
			continue
		}
		st := &xrayconf.State{Interfaces: []xrayconf.Iface{iface}}
		cfg, err := xraygen.Config(st, APIPort)
		if err != nil {
			continue
		}
		mode, source := xraygen.GeoPolicy(st)
		if _, err := a.sys.EnsureGeo(ctx, mode, source, xraygen.NeedsGeo(st)); err != nil {
			continue
		}
		listen, networks := xraygen.Listens(iface.Inbound)
		if a.sys.Check(ctx, cfg) == nil && a.sys.PortHeld(listen, iface.Port, networks) == "" {
			return true
		}
	}
	return false
}

// without is a state less some of its inbounds.
func (a *Agent) without(st *xrayconf.State, out map[uint]string) *xrayconf.State {
	keep := make([]xrayconf.Iface, 0, len(st.Interfaces))
	for _, iface := range st.Interfaces {
		if _, gone := out[iface.ID]; !gone {
			keep = append(keep, iface)
		}
	}
	return &xrayconf.State{Interfaces: keep}
}

// needsRestart reports whether want differs from what xray carries in a way the
// api cannot express: an inbound added or removed, or one whose own settings
// changed. A device change alone is not one.
func (a *Agent) needsRestart(want *xrayconf.State) bool {
	if len(a.appliedInbound) != len(want.Interfaces) {
		return true
	}
	for _, iface := range want.Interfaces {
		fp, ok := a.appliedInbound[iface.ID]
		if !ok || fp != ifaceFingerprint(iface) {
			return true
		}
	}
	return false
}

// diffUsers adds the devices xray does not have on one inbound and removes the
// ones it should not, and changes one whose identity or flow moved by removing
// and re-adding. Each add is sent as the served inbound carrying that one
// device, which is what `xray api adu` reads a user out of. It reports whether
// anything changed.
func (a *Agent) diffUsers(ctx context.Context, iface xrayconf.Iface) (changed bool, err error) {
	tag := fmt.Sprintf("inbound-%d", iface.ID)
	desired := byID(iface.Accounts)
	applied := a.applied[iface.ID]
	if applied == nil {
		applied = map[uint]xrayconf.Account{}
		a.applied[iface.ID] = applied
	}
	// Together, and not a command for each: a few hundred customers added or run
	// out at once kept the agent from everything else for as many commands.
	var gone []string
	fresh := iface
	fresh.Accounts = nil
	for id, acc := range applied {
		if now, keep := desired[id]; !keep || now != acc {
			// A changed device's old identity goes before the new one comes.
			gone = append(gone, acc.Email)
		}
	}
	for _, acc := range iface.Accounts {
		if prev, had := applied[acc.ID]; !had || prev != acc {
			fresh.Accounts = append(fresh.Accounts, acc)
		}
	}
	if len(gone) > 0 {
		online, err := a.sys.OnlineIPs(ctx)
		if err != nil {
			a.log.Warn("could not read who is online on xray", "error", err)
		}
		if err := a.sys.RemoveUsers(ctx, tag, gone); err != nil {
			return false, fmt.Errorf("removing devices: %w", err)
		}
		changed = true
		// Removed is not gone: what a device has open it keeps, and one app
		// that carries everything over one connection kept its customer online
		// for hours past the end of the plan. Somebody else behind the same
		// address reconnects by itself.
		var from []string
		for _, email := range gone {
			from = append(from, online[email]...)
		}
		slices.Sort(from)
		if from = slices.Compact(from); len(from) > 0 {
			if err := a.sys.Drop(ctx, iface.Port, from); err != nil {
				a.log.Warn("could not end the connections of devices cut off", "interface", iface.Name, "error", err)
			}
		}
	}
	if len(fresh.Accounts) > 0 {
		doc, err := xraygen.AddUserDoc(fresh)
		if err != nil {
			return changed, fmt.Errorf("building the devices to add: %w", err)
		}
		if err := a.sys.AddUsers(ctx, doc); err != nil {
			return changed, fmt.Errorf("adding devices: %w", err)
		}
		changed = true
	}
	a.applied[iface.ID] = desired
	return changed, nil
}

// collect reads what each device carried since the last pass and who is
// online, mapped from xray's email key back to the account.
func (a *Agent) collect(ctx context.Context, want *xrayconf.State) ([]xrayconf.ReportAccount, error) {
	accountOf := map[string]uint{}
	for _, iface := range want.Interfaces {
		for _, acc := range iface.Accounts {
			accountOf[acc.Email] = acc.ID
		}
	}

	raw, err := a.sys.Stats(ctx)
	if err != nil {
		return nil, err
	}
	perEmail := perUser(raw)
	// Without it the counts still stand; the sharing detector waits a pass.
	online, err := a.sys.OnlineIPs(ctx)
	if err != nil {
		a.log.Warn("could not read who is online on xray", "error", err)
	}

	byAccount := map[uint]*xrayconf.ReportAccount{}
	get := func(id uint) *xrayconf.ReportAccount {
		if byAccount[id] == nil {
			byAccount[id] = &xrayconf.ReportAccount{Account: id}
		}
		return byAccount[id]
	}
	for email := range a.overrun {
		if _, back := accountOf[email]; back {
			delete(a.overrun, email)
		}
	}
	for email, u := range perEmail {
		id, ok := accountOf[email]
		if !ok {
			if a.overrun == nil {
				a.overrun = map[string]int{}
			}
			a.overrun[email]++
			// A device cut off since the last pass: what it carried up to then
			// is still its customer's.
			if _, err := fmt.Sscanf(email, "acct-%d@wui", &id); err != nil {
				continue
			}
		}
		r := get(id)
		r.Up += u.up
		r.Down += u.down
	}
	for email, ips := range online {
		if id, ok := accountOf[email]; ok {
			r := get(id)
			r.Online = true
			r.IPs = ips
		}
	}

	out := make([]xrayconf.ReportAccount, 0, len(byAccount))
	for _, r := range byAccount {
		out = append(out, *r)
	}
	return out, nil
}

type usage struct{ up, down uint64 }

// A device cut off is given overrunPasses to fall silent, and xray restarted
// over one no more often than overrunEvery: that ends everybody's session.
const (
	overrunPasses = 10
	overrunEvery  = 10 * time.Minute
)

// endOverruns restarts xray when a device that was cut off is still being
// served: over UDP, or through a CDN or relay whose address is not the one xray
// names, there was no connection of its own to end.
func (a *Agent) endOverruns() {
	for email, n := range a.overrun {
		if n < overrunPasses || a.now().Sub(a.forced) < overrunEvery {
			continue
		}
		a.log.Warn("a device cut off is still connected and nothing else ends it; restarting xray", "device", email)
		a.forced, a.overrun = a.now(), nil
		a.appliedInbound = nil // the next pass starts it again, without them
		return
	}
}

// perUser sums the counters by email. A user's is named
// "user>>><email>>>>traffic>>>uplink" or "...>>>downlink"; anything else
// (inbound totals, api traffic) is left out.
func perUser(counters map[string]int64) map[string]usage {
	out := map[string]usage{}
	for name, v := range counters {
		parts := strings.Split(name, ">>>")
		if len(parts) != 4 || parts[0] != "user" || parts[2] != "traffic" || v <= 0 {
			continue
		}
		u := out[parts[1]]
		switch parts[3] {
		case "uplink":
			u.up += uint64(v)
		case "downlink":
			u.down += uint64(v)
		}
		out[parts[1]] = u
	}
	return out
}

// teardown stops xray when the last inbound is gone, and clears what was applied so
// a new inbound starts clean.
func (a *Agent) teardown(ctx context.Context) {
	if err := a.sys.Stop(ctx); err != nil {
		a.log.Warn("could not stop xray", "error", err)
	}
	a.appliedInbound = nil
	a.applied = nil
	a.notice, a.refused, a.served, a.down = "", nil, nil, 0
	a.broken, a.brokenErr = "", nil
	_ = a.files.RemoveReport()
}

// fail writes a failed report and returns the error, so the panel sees the
// reason rather than only a stale report.
func (a *Agent) fail(err error) error {
	a.report(xrayconf.StateFailed, err.Error(), nil)
	return err
}

// report writes the agent's report.
func (a *Agent) report(stateName, errMsg string, accounts []xrayconf.ReportAccount) {
	var online []xrayconf.ReportAccount
	for _, u := range accounts {
		a.meter.Add(u.Account, u.Up, u.Down)
		if u.Online {
			u.Up, u.Down = 0, 0
			online = append(online, u)
		}
	}
	batch, carried, waiting := a.meter.Report(a.files.Ack())
	r := &xrayconf.Report{
		At:       a.now().Unix(),
		State:    stateName,
		Error:    errMsg,
		Notice:   a.notice,
		Refused:  a.refused,
		Applied:  a.appliedSummary(),
		Accounts: online,
		Batch:    batch,
		Carried:  carried,
		Waiting:  waiting,
	}
	if err := a.files.WriteReport(r); err != nil {
		a.log.Warn("could not write the report", "error", err)
	}
}

// ifaceFingerprint is one inbound's own settings, without the devices: a change
// here restarts xray, a device change alone does not.
func ifaceFingerprint(iface xrayconf.Iface) string {
	h := sha256.New()
	fmt.Fprintf(h, "%d\x00%d\x00", iface.ID, iface.Port)
	h.Write(iface.Inbound)
	return hex.EncodeToString(h.Sum(nil))
}

// appliedSummary folds every applied inbound's fingerprint into the one string
// the report carries, in id order so it is stable. Empty when xray is known to
// carry nothing, as after an inbound's live update failed and was forgotten.
func (a *Agent) appliedSummary() string {
	if len(a.appliedInbound) == 0 {
		return ""
	}
	ids := make([]uint, 0, len(a.appliedInbound))
	for id := range a.appliedInbound {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	h := sha256.New()
	for _, id := range ids {
		fmt.Fprintf(h, "%d\x00%s\x00", id, a.appliedInbound[id])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// byID indexes accounts by their id.
func byID(accounts []xrayconf.Account) map[uint]xrayconf.Account {
	m := make(map[uint]xrayconf.Account, len(accounts))
	for _, a := range accounts {
		m[a.ID] = a
	}
	return m
}
