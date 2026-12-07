package model

import "testing"

// The native tag is its own protocol, not the node one, and only it meters
// itself. The node xray tag keeps meaning exactly what it did, so none of the
// ~20 places that read it as a foreign inbound are disturbed.
func TestXrayNativeIsDistinctAndSelfMetered(t *testing.T) {
	if !ProtocolXrayNative.SelfMetered() {
		t.Error("native xray must be self-metered")
	}
	for _, p := range []Protocol{ProtocolXray, ProtocolWireGuard, ProtocolOpenVPN, ProtocolIKEv2, ProtocolOpenConnect, ProtocolL2TP, ProtocolPPTP} {
		if p.SelfMetered() {
			t.Errorf("%q must not be self-metered; only native xray is", p)
		}
	}
	if ProtocolXrayNative == ProtocolXray {
		t.Error("native and node xray must be different protocol values")
	}
	// Native xray is a protocol the panel serves, so it is Valid().
	if !ProtocolXrayNative.Valid() {
		t.Error("native xray must be Valid()")
	}
	// The node tag's own meaning is unchanged: still not something served here,
	// still not self-metered.
	if ProtocolXray.Valid() || ProtocolXray.SelfMetered() {
		t.Error("the node xray tag changed meaning")
	}
}

func validReality() XrayParams {
	return XrayParams{
		Variant: XrayVLESS, Transport: XrayTCP, Security: XraySecurityReality,
		Flow: "xtls-rprx-vision",
		Reality: XrayReality{
			Dest: "www.cloudflare.com:443", ServerNames: []string{"www.cloudflare.com"},
			PrivateKey: "priv", PublicKey: "pub", ShortIDs: []string{"0123abcd"},
		},
	}
}

