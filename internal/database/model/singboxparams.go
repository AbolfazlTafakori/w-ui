package model

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"slices"
	"strings"
)

// SingboxName is a device's stable stats key in sing-box, derived from its
// account id so it never collides and never has to be stored. It names the
// device in an inbound's users array and is what the agent reads usage against.
// It is not an address.
func SingboxName(accountID uint) string { return fmt.Sprintf("acct-%d", accountID) }

// SingboxCertMode is where an inbound's TLS certificate comes from.
type SingboxCertMode string

const (
	// SingboxCertSelf is a self-signed certificate the panel draws on create
	// for the inbound's server name. The neutral default: these protocols hide
	// behind QUIC or a cover handshake rather than presenting a trusted name,
	// so a real certificate is an option, not a requirement.
	SingboxCertSelf SingboxCertMode = "self"
	// SingboxCertFile points sing-box at certificate and key files on disk.
	SingboxCertFile SingboxCertMode = "file"
	// SingboxCertInline carries the certificate and key as PEM in the inbound.
	SingboxCertInline SingboxCertMode = "inline"
)

var singboxCertModes = []SingboxCertMode{SingboxCertSelf, SingboxCertFile, SingboxCertInline}

// singboxTLSVersions are the TLS versions sing-box accepts for min/max.
var singboxTLSVersions = []string{"1.0", "1.1", "1.2", "1.3"}

// SingboxTLS is the server-side TLS of a sing-box inbound: the handshake it
// presents. It maps to sing-box's InboundTLS block. The certificate is the
// panel's to draw on create in the self mode; the operator supplies it in the
// file or inline modes.
type SingboxTLS struct {
	// ServerName is the name the certificate is for and the SNI clients send.
	ServerName string `json:"serverName,omitempty"`
	// ALPN is the application protocols offered. Hysteria2 and TUIC ride h3.
	ALPN []string `json:"alpn,omitempty"`
	// MinVersion and MaxVersion bound the TLS version; empty leaves sing-box's
	// own default.
	MinVersion string `json:"minVersion,omitempty"`
	MaxVersion string `json:"maxVersion,omitempty"`
	// CipherSuites restricts the TLS 1.2 cipher suites; empty leaves the
	// default set.
	CipherSuites []string `json:"cipherSuites,omitempty"`
	// CertMode is where the certificate comes from.
	CertMode SingboxCertMode `json:"certMode,omitempty"`
	// CertPath and KeyPath are the files, in the file mode.
	CertPath string `json:"certPath,omitempty"`
	KeyPath  string `json:"keyPath,omitempty"`
	// Cert and Key are PEM, in the inline mode and where the panel has drawn a
	// self-signed pair for the self mode.
	Cert string `json:"cert,omitempty"`
	Key  string `json:"key,omitempty"`
}

// normalize defaults the TLS block. It does not draw the self-signed pair --
// that is the create path's, which has the panel's key material -- it only
// settles the mode and the server name's companions.
func (t *SingboxTLS) normalize(defaultALPN []string) {
	if t.CertMode == "" {
		t.CertMode = SingboxCertSelf
	}
	if len(t.ALPN) == 0 && len(defaultALPN) > 0 {
		t.ALPN = slices.Clone(defaultALPN)
	}
	t.ServerName = strings.TrimSpace(t.ServerName)
	t.CertPath = strings.TrimSpace(t.CertPath)
	t.KeyPath = strings.TrimSpace(t.KeyPath)
}

// validateShape checks the TLS block except the certificate the panel draws on
// create: the mode is known, and the file mode has its paths.
func (t SingboxTLS) validateShape() error {
	if t.CertMode != "" && !slices.Contains(singboxCertModes, t.CertMode) {
		return fmt.Errorf("tls: unknown certificate mode %q", t.CertMode)
	}
	if t.MinVersion != "" && !slices.Contains(singboxTLSVersions, t.MinVersion) {
		return fmt.Errorf("tls: unknown min version %q", t.MinVersion)
	}
	if t.MaxVersion != "" && !slices.Contains(singboxTLSVersions, t.MaxVersion) {
		return fmt.Errorf("tls: unknown max version %q", t.MaxVersion)
	}
	switch t.CertMode {
	case SingboxCertFile:
		if t.CertPath == "" || t.KeyPath == "" {
			return fmt.Errorf("tls: the file mode needs a certificate and a key path")
		}
	case SingboxCertInline:
		if strings.TrimSpace(t.Cert) == "" || strings.TrimSpace(t.Key) == "" {
			return fmt.Errorf("tls: the inline mode needs a certificate and a key")
		}
	}
	return nil
}

