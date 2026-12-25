// Package sblink renders a sing-box inbound and a device as the share link the
// proxy apps import -- hysteria2://, tuic://, anytls:// for NekoBox, Hiddify,
// v2rayN, Streisand. It is the client side of what singboxgen writes the server
// side, the same inbound seen from the other end, so the two cannot disagree.
package sblink

import (
	"encoding/json"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// Link is the device's link in the form its interface's protocol takes, or ""
// for a protocol with no link form yet.
func Link(iface *model.Interface, acc *model.Account, name string) string {
	switch iface.Protocol {
	case model.ProtocolHysteria2:
		return hysteria2(iface, acc, name)
	case model.ProtocolTUIC:
		return tuic(iface, acc, name)
	case model.ProtocolAnyTLS:
		return anytls(iface, acc, name)
	default:
		return ""
	}
}

// hostport is the inbound's dialable address: the interface's endpoint host and
// its listen port.
func hostport(iface *model.Interface) string {
	return net.JoinHostPort(dialHost(iface), strconv.Itoa(iface.ListenPort))
}

// dialHost is the interface's endpoint host bare. An IPv6 one is stored in
// brackets, which belong to the host:port form alone: joined as it is it came
// out in two pairs, and as a server name it is no name at all.
func dialHost(iface *model.Interface) string {
	if h := bare(iface.EndpointHost); h != "" {
		return h
	}
	return "127.0.0.1"
}

func bare(host string) string { return strings.Trim(strings.TrimSpace(host), "[]") }

// hysteria2 is the device's hysteria2:// link. The password is the device's
// secret; the query carries the SNI, whether to skip certificate verification
// (a self-drawn certificate is not trusted), and the obfuscation when it is on.
func hysteria2(iface *model.Interface, acc *model.Account, name string) string {
	p := iface.Hysteria2.V
	q := url.Values{}
	sni := strings.TrimSpace(p.TLS.ServerName)
	if sni == "" {
		sni = bare(iface.EndpointHost)
	}
	if sni != "" {
		q.Set("sni", sni)
	}
	// A self-signed or inline certificate the panel drew is not in any trust
	// store, so the client is told to accept it; a real certificate from files
	// is verified.
	if p.TLS.CertMode != model.SingboxCertFile {
		q.Set("insecure", "1")
	}
	// Named whichever it is. A link that left Gecko out imported as a server
	// with no obfuscation, which never connects and says nothing of why.
	if p.Obfs.Type != model.Hysteria2ObfsNone {
		q.Set("obfs", string(p.Obfs.Type))
		if p.Obfs.Password != "" {
			q.Set("obfs-password", p.Obfs.Password)
		}
	}
	u := url.URL{
		Scheme:   "hysteria2",
		User:     url.User(acc.Secret),
		Host:     hostport(iface),
		RawQuery: q.Encode(),
		Fragment: name,
	}
	return u.String()
}

// tuic is the device's tuic:// link. The user info is the UUID and its derived
// password; the query carries the SNI and ALPN, the congestion control and UDP
// relay mode the client should match, and whether to accept a self-drawn
// certificate.
func tuic(iface *model.Interface, acc *model.Account, name string) string {
	p := iface.TUIC.V
	q := url.Values{}
	sni := strings.TrimSpace(p.TLS.ServerName)
	if sni == "" {
		sni = bare(iface.EndpointHost)
	}
	if sni != "" {
		q.Set("sni", sni)
	}
	if len(p.TLS.ALPN) > 0 {
		q.Set("alpn", strings.Join(p.TLS.ALPN, ","))
	}
	if p.CongestionControl != "" {
		q.Set("congestion_control", p.CongestionControl)
	}
	if p.UDPRelayMode != "" {
		q.Set("udp_relay_mode", p.UDPRelayMode)
	}
	// A self-signed or inline certificate the panel drew is not in any trust
	// store, so the client is told to accept it; a real certificate from files
	// is verified.
	if p.TLS.CertMode != model.SingboxCertFile {
		q.Set("allow_insecure", "1")
	}
	u := url.URL{
		Scheme:   "tuic",
		User:     url.UserPassword(acc.Secret, model.TUICPassword(acc.Secret)),
		Host:     hostport(iface),
		RawQuery: q.Encode(),
		Fragment: name,
	}
	return u.String()
}

// anytls is the device's anytls:// link. The user info is the device's
// password; the query carries the SNI and ALPN (when the operator set one) and
// whether to accept a self-drawn certificate.
func anytls(iface *model.Interface, acc *model.Account, name string) string {
	p := iface.AnyTLS.V
	q := url.Values{}
	sni := strings.TrimSpace(p.TLS.ServerName)
	if sni == "" {
		sni = bare(iface.EndpointHost)
	}
	if sni != "" {
		q.Set("sni", sni)
	}
	if len(p.TLS.ALPN) > 0 {
		q.Set("alpn", strings.Join(p.TLS.ALPN, ","))
	}
	// A self-signed or inline certificate the panel drew is not in any trust
	// store, so the client is told to accept it; a real certificate from files
	// is verified.
	if p.TLS.CertMode != model.SingboxCertFile {
		q.Set("insecure", "1")
	}
	u := url.URL{
		Scheme:   "anytls",
		User:     url.User(acc.Secret),
		Host:     hostport(iface),
		RawQuery: q.Encode(),
		Fragment: name,
	}
	return u.String()
}

// ShadowTLSOutbounds renders a device's ShadowTLS profile as a sing-box outbound
// pair: a shadowsocks outbound carrying the proxy, detoured through a shadowtls
// outbound that dials the server under the cover of the handshake site. No
// single-line URI carries the pair, so this is what sing-box-based clients
// import. ok is false when the inbound has not been fully drawn yet.
func ShadowTLSOutbounds(iface *model.Interface, acc *model.Account, name string) ([]byte, bool) {
	p := iface.ShadowTLS.V
	if p.CoverPassword == "" || p.ServerKey == "" || acc.Secret == "" {
		return nil, false
	}
	host := dialHost(iface)
	const stlsTag = "shadowtls-out"
	outbounds := []any{
		// The proxy the client selects: Shadowsocks 2022, its password the
		// server key joined to this device's key, detoured through ShadowTLS.
		map[string]any{
			"type":     "shadowsocks",
			"tag":      name,
			"method":   p.Method,
			"password": p.ServerKey + ":" + acc.Secret,
			"detour":   stlsTag,
		},
		// The cover dialer: ShadowTLS v3 presenting the handshake site's name.
		map[string]any{
			"type":        "shadowtls",
			"tag":         stlsTag,
			"server":      host,
			"server_port": iface.ListenPort,
			"version":     3,
			"password":    p.CoverPassword,
			"tls": map[string]any{
				"enabled":     true,
				"server_name": p.Handshake.Server,
			},
		},
	}
	body, err := json.MarshalIndent(map[string]any{"outbounds": outbounds}, "", "  ")
	if err != nil {
		return nil, false
	}
	return body, true
}
