// Package xraylink renders a native xray inbound and a device as the link every
// proxy app imports -- vless://, vmess://, trojan:// for v2rayNG, v2rayN,
// Hiddify, NekoBox, Streisand. It is the client side of what xraygen writes the
// server side, the same inbound seen from the other end, so the two cannot
// disagree about a transport or a security layer.
package xraylink

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// clientFingerprint is the TLS fingerprint a client presents. Chrome's is the
// safe default Reality and TLS both expect.
const clientFingerprint = "chrome"

// Link is the device's link in the form its inbound's variant takes.
func Link(iface *model.Interface, acc *model.Account, name string) string {
	switch iface.Xray.V.Variant {
	case model.XrayVMess:
		return vmess(iface, acc, name)
	case model.XrayTrojan:
		return trojan(iface, acc, name)
	case model.XrayShadowsocks:
		return shadowsocks(iface, acc, name)
	default:
		return VLESS(iface, acc, name)
	}
}

// Links is the inbound's own link, then one per external-proxy front: the same
// device and transport, but dialing the front's address and showing the
// security that front terminates. An inbound with no fronts returns just its own
// link, so a subscription is unchanged until the operator adds one.
func Links(iface *model.Interface, acc *model.Account, name string) []string {
	out := []string{Link(iface, acc, name)}
	for _, ep := range iface.Xray.V.ExternalProxy {
		if strings.TrimSpace(ep.Dest) == "" {
			continue
		}
		out = append(out, Link(frontedIface(iface, ep), acc, frontLabel(name, ep)))
	}
	return out
}

// frontLabel appends the front's remark to the link's label, so a client tells
// the fronts apart; without a remark the base name stands.
func frontLabel(name string, ep model.XrayExternalProxy) string {
	if r := strings.TrimSpace(ep.Remark); r != "" {
		return name + " · " + r
	}
	return name
}

// frontedIface is the inbound as one external-proxy front advertises it: the
// front's address and port in place of the inbound's own, the node strategy so
// shareHost dials that address, and the security face the front terminates. The
// copy is deep in the one field it rewrites (the params value), so the caller's
// inbound is untouched.
func frontedIface(iface *model.Interface, ep model.XrayExternalProxy) *model.Interface {
	fi := *iface
	p := iface.Xray.V
	fi.EndpointHost = strings.TrimSpace(ep.Dest)
	if ep.Port > 0 {
		fi.ListenPort = ep.Port
	}
	// The front's address wins, so the link advertises it and not the inbound's
	// own listen address or a custom host meant for the direct path.
	p.Sub.AddrStrategy = model.XraySubAddrNode
	switch ep.ForceTls {
	case "tls":
		// The front terminates TLS: the link shows a plain TLS face, not the
		// inbound's reality handshake, which the front has already stripped.
		p.Security = model.XraySecurityTLS
		p.Reality = model.XrayReality{}
	case "none":
		p.Security = model.XraySecurityNone
	}
	if ep.SNI != "" {
		p.TLS.ServerName = ep.SNI
		if p.Security == model.XraySecurityReality {
			p.Reality.ServerNames = []string{ep.SNI}
		}
	}
	if ep.Fingerprint != "" {
		p.Fingerprint = ep.Fingerprint
	}
	if len(ep.ALPN) > 0 {
		p.TLS.ALPN = append([]string(nil), ep.ALPN...)
	}
	fi.Xray.V = p
	return &fi
}

// shadowsocks is the device's SIP002 link. For a 2022 inbound the userinfo is
// base64url(method:serverKey:userKey): the client's key is the inbound's server
// key joined to the device's own, which is what makes one inbound serve many
// devices.
func shadowsocks(iface *model.Interface, acc *model.Account, name string) string {
	p := iface.Xray.V
	userinfo := base64.RawURLEncoding.EncodeToString([]byte(p.Method + ":" + p.SSPassword + ":" + acc.Secret))
	return fmt.Sprintf("ss://%s@%s#%s", userinfo, hostport(iface), url.PathEscape(name))
}