// NeedsDrawnCert reports whether the create path must draw a self-signed
// certificate for this TLS block: the self mode with nothing drawn yet.
func (t SingboxTLS) NeedsDrawnCert() bool {
	return (t.CertMode == "" || t.CertMode == SingboxCertSelf) && strings.TrimSpace(t.Cert) == ""
}

// --- Hysteria2 ---------------------------------------------------------------

// Hysteria2ObfsType is the obfuscation wrapped around Hysteria2's QUIC.
type Hysteria2ObfsType string

const (
	// Hysteria2ObfsNone is plain QUIC, which already looks like HTTP/3.
	Hysteria2ObfsNone Hysteria2ObfsType = ""
	// Hysteria2ObfsSalamander scrambles the QUIC packets with a shared
	// password so a censor cannot fingerprint the handshake.
	Hysteria2ObfsSalamander Hysteria2ObfsType = "salamander"
	// Hysteria2ObfsGecko (sing-box 1.14) is a newer QUIC obfuscator that also
	// shapes the on-wire packet size between a min and a max.
	Hysteria2ObfsGecko Hysteria2ObfsType = "gecko"
)

var hysteria2ObfsTypes = []Hysteria2ObfsType{Hysteria2ObfsNone, Hysteria2ObfsSalamander, Hysteria2ObfsGecko}

// Hysteria2Obfs is Hysteria2's packet obfuscation. The password is shared by
// every device on the inbound and drawn by the panel on create when the layer
// is on.
type Hysteria2Obfs struct {
	Type     Hysteria2ObfsType `json:"type,omitempty"`
	Password string            `json:"password,omitempty"`
	// MinPacketSize and MaxPacketSize bound the on-wire packet size; gecko only.
	// Zero leaves sing-box's defaults (512 / 1200).
	MinPacketSize int `json:"minPacketSize,omitempty"`
	MaxPacketSize int `json:"maxPacketSize,omitempty"`
}

// Hysteria2MasqType is what Hysteria2's TLS face answers to a plain browser.
type Hysteria2MasqType string

const (
	Hysteria2MasqNone   Hysteria2MasqType = ""
	Hysteria2MasqProxy  Hysteria2MasqType = "proxy"  // reverse-proxy a real site
	Hysteria2MasqFile   Hysteria2MasqType = "file"   // serve a directory
	Hysteria2MasqString Hysteria2MasqType = "string" // a fixed response
)

var hysteria2MasqTypes = []Hysteria2MasqType{Hysteria2MasqNone, Hysteria2MasqProxy, Hysteria2MasqFile, Hysteria2MasqString}

// Hysteria2Masquerade is what a non-client that reaches the port sees, so the
// inbound looks like an ordinary web server rather than returning a 404.
type Hysteria2Masquerade struct {
	Type Hysteria2MasqType `json:"type,omitempty"`
	// URL is the site reverse-proxied, in the proxy mode.
	URL string `json:"url,omitempty"`
	// Directory is the web root served, in the file mode.
	Directory string `json:"directory,omitempty"`
	// Status and Content are the fixed response, in the string mode.
	Status  int    `json:"status,omitempty"`
	Content string `json:"content,omitempty"`
	// Headers are extra fixed response headers, in the string mode.
	Headers map[string]string `json:"headers,omitempty"`
}

