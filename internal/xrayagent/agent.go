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
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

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
	Restart(ctx context.Context, config []byte) error
	// Stop ends xray and every session on it.
	Stop(ctx context.Context) error
	// Running reports whether xray is up.
	Running() bool

	// AddUser adds a device to the live inbound with no restart, through
	// `xray api adu`, which reads it out of doc -- the served inbound carrying
	// the one device, built by the agent. RemoveUser removes a device by its
	// email through `xray api rmu -tag`.
	AddUser(ctx context.Context, doc []byte) error
	RemoveUser(ctx context.Context, tag, email string) error

	// StatsQuery is `xray api statsquery --reset`: every counter's name and
	// value, read-and-zeroed, as JSON. OnlineIPs maps each online device's
	// email to the source addresses it is live from, for the sharing detector.
	StatsQuery(ctx context.Context) ([]byte, error)
	OnlineIPs(ctx context.Context) (map[string][]string, error)
}

// Files is the agent's view of the panel's directory.
type Files interface {
	ReadState() (raw []byte, ok bool, err error)
	WriteReport(r *xrayconf.Report) error
	RemoveReport() error
}

// Agent carries out the panel's state for the native xray inbound.
type Agent struct {
	sys   Engine
	files Files
	log   *slog.Logger
	now   func() time.Time

	installed bool
	// appliedInbound is the fingerprint of the inbound's own settings
	// (everything but the devices): a change there rewrites the config and
	// restarts xray, a change in the devices alone does not.
	appliedInbound string
	// applied is the device set xray is carrying, by account id, so a pass can
	// tell what to add and what to remove.
	applied map[uint]xrayconf.Account
	// tag is the served inbound's tag, which `xray api` addresses.
	tag string
	// notice is something the operator should see about an inbound that is
	// otherwise running -- geo files set to manual but missing, say -- carried
	// into the report. Set when the inbound is (re)started.
	notice string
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

	want, err := xrayconf.DecodeState(raw)
	if err != nil {
		// What is running stays: a state that cannot be read is no reason to
		// take down one that works.
		return a.fail(fmt.Errorf("the panel's state was refused: %w", err))
	}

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

	usage, err := a.collect(ctx, want)
	if err != nil {
		a.log.Warn("could not read xray's usage", "error", err)
	}
	a.report(xrayconf.StateRunning, "", usage)
	return nil
}

// apply brings xray to want: the inbound restarted when its own settings
// change, the devices added and removed in place when only they do.
func (a *Agent) apply(ctx context.Context, want *xrayconf.State) error {
	a.tag = fmt.Sprintf("inbound-%d", want.Interface.ID)
	fp := inboundFingerprint(want)

	if fp != a.appliedInbound {
		cfg, err := xraygen.Config(want, APIPort)
		if err != nil {
			return err
		}
		// The geo files must be in place before xray loads a config that names
		// them, or it refuses the config and the inbound (and everyone on it)
		// drops. EnsureGeo fetches or checks them first; its error here means the
		// running config is left as it was rather than restarted into a broken
		// one.
		mode, source := xraygen.GeoPolicy(want)
		notice, err := a.sys.EnsureGeo(ctx, mode, source, xraygen.NeedsGeo(want))
		if err != nil {
			return fmt.Errorf("preparing geo data: %w", err)
		}
		a.notice = notice
		if err := a.sys.Restart(ctx, cfg); err != nil {
			return fmt.Errorf("starting xray: %w", err)
		}
		// The config seeded every current device, so the applied set is the
		// desired one; no api calls this pass.
		a.appliedInbound = fp
		a.applied = byID(want.Interface.Accounts)
		return nil
	}

	// The inbound is unchanged: bring only the device set in line, through the
	// api, with no restart.
	if err := a.diffUsers(ctx, want); err != nil {
		// A live add or remove that xray refused -- a version that will not, a
		// duplicate it rejects -- is recovered by forgetting the applied
		// inbound, so the next pass rewrites the config and restarts, which
		// seeds every device correctly. The api is the fast path, the restart
		// the fallback, as the community tooling does it.
		a.appliedInbound = ""
		return err
	}
	return nil
}

// diffUsers adds the devices xray does not have and removes the ones it should
// not, and changes one whose identity or flow moved by removing and re-adding.
// Each add is sent as the served inbound carrying that one device, which is
// what `xray api adu` reads a user out of.
func (a *Agent) diffUsers(ctx context.Context, want *xrayconf.State) error {
	desired := byID(want.Interface.Accounts)
	for id, acc := range desired {
		prev, had := a.applied[id]
		if had && prev == acc {
			continue
		}
		if had {
			// A changed device: drop the old identity before the new one.
			_ = a.sys.RemoveUser(ctx, a.tag, prev.Email)
		}
		doc, err := xraygen.AddUserDoc(oneAccount(want, acc))
		if err != nil {
			return fmt.Errorf("building the device to add: %w", err)
		}
		if err := a.sys.AddUser(ctx, doc); err != nil {
			return fmt.Errorf("adding a device: %w", err)
		}
		a.applied[id] = acc
	}
	for id, acc := range a.applied {
		if _, keep := desired[id]; keep {
			continue
		}
		if err := a.sys.RemoveUser(ctx, a.tag, acc.Email); err != nil {
			return fmt.Errorf("removing a device: %w", err)
		}
		delete(a.applied, id)
	}
	return nil
}

