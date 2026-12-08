package model

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"strings"
)

// xrayVariants, xrayTransports and xraySecurities are the values the panel's
// own xray inbound may take. Kept beside Validate so the check and the set it
// checks against cannot drift.
var (
	xrayVariants   = []XrayVariant{XrayVLESS, XrayVMess, XrayTrojan, XrayShadowsocks}
	xrayTransports = []XrayTransport{XrayTCP, XrayWS, XrayGRPC, XrayHTTPUpgrade, XrayXHTTP, XrayKCP}
	xraySecurities = []XraySecurity{XraySecurityNone, XraySecurityTLS, XraySecurityReality}
	// The networks Reality may wrap: it needs a stream it can read a TLS
	// ClientHello out of, which the UDP and WebSocket transports are not.
	xrayRealityNetworks = []XrayTransport{XrayTCP, XrayGRPC, XrayXHTTP}
	// The mKCP camouflage headers, which disguise the UDP packets as something
	// a network expects to see.
	xrayKCPHeaders = []string{"none", "srtp", "utp", "wechat-video", "dtls", "wireguard"}
	// How an xhttp stream carries its data.
	xrayXHTTPModes = []string{"auto", "packet-up", "stream-up", "stream-one"}
	// Only the AES 2022 methods: they alone take more than one user, which a
	// panel's inbound always has. chacha20 is single-user, so it is left out.
	xraySSMethods = []string{"2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm"}
	// The uTLS browser fingerprints a client may present on a TLS or Reality
	// handshake, so it looks like a real browser's.
	xrayFingerprints = []string{"chrome", "firefox", "safari", "ios", "android", "edge", "360", "qq", "random", "randomized"}
	// The protocols a TLS inbound may offer.
	xrayALPNs = []string{"h2", "http/1.1", "h3"}
	// The TLS versions an inbound may pin its floor or ceiling to.
	xrayTLSVersions = []string{"1.0", "1.1", "1.2", "1.3"}

	// Sockopt enums: the transparent-proxy modes, the congestion algorithms, and
	// the per-connection domain-resolution strategies xray's sockopt accepts.
	xraySockoptTProxy      = []string{"off", "redirect", "tproxy"}
	xraySockoptCongestion  = []string{"bbr", "cubic", "reno"}
	xraySockoptDomainStrat = []string{"AsIs", "UseIP", "UseIPv4", "UseIPv6", "UseIPv6v4", "UseIPv4v6", "ForceIP", "ForceIPv4", "ForceIPv6", "ForceIPv6v4", "ForceIPv4v6"}
	// The port-allocation strategies an inbound may take: the single fixed port,
	// or a rotating span of ports.
	xrayAllocateStrategies = []string{"always", "random"}
	// What a fronting external proxy may do to the security a link advertises:
	// keep the inbound's (""), speak plain ("none"), or terminate TLS ("tls").
	xrayForceTls = []string{"none", "tls"}

	// Routing. The domain-resolution strategies xray routing takes, the DNS
	// query strategies, the networks a rule may name, the sniffed protocols a
	// rule may match, and the outbound protocols the panel lets an operator add.
	xrayDomainStrategies = []string{"AsIs", "IPIfNonMatch", "IPOnDemand"}
	xrayQueryStrategies  = []string{"UseIP", "UseIPv4", "UseIPv6"}
	xrayRuleNetworks     = []string{"tcp", "udp", "tcp,udp"}
	xrayRuleProtocols    = []string{"http", "tls", "quic", "bittorrent"}
	// The protocols an inbound's sniffer may inspect.
	xraySniffDestOverride = []string{"http", "tls", "quic", "fakedns"}
	xrayOutboundProtos    = []string{"freedom", "blackhole", "dns", "vless", "vmess", "trojan", "shadowsocks", "socks", "http", "wireguard", "loopback"}
	// Tags the generated config reserves, so an operator outbound cannot shadow
	// the control inbound's outbound or the two built-ins a rule may always name.
	xrayReservedTags = []string{"api", "direct", "block"}
)

// XrayEmail is a device's stable stats and routing key in xray, derived from
// its account id. It is what the agent reads usage against and what a routing
// rule's "user" selector names; it is not a real address. Kept here so the
// driver that writes it and the routing projector that references it cannot
// drift apart.
func XrayEmail(accountID uint) string { return fmt.Sprintf("acct-%d@wui", accountID) }