// Hysteria2Params is a Hysteria2 inbound: QUIC with an optional obfuscation
// layer, a mandatory TLS face with an HTTP masquerade, and a per-device
// password. Every new field is omitempty so an untouched inbound carries none
// of it and generates a minimal config.
type Hysteria2Params struct {
	TLS        SingboxTLS          `json:"tls,omitzero"`
	Obfs       Hysteria2Obfs       `json:"obfs,omitzero"`
	Masquerade Hysteria2Masquerade `json:"masquerade,omitzero"`
	// UpMbps and DownMbps cap the server's view of each client's bandwidth;
	// zero leaves it to the client's own estimate. Ignored when
	// IgnoreClientBandwidth is set.
	UpMbps   int `json:"upMbps,omitempty"`
	DownMbps int `json:"downMbps,omitempty"`
	// IgnoreClientBandwidth tells the server to use its own congestion control
	// (BBR) and ignore the client's bandwidth hints. Mutually exclusive with
	// the up/down caps.
	IgnoreClientBandwidth bool `json:"ignoreClientBandwidth,omitempty"`
	// BBRProfile (sing-box 1.14) picks the BBR congestion-control profile used
	// when BBR is in play; empty leaves sing-box's default (standard).
	BBRProfile string `json:"bbrProfile,omitempty"`
}

// hysteria2BBRProfiles are the BBR profiles sing-box accepts; empty is the
// default (standard).
var hysteria2BBRProfiles = []string{"", "conservative", "standard", "aggressive"}

// Normalize settles defaults so an untouched inbound is served the plain way.
func (p *Hysteria2Params) Normalize() {
	p.TLS.normalize([]string{"h3"})
	if p.IgnoreClientBandwidth {
		// The client-ignoring mode and the explicit caps cannot both apply;
		// the mode wins, so the stored inbound and what is served agree.
		p.UpMbps = 0
		p.DownMbps = 0
	}
	if p.Obfs.Type == Hysteria2ObfsNone {
		// No obfuscation means no password to carry.
		p.Obfs.Password = ""
	}
	if p.Obfs.Type != Hysteria2ObfsGecko {
		// The packet-size shaping is gecko's alone; drop it for anything else so
		// the stored inbound and what is served agree.
		p.Obfs.MinPacketSize = 0
		p.Obfs.MaxPacketSize = 0
	}
	if p.Masquerade.Type != Hysteria2MasqString {
		// The fixed-response fields belong to the string masquerade only.
		p.Masquerade.Headers = nil
	}
	p.BBRProfile = strings.TrimSpace(p.BBRProfile)
}

// ValidateShape checks everything except the secrets the panel draws on create
// (the obfs password and a self-signed certificate).
func (p Hysteria2Params) ValidateShape() error {
	if err := p.TLS.validateShape(); err != nil {
		return fmt.Errorf("hysteria2: %w", err)
	}
	if !slices.Contains(hysteria2ObfsTypes, p.Obfs.Type) {
		return fmt.Errorf("hysteria2: unknown obfs type %q", p.Obfs.Type)
	}
	if p.Obfs.MinPacketSize < 0 || p.Obfs.MaxPacketSize < 0 {
		return fmt.Errorf("hysteria2: obfs packet size cannot be negative")
	}
	if p.Obfs.MinPacketSize > 0 && p.Obfs.MaxPacketSize > 0 && p.Obfs.MinPacketSize > p.Obfs.MaxPacketSize {
		return fmt.Errorf("hysteria2: obfs min packet size cannot exceed max")
	}
	if (p.Obfs.MinPacketSize > 0 || p.Obfs.MaxPacketSize > 0) && p.Obfs.Type != Hysteria2ObfsGecko {
		return fmt.Errorf("hysteria2: obfs packet size is only for the gecko obfuscator")
	}
	if !slices.Contains(hysteria2BBRProfiles, p.BBRProfile) {
		return fmt.Errorf("hysteria2: unknown bbr profile %q", p.BBRProfile)
	}
	if !slices.Contains(hysteria2MasqTypes, p.Masquerade.Type) {
		return fmt.Errorf("hysteria2: unknown masquerade type %q", p.Masquerade.Type)
	}
	switch p.Masquerade.Type {
	case Hysteria2MasqProxy:
		if strings.TrimSpace(p.Masquerade.URL) == "" {
			return fmt.Errorf("hysteria2: the proxy masquerade needs a URL")
		}
	case Hysteria2MasqFile:
		if strings.TrimSpace(p.Masquerade.Directory) == "" {
			return fmt.Errorf("hysteria2: the file masquerade needs a directory")
		}
	}
	if p.UpMbps < 0 || p.DownMbps < 0 {
		return fmt.Errorf("hysteria2: bandwidth cannot be negative")
	}
	if p.IgnoreClientBandwidth && (p.UpMbps > 0 || p.DownMbps > 0) {
		return fmt.Errorf("hysteria2: ignore-client-bandwidth and the up/down caps cannot both be set")
	}
	return nil
}

