// Package sbconf is the file contract between the panel and the agent that runs
// the panel's own sing-box, the same shape every agent-run engine keeps (compare
// xrayconf): the panel writes a state file saying which inbounds are on the
// server and which devices are on each, and the agent writes back a report of
// what each device has carried and who is online.
//
// Unlike the xray engine, one sing-box carries every sing-box inbound on the
// server at once, so State holds a list of interfaces rather than a single one.
// The report is flat and keyed by account id -- account ids are unique across
// the panel -- so a driver reads the whole report and keeps its own accounts.
//
// It is deliberately free of the database model and of sing-box: the agent links
// this package, not the panel's innards, and the heavy work that drives sing-box
// (config generation, process supervision, the stats gRPC) is the agent's own.
// Each inbound is carried as raw JSON (the panel's protocol params, marshalled)
// so this package need not restate those shapes or move with them.
package sbconf

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/abolfazl/w-ui/internal/enginekit"
)

// SchemaVersion is the shape of State and Report. The agent refuses a state of
// another version rather than guessing, and the panel the same for a report.
const SchemaVersion = 1

// MaxAccounts bounds the device set across all inbounds, so a corrupt state
// cannot ask the agent for an unbounded one.
const MaxAccounts = 1 << 18

// MaxInterfaces bounds how many inbounds one sing-box is asked to carry.
const MaxInterfaces = 1 << 12

// Paths is where the panel and the agent meet for the sing-box engine, under the
// panel's data directory, beside the other engines' directories.
type Paths struct{ Dir string }

// NewPaths is the sing-box engine's own directory.
func NewPaths(dataDir string) Paths { return Paths{Dir: filepath.Join(dataDir, "singbox")} }

// State is the file the panel writes; Report is the one the agent writes.
func (p Paths) State() string  { return filepath.Join(p.Dir, "state.json") }
func (p Paths) Report() string { return filepath.Join(p.Dir, "report.json") }

// State is the whole of what the panel asks the agent for. An absent state file
// -- or one with no interfaces -- means no sing-box inbound on this server.
type State struct {
	Version    int     `json:"version"`
	Interfaces []Iface `json:"interfaces"`
}

// Iface is one sing-box inbound.
type Iface struct {
	ID uint `json:"id"`
	// Name is the inbound's panel name, for logs and notices only.
	Name string `json:"name"`
	// Protocol is the sing-box protocol this inbound serves: "hysteria2",
	// "tuic", "anytls", "shadowtls" or "masque". The agent picks the emitter
	// by this value.
	Protocol string `json:"protocol"`
	// Port is where sing-box listens for this inbound.
	Port int `json:"port"`
	// Inbound is the panel's protocol params for this inbound, marshalled
	// (e.g. model.Hysteria2Params). Carried opaque so this contract does not
	// restate those shapes.
	Inbound json.RawMessage `json:"inbound"`
	// Accounts are the devices on this inbound. The agent makes sing-box carry
	// exactly these, rewriting config and reloading when the set changes.
	Accounts []Account `json:"accounts"`
}

// Account is one device on an inbound. The fields are general so one contract
// serves every sing-box protocol; the emitter reads what its protocol needs.
type Account struct {
	ID uint `json:"id"`
	// Name is the device's stable stats key in sing-box, derived from its
	// account id, never a real address. It is what the agent reads usage
	// against and what names the device in the inbound's users array.
	Name string `json:"name"`
	// Secret is the device's primary identity: the password for Hysteria2 and
	// AnyTLS; the UUID for TUIC; the inner Shadowsocks per-user key for
	// ShadowTLS (whose shared cover password lives on the inbound, not the
	// device).
	Secret string `json:"secret"`
	// Secret2 is a device's second identity where a protocol needs one: the
	// password for TUIC, whose Secret is the UUID. Empty for protocols with a
	// single identity.
	Secret2 string `json:"secret2,omitempty"`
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
	// Notice is something the operator should know of an engine that is
	// otherwise running (e.g. an inbound a too-old sing-box cannot serve).
	Notice string `json:"notice,omitempty"`
	// Refused is the inbounds left out while the others are served, by
	// interface id, with why each could not be.
	Refused map[uint]string `json:"refused,omitempty"`
	// Applied is the fingerprint of the state sing-box is carrying, so the
	// panel can tell a report about the state it just wrote from a stale one.
	Applied string `json:"applied,omitempty"`
	// Accounts is each device's usage since the last report (read-and-zero at
	// the agent, from sing-box's stats) and whether it is online.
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
	// sing-box and zeroed, so the panel bills exactly what flowed, as the
	// kernel drain gives every other protocol.
	Up   uint64 `json:"up"`
	Down uint64 `json:"down"`
	// Online is whether the device has a live session. IPs are its current
	// online source addresses, which the panel's sharing detector counts.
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
var ErrInvalid = errors.New("sbconf: invalid")

// EncodeState marshals a state for the panel to write.
func EncodeState(s *State) ([]byte, error) {
	s.Version = SchemaVersion
	b, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("sbconf: encode state: %w", err)
	}
	return b, nil
}

// DecodeState reads a state file the panel wrote, as the agent does.
func DecodeState(raw []byte) (*State, error) {
	var s State
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("%w: state is not JSON: %v", ErrInvalid, err)
	}
	if s.Version != SchemaVersion {
		return nil, fmt.Errorf("%w: state version %d, this build reads %d", ErrInvalid, s.Version, SchemaVersion)
	}
	if len(s.Interfaces) > MaxInterfaces {
		return nil, fmt.Errorf("%w: %d interfaces, more than %d", ErrInvalid, len(s.Interfaces), MaxInterfaces)
	}
	var total int
	for _, i := range s.Interfaces {
		total += len(i.Accounts)
	}
	if total > MaxAccounts {
		return nil, fmt.Errorf("%w: %d accounts, more than %d", ErrInvalid, total, MaxAccounts)
	}
	return &s, nil
}

// EncodeReport marshals a report for the agent to write.
func EncodeReport(r *Report) ([]byte, error) {
	r.Version = SchemaVersion
	b, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("sbconf: encode report: %w", err)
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
