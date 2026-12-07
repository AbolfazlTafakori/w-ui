package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSONField stores a Go value as a JSON text column. It is used for grouped
// settings that are always read and written as a unit, so they do not earn
// their own columns.
type JSONField[T any] struct {
	V T
}

// JSON wraps a value for storage.
func JSON[T any](v T) JSONField[T] { return JSONField[T]{V: v} }

// Value implements driver.Valuer.
func (j JSONField[T]) Value() (driver.Value, error) {
	b, err := json.Marshal(j.V)
	if err != nil {
		return nil, fmt.Errorf("encode json column: %w", err)
	}
	return string(b), nil
}

// Scan implements sql.Scanner.
func (j *JSONField[T]) Scan(src any) error {
	var zero T
	if src == nil {
		j.V = zero
		return nil
	}

	var raw []byte
	switch s := src.(type) {
	case []byte:
		raw = s
	case string:
		raw = []byte(s)
	default:
		return fmt.Errorf("decode json column: unsupported source type %T", src)
	}

	if len(raw) == 0 {
		j.V = zero
		return nil
	}
	if err := json.Unmarshal(raw, &j.V); err != nil {
		return fmt.Errorf("decode json column: %w", err)
	}
	return nil
}

// GormDataType tells GORM which column type to create.
func (JSONField[T]) GormDataType() string { return "text" }

// MarshalJSON keeps the wrapper invisible in API responses.
func (j JSONField[T]) MarshalJSON() ([]byte, error) { return json.Marshal(j.V) }

// UnmarshalJSON keeps the wrapper invisible in API requests.
func (j *JSONField[T]) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, &j.V) }

// AWGParams holds the AmneziaWG obfuscation profile.
//
// These belong to the interface, never to an individual account. S1-S4 and
// HeaderProtectionKey must be byte-identical on the server and every client, so
// storing them per-account would mean the first edit silently disconnects every
// customer at once.
//
// Jc/Jmin/Jmax and I1-I5 are chosen by whoever sends and ignored by the
// receiver, so they may differ per client; they live here anyway because the
// panel generates them once per interface.
type AWGParams struct {
	Jc   int `json:"jc"`   // junk packet count, 3-6
	Jmin int `json:"jmin"` // min junk size, 40-89
	Jmax int `json:"jmax"` // max junk size, Jmin+50..250

	S1 int `json:"s1"` // init message padding      — must match
	S2 int `json:"s2"` // response message padding  — must match
	S3 int `json:"s3"` // cookie message padding    — must match
	S4 int `json:"s4"` // data message padding      — must match

	H1 uint32 `json:"h1"` // init message identifier
	H2 uint32 `json:"h2"` // response identifier
	H3 uint32 `json:"h3"` // cookie identifier
	H4 uint32 `json:"h4"` // data identifier

	// H1Max-H4Max make each identifier a range (AmneziaWG 2.0): every packet
	// carries a value drawn from H..HMax rather than one fixed number, so no
	// single value marks the protocol. Zero, or no more than H, is the single
	// value H -- what every profile before ranges was, and what a panel that
	// predates them reads.
	H1Max uint32 `json:"h1Max,omitempty"`
	H2Max uint32 `json:"h2Max,omitempty"`
	H3Max uint32 `json:"h3Max,omitempty"`
	H4Max uint32 `json:"h4Max,omitempty"`

	// AmneziaWG 3.0+. HeaderProtectionKey requires S1-S4 >= 12 because the
	// ChaCha20 nonce is drawn from the first 12 bytes of the S padding.
	HeaderProtectionKey string `json:"headerProtectionKey,omitempty"`

	// I1-I5 are packets sent before each handshake to look like another
	// protocol (AmneziaWG 1.5): a chain of tags, <b 0x..> bytes, <r N>
	// random bytes, <rc N> random letters, <rd N> random digits, <t> the
	// time. Only the sender uses them.
	I1 string `json:"i1,omitempty"`
	I2 string `json:"i2,omitempty"`
	I3 string `json:"i3,omitempty"`
	I4 string `json:"i4,omitempty"`
	I5 string `json:"i5,omitempty"`
}

// HeaderRange is identifier n (1-4) as a range: lo-hi, or lo alone.
func (p AWGParams) HeaderRange(n int) (lo, hi uint32) {
	switch n {
	case 1:
		lo, hi = p.H1, p.H1Max
	case 2:
		lo, hi = p.H2, p.H2Max
	case 3:
		lo, hi = p.H3, p.H3Max
	case 4:
		lo, hi = p.H4, p.H4Max
	}
	if hi < lo {
		hi = lo
	}
	return lo, hi
}

// Specials are I1-I5 in order.
func (p AWGParams) Specials() [5]string { return [5]string{p.I1, p.I2, p.I3, p.I4, p.I5} }

// UsesAWG2 reports whether the profile needs AmneziaWG 1.5 or later on both
// ends: identifier ranges, or packets before the handshake.
func (p AWGParams) UsesAWG2() bool {
	for n := 1; n <= 4; n++ {
		if lo, hi := p.HeaderRange(n); hi > lo {
			return true
		}
	}
	for _, s := range p.Specials() {
		if s != "" {
			return true
		}
	}
	return false
}

// L2TPParams holds interface-scoped L2TP/IPsec settings.
//
// PSK is the IPsec pre-shared key every device on the tunnel types in beside
// its own username and password. It is the tunnel's, not a customer's: the
// clients built into Windows, macOS and iOS have no other way to start the
// IPsec half, so it is handed to everyone and shown on the panel, and taking
// a customer away is removing their credentials, not changing it.
type L2TPParams struct {
	PSK string `json:"psk"`
	// AllowPlain also accepts L2TP without IPsec, for routers whose L2TP
	// client has none. Off unless an operator turns it on: those sessions are
	// not encrypted.
	AllowPlain bool `json:"allowPlain"`
}

