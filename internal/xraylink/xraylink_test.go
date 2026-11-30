package xraylink

import (
	"net/url"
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
