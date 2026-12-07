package xraylink

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
)

func ifaceWith(p model.XrayParams) *model.Interface {
	return &model.Interface{
		Name: "xr0", Protocol: model.ProtocolXrayNative,
		EndpointHost: "vpn.example.com", ListenPort: 443,
		Xray: model.JSON(p),
	}
}

func dev() *model.Account {
	return &model.Account{Secret: "11111111-1111-1111-1111-111111111111", DeviceName: "phone"}
}

// parseLink decodes a vless link into the pieces a proxy app reads.
func parseLink(t *testing.T, link string) (*url.URL, url.Values) {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatalf("link is not a URL: %v (%q)", err, link)
	}
	if u.Scheme != "vless" {
		t.Fatalf("scheme %q, want vless", u.Scheme)
	}
	return u, u.Query()
}

func TestRealityLinkCarriesTheClientHandshake(t *testing.T) {
	link := VLESS(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityReality,
		Flow: "xtls-rprx-vision",
		Reality: model.XrayReality{
			ServerNames: []string{"www.cloudflare.com"}, PublicKey: "PUBKEY", ShortIDs: []string{"0123abcd"},
		},
	}), dev(), "My Server")
	u, q := parseLink(t, link)

	if u.User.String() != "11111111-1111-1111-1111-111111111111" {
		t.Errorf("uuid: %q", u.User.String())
	}
	if u.Host != "vpn.example.com:443" {
		t.Errorf("host: %q", u.Host)
	}
	if u.Fragment != "My Server" {
		t.Errorf("name: %q", u.Fragment)
	}
	for k, want := range map[string]string{
		"encryption": "none", "type": "tcp", "security": "reality", "flow": "xtls-rprx-vision",
		"sni": "www.cloudflare.com", "pbk": "PUBKEY", "sid": "0123abcd", "fp": "chrome",
	} {
		if q.Get(k) != want {
			t.Errorf("%s = %q, want %q", k, q.Get(k), want)
		}
	}
	// The private key is never in a client's link.
	for k, v := range q {
		if k == "privateKey" || k == "pvk" {
			t.Errorf("a private key leaked into the link: %v", v)
		}
	}
}

func TestTlsWebSocketLink(t *testing.T) {
	link := VLESS(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayWS, Security: model.XraySecurityTLS,
		Path: "/ws", Host: "cdn.example.com",
		TLS: model.XrayTLS{ServerName: "cdn.example.com"},
	}), dev(), "ws")
	_, q := parseLink(t, link)
	for k, want := range map[string]string{
		"type": "ws", "security": "tls", "path": "/ws", "host": "cdn.example.com", "sni": "cdn.example.com", "fp": "chrome",
	} {
		if q.Get(k) != want {
			t.Errorf("%s = %q, want %q", k, q.Get(k), want)
		}
	}
}

func TestGrpcLink(t *testing.T) {
	link := VLESS(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayGRPC, Security: model.XraySecurityReality,
		ServiceName: "gun",
		Reality:     model.XrayReality{ServerNames: []string{"d"}, PublicKey: "P"},
	}), dev(), "grpc")
	_, q := parseLink(t, link)
	if q.Get("type") != "grpc" || q.Get("serviceName") != "gun" || q.Get("mode") != "gun" {
		t.Errorf("grpc params: %v", q)
	}
}

// Link dispatches on the variant: a vmess inbound gives a base64 vmess link, a
// trojan inbound a trojan link with the password in the userinfo.
func TestLinkDispatchesByVariant(t *testing.T) {
	// VMess: a base64 JSON object with the device and the stream.
	iface := ifaceWith(model.XrayParams{
		Variant: model.XrayVMess, Transport: model.XrayWS, Security: model.XraySecurityTLS,
		Path: "/m", Host: "h.example.com", TLS: model.XrayTLS{ServerName: "h.example.com"},
	})
	link := Link(iface, dev(), "vm")
	if !strings.HasPrefix(link, "vmess://") {
		t.Fatalf("not a vmess link: %q", link)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(link, "vmess://"))
	if err != nil {
		t.Fatalf("vmess body not base64: %v", err)
	}
	var j map[string]string
	if err := json.Unmarshal(raw, &j); err != nil {
		t.Fatalf("vmess body not JSON: %v", err)
	}
	if j["id"] != "11111111-1111-1111-1111-111111111111" || j["add"] != "vpn.example.com" || j["port"] != "443" ||
		j["net"] != "ws" || j["path"] != "/m" || j["tls"] != "tls" {
		t.Fatalf("vmess json wrong: %v", j)
	}

	// Trojan: the password at the inbound's address, same stream params.
	iface = ifaceWith(model.XrayParams{
		Variant: model.XrayTrojan, Transport: model.XrayGRPC, Security: model.XraySecurityTLS,
		ServiceName: "gun", TLS: model.XrayTLS{ServerName: "h"},
	})
	acc := &model.Account{Secret: "p@ss word", DeviceName: "phone"}
	link = Link(iface, acc, "tj")
	u, q := parseLink2(t, link, "trojan")
	// The password is percent-escaped in the userinfo, so a special character
	// cannot break the link; url.Parse hands it back decoded.
	if u.User.Username() != "p@ss word" || u.Host != "vpn.example.com:443" {
		t.Fatalf("trojan userinfo/host wrong: user=%q host=%q", u.User.Username(), u.Host)
	}
	if q.Get("type") != "grpc" || q.Get("serviceName") != "gun" || q.Get("security") != "tls" {
		t.Fatalf("trojan stream params: %v", q)
	}
}