// IKEv2Params holds interface-scoped IKEv2/IPsec settings.
//
// A tunnel can let a device sign in four ways, each one a type in the VPN
// settings Android, iOS, macOS and Windows have built in; which ones it
// allows is the operator's choice. Every device has one identity for all of
// them -- its username -- and one address.
//
// The tunnel is its own certificate authority: it signs the server's
// certificate, which every way but PSK shows the device, and each device's
// own, for the two that sign in by certificate. The keys are stored here,
// like OpenVPN's, and taken out on the way out of the API (redactKeys).
type IKEv2Params struct {
	// MSCHAPv2 is a username and password (EAP-MSCHAPv2), PSK a key of the
	// device's own, RSA a certificate, EAPTLS a certificate inside EAP.
	MSCHAPv2 bool `json:"mschapv2"`
	PSK      bool `json:"psk"`
	RSA      bool `json:"rsa"`
	EAPTLS   bool `json:"eapTls"`

	CACert     string `json:"caCert,omitempty"`
	CAKey      string `json:"caKey,omitempty"`
	ServerCert string `json:"serverCert,omitempty"`
	ServerKey  string `json:"serverKey,omitempty"`
	// ServerNames are the names and addresses the server's certificate is
	// for: what devices dial. A device checking it (iOS, Windows) refuses a
	// certificate that does not name what it dialled.
	ServerNames []string `json:"serverNames,omitempty"`
}

// AnyMode reports whether the tunnel lets a device in at all.
func (p IKEv2Params) AnyMode() bool { return p.MSCHAPv2 || p.PSK || p.RSA || p.EAPTLS }

// ByCertificate reports whether a device may sign in with a certificate of
// its own, which then has to be issued to it.
func (p IKEv2Params) ByCertificate() bool { return p.RSA || p.EAPTLS }

// OpenConnectParams holds interface-scoped OpenConnect settings.
//
// The server's certificate is the tunnel's own, made by the panel, unless
// the panel has one of its own for the name devices dial (UsePanelCert):
// the Cisco client refuses a certificate no authority it knows has signed
// unless its "Block untrusted servers" switch is turned off, so a real one is
// the one that needs nothing from the customer. Key is taken out on the way
// out of the API (redactKeys).
type OpenConnectParams struct {
	// DTLS carries a signed-in device's traffic over UDP on the same port,
	// which is faster; off, everything goes over TLS on TCP.
	DTLS bool `json:"dtls"`
	// Camouflage answers like an ordinary web server unless the address has
	// "?CamouflageSecret" on it (ocserv 1.2 and later).
	Camouflage       bool   `json:"camouflage"`
	CamouflageSecret string `json:"camouflageSecret,omitempty"`
	// UsePanelCert puts the panel's own certificate on the tunnel when it
	// has one for the tunnel's address.
	UsePanelCert bool   `json:"usePanelCert"`
	Cert         string `json:"cert,omitempty"`
	Key          string `json:"key,omitempty"`
	// CertSource says whose certificate is on the tunnel now: "own" or
	// "panel".
	CertSource string `json:"certSource,omitempty"`
}

// StealthParams is a WireGuard tunnel's transport, when it is not plain UDP
// alone.
//
// Plain WireGuard stays on the tunnel's own port whatever is chosen, so the
// files stock apps hold keep working. A stealth transport is a second way to
// the same tunnel: a gateway on a port of its own that wraps every packet so
// that nothing of WireGuard shows (package stealthgw), for W-UI's own app.
// The zero value is plain UDP.
// WGAdvancedParams holds the WireGuard client-configuration values an operator
// may override on a tunnel, from an advanced section of its form. Each zero
// value means "the default", so a tunnel that sets none of them renders exactly
// as it did before this existed: a 25-second keepalive, the whole internet in
// AllowedIPs, and the client MTU inherited from the interface. Only a WireGuard
// tunnel (standard or AmneziaWG) has these.
type WGAdvancedParams struct {
	// Keepalive is PersistentKeepalive in seconds, written into each device's
	// [Peer]. Zero means the default of 25.
	Keepalive int `json:"keepalive,omitempty"`
	// AllowedIPs is the client-side [Peer] AllowedIPs: what a device routes
	// into the tunnel. Empty means the whole internet, "0.0.0.0/0, ::/0".
	AllowedIPs string `json:"allowedIps,omitempty"`
	// MTU is the client [Interface] MTU. Zero means the device inherits the
	// interface's own MTU, as it always did; set, it overrides it for clients
	// without touching the server interface.
	MTU int `json:"mtu,omitempty"`

	// PostUp and PostDown are shell run on the server when the panel brings the
	// interface up for the first time and when it tears it down, the way
	// wg-quick's own lines would -- for custom NAT, forwarding or routing an
	// operator keeps outside the panel. One command per line; "%i" stands for
	// the interface name. They run as the panel does (root), are the owner's
	// alone to set, and never reach a client's config. PostUp does not re-run
	// on a panel restart that finds the interface already up, so rules are not
	// stacked twice.
	PostUp   string `json:"postUp,omitempty"`
	PostDown string `json:"postDown,omitempty"`
}

