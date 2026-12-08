package model

import (
	"strings"
	"time"
)

// Node is a machine that terminates tunnels. The panel serves a single local
// node today; the table and the NodeID foreign keys exist so a second node is
// an insert rather than a schema migration.
type Node struct {
	ID      uint     `gorm:"primaryKey" json:"id"`
	Name    string   `gorm:"size:64;uniqueIndex;not null" json:"name"`
	Kind    NodeKind `gorm:"size:16;not null;default:local" json:"kind"`
	Address string   `gorm:"size:255" json:"address"`
	Enabled bool     `gorm:"not null;default:true" json:"enabled"`
	Note    string   `gorm:"size:256" json:"note"`

	// OwnerID reserves this machine for one reseller. Zero, which is every
	// node until somebody says otherwise, means it is shared: the owner
	// adds capacity and everyone selling on the panel gets it. Set, it is
	// the node that reseller brought or paid for, and no other operator's
	// customers are placed on its tunnels.
	OwnerID uint `gorm:"index;not null;default:0" json:"ownerId"`

	// Token authenticates this panel to the remote one. A node is another W-UI
	// panel rather than a purpose-built agent, so the thing being spoken to is
	// the same API served here — which means one implementation to secure and
	// one to keep working, instead of a second protocol nobody exercises.
	//
	// Never returned by the API: it is a bearer credential for a whole panel.
	Token string `gorm:"size:128" json:"-"`

	// Username and Password sign in to a 3x-ui or Pasarguard node that is
	// reached without a token: 3x-ui before version 3 has none, nor does an
	// older Pasarguard. The password, like the token, is never returned.
	Username string `gorm:"size:128" json:"username"`
	Password string `gorm:"size:256" json:"-"`

	// What the last probe found. Held on the row rather than in memory so the
	// page has something to show immediately after a restart instead of an
	// empty table that fills in a few seconds later.
	LastSeenAt *time.Time `json:"lastSeenAt"`
	LatencyMS  int        `gorm:"not null;default:0" json:"latencyMs"`
	Version    string     `gorm:"size:32" json:"version"`
	Reachable  bool       `gorm:"not null;default:false" json:"reachable"`
	LastError  string     `gorm:"size:256" json:"lastError"`
	// LimitWarning says what of a customer's connections the panel cannot
	// count on this node, and so cannot hold to their plan there: noOnlines
	// (it does not say who is online) or noAddrs (it does not say when each
	// address was seen). Empty when every connection there is counted.
	LimitWarning string `gorm:"size:256" json:"limitWarning"`

	// TLSMode is how this panel checks the node's certificate, and TLSPin is
	// the public key it will accept when the mode is "pin".
	//
	// Verification is the default and is right whenever the node has a real
	// certificate. Pinning exists for the common case it cannot help with — a
	// node reached by bare address with a certificate it signed itself — and is
	// stronger than verification there, not weaker: a certificate authority
	// mis-issuing for that address does not help, because the key would still
	// be wrong.
	TLSMode NodeTLSMode `gorm:"size:16;not null;default:verify" json:"tlsMode"`
	TLSPin  string      `gorm:"size:128" json:"tlsPin"`
	// TLSServerName is the name this panel gives in the TLS handshake (SNI)
	// when it talks to the node. A node reached by bare address sends none,
	// and some networks reset a TLS connection that names nothing -- Iran's
	// does, between a server inside and one abroad. With a pinned
	// certificate any name will do: the pin, not the name, is what is
	// checked. With verification the node's certificate has to be for it.
	TLSServerName string `gorm:"size:253" json:"tlsServerName"`

	// AllowPrivateAddress lets this node be reached at an address inside the
	// server's own network.
	//
	// Off by default. Every request to a node carries a token that is full
	// access to a panel, and an address typed by mistake — a leftover one, or
	// 169.254.169.254, which on most clouds hands out credentials to whatever
	// asks — would have that token posted to whatever is listening. Two
	// machines on the same VPN is a real arrangement, so it can be turned on
	// deliberately for the node it applies to.
	AllowPrivateAddress bool `gorm:"not null;default:false" json:"allowPrivateAddress"`

	// UsageCoefficient multiplies what this node reports before it is charged
	// against a customer's allowance.
	//
	// Servers do not cost the same. A gigabyte through an expensive one can be
	// billed as two, or a cheap one discounted below one, without needing a
	// second plan or a second panel. Marzban calls it the same thing and it is
	// the closest a reseller gets to per-server pricing.
	//
	// Applied on the way in rather than stored per node, so a customer's total
	// stays one number and the page that shows it needs no arithmetic.
	UsageCoefficient float64 `gorm:"not null;default:1" json:"usageCoefficient"`

	// DataLimitBytes is the server's own transfer allowance, not a customer's.
	//
	// Hosts sell a machine with a monthly cap and charge for what runs over it,
	// or cut the port to a crawl. An operator who cannot see that coming finds
	// out from an invoice. Zero means no cap, which is what a machine on an
	// unmetered line has.
	//
	// Counted in what the node actually carried, before UsageCoefficient: the
	// coefficient is a price, and the host bills bytes.
	DataLimitBytes uint64 `gorm:"not null;default:0" json:"dataLimitBytes"`
	UsedBytes      uint64 `gorm:"not null;default:0" json:"usedBytes"`

	// ResetDay is the day of the month the host's allowance starts again, 1-28,
	// or zero for a counter that only an operator clears.
	//
	// Capped at 28 because a limit that skips February is a limit that fails in
	// the one month an operator is not watching for it.
	ResetDay     int        `gorm:"not null;default:0" json:"resetDay"`
	UsageResetAt *time.Time `json:"usageResetAt"`

	// OverAllowance is what the page and the sync loop both read, so the rule
	// lives here rather than being written out twice with a chance of drifting.
	//
	// Not stored: it is two columns compared, and a stored copy would be a
	// third thing to keep in step.
	OverAllowance bool `gorm:"-" json:"overAllowance"`

	CPUPercent  float64 `gorm:"not null;default:0" json:"cpuPercent"`
	MemPercent  float64 `gorm:"not null;default:0" json:"memPercent"`
	UptimeSec   int64   `gorm:"not null;default:0" json:"uptimeSec"`
	Clients     int64   `gorm:"not null;default:0" json:"clients"`
	Interfaces  int64   `gorm:"not null;default:0" json:"interfaces"`
	Enforcement string  `gorm:"size:32" json:"enforcement"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// APIToken is a long-lived credential for machine access.
//
// A session token expires and is bound to a person signing in; a node talking to
// another node has neither. Stored as a hash for the same reason a password is:
// a leaked database should not hand over live access to every panel this one
// federates with.
type APIToken struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	Name   string `gorm:"size:64;not null" json:"name"`
	Hash   string `gorm:"size:128;uniqueIndex;not null" json:"-"`
	Prefix string `gorm:"size:12;not null" json:"prefix"`
	// Disabled keeps a token on the list but refuses it, so access can be
	// paused without the token having to be reissued afterwards.
	Disabled bool `gorm:"not null;default:false" json:"disabled"`

	LastUsedAt *time.Time `json:"lastUsedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// OperatorToken is an API token an admin or a reseller issued for
// themselves, for their own scripts.
//
// Apart from APIToken on purpose. A machine token is the owner's and reaches
// what the owner does; this one reaches what its operator does and no more,
// and keeping the two in one table would leave one forgotten condition
// between a reseller's script and the whole panel. The token carries no
// rights of its own: every request it makes is served under its operator as
// they are at that moment, so switching them off or taking a server away
// takes it from the token at once.
type OperatorToken struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	AdminID uint   `gorm:"index;not null" json:"adminId"`
	Name    string `gorm:"size:64;not null" json:"name"`
	// Hash is the SHA-256 of the secret, which is shown once and kept nowhere.
	Hash string `gorm:"size:128;uniqueIndex;not null" json:"-"`
	// Prefix tells two tokens apart in a list without being enough to use one.
	Prefix string `gorm:"size:12;not null" json:"prefix"`
	// ExpiresAt is when it stops working; nil is never.
	ExpiresAt  *time.Time `json:"expiresAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	CreatedAt  time.Time  `json:"createdAt"`

	// Username is whose it is, filled when the list is read for the owner
	// or an admin; never stored.
	Username string `gorm:"-" json:"username,omitempty"`
}

// OperatorAction is one change an admin or a reseller made, kept so the
// admin over them -- or they themselves, when the owner grants it -- can see
// what was done in their tree.
//
// What was asked and how it ended, never what was sent or answered: no
// request body, no response, no query string, so no password, token or
// subscription link can be in it. Not the address it came from either: an
// admin is shown what their resellers did, not where they were.
type OperatorAction struct {
	ID      uint `gorm:"primaryKey" json:"id"`
	AdminID uint `gorm:"index;not null" json:"adminId"`
	// Method and Path are the request as routed: the path holds ids at most.
	Method string `gorm:"size:8;not null" json:"method"`
	Path   string `gorm:"size:255;not null" json:"path"`
	Status int    `gorm:"not null" json:"status"`
	// ViaToken says it came from one of their API tokens, not signed in.
	ViaToken bool      `gorm:"not null;default:false" json:"viaToken"`
	At       time.Time `gorm:"not null;index" json:"at"`

	// Username is who, filled when the list is read; never stored.
	Username string `gorm:"-" json:"username,omitempty"`
}

// CapacityAccount is how much of one thing -- users, or API tokens -- an
// admin or a reseller has been given, how much of it is in use or spent,
// and how much they handed on to the resellers under them.
//
// Kept as running figures rather than counted on each request: making a
// customer is one conditional UPDATE here, in the same transaction as the
// customer, so a ceiling can never be passed by two requests at once and is
// never read from a count that took a table scan. Every change to a figure
// is a CapacityEntry, and each figure is always the sum of its entries.
//
// No row is no ceiling for users (the owner, and an operator the owner set
// no ceiling for) and no tokens for tokens.
type CapacityAccount struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	AdminID uint   `gorm:"not null;uniqueIndex:idx_capacity_owner_kind" json:"adminId"`
	Kind    string `gorm:"size:8;not null;uniqueIndex:idx_capacity_owner_kind" json:"kind"`
	// Mode is how users are counted: CapacityOpen, seats held at once, or
	// CapacityConsumable, units spent and never given back. Tokens are
	// always spent.
	Mode string `gorm:"size:16;not null" json:"mode"`
	// Granted is what they were given, Used what is held (open) or spent
	// (consumable, tokens), Handed what they passed to their resellers.
	// What is free is Granted - Used - Handed, and nothing is taken that
	// would make it negative.
	Granted   int64     `gorm:"not null;default:0" json:"granted"`
	Used      int64     `gorm:"not null;default:0" json:"used"`
	Handed    int64     `gorm:"not null;default:0" json:"handed"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// CapacityEntry is one change to a CapacityAccount: when, by whom, how many
// units of which figure, why, and the customer or token it was for.
type CapacityEntry struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	AccountID uint   `gorm:"not null;index" json:"accountId"`
	AdminID   uint   `gorm:"not null;index" json:"adminId"`
	Kind      string `gorm:"size:8;not null" json:"kind"`
	// Field is which figure moved: granted, used or handed.
	Field string `gorm:"size:8;not null" json:"field"`
	Delta int64  `gorm:"not null" json:"delta"`
	// Reason is what for: CapacityCreate, CapacityExtend and the rest.
	Reason string `gorm:"size:16;not null" json:"reason"`
	// ActorID is the operator who did it; zero is the panel itself (an
	// expiry noticed by the reconciler) or the owner's machine token.
	ActorID  uint      `gorm:"not null;default:0" json:"actorId"`
	ClientID uint      `gorm:"not null;default:0;index" json:"clientId"`
	TokenID  uint      `gorm:"not null;default:0" json:"tokenId"`
	At       time.Time `gorm:"not null;index" json:"at"`
}

