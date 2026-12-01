package model

import (
	"fmt"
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
)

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
	// Flow belongs only to VLESS on a real TLS layer; carried anywhere else it
	// is a client-breaking mismatch, so it is cleared rather than trusted.
	if p.Variant != XrayVLESS || p.Security == XraySecurityNone {
		p.Flow = ""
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
	if p.Security == XraySecurityReality && p.Variant != XrayVLESS && p.Variant != XrayVMess {
		return fmt.Errorf("xray: reality is for vless or vmess, not %q", p.Variant)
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
	if p.Security == XraySecurityTLS && !p.TLS.UsePanelCert &&
		(strings.TrimSpace(p.TLS.Cert) == "" || strings.TrimSpace(p.TLS.Key) == "") {
		return fmt.Errorf("xray: tls needs a certificate, or the panel's own")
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