type StealthParams struct {
	// Transport is the stealth transport, by its name: TransportVeil,
	// TransportAnchor, TransportDrift, TransportRelay or TransportBare.
	Transport string `json:"transport,omitempty"`
	// Port is where it listens.
	Port int `json:"port,omitempty"`

	// The rest is drift's, relay's and bare's: WebSocket, or on
	// relay POST requests, behind the operator's own web server or a CDN,
	// which hands the gateway plain HTTP on Port. In front of drift and
	// relay it ends TLS; bare has none.

	// Host is the front's name: what devices connect to, and on drift and
	// relay what TLS names.
	Host string `json:"host,omitempty"`
	// FrontPort is the front's port; 443 when zero, or 80 on bare.
	FrontPort int `json:"frontPort,omitempty"`
	// Path is the transport's path on the front.
	Path string `json:"path,omitempty"`
	// Origin is the decoy, the operator's own site, where every request that
	// is not a device's goes as it came; empty, such a request is answered
	// 404. bare must have one: a stranger's answer crosses the network
	// in the clear there.
	Origin string `json:"origin,omitempty"`
	// Proxies are the fronts, besides the loopback, trusted to say who a
	// visitor is: addresses and ranges, by commas or spaces. With none the
	// gateway listens on the loopback alone, for a front on the same
	// machine, and its port stays shut in the firewall.
	Proxies string `json:"proxies,omitempty"`
	// ClientHeader is the header a front names the visitor in;
	// X-Forwarded-For when empty.
	ClientHeader string `json:"clientHeader,omitempty"`
	// Cookie is the name of the cookie bare's token travels in, drawn
	// by the panel and kept across its keys.
	Cookie string `json:"cookie,omitempty"`
	// Shape is mold's: the JSON object of the request shape the
	// operator chose, in its one canonical form. Empty on every other
	// transport.
	Shape string `json:"shape,omitempty"`
	// Site is mirror's borrowed site, host:port: whoever is not a device
	// is relayed to it byte for byte, and its name is the SNI a device's hello
	// asks for. Empty on every other transport.
	Site string `json:"site,omitempty"`
	// NodeKey is mirror's transport key, base64 of a 32-byte X25519
	// private value, drawn once and kept. A device's hello is sealed against
	// its public half, which the profile carries. The API never shows it.
	NodeKey string `json:"nodeKey,omitempty"`
	// Key and PreviousKey are the transport's private keys, base64: the
	// current one, which profiles name, and the one before, still taken
	// from apps that have not fetched their profile since. KeyAt is when Key
	// was drawn, Unix seconds. The API never shows either key. bare's
	// keys are its own, never a covered transport's.
	Key         string `json:"key,omitempty"`
	PreviousKey string `json:"previousKey,omitempty"`
	KeyAt       int64  `json:"keyAt,omitempty"`

	// The rest is anchor's: no front, the gateway is the server on Port
	// and ends TLS itself. Host, Path, Origin and the keys above are its
	// too; Origin must be an http:// address, since the gateway hands a
	// stranger's bytes to it as they came.

	// Cert and CertKey are the certificate the panel makes for the tunnel
	// and its key, PEM. The key is drawn once and kept, since devices trust
	// the certificate by its key's pin alone; the certificate is made again
	// with it before it runs out. The API never shows CertKey.
	Cert    string `json:"cert,omitempty"`
	CertKey string `json:"certKey,omitempty"`
	// UsePanelCert asks for the panel's own issued certificate instead,
	// when it is in date for Host and the tunnel is on the panel's own
	// server. Devices then check it as a browser does, by its chain and
	// name. PanelCert and PanelCertKey are a copy of it, PEM; CertSource
	// says which one is served: "own" or "panel".
	UsePanelCert bool   `json:"usePanelCert,omitempty"`
	PanelCert    string `json:"panelCert,omitempty"`
	PanelCertKey string `json:"panelCertKey,omitempty"`
	CertSource   string `json:"certSource,omitempty"`
	// ProxyProtocol opens every connection to the decoy with a PROXY
	// protocol header, version 2, naming the visitor, for a decoy set to
	// expect one.
	ProxyProtocol bool `json:"proxyProtocol,omitempty"`
}

// CertSources: whose certificate a anchor gateway serves.
const (
	CertSourceOwn   = "own"
	CertSourcePanel = "panel"
)

// ServedCert is the certificate and key a anchor gateway serves, PEM.
func (p StealthParams) ServedCert() (cert, key string) {
	if p.CertSource == CertSourcePanel {
		return p.PanelCert, p.PanelCertKey
	}
	return p.Cert, p.CertKey
}

// Proven says whether the transport opens with a proof sealed to its own
// key: anchor, drift, relay or bare.
func (p StealthParams) Proven() bool {
	return p.Transport == TransportAnchor || p.Fronted()
}

// FrontPortOr is the front's port when none is set: 443, or 80 for
// bare, which is plain HTTP.
func (p StealthParams) FrontPortOr() int {
	switch {
	case p.FrontPort != 0:
		return p.FrontPort
	case p.Transport == TransportBare:
		return 80
	}
	return 443
}

// Fronted says whether the transport is behind the operator's web server:
// drift, relay or bare.
func (p StealthParams) Fronted() bool {
	return p.Transport == TransportDrift || p.Transport == TransportRelay || p.Transport == TransportMold || p.Transport == TransportBare
}

// WireGuard's transports, as a tunnel's form and the API name them. Plain
// UDP is WireGuard's own and needs no gateway; the others are package
// stealth's, by the names it gives them.
const (
	TransportUDP    = "udp"
	TransportVeil   = "veil"
	TransportAnchor = "anchor"
	TransportDrift  = "drift"
	TransportRelay  = "relay"
	TransportMold   = "mold"
	TransportBare   = "bare"
	TransportMirror = "mirror"
)

// TransportNetwork is the network a WireGuard transport listens on, or ""
// for a name that is none.
func TransportNetwork(name string) string {
	switch name {
	case TransportVeil:
		return "udp"
	case TransportAnchor, TransportDrift, TransportRelay, TransportMold, TransportBare, TransportMirror:
		return "tcp"
	}
	return ""
}

// OpenVPNParams holds interface-scoped OpenVPN settings.
//
// The panel runs OpenVPN in credential-only mode: verify-client-cert none plus
// an auth-user-pass-verify hook, with tls-crypt to keep unauthenticated probes
// off the port. That means one shared .ovpn profile and per-customer
// credentials, and no per-client PKI or CRL to maintain.
type OpenVPNParams struct {
	Transport   string `json:"transport"`   // udp | tcp
	CipherSuite string `json:"cipherSuite"` // e.g. AES-256-GCM
	Auth        string `json:"auth"`        // e.g. SHA256

	CACert      string `json:"caCert,omitempty"`
	ServerCert  string `json:"serverCert,omitempty"`
	ServerKey   string `json:"serverKey,omitempty"`
	TLSCryptKey string `json:"tlsCryptKey,omitempty"`

	// DuplicateCN off means a second session for the same username evicts the
	// first, which is how the one-device-per-credential guarantee is enforced
	// for free. Turn it on only when the device limit is counted in the panel.
	DuplicateCN bool `json:"duplicateCN"`

	ManagementSocket string `json:"managementSocket,omitempty"`
}