// --- TUIC --------------------------------------------------------------------

// tuicCongestion is the QUIC congestion controllers TUIC accepts; empty leaves
// sing-box's own default (cubic).
var tuicCongestion = []string{"", "cubic", "new_reno", "bbr"}

// tuicRelayModes is how a client relays UDP over the tunnel. It is the client's
// to choose, carried only so the share link can state it; empty leaves the
// client's default (native).
var tuicRelayModes = []string{"", "native", "quic"}

// TUICParams is a TUIC v5 inbound: a lean QUIC proxy with pluggable congestion
// control and a TLS face. A device is a UUID (its account's Secret) and a
// password derived from it (see TUICPassword), both drawn by the panel on
// create. Every field is omitempty so an untouched inbound carries none of it
// and generates a minimal config.
type TUICParams struct {
	TLS SingboxTLS `json:"tls,omitzero"`
	// CongestionControl is the QUIC congestion controller the server uses;
	// empty leaves sing-box's default. It is also stated in the share link so
	// the client matches.
	CongestionControl string `json:"congestionControl,omitempty"`
	// UDPRelayMode is how the client relays UDP (native or quic). The inbound
	// takes whatever the client offers, so this is carried for the share link
	// only; empty leaves the client's default.
	UDPRelayMode string `json:"udpRelayMode,omitempty"`
	// ZeroRTTHandshake lets a client carry data in its first flight: one round
	// trip faster to connect, at the cost of that first flight being replayable.
	ZeroRTTHandshake bool `json:"zeroRttHandshake,omitempty"`
	// HeartbeatSeconds is how often the client sends a keepalive to hold the
	// QUIC session open through a NAT; zero leaves sing-box's default.
	HeartbeatSeconds int `json:"heartbeatSeconds,omitempty"`
	// AuthTimeoutSeconds is how long the server waits for a freshly connected
	// client to send its authentication command before dropping it; zero leaves
	// sing-box's default (3s). Server-side, so it is not carried in the link.
	AuthTimeoutSeconds int `json:"authTimeoutSeconds,omitempty"`
}

// Normalize settles defaults so an untouched inbound is served the plain way.
func (p *TUICParams) Normalize() {
	p.TLS.normalize([]string{"h3"})
	p.CongestionControl = strings.TrimSpace(p.CongestionControl)
	p.UDPRelayMode = strings.TrimSpace(p.UDPRelayMode)
}

// ValidateShape checks everything except the self-signed certificate the panel
// draws on create.
func (p TUICParams) ValidateShape() error {
	if err := p.TLS.validateShape(); err != nil {
		return fmt.Errorf("tuic: %w", err)
	}
	if !slices.Contains(tuicCongestion, p.CongestionControl) {
		return fmt.Errorf("tuic: unknown congestion control %q", p.CongestionControl)
	}
	if !slices.Contains(tuicRelayModes, p.UDPRelayMode) {
		return fmt.Errorf("tuic: unknown udp relay mode %q", p.UDPRelayMode)
	}
	if p.HeartbeatSeconds < 0 {
		return fmt.Errorf("tuic: heartbeat cannot be negative")
	}
	if p.AuthTimeoutSeconds < 0 {
		return fmt.Errorf("tuic: auth timeout cannot be negative")
	}
	return nil
}

// --- AnyTLS ------------------------------------------------------------------