// XrayFingerprints is the uTLS fingerprints a native inbound offers.
func XrayFingerprints() []string { return append([]string(nil), xrayFingerprints...) }

// DefaultXrayFingerprint is what an inbound uses when none is chosen.
const DefaultXrayFingerprint = "chrome"

// XraySSMethods is the Shadowsocks ciphers a native inbound offers.
func XraySSMethods() []string { return append([]string(nil), xraySSMethods...) }

// Normalize fills the defaults a half-specified inbound leaves out, so a
// caller may send only what it cares about. It does not reject anything; that
// is Validate's job, run after.
func (p *XrayParams) Normalize() {
	if p.Variant == "" {
		p.Variant = XrayVLESS
	}
	if p.Transport == "" {
		p.Transport = XrayTCP
	}
	if p.Security == "" {
		// VLESS without a security layer is pointless, and Reality is the
		// reason the native engine exists; but defaulting to it would need keys
		// the caller has not supplied, so the neutral default is plain TLS.
		p.Security = XraySecurityTLS
	}
	if p.Variant == XrayShadowsocks {
		// Shadowsocks has its own encryption and is served over plain TCP; a
		// security or transport set on it would be a mismatch, so it is fixed.
		p.Security = XraySecurityNone
		p.Transport = XrayTCP
		if p.Method == "" {
			p.Method = xraySSMethods[0]
		}
	}
	// Reality is VLESS's and Trojan's: the vision flow rides VLESS, and Trojan
	// is the other protocol the ecosystem pairs Reality with. On VMess (or any
	// other) it is a mismatch, so fall back to plain TLS rather than carry a
	// security the variant cannot present.
	if p.Security == XraySecurityReality && p.Variant != XrayVLESS && p.Variant != XrayTrojan {
		p.Security = XraySecurityTLS
	}
	// Post-quantum is Reality's alone; off any other security it is meaningless,
	// so it and its pair are cleared rather than carried into a config that would
	// never read them.
	if p.Security != XraySecurityReality {
		p.Reality.PostQuantum = false
		p.Reality.MLDSA65Seed = ""
		p.Reality.MLDSA65Verify = ""
	}
	// Flow belongs only to VLESS on a real TLS layer; carried anywhere else it
	// is a client-breaking mismatch, so it is cleared rather than trusted.
	// Turning flow off explicitly clears it too, so the stored inbound and the
	// toggle never disagree.
	if p.Variant != XrayVLESS || p.Security == XraySecurityNone || p.DisableFlow {
		p.Flow = ""
	}
	// A random port span needs a refresh interval and a port count; xray rejects
	// the strategy without them, so fill the panel's defaults when the operator
	// turned it on but left the numbers blank. "always" is the single fixed port
	// and carries neither, so clear any that lingered from a toggle.
	switch p.Allocate.Strategy {
	case "random":
		if p.Allocate.Refresh == 0 {
			p.Allocate.Refresh = 5
		}
		if p.Allocate.Concurrency == 0 {
			p.Allocate.Concurrency = 3
		}
	case "always", "":
		p.Allocate.Refresh = 0
		p.Allocate.Concurrency = 0
	}
	// Each external-proxy front is trimmed, and "same" (keep the inbound's
	// security) is stored as the empty default so the form and the record agree.
	for i := range p.ExternalProxy {
		e := &p.ExternalProxy[i]
		e.Dest = strings.TrimSpace(e.Dest)
		e.SNI = strings.TrimSpace(e.SNI)
		e.Remark = strings.TrimSpace(e.Remark)
		if e.ForceTls == "same" {
			e.ForceTls = ""
		}
	}
	// A fingerprint is a TLS/Reality handshake's; plain and Shadowsocks have no
	// handshake to shape, so it is cleared there and defaulted where it applies.
	if p.Security == XraySecurityTLS || p.Security == XraySecurityReality {
		if p.Fingerprint == "" {
			p.Fingerprint = DefaultXrayFingerprint
		}
	} else {
		p.Fingerprint = ""
	}
}