// XUIInbound is an inbound on a 3x-ui node, as that panel reports it.
type XUIInbound struct {
	// RemoteID is the inbound's id on the 3x-ui panel.
	RemoteID int    `json:"remoteId"`
	Tag      string `json:"tag"`
	Remark   string `json:"remark"`
	// Kind is the xray protocol: vless, vmess, trojan, shadowsocks,
	// hysteria, or another the panel can read but not add clients to.
	Kind     string `json:"kind"`
	Network  string `json:"network"`
	Security string `json:"security"`
	// Method is a Shadowsocks inbound's cipher, which decides the shape of
	// a client's key.
	Method string `json:"method,omitempty"`
	// Flow is the VLESS flow a client on it is given (xtls-rprx-vision on
	// a Reality or TLS inbound over TCP), empty otherwise.
	Flow string `json:"flow,omitempty"`
	// Enabled is the switch on the 3x-ui panel; Gone is an inbound removed
	// there that still has customers here.
	Enabled bool `json:"enabled"`
	Gone    bool `json:"gone,omitempty"`
	// Customers says this panel's customers can be put on it: that panel
	// keeps a client per user on it and counts them (service.InboundKinds).
	Customers bool `json:"customers"`
	// Clients and Up/Down are the inbound's own totals there, every client
	// on it counted, ours or not.
	Clients int    `json:"clients"`
	Up      uint64 `json:"up"`
	Down    uint64 `json:"down"`
}

// XrayVariant is the inbound protocol a native xray interface serves.
type XrayVariant string

const (
	XrayVLESS       XrayVariant = "vless"
	XrayVMess       XrayVariant = "vmess"
	XrayTrojan      XrayVariant = "trojan"
	XrayShadowsocks XrayVariant = "shadowsocks"
)

// XrayTransport is the stream an xray inbound rides.
type XrayTransport string

const (
	XrayTCP         XrayTransport = "tcp"
	XrayWS          XrayTransport = "ws"
	XrayGRPC        XrayTransport = "grpc"
	XrayHTTPUpgrade XrayTransport = "httpupgrade"
	XrayXHTTP       XrayTransport = "xhttp"
	// XrayKCP is mKCP: a UDP transport with an optional camouflage header.
	XrayKCP XrayTransport = "kcp"
)

// XraySecurity is the TLS layer an xray inbound presents.
type XraySecurity string

const (
	XraySecurityNone    XraySecurity = "none"
	XraySecurityTLS     XraySecurity = "tls"
	XraySecurityReality XraySecurity = "reality"
)

