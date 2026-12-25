package sblink

import (
	"net/url"
	"strings"
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
)

func parse(t *testing.T, link string) *url.URL {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatalf("%q: %v", link, err)
	}
	return u
}

// An IPv6 endpoint is stored in brackets; the link has them once, and the
// server name not at all.
func TestAnIPv6EndpointIsBracketedOnce(t *testing.T) {
	acc := &model.Account{ID: 1, Secret: "s"}
	for _, p := range []model.Protocol{model.ProtocolHysteria2, model.ProtocolTUIC, model.ProtocolAnyTLS} {
		u := parse(t, Link(&model.Interface{Protocol: p, EndpointHost: "[2001:db8::1]", ListenPort: 443}, acc, "x"))
		if u.Host != "[2001:db8::1]:443" || u.Query().Get("sni") != "2001:db8::1" {
			t.Errorf("%s: host %q sni %q", p, u.Host, u.Query().Get("sni"))
		}
	}
	iface := &model.Interface{Protocol: model.ProtocolShadowTLS, EndpointHost: "[2001:db8::1]", ListenPort: 443}
	iface.ShadowTLS = model.JSON(model.ShadowTLSParams{CoverPassword: "c", ServerKey: "k"})
	body, ok := ShadowTLSOutbounds(iface, acc, "x")
	if !ok || !strings.Contains(string(body), `"server": "2001:db8::1"`) {
		t.Errorf("shadowtls: %s", body)
	}
}

// Whichever obfuscation is on is in the link.
func TestTheObfuscationIsInTheLink(t *testing.T) {
	for _, o := range []model.Hysteria2ObfsType{model.Hysteria2ObfsSalamander, model.Hysteria2ObfsGecko, model.Hysteria2ObfsNone} {
		iface := &model.Interface{Protocol: model.ProtocolHysteria2, EndpointHost: "h", ListenPort: 443}
		iface.Hysteria2 = model.JSON(model.Hysteria2Params{Obfs: model.Hysteria2Obfs{Type: o, Password: "pw"}})
		q := parse(t, Link(iface, &model.Account{Secret: "s"}, "x")).Query()
		if q.Get("obfs") != string(o) || (q.Get("obfs-password") == "pw") != (o != model.Hysteria2ObfsNone) {
			t.Errorf("%q: %v", o, q)
		}
	}
}
