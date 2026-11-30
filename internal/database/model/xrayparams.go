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
	xrayTransports = []XrayTransport{XrayTCP, XrayWS, XrayGRPC, XrayHTTPUpgrade, XrayXHTTP}
	xraySecurities = []XraySecurity{XraySecurityNone, XraySecurityTLS, XraySecurityReality}
)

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
	// Flow belongs only to VLESS on a real TLS layer; carried anywhere else it
	// is a client-breaking mismatch, so it is cleared rather than trusted.
	if p.Variant != XrayVLESS || p.Security == XraySecurityNone {
		p.Flow = ""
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
	if p.Variant == XrayShadowsocks && strings.TrimSpace(p.Method) == "" {
		return fmt.Errorf("xray: shadowsocks needs a cipher method")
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
	return nil
}