// XrayParams is a native xray inbound: the listener the panel's own xray
// serves. It belongs to the interface, like every other protocol's settings;
// a device's own identity (a UUID for VLESS/VMess, a password for
// Trojan/Shadowsocks) is on its account's Secret, and its stats key is derived
// from the account id, never stored.
//
// It is distinct from XUIInbound, which describes a foreign node's inbound
// read through 3x-ui; this is one this panel runs itself.
type XrayParams struct {
	Variant   XrayVariant   `json:"variant"`
	Transport XrayTransport `json:"transport"`
	Security  XraySecurity  `json:"security"`

	// Flow is the VLESS flow control ("xtls-rprx-vision") or empty. Only VLESS
	// on TLS or Reality carries one.
	Flow string `json:"flow,omitempty"`

	// DisableFlow turns off the VLESS vision flow the panel adds by default, for
	// a client that cannot speak it. When set, the inbound carries no flow even
	// where one would otherwise apply. Normalize clears Flow to keep them in step.
	DisableFlow bool `json:"disableFlow,omitempty"`

	// Listen is the single address the inbound binds to; empty binds every
	// address (0.0.0.0). An IP literal only -- the port is the interface's.
	Listen string `json:"listen,omitempty"`

	// Fingerprint is the uTLS browser fingerprint a client presents on a TLS or
	// Reality connection, so the handshake looks like a real browser's. Empty
	// is the panel's default (chrome).
	Fingerprint string `json:"fingerprint,omitempty"`

	// FallbackDest is where a VLESS or Trojan inbound on TCP sends a connection
	// that is not one of its own -- an ordinary visitor, a probe -- so the port
	// can be shared with a real web server and a stranger sees only the site.
	// A port ("80"), a host and port, or a unix socket path; empty is no
	// fallback.
	FallbackDest string `json:"fallbackDest,omitempty"`

	// Transport detail: Path and Host serve ws, httpupgrade, xhttp and http/2;
	// ServiceName serves grpc; HeaderType and Seed serve mKCP. Method is a
	// Shadowsocks cipher, and SSPassword its inbound-wide server key (base64),
	// which the panel draws and every client's key is joined to.
	Path        string `json:"path,omitempty"`
	Host        string `json:"host,omitempty"`
	ServiceName string `json:"serviceName,omitempty"`
	HeaderType  string `json:"headerType,omitempty"`
	Seed        string `json:"seed,omitempty"`
	// XHTTPMode is how an xhttp stream carries its data: "auto", "packet-up",
	// "stream-up" or "stream-one". Empty is xray's default (auto).
	XHTTPMode  string `json:"xhttpMode,omitempty"`
	Method     string `json:"method,omitempty"`
	SSPassword string `json:"ssPassword,omitempty"`
	// SSNetwork is the network a Shadowsocks inbound serves ("tcp", "udp" or
	// "tcp,udp"); empty keeps the panel's default of both. IVCheck rejects a
	// replayed nonce. Both Shadowsocks only.
	SSNetwork string `json:"ssNetwork,omitempty"`
	IVCheck   bool   `json:"ivCheck,omitempty"`

	// Sniffing lets the inbound read the real destination out of a connection
	// (its TLS SNI, its HTTP host) for routing. Off by default, as a plain VPN
	// inbound forwards everything and has no need to look. Kept as a bare bool
	// for inbounds made before SniffingOpts; new inbounds carry the full policy
	// in SniffingOpts and leave this false.
	Sniffing bool `json:"sniffing,omitempty"`

	// SniffingOpts is the full sniffing policy for a new inbound. When its
	// Enabled is set it supersedes the bare Sniffing bool; an untouched inbound
	// carries a zero SniffingOpts and still behaves by Sniffing alone.
	SniffingOpts XraySniffing `json:"sniffingOpts,omitzero"`

	// Fallbacks are the ordered fallback targets a VLESS or Trojan inbound on
	// TCP hands a non-matching connection to, so the port can be shared with a
	// real site. When present they supersede FallbackDest; an inbound made
	// before this field keeps its single FallbackDest.
	Fallbacks []XrayFallback `json:"fallbacks,omitempty"`

	// TLS is set when Security is "tls".
	TLS XrayTLS `json:"tls,omitzero"`
	// Reality is set when Security is "reality".
	Reality XrayReality `json:"reality,omitzero"`
	// VlessEnc is VLESS Encryption: a post-quantum-safe layer inside VLESS
	// itself, instead of (or beside) a transport security. VLESS only.
	VlessEnc XrayVlessEnc `json:"vlessEnc,omitzero"`

	// Stream is extra transport tuning beyond the flat fields above: the PROXY
	// protocol, a raw-TCP HTTP masquerade, ws/grpc/kcp knobs, and socket options.
	// A zero XrayStream carries none of it, so an untouched inbound generates
	// exactly as before.
	Stream XrayStream `json:"stream,omitzero"`

	// Raw is the operator's escape hatch: per-section JSON that is deep-merged
	// onto the generated inbound, for an xray option the form does not surface.
	// Empty merges nothing, so an untouched inbound is unchanged.
	Raw XrayRaw `json:"raw,omitzero"`

	// Allocate is the inbound's port-allocation policy: "always" (the default,
	// the one listen port) or "random" (rotate across a span of ports, refreshed
	// on an interval), which spreads a mKCP inbound over many ports to shake off
	// per-port blocking. A zero XrayAllocate keeps the single fixed port.
	Allocate XrayAllocate `json:"allocate,omitzero"`

	// ExternalProxy are extra fronts the inbound's share links advertise, each
	// one more link dialing a reverse proxy, CDN edge or tunnel that forwards
	// here. Empty makes only the inbound's own link, so an untouched inbound is
	// unchanged. Link-side only; nothing the server generates depends on it.
	ExternalProxy []XrayExternalProxy `json:"externalProxy,omitempty"`

	// RoutingMode is where this inbound's traffic policy comes from:
	//   - "" (the default, and every inbound made before this field): the
	//     inbound's own Routing below, which is empty unless set -- so an
	//     untouched inbound is routed exactly as it was.
	//   - "global": the panel's own routing, projected from the Outbound,
	//     RoutingRule and DNS the operator manages on the Routing page, so the
	//     native inbound honours the same policy as the rest of the panel. The
	//     Routing below is ignored.
	//   - "custom": the inbound's own Routing below, the same as "" but chosen
	//     deliberately, so the form can offer it apart from "global".
	// New inbounds default to "global" in the form; the empty value is kept only
	// so a stored inbound that predates this is read without surprise.
	RoutingMode string `json:"routingMode,omitempty"`

	// Routing is this inbound's own traffic policy, used when RoutingMode is ""
	// or "custom": extra outbounds, the rules that pick between them, and an
	// optional DNS block. Empty leaves the generated config as it was -- one
	// "direct" outbound and no routing but xray's own api rule. Carried in the
	// same opaque XrayParams JSON the agent already reads.
	Routing XrayRouting `json:"routing,omitzero"`

	// Geo is how the server's geoip.dat and geosite.dat -- the files a
	// geosite:/geoip: routing rule needs -- are provided. Engine-level, but
	// carried here because a server runs one native xray inbound and this rides
	// the same JSON the agent already reads. Empty is the manual default.
	Geo XrayGeo `json:"geo,omitzero"`

	// Sub is how this inbound shows in a customer's subscription: the address
	// its links advertise, where it sorts, and whether it appears at all.
	// Panel-only metadata, read when a link is rendered; the generated xray
	// config never carries it, so an untouched inbound is unchanged.
	Sub XraySub `json:"sub,omitzero"`
}

// The share-address strategies a native inbound's links may use; empty is read
// as XraySubAddrNode, the endpoint host the interface already dials.
const (
	XraySubAddrNode   = "node"
	XraySubAddrListen = "listen"
	XraySubAddrCustom = "custom"
)

// XraySub is how a native xray inbound appears in a customer's subscription. It
// is presentation only -- nothing here reaches the generated config. A zero
// XraySub advertises the interface's endpoint host, keeps the inbound's place
// in account order, and shows it like any other.
type XraySub struct {
	// AddrStrategy picks the address this inbound's share links advertise:
	//   "" or "node" -- the interface's endpoint host (the default)
	//   "listen"     -- the inbound's own Listen address
	//   "custom"     -- Addr below
	AddrStrategy string `json:"addrStrategy,omitempty"`
	// Addr is the host the links advertise when AddrStrategy is "custom": a
	// hostname or IP only, no scheme, port or path.
	Addr string `json:"addr,omitempty"`
	// SortIndex orders this inbound among a customer's inbounds in the
	// subscription, ascending; inbounds that share an index (or leave it 0)
	// keep their account order. 0 is unset.
	SortIndex int `json:"sortIndex,omitempty"`
	// Exclude hides this inbound from every subscription while it keeps serving
	// the clients that already hold its link.
	Exclude bool `json:"exclude,omitempty"`
}

// XrayGeo is the server's geo-data policy. A beginner leaves it on automatic
// and the agent fetches and keeps the files; an operator who would rather hold
// the files themselves sets it manual and the agent only points xray at them,
// warning when a rule needs a file that is not there.
type XrayGeo struct {
	// Mode is "" or "manual" (the operator places geoip.dat/geosite.dat; the
	// agent never fetches) or "auto" (the agent downloads them when a routing
	// rule needs one and keeps them). The empty default is manual, so an inbound
	// that never set this -- and a server that never reaches the internet to
	// fetch -- behaves exactly as before.
	Mode string `json:"mode,omitempty"`
	// Source is the base URL auto mode fetches geoip.dat and geosite.dat from,
	// with a trailing slash. Empty uses the panel's default. Only http/https.
	Source string `json:"source,omitempty"`
}