// oneAccount is want with a single device on it, for the adu document that adds
// that device.
func oneAccount(want *xrayconf.State, acc xrayconf.Account) *xrayconf.State {
	s := *want
	s.Interface.Accounts = []xrayconf.Account{acc}
	return &s
}

// collect reads what each device carried since the last pass and who is
// online, mapped from xray's email key back to the account.
func (a *Agent) collect(ctx context.Context, want *xrayconf.State) ([]xrayconf.ReportAccount, error) {
	accountOf := map[string]uint{}
	for _, acc := range want.Interface.Accounts {
		accountOf[acc.Email] = acc.ID
	}

	raw, err := a.sys.StatsQuery(ctx)
	if err != nil {
		return nil, err
	}
	perEmail, err := parseStats(raw)
	if err != nil {
		return nil, err
	}
	online, _ := a.sys.OnlineIPs(ctx)

	byAccount := map[uint]*xrayconf.ReportAccount{}
	get := func(id uint) *xrayconf.ReportAccount {
		if byAccount[id] == nil {
			byAccount[id] = &xrayconf.ReportAccount{Account: id}
		}
		return byAccount[id]
	}
	for email, u := range perEmail {
		id, ok := accountOf[email]
		if !ok {
			continue // a device removed since: its last bytes are not billed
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

// parseStats reads `xray api statsquery` output into per-email totals. A stat
// name is "user>>><email>>>>traffic>>>uplink" or "...>>>downlink"; anything
// else (inbound totals, api traffic) is ignored.
func parseStats(raw []byte) (map[string]usage, error) {
	var doc struct {
		Stat []struct {
			Name  string      `json:"name"`
			Value json.Number `json:"value"`
		} `json:"stat"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("xrayagent: stats are not readable: %w", err)
	}
	out := map[string]usage{}
	for _, s := range doc.Stat {
		parts := strings.Split(s.Name, ">>>")
		if len(parts) != 4 || parts[0] != "user" || parts[2] != "traffic" {
			continue
		}
		email, dir := parts[1], parts[3]
		v, err := strconv.ParseUint(string(s.Value), 10, 64)
		if err != nil {
			continue
		}
		u := out[email]
		switch dir {
		case "uplink":
			u.up += v
		case "downlink":
			u.down += v
		default:
			continue
		}
		out[email] = u
	}
	return out, nil
}

// parseOnlineUsers reads `xray api statsgetallonlineusers` output -- a list of
// stat names "user>>><email>>>>online" -- into the emails that are online.
func parseOnlineUsers(raw []byte) []string {
	var doc struct {
		Users []string `json:"users"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return nil
	}
	out := make([]string, 0, len(doc.Users))
	for _, name := range doc.Users {
		parts := strings.Split(name, ">>>")
		if len(parts) == 3 && parts[0] == "user" && parts[2] == "online" {
			out = append(out, parts[1])
		}
	}
	return out
}

// parseOnlineIPs reads `xray api statsonlineiplist` output -- {"ips":{"addr":
// lastSeen, ...}} -- into the addresses a device is live from.
func parseOnlineIPs(raw []byte) []string {
	var doc struct {
		IPs map[string]int64 `json:"ips"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return nil
	}
	out := make([]string, 0, len(doc.IPs))
	for ip := range doc.IPs {
		out = append(out, ip)
	}
	sort.Strings(out)
	return out
}

// teardown stops xray when the inbound is gone, and clears what was applied so
// a new inbound starts clean.
func (a *Agent) teardown(ctx context.Context) {
	if err := a.sys.Stop(ctx); err != nil {
		a.log.Warn("could not stop xray", "error", err)
	}
	a.appliedInbound = ""
	a.applied = nil
	a.notice = ""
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
	r := &xrayconf.Report{
		At:       a.now().Unix(),
		State:    stateName,
		Error:    errMsg,
		Notice:   a.notice,
		Applied:  a.appliedInbound,
		Accounts: accounts,
	}
	if err := a.files.WriteReport(r); err != nil {
		a.log.Warn("could not write the report", "error", err)
	}
}

// inboundFingerprint is the inbound's own settings, without the devices: a
// change here restarts xray, a device change alone does not.
func inboundFingerprint(s *xrayconf.State) string {
	h := sha256.New()
	fmt.Fprintf(h, "%d\x00%d\x00", s.Interface.ID, s.Interface.Port)
	h.Write(s.Interface.Inbound)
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