// ValidateShape checks everything about an inbound except the keys the panel
// itself generates: the variant, transport and security are known and go
// together, and the operator-supplied pieces are present. It is what the
// create path runs before the panel fills a Reality inbound's key pair.
func (p XrayParams) ValidateShape() error {
	if !slices.Contains(xrayVariants, p.Variant) {
		return fmt.Errorf("xray: unknown variant %q", p.Variant)
	}
	if !slices.Contains(xrayTransports, p.Transport) {
		return fmt.Errorf("xray: unknown transport %q", p.Transport)
	}
	if !slices.Contains(xraySecurities, p.Security) {
		return fmt.Errorf("xray: unknown security %q", p.Security)
	}
	if p.Security == XraySecurityReality && p.Variant != XrayVLESS && p.Variant != XrayTrojan {
		return fmt.Errorf("xray: reality is for vless or trojan, not %q", p.Variant)
	}
	if p.Security == XraySecurityReality && !slices.Contains(xrayRealityNetworks, p.Transport) {
		return fmt.Errorf("xray: reality cannot wrap the %q transport", p.Transport)
	}
	if p.Transport == XrayKCP && p.HeaderType != "" && !slices.Contains(xrayKCPHeaders, p.HeaderType) {
		return fmt.Errorf("xray: unknown mkcp header %q", p.HeaderType)
	}
	if p.Transport == XrayXHTTP && p.XHTTPMode != "" && !slices.Contains(xrayXHTTPModes, p.XHTTPMode) {
		return fmt.Errorf("xray: unknown xhttp mode %q", p.XHTTPMode)
	}
	if p.VlessEnc.On && p.Variant != XrayVLESS {
		return fmt.Errorf("xray: VLESS Encryption is for vless, not %q", p.Variant)
	}
	if p.TLS.ECH.On {
		if p.Security != XraySecurityTLS {
			return fmt.Errorf("xray: ECH is a TLS feature, not for %q", p.Security)
		}
		if strings.TrimSpace(p.TLS.ECH.PublicName) == "" {
			return fmt.Errorf("xray: ECH needs a public (cover) name")
		}
	}
	if strings.TrimSpace(p.FallbackDest) != "" {
		// A fallback is a raw-TCP handoff, so it is VLESS or Trojan over tcp:
		// the variants and the transport that carry the connection unwrapped.
		if p.Variant != XrayVLESS && p.Variant != XrayTrojan {
			return fmt.Errorf("xray: a fallback is for vless or trojan, not %q", p.Variant)
		}
		if p.Transport != XrayTCP {
			return fmt.Errorf("xray: a fallback needs the tcp transport")
		}
	}
	if p.Variant == XrayShadowsocks {
		if !slices.Contains(xraySSMethods, p.Method) {
			return fmt.Errorf("xray: shadowsocks needs one of its AES 2022 ciphers, not %q", p.Method)
		}
		// Shadowsocks carries its own encryption and has no TLS handshake to
		// wrap, and xray serves it over plain TCP.
		if p.Security != XraySecurityNone {
			return fmt.Errorf("xray: shadowsocks takes no transport security")
		}
		if p.Transport != XrayTCP {
			return fmt.Errorf("xray: shadowsocks is served over tcp")
		}
	}
	if p.Security == XraySecurityReality {
		if strings.TrimSpace(p.Reality.Dest) == "" {
			return fmt.Errorf("xray: reality needs a dest to borrow a handshake from")
		}
		if len(p.Reality.ServerNames) == 0 {
			return fmt.Errorf("xray: reality needs at least one server name")
		}
	}
	if p.Security == XraySecurityTLS && !p.TLS.UsePanelCert {
		inline := strings.TrimSpace(p.TLS.Cert) != "" && strings.TrimSpace(p.TLS.Key) != ""
		file := strings.TrimSpace(p.TLS.CertFile) != "" && strings.TrimSpace(p.TLS.KeyFile) != ""
		if !inline && !file {
			return fmt.Errorf("xray: tls needs a certificate, or the panel's own")
		}
	}
	for _, v := range []string{p.TLS.MinVersion, p.TLS.MaxVersion} {
		if v != "" && !slices.Contains(xrayTLSVersions, v) {
			return fmt.Errorf("xray: unknown tls version %q", v)
		}
	}
	if p.Reality.Xver != 0 && p.Reality.Xver != 1 && p.Reality.Xver != 2 {
		return fmt.Errorf("xray: reality xver is 0, 1 or 2, not %d", p.Reality.Xver)
	}
	for _, d := range p.SniffingOpts.DestOverride {
		if !slices.Contains(xraySniffDestOverride, d) {
			return fmt.Errorf("xray: unknown sniffing target %q", d)
		}
	}
	if p.SSNetwork != "" && !slices.Contains(xrayRuleNetworks, p.SSNetwork) {
		return fmt.Errorf("xray: unknown shadowsocks network %q", p.SSNetwork)
	}
	for _, f := range p.Fallbacks {
		if f.ALPN != "" && !slices.Contains(xrayALPNs, f.ALPN) {
			return fmt.Errorf("xray: unknown fallback alpn %q", f.ALPN)
		}
		if f.Xver != 0 && f.Xver != 1 && f.Xver != 2 {
			return fmt.Errorf("xray: fallback xver is 0, 1 or 2, not %d", f.Xver)
		}
	}
	if p.Flow != "" {
		if p.Variant != XrayVLESS || p.Security == XraySecurityNone {
			return fmt.Errorf("xray: a flow is for vless over tls or reality, not %q/%q", p.Variant, p.Security)
		}
		if p.Flow != "xtls-rprx-vision" {
			return fmt.Errorf("xray: unknown flow %q", p.Flow)
		}
	}
	if p.Fingerprint != "" && !slices.Contains(xrayFingerprints, p.Fingerprint) {
		return fmt.Errorf("xray: unknown fingerprint %q", p.Fingerprint)
	}
	for _, a := range p.TLS.ALPN {
		if !slices.Contains(xrayALPNs, a) {
			return fmt.Errorf("xray: unknown alpn %q", a)
		}
	}
	if p.RoutingMode != "" && p.RoutingMode != XrayRoutingGlobal && p.RoutingMode != XrayRoutingCustom {
		return fmt.Errorf("xray: unknown routing mode %q", p.RoutingMode)
	}
	if err := p.Stream.validate(); err != nil {
		return err
	}
	if err := p.Allocate.validate(); err != nil {
		return err
	}
	for i := range p.ExternalProxy {
		if err := p.ExternalProxy[i].validate(); err != nil {
			return fmt.Errorf("xray: external proxy %d: %w", i+1, err)
		}
	}
	// The inbound's own routing is validated whenever it is carried; under
	// "global" it is ignored at generation but still kept, so a round-trip
	// through the form does not have to discard it.
	if err := p.Routing.validate(); err != nil {
		return err
	}
	if err := p.Geo.validate(); err != nil {
		return err
	}
	if err := p.Raw.validate(); err != nil {
		return err
	}
	if p.Listen != "" {
		if _, err := netip.ParseAddr(p.Listen); err != nil {
			return fmt.Errorf("xray: listen address %q is not an IP", p.Listen)
		}
	}
	if err := p.Sub.validate(); err != nil {
		return err
	}
	return nil
}