// XrayGeoAuto and XrayGeoManual are the two Geo modes; empty means manual.
const (
	XrayGeoAuto   = "auto"
	XrayGeoManual = "manual"
)

// The RoutingMode values; empty is read as the inbound's own routing, the same
// as XrayRoutingCustom.
const (
	XrayRoutingGlobal = "global"
	XrayRoutingCustom = "custom"
)

// XrayRouting is the operator-level traffic policy for a native xray inbound.
// It is additive: a zero XrayRouting generates no outbound but "direct" and no
// rule but xray's api rule, so an inbound that never set it is unchanged.
type XrayRouting struct {
	// DomainStrategy is how routing resolves a domain before it matches an ip
	// rule: "AsIs" (the default, and empty), "IPIfNonMatch" or "IPOnDemand".
	DomainStrategy string `json:"domainStrategy,omitempty"`
	// Outbounds are the places traffic can be sent beyond the built-in "direct".
	// Each carries a Tag a rule names. "block" (a blackhole) is built in and
	// needs no entry; it is added to the config when a rule points at it.
	Outbounds []XrayOutbound `json:"outbounds,omitempty"`
	// Rules choose an outbound by what the traffic is, in order: the first that
	// matches wins, and traffic that matches none goes "direct". They are
	// appended after xray's api rule, never before it, so the control inbound
	// can always be reached.
	Rules []XrayRoutingRule `json:"rules,omitempty"`
	// DNS is this inbound's DNS resolution. Empty leaves xray's own default.
	DNS XrayDNS `json:"dns,omitzero"`
}

// XrayOutbound is one place routing can send traffic. Settings and Stream are
// carried as xray-native JSON so any outbound xray understands is expressible,
// while the panel still guarantees a unique Tag and a known Protocol. Whether
// the settings actually work is xray's to decide when it loads the config, and
// a failure is surfaced through the agent's report.
type XrayOutbound struct {
	Tag      string          `json:"tag"`
	Protocol string          `json:"protocol"`
	Settings json.RawMessage `json:"settings,omitempty"`
	Stream   json.RawMessage `json:"streamSettings,omitempty"`
}

// XrayRoutingRule mirrors an xray field routing rule. Every selector is
// optional; a rule with none and only an outbound matches everything, which is
// how a catch-all is written. The panel sets the rule's inbound itself, so
// there is no inboundTag here to get wrong.
type XrayRoutingRule struct {
	// OutboundTag is where matching traffic goes: "direct", "block", or a tag
	// from Outbounds. BalancerTag is left for a later phase.
	OutboundTag string `json:"outboundTag"`
	// Domain matches the destination domain: "geosite:category-ads-all",
	// "domain:example.com", "full:host.example.com", "regexp:...", "keyword:ads".
	Domain []string `json:"domain,omitempty"`
	// IP matches the destination address: "geoip:ir", "geoip:private", a CIDR,
	// or a bare address.
	IP []string `json:"ip,omitempty"`
	// Source matches the client's own address, the same forms as IP.
	Source []string `json:"source,omitempty"`
	// Port and SourcePort are xray's port expressions: "443", "1000-2000",
	// "80,443,1000-2000".
	Port       string `json:"port,omitempty"`
	SourcePort string `json:"sourcePort,omitempty"`
	// Network is "tcp", "udp" or "tcp,udp".
	Network string `json:"network,omitempty"`
	// Protocol matches sniffed traffic: "http", "tls", "quic", "bittorrent".
	// Requires the inbound's Sniffing to be on to match anything.
	Protocol []string `json:"protocol,omitempty"`
	// User matches by a device's xray email ("acct-<id>@wui"). It is how the
	// panel's per-customer routing is expressed when the global policy is
	// projected onto a native inbound; a hand-written custom rule rarely sets it.
	User []string `json:"user,omitempty"`
	// InboundTag restricts the rule to traffic that arrived on the named
	// inbound(s) ("inbound-<id>"). Set when the global policy scopes a rule to
	// particular tunnels; on a config whose served inbound is not named, such a
	// rule simply never matches, which is harmless.
	InboundTag []string `json:"inboundTag,omitempty"`
}

// XrayDNS is a native inbound's DNS block. Empty leaves xray's default
// resolver. Servers are resolvers in order ("1.1.1.1", "https://dns.google/dns-query",
// "localhost"); Hosts are static name-to-address overrides.
type XrayDNS struct {
	Servers       []string          `json:"servers,omitempty"`
	Hosts         map[string]string `json:"hosts,omitempty"`
	QueryStrategy string            `json:"queryStrategy,omitempty"`
}

// XrayVlessEnc is a VLESS Encryption key pair the panel draws: an x25519 pair
// carried in xray's hybrid "mlkem768x25519plus" cipher, which is
// post-quantum-safe in its ephemeral exchange whatever the authentication key.
// The private key is the server's decryption; the public key goes to clients.
type XrayVlessEnc struct {
	On         bool   `json:"on,omitempty"`
	PrivateKey string `json:"privateKey,omitempty"` // x25519, server (decryption)
	PublicKey  string `json:"publicKey,omitempty"`  // x25519, client (encryption)
}

