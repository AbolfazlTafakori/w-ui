// Package singboxagent is the root half of the panel's sing-box engine.
//
// It runs as `wui singbox-agent <data dir>`, started by a systemd path unit the
// moment the panel writes the sing-box state file and stopping when none is
// left: nothing runs, and no sing-box, on a server with no sing-box inbound.
//
// The panel runs unprivileged and cannot run sing-box, so it describes every
// sing-box inbound and its devices in a state file and this carries it out: it
// writes sing-box's config, runs sing-box against it, and reads each device's
// usage through sing-box's V2Ray stats gRPC. It writes back a report of what
// each device carried, which the panel bills from.
//
// Unlike the xray engine, sing-box has no live user API: adding or removing a
// device needs a config rewrite and a reload. So the agent regenerates the whole
// config and reloads sing-box whenever anything in the state changes -- an
// inbound or a device alike -- and otherwise only reads usage. One sing-box
// carries every sing-box inbound on the server.
//
// The data directory belongs to the panel's user, so the state read from it is
// untrusted and is decoded and bounded again here before any of it reaches a
// file or a command.
package singboxagent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"strings"
	"time"

	"github.com/abolfazl/w-ui/internal/enginekit"
	"github.com/abolfazl/w-ui/internal/sbconf"
	"github.com/abolfazl/w-ui/internal/singboxgen"
)

// Engine is what the agent does to the machine: everything that touches
// sing-box. The Linux implementation runs the real binary under systemd; tests
// give it a recording stand-in, so the agent's logic is checked with no
// sing-box present.
type Engine interface {
	// EnsureInstalled checks sing-box is present and installs the systemd unit.
	// It does not download sing-box: install.sh puts it on the server.
	EnsureInstalled(ctx context.Context) error
	// Restart writes the config and (re)starts sing-box on it. sing-box has no
	// live user API, so this is used for the first start and for every change.
	// It returns once sing-box answers, or with why it does not.
	Restart(ctx context.Context, config []byte) error
	// Check has sing-box read a config without serving it.
	Check(ctx context.Context, config []byte) error
	// Current is the config last written.
	Current() []byte
	// PortHeld says why an inbound cannot take its port, "" when it can. Asked
	// with sing-box down.
	PortHeld(port int, networks []string) string
	// Stop ends sing-box and every session on it.
	Stop(ctx context.Context) error
	// Running reports whether sing-box is up.
	Running() bool
	// Stats reads every counter from sing-box's V2Ray stats service,
	// read-and-zeroed, as a name->value map.
	Stats(ctx context.Context) (map[string]int64, error)
}

// Files is the agent's view of the panel's directory.
type Files interface {
	ReadState() (raw []byte, ok bool, err error)
	WriteReport(r *sbconf.Report) error
	RemoveReport() error
	// Ack is the batch of usage the panel took last, and LastReport what the
	// agent before this one left behind.
	Ack() string
	LastReport() *sbconf.Report
}

// Agent carries out the panel's state for the sing-box engine.
type Agent struct {
	sys   Engine
	files Files
	log   *slog.Logger
	now   func() time.Time

	// meter holds what the devices carried until the panel has charged it.
	meter    enginekit.Batches
	restored bool

	installed bool
	// applied is the fingerprint of the whole state sing-box is carrying; a
	// change anywhere rewrites the config and reloads.
	applied string
	// notice is something the operator should see about an engine that is
	// otherwise running -- an inbound this sing-box build cannot serve, say --
	// carried into the report.
	notice string
	// refused is the inbounds sing-box will not take, by id, with why. They are
	// left out so the others are served, and tried again after retryAt.
	refused map[uint]string
	retryAt time.Time
	// broken is the state sing-box did not stay up on, for no reason that could
	// be laid on one inbound; brokenErr is what it said. It is not tried again
	// before retryAt: each try ends every session.
	broken    string
	brokenErr error
	// served is the state sing-box was last started on.
	served *sbconf.State
	// down is how many passes in a row found sing-box not running.
	down int
	// idle is whether the last pass found no inbound and took sing-box down.
	idle bool
}

// New builds the agent.
func New(sys Engine, files Files, log *slog.Logger) *Agent {
	return &Agent{sys: sys, files: files, log: log.With("engine", "singbox"), now: time.Now}
}

// ErrNoInbound is returned by Step when the panel has no sing-box inbound here:
// the agent has taken sing-box down.
var ErrNoInbound = errors.New("singboxagent: no sing-box inbound is configured")