// validate checks the subscription presentation: the share-address strategy is
// one of the known ones, a custom strategy carries a bare host (no scheme, port
// or path), and the sort order is not negative. A zero XraySub passes.
func (s XraySub) validate() error {
	switch s.AddrStrategy {
	case "", XraySubAddrNode, XraySubAddrListen, XraySubAddrCustom:
	default:
		return fmt.Errorf("xray: unknown share address strategy %q", s.AddrStrategy)
	}
	if s.AddrStrategy == XraySubAddrCustom && strings.TrimSpace(s.Addr) == "" {
		return fmt.Errorf("xray: a custom share address needs an address")
	}
	if a := strings.TrimSpace(s.Addr); a != "" {
		if strings.Contains(a, "://") || strings.ContainsAny(a, "/?#@ ") {
			return fmt.Errorf("xray: a share address is a host only, no scheme, port or path")
		}
	}
	if s.SortIndex < 0 {
		return fmt.Errorf("xray: subscription sort order cannot be negative")
	}
	return nil
}

// validate checks the operator's raw escape hatch: each section it carries must
// be a JSON object (or empty), so a deep-merge onto the generated inbound can
// only add or replace keys, never turn a block into an array or a bare value. A
// zero XrayRaw merges nothing and passes.
func (r XrayRaw) validate() error {
	if err := jsonObjectOrEmpty(r.Settings); err != nil {
		return fmt.Errorf("xray: raw settings: %w", err)
	}
	if err := jsonObjectOrEmpty(r.Stream); err != nil {
		return fmt.Errorf("xray: raw streamSettings: %w", err)
	}
	if err := jsonObjectOrEmpty(r.Sniffing); err != nil {
		return fmt.Errorf("xray: raw sniffing: %w", err)
	}
	return nil
}