// streamQuery is the transport-and-security parameters a vless or trojan link
// carries, shared because the two read them the same way.
func streamQuery(p model.XrayParams) url.Values {
	q := url.Values{}
	q.Set("type", str(p.Transport, string(model.XrayTCP)))
	q.Set("security", str(p.Security, string(model.XraySecurityNone)))

	switch p.Transport {
	case model.XrayWS, model.XrayHTTPUpgrade, model.XrayXHTTP:
		if p.Path != "" {
			q.Set("path", p.Path)
		}
		if p.Host != "" {
			q.Set("host", p.Host)
		}
		if p.Transport == model.XrayXHTTP && p.XHTTPMode != "" {
			q.Set("mode", p.XHTTPMode)
		}
	case model.XrayGRPC:
		if p.ServiceName != "" {
			q.Set("serviceName", p.ServiceName)
		}
		q.Set("mode", "gun")
		if p.Stream.GRPCMultiMode {
			q.Set("mode", "multi")
		}
	case model.XrayKCP:
		if p.HeaderType != "" {
			q.Set("headerType", p.HeaderType)
		}
		if p.Seed != "" {
			q.Set("seed", p.Seed)
		}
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
		if p.Reality.SpiderX != "" {
			q.Set("spx", p.Reality.SpiderX)
		}
		if p.Reality.MLDSA65Verify != "" {
			// The post-quantum public key the client verifies the handshake
			// against; xray reads it from the link's "pqv" parameter.
			q.Set("pqv", p.Reality.MLDSA65Verify)
		}
		q.Set("fp", fingerprint(p))
	case model.XraySecurityTLS:
		if sni := tlsSNI(p); sni != "" {
			q.Set("sni", sni)
		}
		if len(p.TLS.ALPN) > 0 {
			q.Set("alpn", strings.Join(p.TLS.ALPN, ","))
		}
		if p.TLS.ECH.On && p.TLS.ECH.ConfigList != "" {
			// The client needs the inbound's public ECH config to encrypt its
			// real ClientHello; it shows the cover name in the clear.
			q.Set("ech", p.TLS.ECH.ConfigList)
			if p.TLS.ECH.PublicName != "" {
				q.Set("sni", p.TLS.ECH.PublicName)
			}
		}
		q.Set("fp", fingerprint(p))
	}
	return q
}

// fingerprint is the uTLS fingerprint a client presents, or the default.
func fingerprint(p model.XrayParams) string {
	if p.Fingerprint != "" {
		return p.Fingerprint
	}
	return clientFingerprint
}

// VLESS is the device's link: its UUID at the inbound's address, with the
// stream and security the inbound serves, and name as the label the app lists
// it under.
func VLESS(iface *model.Interface, acc *model.Account, name string) string {
	p := iface.Xray.V
	q := streamQuery(p)
	// VLESS Encryption replaces the plain "none" with the client's half of the
	// post-quantum cipher the panel drew.
	if p.VlessEnc.On && p.VlessEnc.PublicKey != "" {
		q.Set("encryption", "mlkem768x25519plus.native.0rtt."+p.VlessEnc.PublicKey)
	} else {
		q.Set("encryption", "none")
	}
	if p.Flow != "" {
		q.Set("flow", p.Flow)
	}
	return fmt.Sprintf("vless://%s@%s?%s#%s", acc.Secret, hostport(iface), q.Encode(), url.PathEscape(name))
}

// trojan is the device's link: its password at the inbound's address, with the
// same stream parameters a vless link carries.
func trojan(iface *model.Interface, acc *model.Account, name string) string {
	// url.User escapes the password by the userinfo rules (a space becomes
	// %20, not +), so a special character cannot break the link.
	return fmt.Sprintf("trojan://%s@%s?%s#%s", url.User(acc.Secret).String(), hostport(iface), streamQuery(iface.Xray.V).Encode(), url.PathEscape(name))
}