// Step does one pass: reads the state, brings sing-box to it, reads what each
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
		if !a.idle {
			a.teardown(ctx)
		}
		a.idle = true
		return ErrNoInbound
	}
	a.idle = false

	want, err := sbconf.DecodeState(raw)
	if err != nil {
		// What is running stays: a state that cannot be read is no reason to
		// take down one that works.
		return a.fail(fmt.Errorf("the panel's state was refused: %w", err))
	}
	if len(want.Interfaces) == 0 {
		if !a.idle {
			a.teardown(ctx)
		}
		a.idle = true
		return ErrNoInbound
	}

	if !a.installed {
		a.report(sbconf.StateInstalling, "", nil)
		if err := a.sys.EnsureInstalled(ctx); err != nil {
			return a.fail(fmt.Errorf("installing the sing-box engine: %w", err))
		}
		a.installed = true
	}

	if err := a.apply(ctx, raw, want); err != nil {
		return a.fail(err)
	}

	// Up a moment ago is not up now; one systemd is starting again is given a
	// pass, and one it gave up on is started from here.
	if !a.sys.Running() {
		if a.down++; a.down > 1 {
			a.down, a.applied = 0, ""
			return a.fail(errors.New("sing-box stopped; starting it again"))
		}
	} else {
		a.down = 0
	}

	usage := a.collect(ctx, want)
	a.report(sbconf.StateRunning, "", usage)
	return nil
}

// apply brings sing-box to want. Any change to the state -- an inbound or a
// device -- rewrites the whole config and reloads, since sing-box cannot change
// users live. An inbound sing-box will not take is left out, so the others are
// served; what is running is touched only once sing-box has read the new config.
func (a *Agent) apply(ctx context.Context, raw []byte, want *sbconf.State) error {
	fp := fingerprint(raw)
	if fp == a.applied && !a.refusalLifted(ctx, want) {
		return nil
	}
	if fp == a.broken && a.now().Before(a.retryAt) {
		return a.brokenErr
	}
	try := func(in []sbconf.Iface) error {
		cfg, _, err := singboxgen.Config(&sbconf.State{Interfaces: in})
		if err != nil {
			return err
		}
		return a.sys.Check(ctx, cfg)
	}
	keep, refused, err := enginekit.Split(want.Interfaces, func(i sbconf.Iface) uint { return i.ID }, try)
	if err != nil {
		return fmt.Errorf("starting sing-box: %w", err)
	}
	cfg, notes, err := singboxgen.Config(&sbconf.State{Interfaces: keep})
	if err != nil {
		return err
	}

	// An agent started again -- by an update -- finds sing-box serving exactly
	// this, and leaves its sessions alone.
	before := a.sys.Current()
	if a.served != nil || !a.sys.Running() || !bytes.Equal(before, cfg) {
		if a.served != nil {
			// The counters go with the process.
			for _, u := range a.collect(ctx, a.served) {
				a.meter.Add(u.Account, u.Up, u.Down)
			}
		}
		if err := a.sys.Restart(ctx, cfg); err != nil {
			// Read and found good, and still not up: a port somebody else holds
			// ends sing-box at its start.
			held := map[uint]string{}
			var rest []sbconf.Iface
			for _, iface := range keep {
				if why := a.sys.PortHeld(iface.Port, networksOf(iface.Protocol)); why != "" {
					held[iface.ID] = why
				} else {
					rest = append(rest, iface)
				}
			}
			if len(held) > 0 && len(rest) > 0 {
				if cfg, notes, err = singboxgen.Config(&sbconf.State{Interfaces: rest}); err == nil {
					err = a.sys.Restart(ctx, cfg)
				}
			}
			if err != nil {
				a.broken, a.brokenErr, a.retryAt = fp, fmt.Errorf("starting sing-box: %w", err), a.now().Add(refusedRetry)
				if a.served != nil && len(before) > 0 {
					if err := a.sys.Restart(ctx, before); err != nil {
						a.log.Error("sing-box did not come back on what it served before", "error", err)
					}
				}
				return a.brokenErr
			}
			keep = rest
			if refused == nil {
				refused = map[uint]string{}
			}
			maps.Copy(refused, held)
		}
	}
	for _, iface := range want.Interfaces {
		if why, out := refused[iface.ID]; out {
			a.log.Warn("sing-box will not serve an inbound; the others are served without it", "interface", iface.Name, "reason", why)
		}
	}
	a.applied, a.broken, a.brokenErr = fp, "", nil
	a.notice, a.refused, a.retryAt = strings.Join(notes, "; "), refused, a.now().Add(refusedRetry)
	a.served = &sbconf.State{Interfaces: keep}
	return nil
}

// refusedRetry is how long an inbound left out waits to be tried again.
const refusedRetry = time.Minute

