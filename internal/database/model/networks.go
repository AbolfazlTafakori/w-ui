package model

import (
	"net/netip"
	"slices"
	"strings"
)

// Networks is what an interface takes on its own port, "tcp", "udp" or both.
// The port checks, the clash between two tunnels and the server's firewall all
// ask here, so none of them can believe an inbound listens on another network
// than it does.
func (i Interface) Networks() []string {
	switch i.Protocol {
	case ProtocolPPTP, ProtocolAnyTLS, ProtocolShadowTLS:
		return []string{"tcp"}
	case ProtocolOpenVPN:
		if i.OpenVPN.V.Transport == "tcp" {
			return []string{"tcp"}
		}
	case ProtocolOpenConnect:
		if i.OpenConnect.V.DTLS {
			return []string{"tcp", "udp"}
		}
		return []string{"tcp"}
	case ProtocolXrayNative:
		return i.Xray.V.Networks()
	}
	return []string{"udp"}
}

// Networks is what a native xray inbound listens on. Everything xray serves is
// over TCP but for mKCP; Shadowsocks, which carries UDP on the same number
// unless the operator pinned it to one; and XHTTP offering HTTP/3 alone, which
// xray then serves over QUIC and nothing else.
func (p XrayParams) Networks() []string {
	switch {
	case p.Variant == XrayShadowsocks:
		if p.SSNetwork == "tcp" || p.SSNetwork == "udp" {
			return []string{p.SSNetwork}
		}
		return []string{"tcp", "udp"}
	case p.Transport == XrayKCP:
		return []string{"udp"}
	case p.Transport == XrayXHTTP && p.Security == XraySecurityTLS && slices.Equal(p.TLS.ALPN, []string{"h3"}):
		return []string{"udp"}
	}
	return []string{"tcp"}
}

// ListensLocally reports whether an inbound is bound to this machine alone,
// behind a web server or another proxy on it: nothing outside reaches it, so
// nothing is to be let in for it.
func (p XrayParams) ListensLocally() bool {
	a, err := netip.ParseAddr(strings.TrimSpace(p.Listen))
	return err == nil && a.IsLoopback()
}

// TLSName is the name a client asks a TLS inbound for, and so the one its
// certificate has to be for: the server name, else the transport's host, else
// the address it dials.
func (p XrayParams) TLSName(endpointHost string) string {
	for _, n := range []string{p.TLS.ServerName, p.Host, endpointHost} {
		if n = strings.TrimSpace(n); n != "" {
			return strings.Trim(n, "[]")
		}
	}
	return ""
}

// WantsPanelCert reports whether an inbound is to carry the panel's own
// certificate.
func (p XrayParams) WantsPanelCert() bool {
	return p.Security == XraySecurityTLS && p.TLS.UsePanelCert
}

// Overlay says a protocol gives its devices addresses of its own. xray and the
// sing-box ones only relay: the subnet on their row is the panel's bookkeeping.
func (p Protocol) Overlay() bool { return p != ProtocolXrayNative && !p.BySingbox() }