// XrayTLS is an xray inbound's ordinary TLS.
type XrayTLS struct {
	ServerName string `json:"serverName,omitempty"`
	// UsePanelCert puts the panel's own certificate on the inbound; otherwise
	// Cert and Key are the PEM the operator supplied, or CertFile and KeyFile are
	// paths xray reads the certificate from on the server.
	UsePanelCert bool   `json:"usePanelCert"`
	Cert         string `json:"cert,omitempty"`
	Key          string `json:"key,omitempty"`
	CertFile     string `json:"certFile,omitempty"`
	KeyFile      string `json:"keyFile,omitempty"`
	// ALPN is the protocols the inbound offers, in order ("h2", "http/1.1").
	// Empty leaves xray's default.
	ALPN []string `json:"alpn,omitempty"`
	// MinVersion and MaxVersion bound the TLS version ("1.0".."1.3"); empty
	// leaves xray's default. CipherSuites is an optional colon-joined list for
	// TLS 1.2. RejectUnknownSNI drops a handshake whose SNI is not ServerName.
	MinVersion       string `json:"minVersion,omitempty"`
	MaxVersion       string `json:"maxVersion,omitempty"`
	CipherSuites     string `json:"cipherSuites,omitempty"`
	RejectUnknownSNI bool   `json:"rejectUnknownSni,omitempty"`
	// OCSPStapling is the refresh interval in seconds for OCSP stapling (0 off);
	// BuildChain has xray build the certificate chain. Both ride the cert entry.
	OCSPStapling int  `json:"ocspStapling,omitempty"`
	BuildChain   bool `json:"buildChain,omitempty"`
	// ECH is Encrypted Client Hello on this TLS inbound.
	ECH XrayECH `json:"ech,omitzero"`
}

// XrayECH is Encrypted Client Hello: the real SNI and the rest of a client's
// ClientHello travel encrypted under the inbound's public key, so a watcher
// sees only the cover name. The panel draws the key pair: ServerKeys is the
// private half the inbound decrypts with, ConfigList the public half a client
// carries. PublicName is the cover SNI a client shows in the clear.
type XrayECH struct {
	On         bool   `json:"on,omitempty"`
	PublicName string `json:"publicName,omitempty"`
	ConfigList string `json:"configList,omitempty"` // base64, client (in links)
	ServerKeys string `json:"serverKeys,omitempty"` // base64, server (decryption)
}

// XrayReality holds a Reality inbound's keys and the site whose TLS handshake
// it borrows. PrivateKey stays on the server; PublicKey and a ShortID are what
// a client is given. Dest and ServerNames name the real site that is fronted.
type XrayReality struct {
	Dest        string   `json:"dest,omitempty"`        // e.g. "www.cloudflare.com:443"
	ServerNames []string `json:"serverNames,omitempty"` // the SNIs the inbound accepts
	PrivateKey  string   `json:"privateKey,omitempty"`  // x25519, server side
	PublicKey   string   `json:"publicKey,omitempty"`   // x25519, handed to clients
	ShortIDs    []string `json:"shortIds,omitempty"`
	// SpiderX is the crawler path a client walks on the borrowed site before
	// the real handshake, "/" or empty for none. Client-side, carried in links.
	SpiderX string `json:"spiderX,omitempty"`
	// Show logs the reality handshake for debugging. Xver is the PROXY-protocol
	// version to expect in front of the borrowed target (0 none, 1 or 2).
	Show bool `json:"show,omitempty"`
	Xver int  `json:"xver,omitempty"`
	// MinClientVer and MaxClientVer bound the xray version a client may present
	// ("", or dotted like "1.8.0"). MaxTimeDiff is the tolerated clock skew in
	// milliseconds (0 = xray's default).
	MinClientVer string `json:"minClientVer,omitempty"`
	MaxClientVer string `json:"maxClientVer,omitempty"`
	MaxTimeDiff  int    `json:"maxTimeDiff,omitempty"`

	// PostQuantum turns on Reality's ML-DSA-65 (FIPS 204) signature, beside the
	// x25519 handshake, so the server proves itself with a post-quantum key a
	// future quantum computer still cannot forge. When on, the panel draws the
	// pair: MLDSA65Seed is the 32-byte seed the server signs from (base64url,
	// server-side), MLDSA65Verify the public key a client checks with (base64url,
	// carried in links as the "pqv" parameter). Off leaves both empty and the
	// inbound generates exactly as a pre-PQ one.
	PostQuantum   bool   `json:"postQuantum,omitempty"`
	MLDSA65Seed   string `json:"mldsa65Seed,omitempty"`   // base64url, server side
	MLDSA65Verify string `json:"mldsa65Verify,omitempty"` // base64url, handed to clients
}

// XrayFallback is one fallback target on a VLESS or Trojan inbound that shares
// its TCP port with a real site. A connection that is not one of the inbound's
// own and matches Name (SNI), ALPN and Path is handed to Dest; empty match
// fields catch anything. Dest is a port ("80"), a host and port, or a unix
// socket path. Xver is the PROXY-protocol version to prepend (0 none).
type XrayFallback struct {
	Name string `json:"name,omitempty"`
	ALPN string `json:"alpn,omitempty"`
	Path string `json:"path,omitempty"`
	Dest string `json:"dest,omitempty"`
	Xver int    `json:"xver,omitempty"`
}

// XraySniffing is the full sniffing policy. When Enabled, the inbound reads the
// real destination of a connection for routing. DestOverride is the protocols it
// inspects ("http", "tls", "quic", "fakedns"); empty inspects http/tls/quic.
// MetadataOnly reads only connection metadata, RouteOnly keeps the original
// address while still routing on the sniffed one, and the two excluded lists
// leave matching domains or IPs unsniffed.
type XraySniffing struct {
	Enabled         bool     `json:"enabled,omitempty"`
	DestOverride    []string `json:"destOverride,omitempty"`
	MetadataOnly    bool     `json:"metadataOnly,omitempty"`
	RouteOnly       bool     `json:"routeOnly,omitempty"`
	DomainsExcluded []string `json:"domainsExcluded,omitempty"`
	IPsExcluded     []string `json:"ipsExcluded,omitempty"`
}

// XrayRaw holds per-section JSON overrides deep-merged onto the generated
// inbound: Settings onto the protocol settings, Stream onto streamSettings, and
// Sniffing onto the sniffing block. Each must be a JSON object; an object key
// the override carries replaces the generated one, and a nested object is merged
// in turn. Empty sections merge nothing.
type XrayRaw struct {
	Settings json.RawMessage `json:"settings,omitempty"`
	Stream   json.RawMessage `json:"stream,omitempty"`
	Sniffing json.RawMessage `json:"sniffing,omitempty"`
}

