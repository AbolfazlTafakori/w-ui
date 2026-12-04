package egress

import (
	"context"
	"strconv"
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// ruleByOutbound returns the first projected rule pointing at tag, or false.
func ruleByOutbound(rules []model.XrayRoutingRule, tag string) (model.XrayRoutingRule, bool) {
	for _, r := range rules {
		if r.OutboundTag == tag {
			return r, true
		}
	}
	return model.XrayRoutingRule{}, false
}

func outboundTagSet(obs []model.XrayOutbound) map[string]model.XrayOutbound {
	m := make(map[string]model.XrayOutbound, len(obs))
	for _, o := range obs {
		m[o.Tag] = o
	}
	return m
}

// A clean panel with only the built-ins projects to nothing but the default
// block/direct basics, and never names the built-ins as operator outbounds.
func TestXrayPolicyBuiltinsOnly(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	obs := NewOutbounds(db, NewTuning(), quietLog())
	if err := obs.EnsureBuiltins(ctx); err != nil {
		t.Fatal(err)
	}
	rt := NewRouting(db, NewTuning(), quietLog())

	pol, err := rt.XrayPolicy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pol.Outbounds) != 0 {
		t.Errorf("built-ins must not appear as operator outbounds: %+v", pol.Outbounds)
	}
	// The template default blocks private ranges and BitTorrent, so those rules
	// are present and point at xray's own "block" tag (not the panel's "blocked").
	if _, ok := ruleByOutbound(pol.Rules, "block"); !ok {
		t.Errorf("default block rules should be projected: %+v", pol.Rules)
	}
	if _, ok := ruleByOutbound(pol.Rules, TagBlocked); ok {
		t.Error(`the panel tag "blocked" must be translated to xray's "block"`)
	}
}

// A WireGuard hop and an xray-family hop are projected; an OpenVPN hop is left
// out because xray cannot carry it; a rule to the WG hop is carried.
func TestXrayPolicyProjectsHopsAndRules(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	on := true
	obs := NewOutbounds(db, NewTuning(), quietLog())
	if err := obs.EnsureBuiltins(ctx); err != nil {
		t.Fatal(err)
	}
	wg, err := obs.Create(ctx, OutboundInput{Tag: "wg-hop", Kind: model.OutboundWireGuard, Enabled: &on,
		Address: "1.2.3.4:51820", PeerPubKey: "xTIBA5rboUvnH4htodjb6e697QjLERt1NAB4mZqp8Dg=", PrivateKey: "yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk=", HopAddress: "10.2.0.2/32"})
	if err != nil {
		t.Fatal(err)
	}
	_ = wg
	// Inserted directly: the service would validate the profile, and all this
	// test needs is an OpenVPN outbound present to prove it is left out.
	if err := db.Create(&model.Outbound{Tag: "ovpn-hop", Kind: model.OutboundOpenVPN, Enabled: true, Position: 50}).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := obs.Create(ctx, OutboundInput{Tag: "ss-hop", Kind: model.OutboundShadowsocks, Enabled: &on,
		Address: "5.6.7.8:443", Config: `{"protocol":"shadowsocks","settings":{"servers":[{"address":"5.6.7.8","port":443,"method":"aes-128-gcm","password":"p"}]},"panelSkipVerify":true}`}); err != nil {
		t.Fatal(err)
	}

	rt := NewRouting(db, NewTuning(), quietLog())
	if _, err := rt.CreateRule(ctx, RuleInput{Name: "to-wg", OutboundTag: "wg-hop", Domains: "openai.com,chat.com"}); err != nil {
		t.Fatal(err)
	}

	pol, err := rt.XrayPolicy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	set := outboundTagSet(pol.Outbounds)
	if _, ok := set["wg-hop"]; !ok {
		t.Error("the WireGuard hop should be projected")
	}
	if wgob := set["wg-hop"]; wgob.Protocol != "wireguard" || len(wgob.Settings) == 0 {
		t.Errorf("WireGuard hop projected wrong: %+v", wgob)
	}
	if ss, ok := set["ss-hop"]; !ok || ss.Protocol != "shadowsocks" {
		t.Errorf("the shadowsocks hop should be projected as shadowsocks: %+v", ss)
	} else if string(ss.Settings) == "" {
		t.Error("the shadowsocks hop lost its settings")
	}
	if _, ok := set["ovpn-hop"]; ok {
		t.Error("an OpenVPN hop must not be projected into xray")
	}
	r, ok := ruleByOutbound(pol.Rules, "wg-hop")
	if !ok {
		t.Fatalf("the rule to the WG hop should be projected: %+v", pol.Rules)
	}
	if len(r.Domain) != 2 {
		t.Errorf("the rule's domains should carry through: %+v", r)
	}
}

// A customer rule is projected to the devices' xray emails, and a rule whose
// customer has no device is dropped rather than broadened to everyone.
func TestXrayPolicyResolvesClientsToEmails(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	on := true
	obs := NewOutbounds(db, NewTuning(), quietLog())
	if err := obs.EnsureBuiltins(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := obs.Create(ctx, OutboundInput{Tag: "vpn", Kind: model.OutboundSOCKS, Enabled: &on,
		Address: "9.9.9.9:1080", Config: `{"protocol":"socks","settings":{"servers":[{"address":"9.9.9.9","port":1080}]}}`}); err != nil {
		t.Fatal(err)
	}

	cust := model.Client{Name: "Ali", Protocol: model.ProtocolXrayNative}
	if err := db.Create(&cust).Error; err != nil {
		t.Fatal(err)
	}
	iface := model.Interface{Name: "x", Protocol: model.ProtocolXrayNative, ListenPort: 443, Subnet: "10.0.0.0/24", EndpointHost: "h", NodeID: 1}
	if err := db.Create(&iface).Error; err != nil {
		t.Fatal(err)
	}
	acc := model.Account{ClientID: cust.ID, InterfaceID: iface.ID, NodeID: 1, DeviceName: "phone", IP: "10.0.0.2/32"}
	if err := db.Create(&acc).Error; err != nil {
		t.Fatal(err)
	}

	rt := NewRouting(db, NewTuning(), quietLog())
	// A rule naming Ali's customer id.
	if _, err := rt.CreateRule(ctx, RuleInput{Name: "ali-vpn", OutboundTag: "vpn", Clients: strconv.FormatUint(uint64(cust.ID), 10)}); err != nil {
		t.Fatal(err)
	}
	// A rule naming a customer that does not exist -> resolves to nobody.
	if _, err := rt.CreateRule(ctx, RuleInput{Name: "ghost-vpn", OutboundTag: "vpn", Clients: "99999"}); err != nil {
		t.Fatal(err)
	}

	pol, err := rt.XrayPolicy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	r, ok := ruleByOutbound(pol.Rules, "vpn")
	if !ok {
		t.Fatalf("the customer rule should be projected: %+v", pol.Rules)
	}
	want := model.XrayEmail(acc.ID)
	if len(r.User) != 1 || r.User[0] != want {
		t.Errorf("customer rule should resolve to %q, got %+v", want, r.User)
	}
	// Only one "vpn" rule: the ghost rule resolved to nobody and was dropped.
	n := 0
	for _, rr := range pol.Rules {
		if rr.OutboundTag == "vpn" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("a customer rule resolving to nobody must be dropped, not broadened; got %d vpn rules", n)
	}
}