func parseLink2(t *testing.T, link, scheme string) (*url.URL, url.Values) {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil || u.Scheme != scheme {
		t.Fatalf("link %q is not a %s URL: %v", link, scheme, err)
	}
	return u, u.Query()
}

// A Shadowsocks link is SIP002 with the combined key: the userinfo decodes to
// method:serverKey:userKey, so one inbound's server key serves every device.
func TestShadowsocksLink(t *testing.T) {
	iface := ifaceWith(model.XrayParams{
		Variant: model.XrayShadowsocks, Transport: model.XrayTCP, Security: model.XraySecurityNone,
		Method: "2022-blake3-aes-128-gcm", SSPassword: "SERVERKEY",
	})
	acc := &model.Account{Secret: "USERKEY", DeviceName: "phone"}
	link := Link(iface, acc, "ss")
	u, _ := parseLink2(t, link, "ss")
	if u.Host != "vpn.example.com:443" {
		t.Fatalf("host: %q", u.Host)
	}
	raw, err := base64.RawURLEncoding.DecodeString(u.User.Username())
	if err != nil {
		t.Fatalf("userinfo not base64url: %v", err)
	}
	if string(raw) != "2022-blake3-aes-128-gcm:SERVERKEY:USERKEY" {
		t.Fatalf("combined key wrong: %q", raw)
	}
}

// The chosen fingerprint, the spiderX path and ALPN reach the link, so a
// device presents the handshake the operator picked.
func TestTlsRealityDetailInLinks(t *testing.T) {
	// Reality: the chosen fingerprint and spiderX.
	link := VLESS(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityReality,
		Fingerprint: "firefox",
		Reality:     model.XrayReality{ServerNames: []string{"d"}, PublicKey: "P", SpiderX: "/x"},
	}), dev(), "r")
	_, q := parseLink(t, link)
	if q.Get("fp") != "firefox" || q.Get("spx") != "/x" {
		t.Fatalf("reality fp/spx: fp=%q spx=%q", q.Get("fp"), q.Get("spx"))
	}
	// A non-PQ reality link carries no pqv.
	if q.Get("pqv") != "" {
		t.Fatalf("pqv on a non-PQ link: %q", q.Get("pqv"))
	}

	// A post-quantum reality link carries the verify key in the pqv param.
	link = VLESS(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityReality,
		Reality: model.XrayReality{ServerNames: []string{"d"}, PublicKey: "P", PostQuantum: true, MLDSA65Verify: "VERIFYKEY"},
	}), dev(), "pq")
	_, q = parseLink(t, link)
	if q.Get("pqv") != "VERIFYKEY" {
		t.Fatalf("reality pqv: %q", q.Get("pqv"))
	}

	// TLS: the chosen fingerprint and ALPN.
	link = VLESS(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayWS, Security: model.XraySecurityTLS,
		Fingerprint: "safari", TLS: model.XrayTLS{ServerName: "h", ALPN: []string{"h2", "http/1.1"}},
	}), dev(), "t")
	_, q = parseLink(t, link)
	if q.Get("fp") != "safari" || q.Get("alpn") != "h2,http/1.1" {
		t.Fatalf("tls fp/alpn: fp=%q alpn=%q", q.Get("fp"), q.Get("alpn"))
	}
}

// A VLESS Encryption link carries the client's half of the cipher as its
// encryption, instead of "none".
func TestVlessEncryptionLink(t *testing.T) {
	link := VLESS(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityNone,
		VlessEnc: model.XrayVlessEnc{On: true, PublicKey: "PUBKEY"},
	}), dev(), "e")
	_, q := parseLink(t, link)
	if q.Get("encryption") != "mlkem768x25519plus.native.0rtt.PUBKEY" {
		t.Fatalf("encryption: %q", q.Get("encryption"))
	}
}

// An ECH link carries the inbound's public config list as its ech param and
// shows the cover name as the sni, so a client encrypts its real ClientHello
// and a watcher sees only the cover.
func TestEchLink(t *testing.T) {
	link := VLESS(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityTLS,
		TLS: model.XrayTLS{ServerName: "real.example.com", ECH: model.XrayECH{
			On: true, PublicName: "cover.example.com", ConfigList: "AEH+DQ==",
		}},
	}), dev(), "ech")
	_, q := parseLink(t, link)
	if q.Get("ech") != "AEH+DQ==" {
		t.Errorf("ech: %q", q.Get("ech"))
	}
	if q.Get("sni") != "cover.example.com" {
		t.Errorf("sni should be the cover name: %q", q.Get("sni"))
	}
	// The private server keys never reach a client's link.
	if strings.Contains(link, "serverKeys") {
		t.Error("server keys leaked into the link")
	}
}

