// Package xraylink renders a native xray inbound and a device as the
// vless:// link every proxy app imports -- v2rayNG, v2rayN, Hiddify, NekoBox,
// Streisand. It is the client side of what xraygen writes the server side, the
// same inbound seen from the other end, so the two cannot disagree about a
// transport or a security layer.
package xraylink

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// clientFingerprint is the TLS fingerprint a client presents. Chrome's is the
// safe default Reality and TLS both expect; it is not a per-inbound choice
// worth a column yet.
const clientFingerprint = "chrome"

// VLESS is the device's link: its UUID at the inbound's address, with the
// stream and security the inbound serves as query parameters, and name as the
// label the app lists it under.
func VLESS(iface *model.Interface, acc *model.Account, name string) string {
	p := iface.Xray.V
	q := url.Values{}
	q.Set("encryption", "none")
	q.Set("type", str(p.Transport, string(model.XrayTCP)))
	q.Set("security", str(p.Security, string(model.XraySecurityNone)))
	if p.Flow != "" {
		q.Set("flow", p.Flow)
	}

	switch p.Transport {
	case model.XrayWS, model.XrayHTTPUpgrade, model.XrayXHTTP:
		if p.Path != "" {
			q.Set("path", p.Path)
		}
		if p.Host != "" {
			q.Set("host", p.Host)
		}
	case model.XrayGRPC:
		if p.ServiceName != "" {
			q.Set("serviceName", p.ServiceName)
		}
		q.Set("mode", "gun")
	}

	switch p.Security {
	case model.XraySecurityReality:
		if len(p.Reality.ServerNames) > 0 {
			q.Set("sni", p.Reality.ServerNames[0])
		}
		if p.Reality.PublicKey != "" {
			q.Set("pbk", p.Reality.PublicKey)
		}
		if len(p.Reality.ShortIDs) > 0 && p.Reality.ShortIDs[0] != "" {
			q.Set("sid", p.Reality.ShortIDs[0])
		}
		q.Set("fp", clientFingerprint)
	case model.XraySecurityTLS:
		sni := p.TLS.ServerName
		if sni == "" {
			sni = p.Host
		}
		if sni != "" {
			q.Set("sni", sni)
		}
		q.Set("fp", clientFingerprint)
	}

	host := hostport(iface.EndpointHost, iface.ListenPort)
	return fmt.Sprintf("vless://%s@%s?%s#%s", acc.Secret, host, q.Encode(), url.PathEscape(name))
}

// hostport joins a host and port, bracketing a bare IPv6 address.
func hostport(host string, port int) string {
	if host == "" {
		host = "127.0.0.1"
	}
	return host + ":" + strconv.Itoa(port)
}

// str is value, or fallback when value is empty.
func str[T ~string](value T, fallback string) string {
	if value == "" {
		return fallback
	}
	return string(value)
}
