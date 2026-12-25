// Package masqueconf is the file contract between the panel and the agent that
// runs the panel's own MASQUE engine, the same shape every agent-run engine
// keeps (compare sbconf and xrayconf): the panel writes a state file saying
// which MASQUE inbounds are on the server and which devices are on each, and the
// agent writes back a report of what each device has carried and who is online.
//
// MASQUE is CONNECT-IP over HTTP/3: a real IP tunnel. So, unlike the sing-box
// contract, an inbound carries overlay addressing -- a subnet, an MTU, a DNS and
// an egress interface -- and each device carries the overlay address the engine
// hands it, the way WireGuard addresses a peer. The engine still meters each
// device in userspace, since the QUIC session terminates in the engine and the
// kernel cannot count it, so the report is byte deltas per account exactly as
// the sing-box report is.
//
// One MASQUE engine carries every MASQUE inbound on the server at once, each on
// its own listener and tunnel device, so State holds a list of interfaces. The
// report is flat and keyed by account id -- account ids are unique across the
// panel. It is deliberately free of the database model: the agent links this
// package, not the panel's innards, and the heavy work (the CONNECT-IP server,
// the tunnel device, the metering) is the agent's own. Each inbound's TLS is
// carried as raw JSON (model.MASQUEParams, marshalled) so this package need not
// restate that shape.
package masqueconf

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

// MaxInterfaces bounds how many inbounds one MASQUE engine is asked to carry.
const MaxInterfaces = 1 << 12

// ConnectPath is the fixed request path the CONNECT-IP endpoint answers on. It
// carries no template variables (connect-ip-go does not support IP flow
// forwarding), so the server and every client agree on this one path.
const ConnectPath = "/connect-ip"

// Paths is where the panel and the agent meet for the MASQUE engine, under the
// panel's data directory, beside the other engines' directories.
type Paths struct{ Dir string }

// NewPaths is the MASQUE engine's own directory.
func NewPaths(dataDir string) Paths { return Paths{Dir: filepath.Join(dataDir, "masque")} }

// State is the file the panel writes; Report is the one the agent writes.
func (p Paths) State() string  { return filepath.Join(p.Dir, "state.json") }
func (p Paths) Report() string { return filepath.Join(p.Dir, "report.json") }

// State is the whole of what the panel asks the agent for. An absent state file
// -- or one with no interfaces -- means no MASQUE inbound on this server.
type State struct {
	Version    int     `json:"version"`
	Interfaces []Iface `json:"interfaces"`
}

// Iface is one MASQUE inbound: a CONNECT-IP endpoint with its own overlay
// subnet and tunnel device.
type Iface struct {
	ID uint `json:"id"`
	// Name is the inbound's panel name, for logs and notices only.
	Name string `json:"name"`
	// Port is the UDP port the HTTP/3 listener binds.
	Port int `json:"port"`
	// Subnet is the overlay CIDR the engine assigns device addresses from, the
	// way a WireGuard interface's subnet does.
	Subnet string `json:"subnet"`
	// MTU is the tunnel device's MTU; zero leaves the engine's default.
	MTU int `json:"mtu,omitempty"`
	// DNS is the resolver the engine advertises to devices; empty leaves none.
	DNS string `json:"dns,omitempty"`
	// NAT is the egress interface device traffic is masqueraded out of; empty
	// leaves the engine to pick the default route's.
	NAT string `json:"nat,omitempty"`
	// Inbound is the panel's MASQUE params for this inbound, marshalled
	// (model.MASQUEParams: the server TLS). Carried opaque so this contract does
	// not restate that shape.
	Inbound json.RawMessage `json:"inbound"`
	// Accounts are the devices on this inbound. The agent admits exactly these.
	Accounts []Account `json:"accounts"`
}

// Account is one device on a MASQUE inbound.
type Account struct {
	ID uint `json:"id"`
	// Name is the device's HTTP Basic username and its stable stats key, derived
	// from its account id, never a real address. It is what the agent meters
	// usage against and admits the device by.
	Name string `json:"name"`
	// Secret is the device's HTTP Basic password.
	Secret string `json:"secret"`
	// Address is the overlay address the engine hands this device inside the
	// tunnel, from the inbound's subnet: a single host, e.g. "10.9.0.2". It is
	// the device's identity on the wire the way a WireGuard peer's address is.
	Address string `json:"address"`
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
	// Notice is something the operator should know of an engine that is otherwise
	// running.
	Notice string `json:"notice,omitempty"`
	// Refused is the inbounds left out while the others are served, by
	// interface id, with why each could not be.
	Refused map[uint]string `json:"refused,omitempty"`
	// Applied is the fingerprint of the state the engine is carrying, so the
	// panel can tell a report about the state it just wrote from a stale one.
	Applied string `json:"applied,omitempty"`
	// Accounts is each device's usage since the last report (read-and-zero at the
	// engine) and whether it is online.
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
	// Up and Down are bytes since the last report: what the engine counted in
	// userspace and zeroed, so the panel bills exactly what flowed, as the kernel
	// drain gives every other protocol.
	Up   uint64 `json:"up"`
	Down uint64 `json:"down"`
	// Online is whether the device has a live CONNECT-IP session. IPs are its
	// current online source addresses, which the panel's sharing detector counts.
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
var ErrInvalid = errors.New("masqueconf: invalid")

// EncodeState marshals a state for the panel to write.
func EncodeState(s *State) ([]byte, error) {
	s.Version = SchemaVersion
	b, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("masqueconf: encode state: %w", err)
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
		return nil, fmt.Errorf("masqueconf: encode report: %w", err)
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