// vmess is the device's link: a base64-encoded JSON object, the shape v2rayN
// defined and every app reads.
func vmess(iface *model.Interface, acc *model.Account, name string) string {
	p := iface.Xray.V
	j := map[string]string{
		"v":    "2",
		"ps":   name,
		"add":  shareHost(iface),
		"port": strconv.Itoa(iface.ListenPort),
		"id":   acc.Secret,
		"aid":  "0",
		"scy":  "auto",
		"net":  str(p.Transport, string(model.XrayTCP)),
		"type": "none",
	}
	switch p.Transport {
	case model.XrayWS, model.XrayHTTPUpgrade, model.XrayXHTTP:
		j["path"], j["host"] = p.Path, p.Host
	case model.XrayGRPC:
		j["path"] = p.ServiceName // v2rayN carries the grpc service name in "path"
	case model.XrayKCP:
		j["type"], j["path"] = p.HeaderType, p.Seed // kcp header in "type", seed in "path"
	}
	switch p.Security {
	case model.XraySecurityReality:
		j["tls"] = "reality"
		if len(p.Reality.ServerNames) > 0 {
			j["sni"] = p.Reality.ServerNames[0]
		}
		j["pbk"] = p.Reality.PublicKey
		if len(p.Reality.ShortIDs) > 0 {
			j["sid"] = p.Reality.ShortIDs[0]
		}
		if p.Reality.SpiderX != "" {
			j["spx"] = p.Reality.SpiderX
		}
		if p.Reality.MLDSA65Verify != "" {
			j["pqv"] = p.Reality.MLDSA65Verify
		}
		j["fp"] = fingerprint(p)
	case model.XraySecurityTLS:
		j["tls"] = "tls"
		if sni := tlsSNI(p); sni != "" {
			j["sni"] = sni
		}
		if len(p.TLS.ALPN) > 0 {
			j["alpn"] = strings.Join(p.TLS.ALPN, ",")
		}
		if p.TLS.ECH.On && p.TLS.ECH.ConfigList != "" {
			j["ech"] = p.TLS.ECH.ConfigList
			if p.TLS.ECH.PublicName != "" {
				j["sni"] = p.TLS.ECH.PublicName
			}
		}
		j["fp"] = fingerprint(p)
	default:
		j["tls"] = ""
	}
	body, _ := json.Marshal(j)
	return "vmess://" + base64.StdEncoding.EncodeToString(body)
}

// tlsSNI is a TLS inbound's server name, falling back to the transport host.
func tlsSNI(p model.XrayParams) string {
	if p.TLS.ServerName != "" {
		return p.TLS.ServerName
	}
	return p.Host
}

// hostport is the inbound's dialable address, as the inbound's share-address
// strategy advertises it.
func hostport(iface *model.Interface) string {
	return shareHost(iface) + ":" + strconv.Itoa(iface.ListenPort)
}

// shareHost is the host a link advertises, chosen by the inbound's
// subscription strategy: the interface's endpoint host (the default), the
// inbound's own listen address, or an operator-set custom host. A "listen"
// strategy with no listen address -- the inbound binds every address -- and a
// custom strategy with no host both fall back to the endpoint host, since
// neither 0.0.0.0 nor a blank is a thing a client can dial.
func shareHost(iface *model.Interface) string {
	sub := iface.Xray.V.Sub
	switch sub.AddrStrategy {
	case model.XraySubAddrListen:
		if h := strings.TrimSpace(iface.Xray.V.Listen); h != "" {
			return h
		}
	case model.XraySubAddrCustom:
		if h := strings.TrimSpace(sub.Addr); h != "" {
			return h
		}
	}
	if iface.EndpointHost != "" {
		return iface.EndpointHost
	}
	return "127.0.0.1"
}

// str is value, or fallback when value is empty.
func str[T ~string](value T, fallback string) string {
	if value == "" {
		return fallback
	}
	return string(value)
}