// XrayStream is the extra stream tuning a native inbound may carry beyond the
// flat Path/Host/ServiceName/HeaderType/Seed/XHTTPMode above. These are the
// knobs an operator reaches for rarely, grouped so an untouched inbound carries
// none of them and generates exactly as before. Every field is emitted only
// when set.
type XrayStream struct {
	// ProxyProtocol accepts the PROXY-protocol header a fronting CDN or load
	// balancer prepends, so the real client address survives. tcp, ws and
	// httpupgrade.
	ProxyProtocol bool `json:"proxyProtocol,omitempty"`
	// TCPHeaderHTTP disguises a raw-tcp stream as HTTP/1.1, so a plain-tcp
	// inbound reads like web traffic. HTTPHost and HTTPPath shape the masquerade;
	// empty leaves xray's defaults ("/" and no host).
	TCPHeaderHTTP bool     `json:"tcpHeaderHttp,omitempty"`
	HTTPHost      []string `json:"httpHost,omitempty"`
	HTTPPath      []string `json:"httpPath,omitempty"`
	// WSHeaders are extra request headers on a ws or httpupgrade stream;
	// Heartbeat is a ws keep-alive period in seconds (0 = none).
	WSHeaders map[string]string `json:"wsHeaders,omitempty"`
	Heartbeat int               `json:"heartbeat,omitempty"`
	// GRPCMultiMode turns on grpc multi-mode; GRPCAuthority overrides the
	// :authority header a client sends.
	GRPCMultiMode bool   `json:"grpcMultiMode,omitempty"`
	GRPCAuthority string `json:"grpcAuthority,omitempty"`
	// mKCP tuning. Zero leaves xray's own defaults. KCPUp/KCPDown are the
	// uplink/downlink capacities in MB/s, KCPCongestion turns congestion control
	// on.
	KCPMTU        int  `json:"kcpMtu,omitempty"`
	KCPTTI        int  `json:"kcpTti,omitempty"`
	KCPUp         int  `json:"kcpUp,omitempty"`
	KCPDown       int  `json:"kcpDown,omitempty"`
	KCPCongestion bool `json:"kcpCongestion,omitempty"`
	// XHTTPExtra is the xhttp "extra" object, carried as xray-native JSON so the
	// long tail of padding, xmux and sc* controls is expressible without a field
	// each. Validated as a JSON object; empty writes nothing.
	XHTTPExtra json.RawMessage `json:"xhttpExtra,omitempty"`
	// Sockopt is socket-level tuning applied to the listener.
	Sockopt XraySockopt `json:"sockopt,omitzero"`
}

// XraySockopt is xray's streamSettings.sockopt: socket options on the inbound
// listener. A zero XraySockopt writes no sockopt block at all, so an inbound
// that never set one is unchanged.
type XraySockopt struct {
	AcceptProxyProtocol  bool   `json:"acceptProxyProtocol,omitempty"`
	TCPFastOpen          bool   `json:"tcpFastOpen,omitempty"`
	Mark                 int    `json:"mark,omitempty"`
	TProxy               string `json:"tproxy,omitempty"` // "", "off", "redirect", "tproxy"
	TCPMptcp             bool   `json:"tcpMptcp,omitempty"`
	DomainStrategy       string `json:"domainStrategy,omitempty"`
	DialerProxy          string `json:"dialerProxy,omitempty"`
	TCPKeepAliveIdle     int    `json:"tcpKeepAliveIdle,omitempty"`
	TCPKeepAliveInterval int    `json:"tcpKeepAliveInterval,omitempty"`
	TCPUserTimeout       int    `json:"tcpUserTimeout,omitempty"`
	TCPCongestion        string `json:"tcpcongestion,omitempty"` // "", "bbr", "cubic", "reno"
	V6Only               bool   `json:"v6only,omitempty"`
	Interface            string `json:"interface,omitempty"`
	TCPMaxSeg            int    `json:"tcpMaxSeg,omitempty"`
}

// XrayExternalProxy is one extra front a share link may advertise instead of
// the inbound's own address: a reverse proxy, a CDN edge or a tunnel that
// forwards to this inbound. Each entry makes one more link, carrying the same
// device and transport but dialing Dest (and Port, when set) and, when the
// front terminates TLS of its own, overriding the security the link shows. It
// changes nothing the server generates -- it is purely a link-side fan-out, the
// way the classic panel's externalProxy behaves.
type XrayExternalProxy struct {
	// Dest is the host the link dials -- the front's address. Required.
	Dest string `json:"dest"`
	// Port overrides the inbound's listen port; 0 keeps it.
	Port int `json:"port,omitempty"`
	// ForceTls is the security the link advertises for this front: "" (same as
	// the inbound), "none" (the front speaks plain), or "tls" (the front
	// terminates TLS). A reality inbound reached through a TLS front shows "tls".
	ForceTls string `json:"forceTls,omitempty"` // "", "none", "tls"
	// Remark is appended to the link's label, so a client tells the fronts apart.
	Remark string `json:"remark,omitempty"`
	// SNI, Fingerprint and ALPN override the TLS face the link shows for this
	// front, for when it differs from the inbound's. Empty keeps the inbound's.
	SNI         string   `json:"sni,omitempty"`
	Fingerprint string   `json:"fp,omitempty"`
	ALPN        []string `json:"alpn,omitempty"`
}

// XrayAllocate is xray's inbound port-allocation policy. A zero value writes no
// allocate block, so the inbound stays on its single listen port. Strategy
// "always" is the default single port; "random" has xray listen on a rotating
// span of Concurrency ports, each reshuffled every Refresh minutes, which spreads
// a port-blocked inbound (mKCP above all) across many ports to outlast blocking.
type XrayAllocate struct {
	Strategy    string `json:"strategy,omitempty"` // "", "always", "random"
	Refresh     int    `json:"refresh,omitempty"`  // minutes between reshuffles (random)
	Concurrency int    `json:"concurrency,omitempty"`
}
