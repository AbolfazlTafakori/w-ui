// Package xrayconf is the file contract between the panel and the agent that
// runs xray, the same shape every agent-run protocol keeps (compare occonf):
// the panel writes a state file saying what the inbound is and which devices
// are on it, and the agent writes back a report of what each device has
// carried and who is online.
//
// It is deliberately free of the database model and of xray-core: the agent
// links this package, not the panel's innards, and the heavy gRPC that drives
// xray is the agent's own. The inbound is carried as raw JSON (the panel's
// model.XrayParams, marshalled) so this package need not restate that shape or
// move with it.
package xrayconf

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/abolfazl/w-ui/internal/enginekit"
)

// SchemaVersion is the shape of State and Report. The agent refuses a state of
// another version rather than guessing, and the panel the same for a report.
//
// Version 2 made State carry several inbounds (Interfaces) rather than one, so
// one xray serves every native inbound on the server, the way one sing-box
// serves every sing-box inbound. A panel and an agent of different versions
// refuse each other rather than one of them reading a single-inbound state as a
// list, or the reverse.
const SchemaVersion = 2

// MaxAccounts bounds a single inbound's device set, so a corrupt state cannot
// ask the agent for an unbounded one.
const MaxAccounts = 1 << 16

// Paths is where the panel and the agent meet for the xray engine, under the
// panel's data directory.
type Paths struct{ Dir string }

// NewPaths is the xray engine's own directory, beside the other protocols'.
func NewPaths(dataDir string) Paths { return Paths{Dir: filepath.Join(dataDir, "xray")} }

// State is the file the panel writes; Report is the one the agent writes.
func (p Paths) State() string  { return filepath.Join(p.Dir, "state.json") }
func (p Paths) Report() string { return filepath.Join(p.Dir, "report.json") }

// State is the whole of what the panel asks the agent for: every native xray
// inbound on this server, each with its own devices. An absent state file, or
// one with no interfaces, means no native xray inbound here and the agent takes
// xray down.
type State struct {
	Version    int     `json:"version"`
	Interfaces []Iface `json:"interfaces"`
}

// Iface is one native xray inbound.
type Iface struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	// Port is where xray listens for this inbound.
	Port int `json:"port"`
	// Inbound is the panel's model.XrayParams, marshalled: the variant,
	// transport, security and their detail. Carried opaque so this contract
	// does not restate that shape.
	Inbound json.RawMessage `json:"inbound"`
	// Accounts are the devices on the inbound. The agent makes xray hold
	// exactly these, adding and removing clients over its gRPC with no
	// restart.
	Accounts []Account `json:"accounts"`
}

// Account is one device on the inbound.
type Account struct {
	ID uint `json:"id"`
	// Secret is the device's identity: a UUID for VLESS and VMess, a password
	// for Trojan and Shadowsocks.
	Secret string `json:"secret"`
	// Email is the device's stable stats key in xray, derived from its account
	// id, never a real address. It is what the agent reads usage against.
	Email string `json:"email"`
	// Flow is the VLESS flow, empty for the rest.
	Flow string `json:"flow,omitempty"`
}

// Report is what the agent writes back each collection round.
type Report struct {
	Version int `json:"version"`
	// At is when this was written, Unix seconds. A report older than a few
	// collection ticks means the agent is not running.
	At int64 `json:"at"`
	// State is "running", "installing" or "failed"; Error says why when it is
	// not running.
	State string `json:"state"`
	Error string `json:"error,omitempty"`
	// Notice is something the operator should know of an inbound that is
	// otherwise running.
	Notice string `json:"notice,omitempty"`
	// Refused is the inbounds left out while the others are served, by
	// interface id, with why each could not be.
	Refused map[uint]string `json:"refused,omitempty"`
	// Applied is the fingerprint of the state xray is carrying, so the panel
	// can tell a report about the state it just wrote from a stale one.
	Applied string `json:"applied,omitempty"`
	// Accounts is each device's usage since the last report (read-and-zero at
	// the agent, from xray's StatsService) and whether it is online.
	Accounts []ReportAccount `json:"accounts"`
	// Batch names the usage to be charged, Carried what it is, and Waiting what
	// has been counted since: see enginekit.Batches. Accounts says who is online,
	// and carries no bytes.
	Batch   string              `json:"batch,omitempty"`
	Carried []enginekit.Carried `json:"carried,omitempty"`
	Waiting []enginekit.Carried `json:"waiting,omitempty"`
}

// ReportAccount is one device's line in the report.
type ReportAccount struct {
	Account uint `json:"account"`
	// Up and Down are bytes since the last report: what the agent read from
	// xray and zeroed, so the panel bills exactly what flowed, as the kernel
	// drain gives every other protocol.
	Up   uint64 `json:"up"`
	Down uint64 `json:"down"`
	// Online is whether the device has a live session. IPs are its current
	// online source addresses, which the panel's sharing detector counts: a
	// device live from several at once is being shared.
	Online bool     `json:"online,omitempty"`
	IPs    []string `json:"ips,omitempty"`
}

// The agent's State values.
const (
	StateRunning    = "running"
	StateInstalling = "installing"
	StateFailed     = "failed"
)

// ErrInvalid is wrapped by every decode failure.
var ErrInvalid = errors.New("xrayconf: invalid")

// EncodeState marshals a state for the panel to write.
func EncodeState(s *State) ([]byte, error) {
	s.Version = SchemaVersion
	b, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("xrayconf: encode state: %w", err)
	}
	return b, nil
}

// DecodeState reads a state file the panel wrote, as the agent does.
func DecodeState(raw []byte) (*State, error) {
	var s State
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("%w: state is not JSON: %v", ErrInvalid, err)
	}
	if s.Version == 1 {
		// A state the previous release wrote carried a single inbound under
		// "interface". Migrate it to the list this build reads, so an upgrade
		// keeps serving that inbound without a gap -- the agent reads the old
		// file, finds the same inbound, and never takes xray down -- rather than
		// refusing it and dropping every device until the panel rewrites the
		// state in the new shape.
		var legacy struct {
			Interface Iface `json:"interface"`
		}
		if err := json.Unmarshal(raw, &legacy); err != nil {
			return nil, fmt.Errorf("%w: v1 state is not readable: %v", ErrInvalid, err)
		}
		s.Version = SchemaVersion
		s.Interfaces = nil
		if legacy.Interface.ID != 0 {
			s.Interfaces = []Iface{legacy.Interface}
		}
	}
	if s.Version != SchemaVersion {
		return nil, fmt.Errorf("%w: state version %d, this build reads %d", ErrInvalid, s.Version, SchemaVersion)
	}
	for _, iface := range s.Interfaces {
		if len(iface.Accounts) > MaxAccounts {
			return nil, fmt.Errorf("%w: inbound %d has %d accounts, more than %d", ErrInvalid, iface.ID, len(iface.Accounts), MaxAccounts)
		}
	}
	return &s, nil
}

// EncodeReport marshals a report for the agent to write.
func EncodeReport(r *Report) ([]byte, error) {
	r.Version = SchemaVersion
	b, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("xrayconf: encode report: %w", err)
	}
	return b, nil
}

// DecodeReport reads a report the agent wrote, as the panel does. A report of
// another schema is refused rather than read as if its fields meant what this
// build expects.
func DecodeReport(raw []byte) (*Report, error) {
	var r Report
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("%w: report is not JSON: %v", ErrInvalid, err)
	}
	if r.Version != SchemaVersion {
		return nil, fmt.Errorf("%w: report version %d, this build reads %d", ErrInvalid, r.Version, SchemaVersion)
	}
	return &r, nil
}
