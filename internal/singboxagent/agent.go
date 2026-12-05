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
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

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
	Restart(ctx context.Context, config []byte) error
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
}

// Agent carries out the panel's state for the sing-box engine.
type Agent struct {
	sys   Engine
	files Files
	log   *slog.Logger
	now   func() time.Time

	installed bool
	// applied is the fingerprint of the whole state sing-box is carrying; a
	// change anywhere rewrites the config and reloads.
	applied string
	// notice is something the operator should see about an engine that is
	// otherwise running -- an inbound this sing-box build cannot serve, say --
	// carried into the report.
	notice string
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

	usage := a.collect(ctx, want)
	a.report(sbconf.StateRunning, "", usage)
	return nil
}

// apply brings sing-box to want. Any change to the state -- an inbound or a
// device -- rewrites the whole config and reloads, since sing-box cannot change
// users live.
func (a *Agent) apply(ctx context.Context, raw []byte, want *sbconf.State) error {
	fp := fingerprint(raw)
	if fp == a.applied {
		return nil
	}
	cfg, notes, err := singboxgen.Config(want)
	if err != nil {
		return err
	}
	if err := a.sys.Restart(ctx, cfg); err != nil {
		return fmt.Errorf("starting sing-box: %w", err)
	}
	a.applied = fp
	a.notice = strings.Join(notes, "; ")
	return nil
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
	a.notice = ""
	_ = a.files.RemoveReport()
}

// fail writes a failed report and returns the error.
func (a *Agent) fail(err error) error {
	a.report(sbconf.StateFailed, err.Error(), nil)
	return err
}

// report writes the agent's report.
func (a *Agent) report(stateName, errMsg string, accounts []sbconf.ReportAccount) {
	r := &sbconf.Report{
		At:       a.now().Unix(),
		State:    stateName,
		Error:    errMsg,
		Notice:   a.notice,
		Applied:  a.applied,
		Accounts: accounts,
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