// validate checks the extra stream tuning: the xhttp extra is an object or
// empty, and the sockopt enums are known. A zero XrayStream passes silently, so
// an inbound that never set one is never held to these.
func (s XrayStream) validate() error {
	if err := jsonObjectOrEmpty(s.XHTTPExtra); err != nil {
		return fmt.Errorf("xray: xhttp extra: %w", err)
	}
	so := s.Sockopt
	if so.TProxy != "" && !slices.Contains(xraySockoptTProxy, so.TProxy) {
		return fmt.Errorf("xray: unknown sockopt tproxy %q", so.TProxy)
	}
	if so.TCPCongestion != "" && !slices.Contains(xraySockoptCongestion, so.TCPCongestion) {
		return fmt.Errorf("xray: unknown sockopt tcpcongestion %q", so.TCPCongestion)
	}
	if so.DomainStrategy != "" && !slices.Contains(xraySockoptDomainStrat, so.DomainStrategy) {
		return fmt.Errorf("xray: unknown sockopt domainStrategy %q", so.DomainStrategy)
	}
	return nil
}

// validate checks the port-allocation policy: the strategy is one of the known
// ones, and neither the refresh interval nor the port count is negative. A zero
// XrayAllocate passes without a word, so an inbound on its single fixed port is
// never held to these.
func (a XrayAllocate) validate() error {
	if a.Strategy != "" && !slices.Contains(xrayAllocateStrategies, a.Strategy) {
		return fmt.Errorf("xray: unknown allocate strategy %q", a.Strategy)
	}
	if a.Refresh < 0 {
		return fmt.Errorf("xray: allocate refresh cannot be negative")
	}
	if a.Concurrency < 0 {
		return fmt.Errorf("xray: allocate concurrency cannot be negative")
	}
	return nil
}

// validate checks one external-proxy front: it has a destination to dial, its
// port is in range, and its security override and TLS face are known values.
func (e XrayExternalProxy) validate() error {
	if strings.TrimSpace(e.Dest) == "" {
		return fmt.Errorf("a front needs a destination to dial")
	}
	if e.Port < 0 || e.Port > 65535 {
		return fmt.Errorf("port %d is out of range", e.Port)
	}
	if e.ForceTls != "" && !slices.Contains(xrayForceTls, e.ForceTls) {
		return fmt.Errorf("unknown forceTls %q", e.ForceTls)
	}
	if e.Fingerprint != "" && !slices.Contains(xrayFingerprints, e.Fingerprint) {
		return fmt.Errorf("unknown fingerprint %q", e.Fingerprint)
	}
	for _, a := range e.ALPN {
		if !slices.Contains(xrayALPNs, a) {
			return fmt.Errorf("unknown alpn %q", a)
		}
	}
	return nil
}

// validate checks the geo-data policy: the mode is one of the two known ones,
// and an auto source, if given, is an http(s) URL. A zero XrayGeo (manual, no
// source) passes.
func (g XrayGeo) validate() error {
	if g.Mode != "" && g.Mode != XrayGeoAuto && g.Mode != XrayGeoManual {
		return fmt.Errorf("xray: unknown geo mode %q", g.Mode)
	}
	if s := strings.TrimSpace(g.Source); s != "" {
		if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
			return fmt.Errorf("xray: geo source must be an http or https URL")
		}
	}
	return nil
}