// Plain security carries no sni or key, and no flow without a security layer.
func TestNoSecurityLink(t *testing.T) {
	link := VLESS(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityNone,
	}), dev(), "plain")
	_, q := parseLink(t, link)
	if q.Get("security") != "none" {
		t.Errorf("security: %q", q.Get("security"))
	}
	if q.Get("sni") != "" || q.Get("pbk") != "" {
		t.Errorf("a plain link carried handshake params: %v", q)
	}
}

// TestShareAddressStrategy proves the address a link advertises follows the
// inbound's subscription strategy, and falls back to the endpoint host when the
// chosen address is not dialable (a blank listen, a blank custom host).
func TestShareAddressStrategy(t *testing.T) {
	base := func() model.XrayParams {
		return model.XrayParams{Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityNone}
	}
	cases := []struct {
		name string
		mut  func(p *model.XrayParams)
		want string
	}{
		{"default advertises the endpoint host", func(p *model.XrayParams) {}, "vpn.example.com:443"},
		{"node strategy advertises the endpoint host", func(p *model.XrayParams) {
			p.Sub = model.XraySub{AddrStrategy: model.XraySubAddrNode}
		}, "vpn.example.com:443"},
		{"listen strategy advertises the listen address", func(p *model.XrayParams) {
			p.Listen = "10.0.0.5"
			p.Sub = model.XraySub{AddrStrategy: model.XraySubAddrListen}
		}, "10.0.0.5:443"},
		{"listen strategy with no listen falls back", func(p *model.XrayParams) {
			p.Sub = model.XraySub{AddrStrategy: model.XraySubAddrListen}
		}, "vpn.example.com:443"},
		{"custom strategy advertises the custom host", func(p *model.XrayParams) {
			p.Sub = model.XraySub{AddrStrategy: model.XraySubAddrCustom, Addr: "edge.example.com"}
		}, "edge.example.com:443"},
	}
	for _, c := range cases {
		p := base()
		c.mut(&p)
		u, _ := parseLink(t, VLESS(ifaceWith(p), dev(), "x"))
		if u.Host != c.want {
			t.Errorf("%s: host = %q, want %q", c.name, u.Host, c.want)
		}
	}
}

// Links is the inbound's own link, then one per external-proxy front: each
// dials the front's address and port, labels itself with the remark, and shows
// the security the front terminates. An inbound with no fronts returns just its
// own link, so a subscription is unchanged until the operator adds one.
func TestLinksFanOutAcrossFronts(t *testing.T) {
	// No fronts: the inbound's own link, alone and unchanged.
	one := Links(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityNone,
	}), dev(), "base")
	if len(one) != 1 {
		t.Fatalf("no fronts should give one link, got %d", len(one))
	}

	links := Links(ifaceWith(model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityReality,
		Reality: model.XrayReality{ServerNames: []string{"d.example.com"}, PublicKey: "PUB"},
		ExternalProxy: []model.XrayExternalProxy{
			{Dest: "edge.cdn.net", Port: 8443, ForceTls: "tls", Remark: "cdn", SNI: "front.example.com", Fingerprint: "safari", ALPN: []string{"h2"}},
			{Dest: "relay.example.com"},
		},
	}), dev(), "base")
	if len(links) != 3 {
		t.Fatalf("one own link plus two fronts, got %d: %v", len(links), links)
	}

	// The first front terminates TLS: it dials its own address and port, shows a
	// plain TLS face (not reality), its own sni/fp/alpn, and the remark label.
	u, q := parseLink(t, links[1])
	if u.Host != "edge.cdn.net:8443" {
		t.Errorf("front host: %q", u.Host)
	}
	if u.Fragment != "base · cdn" {
		t.Errorf("front label: %q", u.Fragment)
	}
	if q.Get("security") != "tls" || q.Get("pbk") != "" {
		t.Errorf("tls front still showed reality: %v", q)
	}
	if q.Get("sni") != "front.example.com" || q.Get("fp") != "safari" || q.Get("alpn") != "h2" {
		t.Errorf("tls front face: sni=%q fp=%q alpn=%q", q.Get("sni"), q.Get("fp"), q.Get("alpn"))
	}

	// The second front keeps the inbound's reality security and port, only
	// swapping the address.
	u2, q2 := parseLink(t, links[2])
	if u2.Host != "relay.example.com:443" {
		t.Errorf("second front host: %q", u2.Host)
	}
	if q2.Get("security") != "reality" || q2.Get("pbk") != "PUB" {
		t.Errorf("second front should keep reality: %v", q2)
	}

	// The caller's inbound is untouched: its own link still shows reality at its
	// own address.
	own, ownq := parseLink(t, links[0])
	if own.Host != "vpn.example.com:443" || ownq.Get("security") != "reality" {
		t.Errorf("own link changed by the fan-out: host=%q sec=%q", own.Host, ownq.Get("security"))
	}
}