// AnyTLSParams is an AnyTLS inbound: a proxy whose framing is shaped to sit
// flush inside a real TLS stream, with an optional padding scheme. A device is
// a password, its account's Secret, drawn by the panel on create. Every field
// is omitempty so an untouched inbound carries none of it.
type AnyTLSParams struct {
	TLS SingboxTLS `json:"tls,omitzero"`
	// PaddingScheme is the packet-padding ruleset, one rule per line, that
	// shapes the stream's packet sizes; empty leaves sing-box's built-in
	// default scheme, which both ends already agree on.
	PaddingScheme []string `json:"paddingScheme,omitempty"`
}

// Normalize settles defaults and drops blank padding lines so an untouched
// inbound is served the plain way.
func (p *AnyTLSParams) Normalize() {
	// AnyTLS presents an ordinary TLS face, so no fixed ALPN is forced; the
	// operator may still set one.
	p.TLS.normalize(nil)
	var lines []string
	for _, l := range p.PaddingScheme {
		if s := strings.TrimSpace(l); s != "" {
			lines = append(lines, s)
		}
	}
	p.PaddingScheme = lines
}

// ValidateShape checks everything except the self-signed certificate the panel
// draws on create. The padding scheme is free-form rules sing-box parses, so
// its content is left to sing-box; only the TLS shape is checked here.
func (p AnyTLSParams) ValidateShape() error {
	if err := p.TLS.validateShape(); err != nil {
		return fmt.Errorf("anytls: %w", err)
	}
	return nil
}

// TUICPassword derives a device's TUIC password from its UUID (its account's
// Secret). A TUIC device authenticates by UUID and password both, but the two
// ride together in the same share link, so storing a second secret would guard
// nothing the UUID does not: deriving the password keeps the account's Secret a
// plain UUID and still gives sing-box the distinct value it wants per user. The
// derivation is stable, so the server config and the share link never disagree.
func TUICPassword(uuid string) string {
	sum := sha256.Sum256([]byte("wui-tuic-password:" + uuid))
	return base64.RawURLEncoding.EncodeToString(sum[:16])
}

// --- ShadowTLS ---------------------------------------------------------------

// shadowTLSMethods is the inner Shadowsocks 2022 AEAD ciphers ShadowTLS carries.
// Only the 2022 methods are offered: they are the ones with per-user keys, which
// is how each device is metered beneath the cover.
var shadowTLSMethods = []string{"2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm", "2022-blake3-chacha20-poly1305"}

// shadowTLSWildcard is how the cover answers an SNI it was not configured for.
// Empty and "off" both leave it off (the inbound only ever presents its one
// handshake site); "authed" relays an authenticated client's requested SNI to
// that real site, "all" relays every connection's. Off is the safe default.
var shadowTLSWildcard = []string{"", "off", "authed", "all"}

// ShadowTLSHandshake is the real site whose TLS handshake ShadowTLS presents, so
// a probe that is not a client is handed that site and sees nothing of a proxy.
type ShadowTLSHandshake struct {
	Server string `json:"server,omitempty"`
	Port   int    `json:"port,omitempty"`
}