// refusalLifted reports whether an inbound left out would be taken now: a port
// let go, a certificate put in place. Tried without touching what is running.
func (a *Agent) refusalLifted(ctx context.Context, want *sbconf.State) bool {
	if len(a.refused) == 0 || a.now().Before(a.retryAt) {
		return false
	}
	a.retryAt = a.now().Add(refusedRetry)
	for _, iface := range want.Interfaces {
		if _, out := a.refused[iface.ID]; !out {
			continue
		}
		cfg, _, err := singboxgen.Config(&sbconf.State{Interfaces: []sbconf.Iface{iface}})
		if err == nil && a.sys.Check(ctx, cfg) == nil && a.sys.PortHeld(iface.Port, networksOf(iface.Protocol)) == "" {
			return true
		}
	}
	return false
}

// networksOf is what a protocol takes its port on.
func networksOf(protocol string) []string {
	if protocol == "anytls" || protocol == "shadowtls" {
		return []string{"tcp"}
	}
	return []string{"udp"}
}

// collect reads what each device carried since the last pass, mapped from
// sing-box's user name back to the account. A stats read that fails leaves the
// usage empty for this pass rather than failing the whole report.
func (a *Agent) collect(ctx context.Context, want *sbconf.State) []sbconf.ReportAccount {
	idOf := map[string]uint{}
	for _, iface := range want.Interfaces {
		for _, acc := range iface.Accounts {
			idOf[acc.Name] = acc.ID
		}
	}

	stats, err := a.sys.Stats(ctx)
	if err != nil {
		a.log.Warn("could not read sing-box usage", "error", err)
		return nil
	}

	byAccount := map[uint]*sbconf.ReportAccount{}
	get := func(id uint) *sbconf.ReportAccount {
		if byAccount[id] == nil {
			byAccount[id] = &sbconf.ReportAccount{Account: id}
		}
		return byAccount[id]
	}
	for name, value := range stats {
		user, dir, ok := parseUserCounter(name)
		if !ok {
			continue
		}
		id, ok := idOf[user]
		if !ok {
			continue // a device removed since: its last bytes are not billed
		}
		r := get(id)
		switch dir {
		case "uplink":
			r.Up += uint64(value)
		case "downlink":
			r.Down += uint64(value)
		}
	}

	out := make([]sbconf.ReportAccount, 0, len(byAccount))
	for _, r := range byAccount {
		out = append(out, *r)
	}
	return out
}

// parseUserCounter reads a per-user stats name
// "user>>><name>>>>traffic>>>uplink" (or downlink) into the user name and
// direction. Anything else -- inbound or outbound totals -- is not a per-user
// counter and is skipped.
func parseUserCounter(name string) (user, dir string, ok bool) {
	parts := strings.Split(name, ">>>")
	if len(parts) != 4 || parts[0] != "user" || parts[2] != "traffic" {
		return "", "", false
	}
	if parts[3] != "uplink" && parts[3] != "downlink" {
		return "", "", false
	}
	return parts[1], parts[3], true
}

// teardown stops sing-box when no inbound is left, and clears what was applied
// so a new inbound starts clean.
func (a *Agent) teardown(ctx context.Context) {
	if err := a.sys.Stop(ctx); err != nil {
		a.log.Warn("could not stop sing-box", "error", err)
	}
	a.applied = ""
	a.notice, a.refused, a.served, a.down = "", nil, nil, 0
	a.broken, a.brokenErr = "", nil
	_ = a.files.RemoveReport()
}

// fail writes a failed report and returns the error.
func (a *Agent) fail(err error) error {
	a.report(sbconf.StateFailed, err.Error(), nil)
	return err
}

// report writes the agent's report.
func (a *Agent) report(stateName, errMsg string, accounts []sbconf.ReportAccount) {
	var online []sbconf.ReportAccount
	for _, u := range accounts {
		a.meter.Add(u.Account, u.Up, u.Down)
		if u.Online {
			u.Up, u.Down = 0, 0
			online = append(online, u)
		}
	}
	batch, carried, waiting := a.meter.Report(a.files.Ack())
	r := &sbconf.Report{
		At:       a.now().Unix(),
		State:    stateName,
		Error:    errMsg,
		Notice:   a.notice,
		Refused:  a.refused,
		Applied:  a.applied,
		Accounts: online,
		Batch:    batch,
		Carried:  carried,
		Waiting:  waiting,
	}
	if err := a.files.WriteReport(r); err != nil {
		a.log.Warn("could not write the report", "error", err)
	}
}

// fingerprint is the whole state the panel wrote: any change reloads sing-box,
// since it cannot change an inbound or a user live.
func fingerprint(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
