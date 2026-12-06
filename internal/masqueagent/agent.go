// Package masqueagent is the root half of the panel's MASQUE engine.
//
// It runs as `wui masque-agent <data dir>`, started by a systemd path unit the
// moment the panel writes the MASQUE state file and stopping when none is left:
// nothing runs on a server with no MASQUE inbound.
//
// Unlike the sing-box engine, the MASQUE engine is not an external binary. The
// agent IS the server: it runs a CONNECT-IP endpoint (HTTP/3 over QUIC) in its
// own process, hands each admitted device an overlay address and a tunnel
// device, forwards IP packets, and counts every device's bytes in userspace,
// since a QUIC session terminates here and the kernel cannot count it. It writes
// back a report of what each device carried, which the panel bills from.
//
// The panel runs unprivileged and cannot open a tunnel device or bind low ports,
// so it describes every MASQUE inbound and its devices in a state file and this
// carries it out. The data directory belongs to the panel's user, so the state
// read from it is untrusted and is decoded and bounded again here before any of
// it reaches the engine.
package masqueagent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/abolfazl/w-ui/internal/masqueconf"
)

// Engine is what the agent does to the machine: everything that runs the
// in-process CONNECT-IP server and its tunnel devices. The Linux implementation
// is the real server; tests give it a recording stand-in, so the agent's logic
// is checked with no tunnel device present.
type Engine interface {
	// EnsureInstalled installs the systemd unit that runs this agent as root. It
	// does not download anything: the MASQUE server is built into wui.
	EnsureInstalled(ctx context.Context) error
	// Reconcile brings the running server to want: it opens a listener and tunnel
	// device for each inbound, closes those no longer wanted, and sets each
	// inbound's admitted device set. It is driven on every state change.
	Reconcile(ctx context.Context, want *masqueconf.State) error
	// Stop tears down every listener and tunnel device and ends every session.
	Stop(ctx context.Context) error
	// Running reports whether the server is up.
	Running() bool
	// Usage is each device's bytes since the last read (read-and-zeroed in the
	// server) and whether it is online, counted in userspace.
	Usage(ctx context.Context) ([]masqueconf.ReportAccount, error)
}

// Files is the agent's view of the panel's directory.
type Files interface {
	ReadState() (raw []byte, ok bool, err error)
	WriteReport(r *masqueconf.Report) error
	RemoveReport() error
}

// Agent carries out the panel's state for the MASQUE engine.
type Agent struct {
	sys   Engine
	files Files
	log   *slog.Logger
	now   func() time.Time

	installed bool
	// applied is the fingerprint of the whole state the server is carrying; a
	// change anywhere reconciles the server.
	applied string
	// idle is whether the last pass found no inbound and took the server down.
	idle bool
}

// New builds the agent.
func New(sys Engine, files Files, log *slog.Logger) *Agent {
	return &Agent{sys: sys, files: files, log: log.With("engine", "masque"), now: time.Now}
}

// ErrNoInbound is returned by Step when the panel has no MASQUE inbound here:
// the agent has taken the server down.
var ErrNoInbound = errors.New("masqueagent: no MASQUE inbound is configured")

// Step does one pass: reads the state, brings the server to it, reads what each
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

	want, err := masqueconf.DecodeState(raw)
	if err != nil {
		// What is running stays: a state that cannot be read is no reason to take
		// down one that works.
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
		a.report(masqueconf.StateInstalling, "", nil)
		if err := a.sys.EnsureInstalled(ctx); err != nil {
			return a.fail(fmt.Errorf("installing the MASQUE engine: %w", err))
		}
		a.installed = true
	}

	if err := a.apply(ctx, raw, want); err != nil {
		return a.fail(err)
	}

	usage := a.collect(ctx)
	a.report(masqueconf.StateRunning, "", usage)
	return nil
}

// apply brings the server to want. Any change to the state reconciles the
// server; an unchanged state is left alone.
func (a *Agent) apply(ctx context.Context, raw []byte, want *masqueconf.State) error {
	fp := fingerprint(raw)
	if fp == a.applied {
		return nil
	}
	if err := a.sys.Reconcile(ctx, want); err != nil {
		return fmt.Errorf("reconciling the MASQUE server: %w", err)
	}
	a.applied = fp
	return nil
}

// collect reads what each device carried since the last pass, straight from the
// in-process server. A read that fails leaves the usage empty for this pass
// rather than failing the whole report.
func (a *Agent) collect(ctx context.Context) []masqueconf.ReportAccount {
	usage, err := a.sys.Usage(ctx)
	if err != nil {
		a.log.Warn("could not read MASQUE usage", "error", err)
		return nil
	}
	return usage
}

// teardown stops the server when no inbound is left, and clears what was applied
// so a new inbound starts clean.
func (a *Agent) teardown(ctx context.Context) {
	if err := a.sys.Stop(ctx); err != nil {
		a.log.Warn("could not stop the MASQUE server", "error", err)
	}
	a.applied = ""
	_ = a.files.RemoveReport()
}

// fail writes a failed report and returns the error.
func (a *Agent) fail(err error) error {
	a.report(masqueconf.StateFailed, err.Error(), nil)
	return err
}

// report writes the agent's report.
func (a *Agent) report(stateName, errMsg string, accounts []masqueconf.ReportAccount) {
	r := &masqueconf.Report{
		At:       a.now().Unix(),
		State:    stateName,
		Error:    errMsg,
		Applied:  a.applied,
		Accounts: accounts,
	}
	if err := a.files.WriteReport(r); err != nil {
		a.log.Warn("could not write the report", "error", err)
	}
}

// fingerprint is the whole state the panel wrote: any change reconciles the
// server.
func fingerprint(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