// ShadowTLSParams is a ShadowTLS v3 inbound with an inner Shadowsocks 2022
// inbound beneath it. ShadowTLS is the cover: it answers the real site's TLS
// handshake and relays the Shadowsocks proxy underneath, which is what moves and
// meters the traffic. The cover layer uses one shared password; each device's
// identity is its inner Shadowsocks per-user key (its account's Secret), so
// metering lives cleanly on the inner inbound. The cover password and the
// Shadowsocks server key are the inbound's, drawn on create. Every field is
// omitempty so an untouched inbound carries none of it.
type ShadowTLSParams struct {
	Handshake ShadowTLSHandshake `json:"handshake,omitzero"`
	// CoverPassword is the shared ShadowTLS secret that gates the cover layer,
	// the panel's to draw on create.
	CoverPassword string `json:"coverPassword,omitempty"`
	// Method is the inner Shadowsocks 2022 AEAD; its key length sets the key
	// lengths. Empty defaults to 2022-blake3-aes-128-gcm.
	Method string `json:"method,omitempty"`
	// ServerKey is the inner Shadowsocks server pre-shared key (the iPSK), the
	// panel's to draw on create; base64 of the method's key length.
	ServerKey string `json:"serverKey,omitempty"`
	// WildcardSNI lets one cover port stand in for any SNI a client asks for,
	// relaying that client's own requested name to the real site rather than the
	// one fixed handshake target. Empty or "off" keeps the single fixed cover.
	WildcardSNI string `json:"wildcardSni,omitempty"`
	// RelaxedMode turns ShadowTLS strict mode off. The cover runs strict by
	// default (the stored zero value), which rejects clients that do not speak
	// the v3 strict handshake; relaxing it accepts them at a little less safety.
	RelaxedMode bool `json:"relaxedMode,omitempty"`
	// HandshakeForServerName routes specific SNIs to their own handshake target,
	// so a client asking for one name is relayed to a site that actually serves
	// it instead of the single default cover. Empty leaves only the default.
	HandshakeForServerName []ShadowTLSSNIHandshake `json:"handshakeForServerName,omitempty"`
}

// ShadowTLSSNIHandshake binds one requested server name to its own handshake
// target, for the per-SNI handshake map.
type ShadowTLSSNIHandshake struct {
	ServerName string `json:"serverName"`
	Server     string `json:"server,omitempty"`
	Port       int    `json:"port,omitempty"`
}

// Normalize settles the handshake target and the inner method so an untouched
// inbound is served a sensible, complete way.
func (p *ShadowTLSParams) Normalize() {
	p.Handshake.Server = strings.TrimSpace(p.Handshake.Server)
	if p.Handshake.Server == "" {
		// A widely reachable, always-up TLS site is the neutral default cover;
		// the operator can point it at one that fits their traffic story.
		p.Handshake.Server = "www.microsoft.com"
	}
	if p.Handshake.Port == 0 {
		p.Handshake.Port = 443
	}
	if p.Method == "" {
		p.Method = "2022-blake3-aes-128-gcm"
	}
	p.WildcardSNI = strings.TrimSpace(p.WildcardSNI)
	if p.WildcardSNI == "off" {
		// "off" and unset are the same inbound; store the unset form so the
		// config generates the same bytes either way.
		p.WildcardSNI = ""
	}
	// Tidy the per-SNI handshakes: trim each, default the port, and drop the
	// blank rows an operator left behind, so the stored list is clean.
	cleaned := p.HandshakeForServerName[:0]
	for _, h := range p.HandshakeForServerName {
		h.ServerName = strings.TrimSpace(h.ServerName)
		h.Server = strings.TrimSpace(h.Server)
		if h.ServerName == "" {
			continue
		}
		if h.Server != "" && h.Port == 0 {
			h.Port = 443
		}
		cleaned = append(cleaned, h)
	}
	if len(cleaned) == 0 {
		p.HandshakeForServerName = nil
	} else {
		p.HandshakeForServerName = cleaned
	}
}

// ValidateShape checks everything except the secrets the panel draws on create
// (the cover password and the Shadowsocks server key).
func (p ShadowTLSParams) ValidateShape() error {
	if p.Method != "" && !slices.Contains(shadowTLSMethods, p.Method) {
		return fmt.Errorf("shadowtls: unknown inner shadowsocks method %q", p.Method)
	}
	if p.Handshake.Port < 0 || p.Handshake.Port > 65535 {
		return fmt.Errorf("shadowtls: handshake port out of range")
	}
	if !slices.Contains(shadowTLSWildcard, p.WildcardSNI) {
		return fmt.Errorf("shadowtls: unknown wildcard sni mode %q", p.WildcardSNI)
	}
	for _, h := range p.HandshakeForServerName {
		if strings.TrimSpace(h.ServerName) == "" {
			return fmt.Errorf("shadowtls: a per-SNI handshake needs a server name")
		}
		if h.Port < 0 || h.Port > 65535 {
			return fmt.Errorf("shadowtls: per-SNI handshake port out of range for %q", h.ServerName)
		}
	}
	return nil
}
