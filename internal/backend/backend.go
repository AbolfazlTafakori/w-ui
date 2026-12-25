// Package backend defines the contract every VPN protocol driver implements.
//
// The panel above this layer is protocol-agnostic: quotas, expiry, the device
// limit, traffic history and the admin API are written once and work for any
// backend. A driver's job is narrow — translate a desired set of accounts into
// live server state, report what it sees, and render a client profile.
//
// Byte accounting and quota cutoff are deliberately NOT part of this interface.
// Both protocols give an account an address inside the tunnel subnet, so
// enforcement is done once against those addresses by package enforce, below
// this layer rather than inside each driver.
package backend

import (
	"context"
	"errors"
	"net/netip"
	"time"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// Errors a driver may return.
var (
	ErrNotSupported  = errors.New("backend: operation not supported by this protocol")
	ErrNotOpen       = errors.New("backend: interface not open")
	ErrUnknownAcct   = errors.New("backend: unknown account")
	ErrWrongProtocol = errors.New("backend: interface protocol does not match driver")
)

// DesiredAccount is one account as the panel wants it to exist on the server.
// It is a flat projection of model.Account so drivers do not reach into the
// database layer.
type DesiredAccount struct {
	ID uint
	// OriginID is the device's id on the panel that owns it, when that is
	// another one: the id its customer's file was written with.
	OriginID   uint
	DeviceName string
	IP         netip.Addr

	// WireGuard.
	PublicKey    string
	PresharedKey string
	// StealthSecret is the device's transport secret, for a tunnel with a
	// stealth transport in front of it.
	StealthSecret string

	// OpenVPN, L2TP, PPTP and IKEv2.
	Username string
	Secret   string

	// IKEv2: the device's certificate, in PEM, for a tunnel that lets it
	// sign in by one.
	Cert string
}

// Stat is what a driver observes for one account since the last call.
//
// RX and TX are raw counters as the data plane reports them, not deltas. They
// reset whenever the interface restarts or a peer is re-added, so the caller
// treats a value lower than the previous reading as a reset and takes the new
// value as the delta.
type Stat struct {
	AccountID     uint
	RX            uint64
	TX            uint64
	LastHandshake time.Time
	// Endpoint is the account's public source address. A single account whose
	// endpoint hops between several addresses in a short window is being shared
	// across devices.
	Endpoint string
}

// Online reports whether the account handshook recently enough to be considered
// connected. WireGuard has no session concept, so presence is inferred from the
// last handshake; three minutes is the interval after which the protocol itself
// considers a session stale.
func (s Stat) Online(now time.Time) bool {
	return !s.LastHandshake.IsZero() && now.Sub(s.LastHandshake) < 3*time.Minute
}

// SyncReport summarises what a Sync call changed.
type SyncReport struct {
	Added     int
	Removed   int
	Updated   int
	Unchanged int
}

// Changed reports whether the server state was modified at all.
func (r SyncReport) Changed() bool { return r.Added+r.Removed+r.Updated > 0 }

// ClientProfile is a rendered configuration ready to hand to a customer.
type ClientProfile struct {
	Filename string
	MIMEType string
	Body     []byte
}

// Backend drives one protocol on one interface.
//
// Implementations must be safe for concurrent use and every method must be
// idempotent: the reconciler calls Sync with the full desired set on every
// tick, and relies on repeated identical calls being free.
type Backend interface {
	// Protocol reports which protocol this driver serves.
	Protocol() model.Protocol

	// Open binds the driver to an interface and brings it up if needed.
	Open(ctx context.Context, iface *model.Interface) error

	// Sync reconciles live server state with desired, adding, updating and
	// removing accounts so that afterwards the server holds exactly desired.
	//
	// Accounts absent from desired are removed. Removal is how a customer is
	// cut off, and it takes effect immediately without disturbing anyone else:
	// neither protocol needs a restart to change its account set.
	Sync(ctx context.Context, desired []DesiredAccount) (SyncReport, error)

	// Stats reports current counters for every account the driver knows about.
	Stats(ctx context.Context) ([]Stat, error)

	// Kick terminates an account's active session. OpenVPN can drop a session
	// outright; WireGuard is connectionless and returns ErrNotSupported, where
	// removing the account through Sync is the equivalent action.
	Kick(ctx context.Context, accountID uint) error

	// Render produces the client profile for an account.
	Render(ctx context.Context, acc *model.Account, iface *model.Interface) (ClientProfile, error)

	// Health reports whether the underlying data plane is reachable.
	Health(ctx context.Context) error

	// Close releases driver resources. It does not tear down the interface.
	Close() error
}

// AccountUsage is one account's bytes since the last call, read-and-zeroed:
// whatever a SelfMetered driver returns is exactly what flowed since it was
// last asked, so the caller needs no delta arithmetic and no reset detection
// -- the same contract the kernel's counter drain gives the address-based
// protocols, in a driver that has no kernel counter to drain.
type AccountUsage struct {
	Account uint
	// Up is what the device sent, Down what it received, from the customer's
	// point of view, so the two add up to what the account carried.
	Up   uint64
	Down uint64
}

// SelfMetered is a driver whose traffic does not pass an nftables counter on a
// tunnel address, so it reports its own usage rather than being metered below
// this layer by package enforce. xray's userspace proxies are the first and,
// for now, only case: an account there is an L7 identity -- a UUID or a
// password keyed by an email -- not an address inside the tunnel subnet, and
// its bytes terminate in the proxy process where no per-address rule can see
// them. enforce, which keys on the tunnel address, never meters these accounts
// at all.
//
// Only accounting is reported here; cutoff is not a separate action, and this
// interface deliberately does not add one. A customer who reaches their
// allowance is marked exhausted by the reconciler's own sweep -- the usage
// reported here is exactly what raises their stored UsedBytes to meet the
// quota -- which makes them non-serviceable, which leaves their accounts out
// of the next desired set, which this driver's Sync then removes. That is the
// same path that cuts off a suspended or expired customer, so a self-metered
// protocol needs no enforcement code of its own. Because there is no kernel
// packet drop, the cutoff is as precise as the collection interval rather than
// to the byte -- the one honest cost of a userspace data plane.
type SelfMetered interface {
	Backend

	// Usage reports each account's bytes since the last call. It is read once
	// per collection tick, read-and-zero, and may return nothing for an idle
	// interface. Accounts it does not mention carried nothing since the last
	// call.
	Usage(ctx context.Context) ([]AccountUsage, error)
}

// Destroyer is a driver that can also take the tunnel down for good: the
// kernel device removed, the server process stopped. Close deliberately does
// not -- a panel restart must not disconnect anyone -- so this is separate,
// for the two moments the tunnel really is going: deletion, and a change of
// name, port, subnet or mode, after which it is brought up again as new.
type Destroyer interface {
	Destroy(ctx context.Context) error
}

// SessionDevicer is a driver whose customers each arrive on a link of their
// own that lasts as long as the session -- L2TP's PPP devices. What a
// customer is sent leaves through that link rather than through the tunnel's
// own device, so a rate limit has to be laid there.
type SessionDevicer interface {
	SessionDevices(ctx context.Context) ([]SessionDevice, error)
}

// SessionDevice is one connected session's link.
type SessionDevice struct {
	AccountID uint
	Device    string
	// Since is when the session began, in Unix seconds. A device name a later
	// session reuses is a new device with nothing laid on it, and this is how
	// the two are told apart.
	Since int64
}

// removers is how each protocol takes a device down by name, registered by
// the driver packages that know how. It needs no open driver.
// DataDir is the panel's data directory, where every driver keeps what its
// tunnels need on disk. Set once by the panel at start, before any driver
// opens; read by the drivers alone.
var DataDir = "/var/lib/wui"

var removers = map[model.Protocol]func(context.Context, *model.Interface) error{}

// RegisterRemover is called by a driver package at init.
func RegisterRemover(p model.Protocol, f func(context.Context, *model.Interface) error) {
	removers[p] = f
}

// Remove takes an interface's device down by name.
func Remove(ctx context.Context, iface *model.Interface) error {
	if f, ok := removers[iface.Protocol]; ok {
		return f(ctx, iface)
	}
	return nil
}