// OperatorCapacity is what an operator has, as the operators page shows it.
type OperatorCapacity struct {
	// UserMode is open (seats) or consumable (units), "" with no user
	// ceiling; the figures are their users account's.
	UserMode    string `json:"userMode,omitempty"`
	UsersGiven  int64  `json:"usersGiven"`
	UsersUsed   int64  `json:"usersUsed"`
	UsersHanded int64  `json:"usersHanded"`
	// TokensGiven is an admin's token capacity, TokensUsed how many of it
	// they have issued.
	TokensGiven int64 `json:"tokensGiven"`
	TokensUsed  int64 `json:"tokensUsed"`
}

// Capacity kinds and user modes.
const (
	CapacityUsers  = "users"
	CapacityTokens = "tokens"

	CapacityOpen       = "open"
	CapacityConsumable = "consumable"
	CapacityFixed      = "fixed" // tokens
)

// Why a CapacityEntry was written.
const (
	CapacityCreate     = "create"
	CapacityExtend     = "extend"
	CapacityGrow       = "grow"
	CapacityShrink     = "shrink"
	CapacityRelease    = "release"
	CapacityEnded      = "ended"
	CapacityRevived    = "revived"
	CapacityCharge     = "charge"
	CapacityDebit      = "debit"
	CapacityRekey      = "rekey"
	CapacityTransferIn = "transferin"
	CapacityGivenAway  = "transferout"
	CapacityHandDown   = "handdown"
	CapacityHandBack   = "handback"
	CapacityModeSwitch = "mode"
	CapacityIssue      = "issue"
	CapacityMigrate    = "migrate"
)