// validate checks the routing policy: the strategies are known, every outbound
// has a unique, unreserved tag and a known protocol, and every rule points at a
// tag that exists. A zero XrayRouting passes without a word, so an inbound that
// never set one is never held to these.
func (r XrayRouting) validate() error {
	if r.DomainStrategy != "" && !slices.Contains(xrayDomainStrategies, r.DomainStrategy) {
		return fmt.Errorf("xray: unknown routing domainStrategy %q", r.DomainStrategy)
	}
	// The tags a rule may name: the two built-ins, plus each operator outbound.
	tags := map[string]bool{"direct": true, "block": true}
	for _, o := range r.Outbounds {
		tag := strings.TrimSpace(o.Tag)
		if tag == "" {
			return fmt.Errorf("xray: an outbound has no tag")
		}
		if slices.Contains(xrayReservedTags, tag) {
			return fmt.Errorf("xray: outbound tag %q is reserved", tag)
		}
		if tags[tag] {
			return fmt.Errorf("xray: duplicate outbound tag %q", tag)
		}
		if !slices.Contains(xrayOutboundProtos, o.Protocol) {
			return fmt.Errorf("xray: outbound %q has unknown protocol %q", tag, o.Protocol)
		}
		if err := jsonObjectOrEmpty(o.Settings); err != nil {
			return fmt.Errorf("xray: outbound %q settings: %w", tag, err)
		}
		if err := jsonObjectOrEmpty(o.Stream); err != nil {
			return fmt.Errorf("xray: outbound %q streamSettings: %w", tag, err)
		}
		tags[tag] = true
	}
	for i, rule := range r.Rules {
		if strings.TrimSpace(rule.OutboundTag) == "" {
			return fmt.Errorf("xray: routing rule %d has no outbound", i+1)
		}
		if !tags[rule.OutboundTag] {
			return fmt.Errorf("xray: routing rule %d names unknown outbound %q", i+1, rule.OutboundTag)
		}
		if rule.Network != "" && !slices.Contains(xrayRuleNetworks, rule.Network) {
			return fmt.Errorf("xray: routing rule %d has unknown network %q", i+1, rule.Network)
		}
		for _, proto := range rule.Protocol {
			if !slices.Contains(xrayRuleProtocols, proto) {
				return fmt.Errorf("xray: routing rule %d names unknown protocol %q", i+1, proto)
			}
		}
	}
	if r.DNS.QueryStrategy != "" && !slices.Contains(xrayQueryStrategies, r.DNS.QueryStrategy) {
		return fmt.Errorf("xray: unknown dns queryStrategy %q", r.DNS.QueryStrategy)
	}
	return nil
}

// jsonObjectOrEmpty accepts an empty RawMessage or one that is a JSON object,
// and rejects anything else -- an array, a bare value, malformed JSON -- so an
// outbound cannot carry settings xray would never read as settings.
func jsonObjectOrEmpty(raw []byte) error {
	if len(raw) == 0 {
		return nil
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return fmt.Errorf("not a JSON object: %w", err)
	}
	return nil
}

// Validate is ValidateShape and the keys too: the whole inbound, as the agent
// needs it. Whether the keys actually work is the driver's to find out.
func (p XrayParams) Validate() error {
	if err := p.ValidateShape(); err != nil {
		return err
	}
	if p.Security == XraySecurityReality &&
		(strings.TrimSpace(p.Reality.PrivateKey) == "" || strings.TrimSpace(p.Reality.PublicKey) == "") {
		return fmt.Errorf("xray: reality needs its key pair")
	}
	if p.Security == XraySecurityReality && p.Reality.PostQuantum &&
		(strings.TrimSpace(p.Reality.MLDSA65Seed) == "" || strings.TrimSpace(p.Reality.MLDSA65Verify) == "") {
		return fmt.Errorf("xray: reality post-quantum needs its ml-dsa-65 pair")
	}
	if p.Variant == XrayShadowsocks && strings.TrimSpace(p.SSPassword) == "" {
		return fmt.Errorf("xray: shadowsocks needs its server key")
	}
	if p.VlessEnc.On && (strings.TrimSpace(p.VlessEnc.PrivateKey) == "" || strings.TrimSpace(p.VlessEnc.PublicKey) == "") {
		return fmt.Errorf("xray: VLESS Encryption needs its key pair")
	}
	if p.TLS.ECH.On && (strings.TrimSpace(p.TLS.ECH.ConfigList) == "" || strings.TrimSpace(p.TLS.ECH.ServerKeys) == "") {
		return fmt.Errorf("xray: ECH needs its key pair")
	}
	return nil
}
