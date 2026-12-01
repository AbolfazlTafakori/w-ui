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
		{"reality on trojan rejected", func() XrayParams { p := validReality(); p.Variant = XrayTrojan; p.Flow = ""; return p }(), false},
		{"reality without dest", func() XrayParams { p := validReality(); p.Reality.Dest = ""; return p }(), false},
		{"reality without server names", func() XrayParams { p := validReality(); p.Reality.ServerNames = nil; return p }(), false},
		{"reality without keys", func() XrayParams { p := validReality(); p.Reality.PublicKey = ""; return p }(), false},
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