// Interface is one listening VPN endpoint on a node.
//
// Running several interfaces on one node is deliberate: a standard WireGuard
// interface and an AmneziaWG one on different ports give a customer a fallback
// when a port is filtered, without moving them to another server.
type Interface struct {
	ID       uint     `gorm:"primaryKey" json:"id"`
	NodeID   uint     `gorm:"index;not null;uniqueIndex:idx_node_ifname" json:"nodeId"`
	Name     string   `gorm:"size:32;not null;uniqueIndex:idx_node_ifname" json:"name"`
	Protocol Protocol `gorm:"size:16;not null;index" json:"protocol"`
	Enabled  bool     `gorm:"not null;default:true" json:"enabled"`

	ListenPort   int    `gorm:"not null" json:"listenPort"`
	Subnet       string `gorm:"size:64;not null" json:"subnet"`        // e.g. 10.66.0.0/16
	EndpointHost string `gorm:"size:255;not null" json:"endpointHost"` // what clients dial
	MTU          int    `gorm:"not null;default:1420" json:"mtu"`
	DNS          string `gorm:"size:128" json:"dns"`
	NATInterface string `gorm:"size:32" json:"natInterface"` // egress iface for masquerade

	// WireGuard identity. Unused for OpenVPN interfaces.
	PrivateKey string `gorm:"size:64" json:"-"`
	PublicKey  string `gorm:"size:64" json:"publicKey"`

	Mode InterfaceMode        `gorm:"size:16;not null;default:standard" json:"mode"`
	AWG  JSONField[AWGParams] `gorm:"type:text" json:"awg"`

	OpenVPN JSONField[OpenVPNParams] `gorm:"type:text" json:"openvpn"`

	// L2TP is left out of the API for every other protocol, so their
	// interfaces answer exactly as they did before it existed.
	L2TP JSONField[L2TPParams] `gorm:"type:text;column:l2tp" json:"l2tp,omitzero"`
	// IKEv2 likewise, for the IKEv2 tunnels alone.
	IKEv2 JSONField[IKEv2Params] `gorm:"type:text;column:ikev2" json:"ikev2,omitzero"`

	// OpenConnect is the OpenConnect settings: certificate, DTLS and
	// camouflage.
	OpenConnect JSONField[OpenConnectParams] `gorm:"type:text;column:openconnect" json:"openconnect,omitzero"`

	// Stealth is the stealth transports a WireGuard tunnel is also reached
	// by, left out of the API while there are none.
	Stealth JSONField[StealthParams] `gorm:"type:text;column:stealth" json:"stealth,omitzero"`

	// WGAdvanced is a WireGuard tunnel's optional client-config overrides
	// (keepalive, AllowedIPs, a separate client MTU). Empty for every other
	// protocol, and empty by default, where the renderers use their own
	// defaults.
	WGAdvanced JSONField[WGAdvancedParams] `gorm:"type:text;column:wg_advanced" json:"wgAdvanced,omitzero"`

	// XUI is the 3x-ui inbound this tunnel is, on a 3x-ui node.
	XUI JSONField[XUIInbound] `gorm:"type:text;column:xui" json:"xui,omitzero"`

	// Xray is a native xray inbound this panel serves itself, left out of the
	// API while there is no driver to serve it. Distinct from XUI, which is a
	// foreign node's inbound.
	Xray JSONField[XrayParams] `gorm:"type:text;column:xray" json:"xray,omitzero"`

	// Hysteria2 is a Hysteria2 inbound this panel serves through its own
	// sing-box engine, one of the protocols sing-box carries. Like Xray, it is
	// left out of the stored row when empty so an inbound of another protocol
	// generates nothing for it.
	Hysteria2 JSONField[Hysteria2Params] `gorm:"type:text;column:hysteria2" json:"hysteria2,omitzero"`

	// TUIC is a TUIC inbound this panel serves through its own sing-box engine,
	// one of the protocols sing-box carries. Left out of the stored row when
	// empty, like Hysteria2.
	TUIC JSONField[TUICParams] `gorm:"type:text;column:tuic" json:"tuic,omitzero"`

	// AnyTLS is an AnyTLS inbound this panel serves through its own sing-box
	// engine, one of the protocols sing-box carries. Left out of the stored row
	// when empty, like Hysteria2 and TUIC.
	AnyTLS JSONField[AnyTLSParams] `gorm:"type:text;column:anytls" json:"anytls,omitzero"`

	// ShadowTLS is a ShadowTLS v3 inbound this panel serves through its own
	// sing-box engine: a cover layer over an inner Shadowsocks. Left out of the
	// stored row when empty, like the other sing-box protocols.
	ShadowTLS JSONField[ShadowTLSParams] `gorm:"type:text;column:shadowtls" json:"shadowtls,omitzero"`

	// MASQUE is a MASQUE (CONNECT-IP over HTTP/3) inbound this panel serves
	// through its own MASQUE engine, separate from sing-box. Overlay-addressed
	// like WireGuard yet metered in userspace. Left out of the stored row when
	// empty, like the other self-metered protocols.
	MASQUE JSONField[MASQUEParams] `gorm:"type:text;column:masque" json:"masque,omitzero"`

	// DataLimitBytes is the inbound's own transfer allowance, enforced across
	// every customer on the tunnel the way a node's allowance is enforced across
	// the whole server: once UsedBytes reaches it the tunnel is taken down and
	// carries nobody until the period rolls over or an operator clears it. Zero
	// is no cap, which is what every interface made before this field has.
	//
	// Counted in what the tunnel's devices actually carried; UsedBytes is kept as
	// a running total written with the per-device usage, not summed on demand, so
	// the pass that enforces it reads one column rather than aggregating every
	// device each tick.
	DataLimitBytes uint64 `gorm:"not null;default:0" json:"dataLimitBytes"`
	UsedBytes      uint64 `gorm:"not null;default:0" json:"usedBytes"`

	// ResetCycle renews the allowance by the period: "" or "none" never resets,
	// otherwise hourly/daily/weekly/monthly zeroes UsedBytes at each boundary and
	// brings a capped tunnel back. Counted from LastResetAt, or CreatedAt before
	// the first reset, the same way a customer's plan renews.
	ResetCycle  ResetCycle `gorm:"size:16;not null;default:none" json:"resetCycle"`
	LastResetAt *time.Time `json:"lastResetAt"`

	// PreserveClientTraffic keeps each device's own usage figures when the
	// allowance resets; by default a reset also zeroes them, so the tunnel's
	// per-device table starts the period fresh alongside its total.
	PreserveClientTraffic bool `gorm:"not null;default:false" json:"preserveClientTraffic"`

	// ExpiresAt ends the inbound's life: once it passes the tunnel is taken down
	// and stays down, the way an expired customer is cut off. Nil never expires,
	// which is every interface made before this field.
	ExpiresAt *time.Time `json:"expiresAt"`

	// OverCapacity and Expired are what a page reads to show a tunnel stopped on
	// its own allowance or lifetime rather than switched off by hand. Not stored:
	// each is columns compared, set on the way out of the API.
	OverCapacity bool `gorm:"-" json:"overCapacity"`
	Expired      bool `gorm:"-" json:"expired"`

	// Configured is set on the way out of the API, not stored. It lets a page
	// say that certificates exist without being handed them.
	Configured bool `gorm:"-" json:"configured"`

	// OriginID is this tunnel's id on the panel that owns it. Only set when
	// Managed, and it is what a sync matches on: a tunnel renamed centrally
	// must move this node's interface rather than leaving the old one behind.
	OriginID uint `gorm:"index;not null;default:0" json:"originId,omitempty"`

	// Managed marks an interface this panel did not create.
	//
	// A panel acting as a node is handed its interfaces and their peers by the
	// panel that holds the records. It programs them exactly as it would its
	// own, and refuses to let anybody edit them here: the central panel would
	// overwrite the change on its next sync, so allowing it would only produce
	// a setting that silently reverts.
	//
	// It also never enforces an allowance on them. The customer's quota is one
	// number on the central panel, spent across every node they reach, and a
	// node deciding for itself would cut them off at its own share.
	Managed bool `gorm:"not null;default:false" json:"managed"`

	// Hosts is filled in on the way to a profile renderer and is neither
	// stored nor serialised.
	//
	// A renderer has no database, and the addresses a customer should dial are
	// not a property of the interface: they are the spares an operator keeps
	// for when the first one is blocked. Attaching them here is what lets one
	// profile carry all of them.
	Hosts []Host `gorm:"-" json:"-"`

	// ListedAs is the name a customer's app lists this tunnel under, set by
	// whoever renders a customer's file -- the subscription's title and the
	// tunnel's -- and never stored. Empty is the tunnel's own name.
	ListedAs string `gorm:"-" json:"-"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// IsWireGuard reports whether this interface is served by the WireGuard backend.
func (i *Interface) IsWireGuard() bool { return i.Protocol == ProtocolWireGuard }

// OverCap reports whether the inbound has carried its whole transfer allowance
// this period. Zero allowance is no cap.
func (i *Interface) OverCap() bool {
	return i.DataLimitBytes > 0 && i.UsedBytes >= i.DataLimitBytes
}

// InboundExpired reports whether the inbound's lifetime has ended by now. A nil
// ExpiresAt never expires.
func (i *Interface) InboundExpired(now time.Time) bool {
	return i.ExpiresAt != nil && !i.ExpiresAt.After(now)
}

// StealthTransport is the stealth transport in front of this tunnel and its
// port, or none. Only a standard WireGuard tunnel has one: AmneziaWG's
// datagrams have other types and sizes, which no gateway reads.
func (i *Interface) StealthTransport() (name string, port int) {
	t := i.Stealth.V
	if i.Protocol != ProtocolWireGuard || i.Mode == ModeAmnezia || TransportNetwork(t.Transport) == "" || t.Port == 0 {
		return "", 0
	}
	return t.Transport, t.Port
}

// WireGuardTransport is the transport a WireGuard tunnel is set to, as its
// form shows it: plain UDP unless a stealth one is in front of it.
func (i *Interface) WireGuardTransport() string {
	if name, _ := i.StealthTransport(); name != "" {
		return name
	}
	return TransportUDP
}

// StealthUDP is the port veil takes for this tunnel, or zero.
func (i *Interface) StealthUDP() int {
	if name, port := i.StealthTransport(); name == TransportVeil {
		return port
	}
	return 0
}

// StealthTLS is the port anchor takes for this tunnel, or zero.
func (i *Interface) StealthTLS() int {
	if name, port := i.StealthTransport(); name == TransportAnchor {
		return port
	}
	return 0
}

// StealthWS is the port drift takes for this tunnel, or zero.
func (i *Interface) StealthWS() int {
	if name, port := i.StealthTransport(); name == TransportDrift {
		return port
	}
	return 0
}

// StealthPoll is the port relay takes for this tunnel, or zero.
func (i *Interface) StealthPoll() int {
	if name, port := i.StealthTransport(); name == TransportRelay {
		return port
	}
	return 0
}

// StealthShape is the port mold takes for this tunnel, or zero.
func (i *Interface) StealthShape() int {
	if name, port := i.StealthTransport(); name == TransportMold {
		return port
	}
	return 0
}

// StealthPlain is the port bare takes for this tunnel, or zero.
func (i *Interface) StealthPlain() int {
	if name, port := i.StealthTransport(); name == TransportBare {
		return port
	}
	return 0
}

// StealthFakeTLS is the port mirror takes for this tunnel, or zero.
func (i *Interface) StealthFakeTLS() int {
	if name, port := i.StealthTransport(); name == TransportMirror {
		return port
	}
	return 0
}

// StealthOpen says whether this tunnel's stealth transport is reached from
// outside the machine, so its port is let through the firewall: veil
// always, drift, relay and bare only when a front elsewhere is
// trusted to reach them. anchor is the server itself, always reached from
// outside.
func (i *Interface) StealthOpen() bool {
	switch name, _ := i.StealthTransport(); name {
	case TransportVeil, TransportAnchor, TransportMirror:
		return true
	case TransportDrift, TransportRelay, TransportMold, TransportBare:
		return strings.TrimSpace(i.Stealth.V.Proxies) != ""
	}
	return false
}

// Client is the unit that gets sold. Quota, expiry and the device limit
// live here and apply to the sum of the client's accounts, so a customer
// who buys "50 GB across 3 devices" is one row here and three in accounts.
type Client struct {
	ID       uint     `gorm:"primaryKey" json:"id"`
	Name     string   `gorm:"size:128;not null;index" json:"name"`
	Note     string   `gorm:"size:512" json:"note"`
	Protocol Protocol `gorm:"size:16;not null;index" json:"protocol"`

	// OwnerID is the operator this customer belongs to, and zero is the
	// owner's own.
	//
	// It is the whole of the separation between resellers: every read and
	// every write a reseller makes is narrowed to their own id before it
	// reaches the database, so a customer of theirs cannot be listed,
	// fetched, changed or deleted by anyone else selling on this panel.
	// Zero rather than a foreign key to the owner's row so that an existing
	// panel's customers are the owner's the moment the column appears,
	// without a backfill that has to guess.
	OwnerID uint `gorm:"index;not null;default:0" json:"ownerId"`

	// AdminID is the admin at the top of this customer's ownership chain, or
	// zero when there is none.
	//
	// OwnerID is who created the customer -- an admin, or a reseller; AdminID
	// is the admin above that reseller, or the admin themselves when they
	// created the customer directly. Keeping both lets the owner's panel show
	// a customer's parent admin and assigned reseller at once, and lets an
	// admin's whole tree be narrowed by this one column. Zero for the owner's
	// own customers and for a reseller the owner created directly, which is
	// every customer on a panel from before admins existed.
	AdminID uint `gorm:"index;not null;default:0" json:"adminId"`

	// OriginID is this customer's id on the panel that owns them.
	//
	// Only set on a node. A node is handed the peers it must serve and nothing
	// about the plan behind them: no allowance, no expiry, not even the
	// customer's name — the row here is called after the id so that a node,
	// which may be rented from somebody else, never learns who the customers
	// are. Usage is reported back against this id.
	OriginID uint `gorm:"index;not null;default:0" json:"originId,omitempty"`

	// Group is a free-text label, not a foreign key. A group has no identity of
	// its own: the groups page is a GROUP BY over this column, so creating one
	// is typing a name and deleting one is clearing it from its members.
	//
	// A customer can be in several groups -- a reseller's and a region's,
	// say -- kept in ClientGroup rows. Group here is the first of them,
	// kept for anything that still reads one label; Groups is the list.
	Group  string   `gorm:"size:64;index" json:"group"`
	Groups []string `gorm:"-" json:"groups"`
	// TelegramID is the customer's Telegram account, for the bot to answer
	// them about their own plan. Zero is nobody.
	TelegramID int64 `gorm:"index" json:"telegramId"`
	// BaleID is the same for Bale, the Iranian messenger whose bot answers
	// beside Telegram's.
	BaleID int64 `gorm:"index" json:"baleId"`

	// QuotaBytes of 0 means unlimited.
	QuotaBytes uint64 `gorm:"not null;default:0" json:"quotaBytes"`
	UsedBytes  uint64 `gorm:"not null;default:0" json:"usedBytes"`
	// UpBytes and DownBytes split the total by direction, from the customer's
	// point of view. The quota is enforced on UsedBytes, not on either one.
	//
	// What a report did not split -- a node of an older release tells the
	// total alone -- is written as received, so the two add up to UsedBytes.
	// A customer counted before there were two counters may still have less
	// in them than in UsedBytes; what they are shown is UpDown.
	UpBytes   uint64     `gorm:"not null;default:0" json:"upBytes"`
	DownBytes uint64     `gorm:"not null;default:0" json:"downBytes"`
	ExpiresAt *time.Time `gorm:"index" json:"expiresAt"`

	// A plan that starts when the customer first connects rather than when it
	// was sold. A reseller who hands out ten configs on Monday should not have
	// them all expiring on the same Wednesday whether or not anyone used them.
	//
	// StartOnFirstUse with a duration and ExpiresAt nil means the clock has
	// not started. ActivatedAt records when it did. The duration is
	// DurationDays and DurationHours together: hours past the whole days, so
	// time added by the hour to a plan still waiting is kept to the hour.
	StartOnFirstUse bool       `gorm:"not null;default:false" json:"startOnFirstUse"`
	DurationDays    int        `gorm:"not null;default:0" json:"durationDays"`
	DurationHours   int        `gorm:"not null;default:0" json:"durationHours"`
	ActivatedAt     *time.Time `json:"activatedAt"`

	// DeviceLimit is how many connections the customer may have at once: the
	// number of credentials issued (one per device file) is capped by it,
	// and a credential used from more places than that at the same time is
	// what the sharing report and OnlineNow show.
	DeviceLimit int `gorm:"not null;default:1" json:"deviceLimit"`

	// OnlineNow is how many distinct public addresses the customer's
	// credentials are connected from right now -- the connections in use,
	// against DeviceLimit. Filled by the list, not stored.
	OnlineNow int `gorm:"-" json:"onlineNow"`

	// Speed is what the customer is moving right now, in bytes a second each
	// way; null while they move nothing. Worked out, never stored. Always
	// sent, null included: the page refreshes its rows by copying the fields
	// that arrive, and a speed left out kept the last one on screen.
	Speed *Speed `gorm:"-" json:"speed"`

	// OwnerPaused says why this customer is off although their own plan is
	// not: the reseller who sold it has been switched off, their term has
	// ended, or their traffic is used up. One of the Pause* values, or empty.
	// Filled on the way out, not stored -- the pause is the reseller's, and
	// writing it onto the customers is exactly what keeps it reversible.
	OwnerPaused string `gorm:"-" json:"ownerPaused,omitempty"`
	// PausedBy is who above the customer is paused -- "admin" or "reseller"
	// -- when OwnerPaused is set: the panel labels the customer "paused by
	// admin/reseller" rather than as used up or switched off.
	PausedBy string `gorm:"-" json:"pausedBy,omitempty"`

	// RateBitsPerSec of 0 means unmetered. Applied via tc by the enforcer.
	RateBitsPerSec uint64 `gorm:"not null;default:0" json:"rateBitsPerSec"`

	ResetCycle  ResetCycle `gorm:"size:16;not null;default:none" json:"resetCycle"`
	LastResetAt *time.Time `json:"lastResetAt"`

	Status ClientStatus `gorm:"size:16;not null;index;default:active" json:"status"`

	// SubToken is the secret in a customer's subscription link -- the
	// subscription id an operator sees and may set. Whoever holds it gets
	// the configuration; it goes to the administrator's own API and nowhere
	// else, and never to a node.
	SubToken string `gorm:"size:64;index" json:"subId,omitempty"`

	Accounts []Account `gorm:"foreignKey:ClientID;constraint:OnDelete:CASCADE" json:"accounts,omitempty"`

	// UserSubs are the links each user of the plan has of their own. They go
	// with the customer: a link left behind could name a row id SQLite hands
	// to the next customer made.
	UserSubs []UserSub `gorm:"foreignKey:ClientID;constraint:OnDelete:CASCADE" json:"-"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// QuotaExceeded reports whether usage has reached the quota. An unlimited
// client never exceeds.
func (s *Client) QuotaExceeded() bool {
	return s.QuotaBytes > 0 && s.UsedBytes >= s.QuotaBytes
}

// Expired reports whether the client is past its expiry at the given
// instant. A client with no expiry never expires.
func (s *Client) Expired(now time.Time) bool {
	return s.ExpiresAt != nil && !s.ExpiresAt.After(now)
}

// RemainingBytes returns how much quota is left, or 0 for unlimited.
func (s *Client) RemainingBytes() uint64 {
	if s.QuotaBytes == 0 || s.UsedBytes >= s.QuotaBytes {
		return 0
	}
	return s.QuotaBytes - s.UsedBytes
}

// Account is one device. In WireGuard it maps to a peer and carries a key pair;
// in OpenVPN it maps to a credential.
//
// One device per account is not a convention but a constraint: two devices
// sharing a WireGuard key make the server rewrite the peer's endpoint on every
// handshake, and both connections thrash.
type Account struct {
	ID          uint `gorm:"primaryKey" json:"id"`
	ClientID    uint `gorm:"index;not null" json:"clientId"`
	InterfaceID uint `gorm:"index;not null;uniqueIndex:idx_iface_ip" json:"interfaceId"`
	NodeID      uint `gorm:"index;not null;default:1" json:"nodeId"`

	DeviceName string `gorm:"size:64;not null" json:"deviceName"`
	IP         string `gorm:"size:45;not null;uniqueIndex:idx_iface_ip" json:"ip"`

	// IKEv2 certificate: the device's own, signed by its tunnel's
	// authority, for the ways that sign in by certificate. Handed to the
	// customer in a file only they can open (PKCS#12, under their password).
	CertPEM    string `gorm:"type:text" json:"-"`
	CertKeyPEM string `gorm:"type:text" json:"-"`

	// WireGuard credentials.
	PrivateKey   string `gorm:"size:64" json:"-"`
	PublicKey    string `gorm:"size:64;index" json:"publicKey,omitempty"`
	PresharedKey string `gorm:"size:64" json:"-"`
	// StealthSecret is the device's transport secret, base64: what lets its
	// packets past a stealth transport. Drawn apart from its WireGuard keys,
	// so a leak of one says nothing of the other.
	StealthSecret string `gorm:"size:64" json:"-"`

	// OpenVPN credentials.
	//
	// Secret is stored recoverably, not hashed. A reseller has to be able to
	// re-read a customer their password months later, which a one-way hash
	// makes impossible; the operator's own login uses bcrypt, where re-display
	// is never needed. The consequence is that the database file holds live
	// credentials and must be protected accordingly.
	Username string `gorm:"size:64;index" json:"username,omitempty"`
	Secret   string `gorm:"size:128" json:"-"`
	// Password is Secret, shown: filled only when one customer is read
	// for the operator's own dialog, so the password each user logs in
	// with can be read off the form and changed there. Never stored, and
	// absent from lists.
	Password string `gorm:"-" json:"password,omitempty"`
	// Online is whether this file is connected right now, by the same
	// reading the list's online count is: filled for one customer, not
	// stored.
	Online bool `gorm:"-" json:"online"`

	Enabled bool `gorm:"not null;default:true" json:"enabled"`

	// UpBytes and DownBytes are what this one file has carried on its own
	// tunnel, read from the tunnel's own counters, so a tunnel's traffic is
	// the sum of its files and not of the customers on it: a customer on
	// WireGuard and OpenVPN both spends one allowance, but each tunnel is
	// charged only with what crossed it.
	UpBytes   uint64 `gorm:"not null;default:0" json:"upBytes"`
	DownBytes uint64 `gorm:"not null;default:0" json:"downBytes"`

	// On a 3x-ui node: the link that panel makes for this client, and the
	// counters it last reported for it. Its counters only grow, so what a
	// client spent since the last read is the difference; a smaller number
	// is a counter reset there, and all of it is new.
	XUILink string `gorm:"type:text;column:xui_link" json:"-"`
	XUIUp   uint64 `gorm:"column:xui_up;not null;default:0" json:"-"`
	XUIDown uint64 `gorm:"column:xui_down;not null;default:0" json:"-"`
	// XUIPlaced is that this panel made this file's client or user on that
	// panel itself. One found there under its name before then is not its:
	// after an older backup is restored, numbers used since are handed out
	// again, and a node that was out of reach still has the clients made
	// under them -- other customers', with their credentials and traffic.
	XUIPlaced bool `gorm:"column:xui_placed;not null;default:false" json:"-"`

	// Adopted is, for a user brought in from a 3x-ui or Pasarguard node, who
	// it is there: its email on 3x-ui, its username on Pasarguard. Such a
	// user is never made again or removed there -- its links and the
	// subscription its owner already gave it keep working -- only switched
	// on and off, its own limits cleared since the allowance is this panel's.
	// XUIOn is what this panel last left it: one found off that was left on
	// was switched off there by hand, which this panel then keeps.
	Adopted string `gorm:"size:128;index;column:adopted" json:"adopted,omitempty"`
	XUIOn   bool   `gorm:"column:xui_on;not null;default:true" json:"-"`

	// OriginID is this account's id on the panel that owns it.
	//
	// Only set on a node, where it is what usage is reported against: the
	// central panel asked for these peers and needs the answer keyed by names
	// it already has, not by ids this node happened to assign.
	OriginID uint `gorm:"index;not null;default:0" json:"originId,omitempty"`

	// Runtime state, written by the collector. LastEndpoint is what the
	// key-sharing detector watches: a peer whose public endpoint hops between
	// several addresses in a short window is being used on more than one device.
	LastHandshake *time.Time `json:"lastHandshake"`
	LastEndpoint  string     `gorm:"size:64" json:"lastEndpoint"`
	LastSeenAt    *time.Time `json:"lastSeenAt"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TrafficSample is one bucket of the usage time series. Buckets are rolled up
// as they age so the table does not grow without bound.
type TrafficSample struct {
	ID          uint        `gorm:"primaryKey" json:"id"`
	ClientID    uint        `gorm:"not null;index:idx_sub_bucket,priority:1" json:"clientId"`
	BucketTS    time.Time   `gorm:"not null;index:idx_sub_bucket,priority:2" json:"bucketTs"`
	Granularity Granularity `gorm:"size:8;not null;index" json:"granularity"`
	RX          uint64      `gorm:"not null;default:0" json:"rx"`
	TX          uint64      `gorm:"not null;default:0" json:"tx"`
}

// IPLease records which account held a tunnel address over a time window.
//
// This is not analytics. When the host forwards an abuse complaint naming a
// timestamp, this table is the only way to answer which customer was behind the
// address; without it the complaint cannot be answered at all.
type IPLease struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	AccountID      uint       `gorm:"index" json:"accountId"`
	ClientID       uint       `gorm:"index" json:"clientId"`
	IP             string     `gorm:"size:45;not null;index" json:"ip"`
	PublicEndpoint string     `gorm:"size:64" json:"publicEndpoint"`
	FromTS         time.Time  `gorm:"not null;index" json:"fromTs"`
	ToTS           *time.Time `json:"toTs"`
}

// Admin is a panel operator. Customers never get an account here; configs are
// handed to them out of band.
//
// An operator is also the unit resale is sold in. A reseller signs in here
// with their own username and password, sees the customers they created and
// nobody else's, and is held to the ceiling on this row. Which is why the
// plan fields sit on the operator rather than in a table beside it: there is
// no reseller without a login, and a login with no plan is simply one with
// no ceiling.
type Admin struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Username     string     `gorm:"size:64;uniqueIndex;not null" json:"username"`
	PasswordHash string     `gorm:"size:255;not null" json:"-"`
	TOTPSecret   string     `gorm:"size:64" json:"-"`
	Locale       string     `gorm:"size:8;not null;default:en" json:"locale"`
	LastLoginAt  *time.Time `json:"lastLoginAt"`
	LastLoginIP  string     `gorm:"size:45" json:"lastLoginIp"`

	// Role is how much of the panel this operator reaches. Defaulted to
	// owner so that the single administrator every existing panel has keeps
	// everything they had when this column appears under them.
	Role AdminRole `gorm:"size:16;not null;default:owner;index" json:"role"`

	// ParentAdminID is the admin a reseller was created under, or zero when
	// they are directly the owner's.
	//
	// It is the middle link in Owner -> Admin -> Reseller: a reseller's
	// customers and allowance deduct from this admin's pool, and switching
	// the admin off switches the reseller off with them. Zero for the owner,
	// for an admin, and for a reseller the owner created directly -- so the
	// panels that existed before admins keep their resellers directly under
	// the owner without a backfill.
	ParentAdminID uint `gorm:"index;not null;default:0" json:"parentAdminId"`

	// CanViewAllInterfaces lets an admin place customers on every tunnel
	// rather than only the ones assigned to them. Default false: an admin is
	// held to their assigned interfaces exactly as a reseller is, and the
	// backend refuses an unassigned interface whatever the form sends.
	CanViewAllInterfaces bool `gorm:"not null;default:false" json:"canViewAllInterfaces"`

	// CanViewAllClients lets an admin read every customer on the panel.
	// Default false: an admin sees only their own customers and those of the
	// resellers they created, and never another admin's. Ignored for the
	// owner, who sees everyone regardless, and for a reseller, who never does.
	CanViewAllClients bool `gorm:"not null;default:false" json:"canViewAllClients"`

	Note string `gorm:"size:256" json:"note"`

	// Enabled is the owner's switch over a reseller.
	//
	// Turning it off stops every customer the reseller holds, at once and
	// without touching their rows: what each customer's own switch says is
	// left exactly as it was, so turning the reseller back on restores the
	// service the customers had rather than reviving ones that were
	// deliberately stopped. Nothing here is written to clients, which is
	// what makes that true.
	Enabled bool `gorm:"not null;default:true;index" json:"enabled"`

	// The ceiling, for a reseller. Zero is no limit in each case.
	//
	// QuotaBytes is measured in what the reseller's customers have actually
	// carried, not in what was promised to them: a reseller who sells ten
	// unlimited plans that nobody uses has spent nothing. UsedBytes is that
	// sum, kept here rather than computed, because the page that shows it
	// and the sweep that enforces it both read it on every pass and a
	// hundred thousand customers make that a table scan each time.
	ClientLimit int        `gorm:"not null;default:0" json:"clientLimit"`
	QuotaBytes  uint64     `gorm:"not null;default:0" json:"quotaBytes"`
	UsedBytes   uint64     `gorm:"not null;default:0" json:"usedBytes"`
	ExpiresAt   *time.Time `gorm:"index" json:"expiresAt"`

	// DurationDays is a term on hold: how long the reseller has, counted
	// from the first time they sign in rather than from today. While it is
	// set ExpiresAt is empty; the first sign-in writes the date and clears
	// this. A reseller sold "thirty days" on Friday who first signs in on
	// Monday gets thirty days, not twenty-seven.
	DurationDays int `gorm:"not null;default:0" json:"durationDays"`

	// The rules of a sale: what one change to a customer may give, when this
	// operator makes it. SaleMaxDays is the longest term one sale adds, and
	// SaleMaxBytes the most traffic; zero is no rule. With either set, a
	// customer they make or extend must have an end, or a traffic limit, and
	// one no larger than the rule: an operator cannot sell a plan with no
	// end on a single unit and run it as many customers by hand.
	SaleMaxDays  int    `gorm:"not null;default:0" json:"saleMaxDays"`
	SaleMaxBytes uint64 `gorm:"not null;default:0" json:"saleMaxBytes"`
	// RekeyFree lets this operator give a customer new credentials -- their
	// link, a user's link, their keys, their passwords -- without spending
	// units. False by default: on consumable users, handing a customer's
	// plan to someone new by changing how they sign in is a new sale, and
	// costs the users it changed. Seats held at once (open) never pay it.
	RekeyFree bool `gorm:"not null;default:false" json:"rekeyFree"`

	// GroupName is the label every customer this operator creates is put
	// in, and which they are never shown.
	//
	// The reseller has their own groups and arranges them as they like; this
	// one is the owner's, so that filtering the customer list by it answers
	// "whose customers are these" without the reseller being able to
	// rename it, delete it, or take a customer out of it. Empty for the
	// owner and for an administrator, who sell nothing of their own.
	GroupName string `gorm:"size:64" json:"groupName"`

	// InterfaceIDs is which tunnels this reseller may put a customer on.
	// Not stored here -- AdminInterface holds the rows -- and always filled
	// on the way out, because the form that edits an operator needs it.
	//
	// Empty means none, not all: a reseller who has not been given a tunnel
	// cannot sell one. The owner and an administrator ignore it.
	InterfaceIDs []uint `gorm:"-" json:"interfaceIds"`

	// Clients is how many customers this operator holds, and Users how many
	// users they have sold -- each customer counted for the users their plan
	// is for -- which is what ClientLimit is measured against. Both filled by
	// the list.
	Clients int64 `gorm:"-" json:"clients"`
	Users   int64 `gorm:"-" json:"users"`

	// MenuIDs is the pages this admin may reach, from AdminMenuPermission.
	// Not stored here -- the rows are -- and filled on the way out, for the
	// form that grants them and the menu the admin is shown. Only an admin
	// has any; empty for the owner, who reaches everything, and a reseller,
	// whose menu is fixed.
	MenuIDs []string `gorm:"-" json:"menuIds"`
	// Capacity is this operator's users and tokens, for their card on the
	// operators page and for the form that edits them. Nil for the owner,
	// who has no ceiling.
	Capacity *OperatorCapacity `gorm:"-" json:"capacity,omitempty"`

	// SessionEpoch is what makes a session endable.
	//
	// A signed token is valid until it expires, and nothing an operator can do
	// changes that — so discovering a break-in, changing the password and
	// finding the intruder still working for the rest of the day was the state
	// of things. Every token carries the epoch it was issued under; raising it
	// makes every one of them stop at once.
	SessionEpoch int       `gorm:"not null;default:1" json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// QuotaExceeded reports whether the reseller's customers have between them
// carried the allowance the owner sold them.
func (a *Admin) QuotaExceeded() bool {
	return a.Role.Capped() && a.QuotaBytes > 0 && a.UsedBytes >= a.QuotaBytes
}

// Expired reports whether the reseller's own term is up.
func (a *Admin) Expired(now time.Time) bool {
	return a.Role.Capped() && a.ExpiresAt != nil && !a.ExpiresAt.After(now)
}

// RemainingBytes is how much of a capped operator's allowance is left, or 0
// for an operator with no limit. It is what an admin has left to hand down:
// a reseller the admin creates may not be given more than this.
func (a *Admin) RemainingBytes() uint64 {
	if a.QuotaBytes == 0 || a.UsedBytes >= a.QuotaBytes {
		return 0
	}
	return a.QuotaBytes - a.UsedBytes
}

// Suspended reports whether this operator's customers should be off right
// now: the owner switched them off, their term ended, or their allowance is
// gone.
//
// Computed, never stored. A stored copy would have to be written back onto
// every customer to take effect, and writing a customer's own switch is
// exactly what must not happen -- a customer stopped by hand before the
// reseller was suspended has to stay stopped after they are restored.
func (a *Admin) Suspended(now time.Time) bool {
	return a.PauseReason(now) != ""
}

// Why an operator's customers are off, in the order they are checked: the
// owner's decision first, then the date, then the traffic.
const (
	PauseSwitchedOff = "switchedOff"
	PauseTermEnded   = "termEnded"
	PauseTrafficUsed = "trafficUsed"
	// PauseByAdmin is a reseller whose own standing is good but whose admin
	// is paused: the whole tree under a paused admin stops with them.
	PauseByAdmin = "byAdmin"
)

// PauseMessage is what a paused operator is told, for each reason: the
// refusal on every change they try, and -- for PauseSwitchedOff -- the answer
// at sign-in. Kept beside the reasons so the rule and its wording are one
// table, not three copies that can drift apart.
func PauseMessage(reason string) string {
	switch reason {
	case PauseSwitchedOff:
		return "your account has been switched off"
	case PauseTermEnded:
		return "your account's term has ended"
	case PauseTrafficUsed:
		return "your data allowance is used up"
	case PauseByAdmin:
		return "your admin's account is paused"
	}
	return ""
}

// PauseReason is why this operator's customers are off right now, or empty
// when they are not. The owner is never paused.
func (a *Admin) PauseReason(now time.Time) string {
	switch {
	case a.Role == RoleOwner:
		return ""
	case !a.Enabled:
		return PauseSwitchedOff
	case a.Expired(now):
		return PauseTermEnded
	case a.QuotaExceeded():
		return PauseTrafficUsed
	}
	return ""
}

// AdminInterface is one tunnel a reseller is allowed to sell.
//
// A row rather than a list on the operator: the set is read as a join when
// a customer is created and as a list when the form is opened, and a
// tunnel being deleted should take its permissions with it rather than
// leaving ids behind that no longer resolve.
type AdminInterface struct {
	AdminID     uint `gorm:"primaryKey;autoIncrement:false" json:"adminId"`
	InterfaceID uint `gorm:"primaryKey;autoIncrement:false" json:"interfaceId"`
}

// AdminMenuPermission is one menu an admin has been allowed to reach.
//
// A row rather than a list on the operator, like AdminInterface: the set is
// read as a join when the admin's menu is drawn and checked when one of the
// pages behind it is hit, and a menu the panel stops having should take its
// grants with it rather than leaving names behind that no longer resolve.
//
// Only an admin ever has rows here. The owner reaches everything; a reseller
// has a fixed menu of their own. And the owner's blacklist -- settings,
// routing, the engine, and the admins page itself -- is never written here
// and never offered in the checklist, so no admin can be granted it even by
// a payload that names it.
type AdminMenuPermission struct {
	AdminID uint   `gorm:"primaryKey;autoIncrement:false" json:"adminId"`
	Menu    string `gorm:"size:32;primaryKey" json:"menu"`
}

// Setting is a key/value row for panel configuration that an operator can
// change at runtime, as opposed to boot-time environment configuration.
type Setting struct {
	Key       string    `gorm:"size:64;primaryKey" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Group is a named bucket of customers.
//
// The membership itself still lives on the client, as a name, so a rename is one
// statement and nothing can point at a group that is gone. What this row adds is
// existence: a group can be created before it has anybody in it, and survives its
// last member leaving. Without it "create a group" is not an action an operator
// can take — they can only type a name onto a customer and hope.
type Group struct {
	ID uint `gorm:"primaryKey" json:"id"`

	// OwnerID is the operator whose group this is; zero is the owner's own.
	//
	// The name is unique per operator rather than across the panel. Two
	// resellers who both call a group "trial" are naming their own things,
	// and a panel that refused the second would be leaking the first one's
	// arrangements through an error message.
	OwnerID uint   `gorm:"not null;default:0;uniqueIndex:idx_groups_owner_name" json:"ownerId"`
	Name    string `gorm:"size:64;not null;uniqueIndex:idx_groups_owner_name" json:"name"`
	Note    string `gorm:"size:256" json:"note"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// UserSub is one user's own subscription link inside a customer's plan.
//
// A plan for several is one customer with several users, and a user is a
// file name: "user-2" is that user's file on every tunnel the plan reaches.
// The customer's own link, Client.SubToken, carries every user's files and
// is untouched by these. A user's link carries that user's files alone, so
// one of them can be given out, or taken back, without the others.
//
// The name is stored and not a position or the files: a user whose file is
// reissued, or who gains a tunnel, keeps their link, and one removed from
// the plan does not pass theirs to the user after them. Device is the name
// lower-cased, the way the panel compares file names.
type UserSub struct {
	ID       uint   `gorm:"primaryKey" json:"-"`
	ClientID uint   `gorm:"not null;uniqueIndex:idx_user_sub_device" json:"clientId"`
	Device   string `gorm:"size:64;not null;uniqueIndex:idx_user_sub_device" json:"device"`
	Token    string `gorm:"size:64;not null;uniqueIndex" json:"-"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ClientGroup is one customer's membership of one group. A customer in
// three groups has three rows; a group with nobody in it has none, and
// lives on as a Group row.
type ClientGroup struct {
	ClientID uint   `gorm:"primaryKey;autoIncrement:false" json:"clientId"`
	Name     string `gorm:"primaryKey;size:64" json:"name"`
}

// AccountEndpoint is one public address an account has connected from.
//
// A credential is sold to one person. Two people using it at once show up as
// two public addresses active in the same short window — which is the only
// signal available, because the tunnel itself cannot tell two devices apart once
// they hold the same key. Keeping the addresses rather than a bare count is what
// lets an operator judge a real case from a phone moving between wifi and
// mobile data.
type AccountEndpoint struct {
	AccountID uint   `gorm:"primaryKey;autoIncrement:false" json:"accountId"`
	Addr      string `gorm:"size:64;primaryKey" json:"addr"`

	FirstSeen time.Time `json:"firstSeen"`
	LastSeen  time.Time `gorm:"index" json:"lastSeen"`
	Hits      uint64    `gorm:"not null;default:1" json:"hits"`
}

// SharingEvent is one time a device was used from several places at once,
// or held off for going over its plan's connections: the record of it, kept
// after the live report has moved on and after the customer is deleted.
//
// The customer's and device's names are copied in, not looked up, for that
// reason: a record that said "account 412" once the customer was gone would
// say nothing.
type SharingEvent struct {
	ID uint `gorm:"primaryKey" json:"id"`
	// Kind is SharingShared or SharingHeld.
	Kind      string `gorm:"size:16;not null;index;uniqueIndex:idx_sharing_event" json:"kind"`
	AccountID uint   `gorm:"index;not null;default:0" json:"accountId"`
	ClientID  uint   `gorm:"index;not null;default:0" json:"clientId"`
	// OwnerID is the operator whose customer this was when it was recorded,
	// as clients.owner_id: zero is the owner's own. Kept here because the
	// record outlives the customer, and a reseller or an admin is shown the
	// record of their own customers, deleted ones included, and nobody
	// else's. Not sent: the owner's page reads the record as before.
	OwnerID uint `gorm:"index;not null;default:0" json:"-"`
	// The names as they were, which is what identifies a record from the
	// log too, where there are no ids.
	ClientName string `gorm:"size:128;not null;uniqueIndex:idx_sharing_event" json:"clientName"`
	DeviceName string `gorm:"size:64;not null;uniqueIndex:idx_sharing_event" json:"deviceName"`
	// Addrs are the public addresses, comma-separated.
	Addrs string `gorm:"type:text" json:"addrs"`
	// Limit is the plan's connections when the device was held off, and
	// Place where the hold was carried out: "here", or "node N".
	Limit int    `gorm:"column:plan_limit;not null;default:0" json:"limit"`
	Place string `gorm:"size:32" json:"place"`
	// Source is SharingLive, or SharingFromLog for what was read back from
	// the server's log of the time before this was kept.
	Source    string    `gorm:"size:16;not null" json:"source"`
	StartedAt time.Time `gorm:"not null;index;uniqueIndex:idx_sharing_event" json:"startedAt"`
	LastSeen  time.Time `gorm:"not null;index" json:"lastSeen"`

	// Deleted says the customer is gone since: filled when the record is
	// read, never stored.
	Deleted bool `gorm:"-" json:"deleted"`
}

// What a SharingEvent is, and where it came from.
const (
	SharingShared  = "shared" // seen from several places at once
	SharingHeld    = "held"   // held off: over the plan's connections
	SharingLive    = "live"
	SharingFromLog = "log"
)

// AllModels is the migration set, in dependency order.
func AllModels() []any {
	return []any{
		&Node{},
		&Interface{},
		&Client{},
		&Account{},
		&UserSub{},
		&TrafficSample{},
		&IPLease{},
		&Admin{},
		&AdminInterface{},
		&AdminMenuPermission{},
		&APIToken{},
		&Group{},
		&ClientGroup{},
		&AccountEndpoint{},
		&SharingEvent{},
		&OperatorToken{},
		&OperatorAction{},
		&CapacityAccount{},
		&CapacityEntry{},
		&Outbound{},
		&OutboundSub{},
		&Balancer{},
		&RoutingRule{},
		&Host{},
		&Setting{},
	}
}

// Waiting reports whether the customer's plan starts on first connection and
// has not started: a duration, and no date yet.
func (c Client) Waiting() bool {
	return c.StartOnFirstUse && c.ExpiresAt == nil && c.ActivatedAt == nil &&
		(c.DurationDays > 0 || c.DurationHours > 0)
}

// Duration is how long a waiting plan runs once it starts.
func (c Client) Duration() time.Duration {
	return time.Duration(c.DurationDays)*24*time.Hour + time.Duration(c.DurationHours)*time.Hour
}

// UpDown is the customer's usage by direction as they are shown it -- their
// app adds upload and download up (subscription-userinfo) -- so that the two
// make what they were charged, whatever was recorded of each.
func (c Client) UpDown() (up, down uint64) {
	return Directions(c.UsedBytes, c.UpBytes, c.DownBytes)
}

// Directions splits bytes spent into sent and received so that the two add
// up to them, always. A share whose direction was not told goes to received,
// which is what most of a customer's traffic is; the total is the same
// either way, and it is the total the allowance is spent by.
func Directions(total, up, down uint64) (uint64, uint64) {
	if up+down == total {
		return up, down
	}
	if up >= total {
		return total, 0
	}
	return up, total - up
}

// Speed is bytes a second, up from the customer and down to them.
type Speed struct {
	Up   uint64 `json:"up"`
	Down uint64 `json:"down"`
}