func TestXrayParamsValidate(t *testing.T) {
	cases := []struct {
		name string
		p    XrayParams
		ok   bool
	}{
		{"vless reality", validReality(), true},
		{"vless tls with panel cert", XrayParams{Variant: XrayVLESS, Transport: XrayWS, Security: XraySecurityTLS, TLS: XrayTLS{UsePanelCert: true}}, true},
		{"trojan tls own cert", XrayParams{Variant: XrayTrojan, Transport: XrayGRPC, Security: XraySecurityTLS, TLS: XrayTLS{Cert: "c", Key: "k"}}, true},
		{"shadowsocks needs a method", XrayParams{Variant: XrayShadowsocks, Transport: XrayTCP, Security: XraySecurityNone}, false},
		{"shadowsocks with method and key", XrayParams{Variant: XrayShadowsocks, Transport: XrayTCP, Security: XraySecurityNone, Method: "2022-blake3-aes-128-gcm", SSPassword: "k"}, true},
		{"shadowsocks takes no tls", XrayParams{Variant: XrayShadowsocks, Transport: XrayTCP, Security: XraySecurityTLS, Method: "2022-blake3-aes-128-gcm", TLS: XrayTLS{UsePanelCert: true}}, false},
		{"shadowsocks is tcp only", XrayParams{Variant: XrayShadowsocks, Transport: XrayWS, Security: XraySecurityNone, Method: "2022-blake3-aes-128-gcm"}, false},
		{"shadowsocks rejects an unknown cipher", XrayParams{Variant: XrayShadowsocks, Transport: XrayTCP, Security: XraySecurityNone, Method: "aes-256-gcm"}, false},
		{"unknown variant", XrayParams{Variant: "wireguard", Transport: XrayTCP, Security: XraySecurityNone}, false},
		{"unknown transport", XrayParams{Variant: XrayVLESS, Transport: "quic", Security: XraySecurityTLS, TLS: XrayTLS{UsePanelCert: true}}, false},
		{"reality on trojan accepted", func() XrayParams { p := validReality(); p.Variant = XrayTrojan; p.Flow = ""; return p }(), true},
		{"reality on vmess rejected", func() XrayParams { p := validReality(); p.Variant = XrayVMess; p.Flow = ""; return p }(), false},
		{"reality without dest", func() XrayParams { p := validReality(); p.Reality.Dest = ""; return p }(), false},
		{"reality without server names", func() XrayParams { p := validReality(); p.Reality.ServerNames = nil; return p }(), false},
		{"reality without keys", func() XrayParams { p := validReality(); p.Reality.PublicKey = ""; return p }(), false},
		{"reality post-quantum with its pair", func() XrayParams {
			p := validReality()
			p.Reality.PostQuantum = true
			p.Reality.MLDSA65Seed, p.Reality.MLDSA65Verify = "SEED", "VERIFY"
			return p
		}(), true},
		{"reality post-quantum without its pair rejected", func() XrayParams {
			p := validReality()
			p.Reality.PostQuantum = true
			return p
		}(), false},
		{"tls without a certificate", XrayParams{Variant: XrayVLESS, Transport: XrayWS, Security: XraySecurityTLS}, false},
		{"flow on plain security rejected", XrayParams{Variant: XrayVLESS, Transport: XrayTCP, Security: XraySecurityNone, Flow: "xtls-rprx-vision"}, false},
		{"unknown flow", func() XrayParams { p := validReality(); p.Flow = "made-up"; return p }(), false},
		{"ech on tls with keys", XrayParams{Variant: XrayVLESS, Transport: XrayWS, Security: XraySecurityTLS, TLS: XrayTLS{UsePanelCert: true, ECH: XrayECH{On: true, PublicName: "cover.example.com", ConfigList: "AEH+DQ==", ServerKeys: "SK"}}}, true},
		{"ech needs a public name", XrayParams{Variant: XrayVLESS, Transport: XrayWS, Security: XraySecurityTLS, TLS: XrayTLS{UsePanelCert: true, ECH: XrayECH{On: true, ConfigList: "AEH+DQ==", ServerKeys: "SK"}}}, false},
		{"ech needs its keys", XrayParams{Variant: XrayVLESS, Transport: XrayWS, Security: XraySecurityTLS, TLS: XrayTLS{UsePanelCert: true, ECH: XrayECH{On: true, PublicName: "cover.example.com"}}}, false},
		{"ech is a tls feature", func() XrayParams {
			p := validReality()
			p.Flow = ""
			p.TLS.ECH = XrayECH{On: true, PublicName: "c", ConfigList: "x", ServerKeys: "y"}
			return p
		}(), false},
		{"raw sections as objects", func() XrayParams {
			p := validReality()
			p.Raw = XrayRaw{Settings: []byte(`{"a":1}`), Stream: []byte(`{"b":2}`), Sniffing: []byte(`{"enabled":true}`)}
			return p
		}(), true},
		{"raw settings must be an object", func() XrayParams {
			p := validReality()
			p.Raw = XrayRaw{Settings: []byte(`[1,2]`)}
			return p
		}(), false},
		{"raw stream rejects a bare value", func() XrayParams {
			p := validReality()
			p.Raw = XrayRaw{Stream: []byte(`"nope"`)}
			return p
		}(), false},
		{"a listen IP is accepted", func() XrayParams { p := validReality(); p.Listen = "10.0.0.5"; return p }(), true},
		{"a listen host name is rejected", func() XrayParams { p := validReality(); p.Listen = "localhost"; return p }(), false},
		{"sub custom address is accepted", func() XrayParams {
			p := validReality()
			p.Sub = XraySub{AddrStrategy: XraySubAddrCustom, Addr: "edge.example.com"}
			return p
		}(), true},
		{"sub listen strategy is accepted", func() XrayParams {
			p := validReality()
			p.Sub = XraySub{AddrStrategy: XraySubAddrListen}
			return p
		}(), true},
		{"sub unknown strategy is rejected", func() XrayParams {
			p := validReality()
			p.Sub = XraySub{AddrStrategy: "made-up"}
			return p
		}(), false},
		{"sub custom needs an address", func() XrayParams {
			p := validReality()
			p.Sub = XraySub{AddrStrategy: XraySubAddrCustom}
			return p
		}(), false},
		{"sub address rejects a scheme or path", func() XrayParams {
			p := validReality()
			p.Sub = XraySub{AddrStrategy: XraySubAddrCustom, Addr: "https://edge.example.com/x"}
			return p
		}(), false},
		{"sub sort order cannot be negative", func() XrayParams {
			p := validReality()
			p.Sub = XraySub{SortIndex: -1}
			return p
		}(), false},
		{"allocate random accepted", func() XrayParams {
			p := validReality()
			p.Allocate = XrayAllocate{Strategy: "random", Refresh: 5, Concurrency: 3}
			return p
		}(), true},
		{"allocate unknown strategy rejected", func() XrayParams {
			p := validReality()
			p.Allocate = XrayAllocate{Strategy: "sometimes"}
			return p
		}(), false},
		{"allocate negative refresh rejected", func() XrayParams {
			p := validReality()
			p.Allocate = XrayAllocate{Strategy: "random", Refresh: -1}
			return p
		}(), false},
		{"external proxy accepted", func() XrayParams {
			p := validReality()
			p.ExternalProxy = []XrayExternalProxy{{Dest: "edge.example.com", Port: 8443, ForceTls: "tls", Fingerprint: "safari", ALPN: []string{"h2"}}}
			return p
		}(), true},
		{"external proxy without a dest rejected", func() XrayParams {
			p := validReality()
			p.ExternalProxy = []XrayExternalProxy{{Port: 8443}}
			return p
		}(), false},
		{"external proxy bad forceTls rejected", func() XrayParams {
			p := validReality()
			p.ExternalProxy = []XrayExternalProxy{{Dest: "e.example.com", ForceTls: "maybe"}}
			return p
		}(), false},
		{"external proxy port out of range rejected", func() XrayParams {
			p := validReality()
			p.ExternalProxy = []XrayExternalProxy{{Dest: "e.example.com", Port: 70000}}
			return p
		}(), false},
	}
	for _, c := range cases {
		err := c.p.Validate()
		if c.ok && err != nil {
			t.Errorf("%s: want valid, got %v", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: want an error, got none", c.name)
		}
	}
}

func TestXrayParamsNormalizeDefaultsAndClearsStrayFlow(t *testing.T) {
	var p XrayParams
	p.Normalize()
	if p.Variant != XrayVLESS || p.Transport != XrayTCP || p.Security != XraySecurityTLS {
		t.Fatalf("defaults wrong: %+v", p)
	}
	// A flow set on a variant/security that cannot carry it is cleared, not
	// trusted into a client-breaking mismatch.
	stray := XrayParams{Variant: XrayTrojan, Transport: XrayTCP, Security: XraySecurityTLS, Flow: "xtls-rprx-vision"}
	stray.Normalize()
	if stray.Flow != "" {
		t.Errorf("a flow on non-vless was kept: %q", stray.Flow)
	}
	// Turning the flow off clears it even where it would otherwise apply, so the
	// stored inbound matches the toggle.
	off := XrayParams{Variant: XrayVLESS, Transport: XrayTCP, Security: XraySecurityReality, Flow: "xtls-rprx-vision", DisableFlow: true}
	off.Normalize()
	if off.Flow != "" {
		t.Errorf("disableFlow did not clear the flow: %q", off.Flow)
	}
	// A random port span left blank is filled with the panel's defaults, since
	// xray rejects the strategy without them.
	rand := XrayParams{Variant: XrayVLESS, Transport: XrayKCP, Security: XraySecurityNone, Allocate: XrayAllocate{Strategy: "random"}}
	rand.Normalize()
	if rand.Allocate.Refresh == 0 || rand.Allocate.Concurrency == 0 {
		t.Errorf("random span not defaulted: %+v", rand.Allocate)
	}
	// "always" is the single fixed port and carries no span controls, so any that
	// linger from a toggle are cleared.
	always := XrayParams{Variant: XrayVLESS, Transport: XrayTCP, Security: XraySecurityTLS, Allocate: XrayAllocate{Strategy: "always", Refresh: 9, Concurrency: 9}}
	always.Normalize()
	if always.Allocate.Refresh != 0 || always.Allocate.Concurrency != 0 {
		t.Errorf("always span not cleared: %+v", always.Allocate)
	}
	// An external-proxy front with forceTls "same" is stored as the empty default,
	// and its fields are trimmed.
	ep := XrayParams{Variant: XrayVLESS, Transport: XrayTCP, Security: XraySecurityTLS, ExternalProxy: []XrayExternalProxy{{Dest: " edge.example.com ", ForceTls: "same", Remark: " cdn "}}}
	ep.Normalize()
	if ep.ExternalProxy[0].ForceTls != "" || ep.ExternalProxy[0].Dest != "edge.example.com" || ep.ExternalProxy[0].Remark != "cdn" {
		t.Errorf("external proxy not normalized: %+v", ep.ExternalProxy[0])
	}
}

// The column survives the round-trip through its JSON text storage unchanged,
// so what an operator configures is what the driver later reads.
func TestXrayParamsColumnRoundTrips(t *testing.T) {
	in := JSON(validReality())
	stored, err := in.Value()
	if err != nil {
		t.Fatal(err)
	}
	var out JSONField[XrayParams]
	if err := out.Scan(stored); err != nil {
		t.Fatal(err)
	}
	if out.V.Variant != XrayVLESS || out.V.Reality.Dest != "www.cloudflare.com:443" ||
		len(out.V.Reality.ServerNames) != 1 || out.V.Flow != "xtls-rprx-vision" {
		t.Fatalf("round-trip lost data: %+v", out.V)
	}
}

// base is a minimal valid VLESS-over-TLS inbound, so a routing test can set
// only the routing and keep the rest valid.
func baseTLSParams() XrayParams {
	p := XrayParams{Variant: XrayVLESS, Transport: XrayTCP, Security: XraySecurityTLS}
	p.TLS.Cert, p.TLS.Key = "cert", "key"
	p.Normalize()
	return p
}

// A zero routing policy passes, so an inbound that never set one is never held
// to the routing checks.
func TestRoutingEmptyIsValid(t *testing.T) {
	if err := baseTLSParams().ValidateShape(); err != nil {
		t.Fatalf("a plain inbound with no routing must validate: %v", err)
	}
}

func TestRoutingValidation(t *testing.T) {
	cases := []struct {
		name string
		r    XrayRouting
		ok   bool
	}{
		{"good full", XrayRouting{
			DomainStrategy: "IPIfNonMatch",
			Outbounds:      []XrayOutbound{{Tag: "warp", Protocol: "wireguard"}},
			Rules:          []XrayRoutingRule{{OutboundTag: "block", Domain: []string{"geosite:category-ads-all"}}, {OutboundTag: "warp"}},
			DNS:            XrayDNS{Servers: []string{"1.1.1.1"}, QueryStrategy: "UseIPv4"},
		}, true},
		{"direct and block always nameable", XrayRouting{Rules: []XrayRoutingRule{{OutboundTag: "direct"}, {OutboundTag: "block"}}}, true},
		{"unknown domainStrategy", XrayRouting{DomainStrategy: "Magic"}, false},
		{"outbound without tag", XrayRouting{Outbounds: []XrayOutbound{{Protocol: "freedom"}}}, false},
		{"reserved outbound tag", XrayRouting{Outbounds: []XrayOutbound{{Tag: "direct", Protocol: "freedom"}}}, false},
		{"duplicate outbound tag", XrayRouting{Outbounds: []XrayOutbound{{Tag: "x", Protocol: "freedom"}, {Tag: "x", Protocol: "blackhole"}}}, false},
		{"unknown outbound protocol", XrayRouting{Outbounds: []XrayOutbound{{Tag: "x", Protocol: "wormhole"}}}, false},
		{"rule without outbound", XrayRouting{Rules: []XrayRoutingRule{{Domain: []string{"domain:x"}}}}, false},
		{"rule names unknown outbound", XrayRouting{Rules: []XrayRoutingRule{{OutboundTag: "ghost"}}}, false},
		{"unknown rule network", XrayRouting{Rules: []XrayRoutingRule{{OutboundTag: "direct", Network: "sctp"}}}, false},
		{"unknown rule protocol", XrayRouting{Rules: []XrayRoutingRule{{OutboundTag: "direct", Protocol: []string{"gopher"}}}}, false},
		{"unknown queryStrategy", XrayRouting{DNS: XrayDNS{QueryStrategy: "UsePixie"}}, false},
		{"outbound settings not an object", XrayRouting{Outbounds: []XrayOutbound{{Tag: "x", Protocol: "freedom", Settings: []byte("[1,2]")}}}, false},
	}
	for _, c := range cases {
		p := baseTLSParams()
		p.Routing = c.r
		err := p.ValidateShape()
		if c.ok && err != nil {
			t.Errorf("%s: want valid, got %v", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: want invalid, got nil", c.name)
		}
	}
}

func TestGeoValidation(t *testing.T) {
	cases := []struct {
		name string
		g    XrayGeo
		ok   bool
	}{
		{"empty is manual", XrayGeo{}, true},
		{"auto no source", XrayGeo{Mode: "auto"}, true},
		{"auto with https source", XrayGeo{Mode: "auto", Source: "https://example.com/dat/"}, true},
		{"manual explicit", XrayGeo{Mode: "manual"}, true},
		{"unknown mode", XrayGeo{Mode: "turbo"}, false},
		{"non-http source", XrayGeo{Mode: "auto", Source: "ftp://example.com/"}, false},
	}
	for _, c := range cases {
		p := baseTLSParams()
		p.Geo = c.g
		err := p.ValidateShape()
		if c.ok && err != nil {
			t.Errorf("%s: want valid, got %v", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: want invalid, got nil", c.name)
		}
	}
}

func TestRoutingModeValidation(t *testing.T) {
	for _, m := range []string{"", "global", "custom"} {
		p := baseTLSParams()
		p.RoutingMode = m
		if err := p.ValidateShape(); err != nil {
			t.Errorf("mode %q should be valid: %v", m, err)
		}
	}
	p := baseTLSParams()
	p.RoutingMode = "sideways"
	if err := p.ValidateShape(); err == nil {
		t.Error("an unknown routing mode must be refused")
	}
}
