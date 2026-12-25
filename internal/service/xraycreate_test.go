package service

import (
	"context"
	"encoding/base64"
	"net/netip"
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/ipam"
)

// Creating a native xray Reality inbound fills what only the panel can: the
// x25519 key pair and a short id. The private key stays, the public key is
// what clients are later handed.
func TestCreateNativeXrayRealityGeneratesKeys(t *testing.T) {
	svc := newInterfaces(t, testDB(t))

	iface, err := svc.Create(context.Background(), CreateInterfaceInput{
		Name: "xr0", Protocol: model.ProtocolXrayNative,
		Subnet: "10.88.0.0/24", EndpointHost: "vpn.example.com", ListenPort: freeTCPPort(t),
		XrayNative: &model.XrayParams{
			Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityReality,
			Flow:    "xtls-rprx-vision",
			Reality: model.XrayReality{Dest: "www.cloudflare.com:443", ServerNames: []string{"www.cloudflare.com"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := iface.Xray.V.Reality
	if r.PrivateKey == "" || r.PublicKey == "" {
		t.Fatalf("the panel did not generate the reality key pair: %+v", r)
	}
	if b, err := base64.RawURLEncoding.DecodeString(r.PrivateKey); err != nil || len(b) != 32 {
		t.Fatalf("private key not a 32-byte base64url: %q", r.PrivateKey)
	}
	if len(r.ShortIDs) == 0 || r.ShortIDs[0] == "" {
		t.Fatalf("no short id was generated: %+v", r.ShortIDs)
	}
	// The stored inbound is whole, as the agent needs it.
	if err := iface.Xray.V.Validate(); err != nil {
		t.Fatalf("the stored inbound is invalid: %v", err)
	}
}

// A native xray inbound needs no subnet from the operator: the panel assigns a
// hidden /24 from the internal CGNAT block, and defaults the MTU, DNS and NAT
// device, so the form never has to show those tunnel fields.
func TestCreateNativeXrayAssignsHiddenSubnet(t *testing.T) {
	svc := newInterfaces(t, testDB(t))
	iface, err := svc.Create(context.Background(), CreateInterfaceInput{
		Name: "xrauto", Protocol: model.ProtocolXrayNative,
		EndpointHost: "vpn.example.com", ListenPort: freeTCPPort(t),
		XrayNative: &model.XrayParams{Variant: model.XrayShadowsocks, Method: "2022-blake3-aes-128-gcm"},
	})
	if err != nil {
		t.Fatal(err)
	}
	pfx, err := netip.ParsePrefix(iface.Subnet)
	if err != nil {
		t.Fatalf("no subnet was assigned: %q (%v)", iface.Subnet, err)
	}
	if !xrayInternalBlock.Overlaps(pfx) || pfx.Bits() != 24 {
		t.Fatalf("subnet %s is not a /24 in %s", iface.Subnet, xrayInternalBlock)
	}
	if iface.MTU != 1420 || iface.DNS == "" || iface.NATInterface == "" {
		t.Fatalf("tunnel defaults not filled: mtu=%d dns=%q nat=%q", iface.MTU, iface.DNS, iface.NATInterface)
	}
	// A second inbound gets a different range, since the first now holds one.
	other, err := svc.Create(context.Background(), CreateInterfaceInput{
		Name: "xrauto2", Protocol: model.ProtocolXrayNative,
		EndpointHost: "vpn.example.com", ListenPort: freeTCPPort(t),
		XrayNative: &model.XrayParams{Variant: model.XrayShadowsocks, Method: "2022-blake3-aes-128-gcm"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if other.Subnet == iface.Subnet {
		t.Fatalf("two inbounds share the subnet %s", iface.Subnet)
	}
}

// Creating a Shadowsocks inbound draws the server key every device's key is
// joined to; the inbound comes out whole.
func TestCreateNativeXrayShadowsocksGeneratesServerKey(t *testing.T) {
	svc := newInterfaces(t, testDB(t))
	iface, err := svc.Create(context.Background(), CreateInterfaceInput{
		Name: "ss0", Protocol: model.ProtocolXrayNative,
		Subnet: "10.91.0.0/24", EndpointHost: "vpn.example.com", ListenPort: freeTCPPort(t),
		XrayNative: &model.XrayParams{Variant: model.XrayShadowsocks, Method: "2022-blake3-aes-128-gcm"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if iface.Xray.V.SSPassword == "" {
		t.Fatal("no server key was generated")
	}
	if b, err := base64.StdEncoding.DecodeString(iface.Xray.V.SSPassword); err != nil || len(b) != 16 {
		t.Fatalf("server key not a 16-byte base64: %q", iface.Xray.V.SSPassword)
	}
	// Normalize fixed the security and transport Shadowsocks must have.
	if iface.Xray.V.Security != model.XraySecurityNone || iface.Xray.V.Transport != model.XrayTCP {
		t.Fatalf("ss security/transport not fixed: %+v", iface.Xray.V)
	}
}

// A Shadowsocks device is given a key of the method's length, not a UUID.
func TestBuildAccountShadowsocksKey(t *testing.T) {
	db := testDB(t)
	s := NewClients(db, ipam.NewPools(), quietLog())
	iface := &model.Interface{ID: 7, Protocol: model.ProtocolXrayNative, Subnet: "10.91.0.0/24",
		Xray: model.JSON(model.XrayParams{Variant: model.XrayShadowsocks, Method: "2022-blake3-aes-256-gcm"})}
	acc, err := s.buildAccount(&model.Client{ID: 1, Name: "Ali"}, iface, "phone", netip.MustParseAddr("10.91.0.2"))
	if err != nil {
		t.Fatal(err)
	}
	if b, err := base64.StdEncoding.DecodeString(acc.Secret); err != nil || len(b) != 32 {
		t.Fatalf("ss device key not a 32-byte base64: %q", acc.Secret)
	}
}

// A half-specified inbound is defaulted, not rejected: variant, transport and
// security are filled, and an inbound with none still comes out servable.
func TestCreateNativeXrayDefaultsAnEmptyInbound(t *testing.T) {
	svc := newInterfaces(t, testDB(t))
	svc.SetPanelCert(panelCertOf(t, "vpn.example.com"))
	iface, err := svc.Create(context.Background(), CreateInterfaceInput{
		Name: "xr1", Protocol: model.ProtocolXrayNative,
		Subnet: "10.89.0.0/24", EndpointHost: "vpn.example.com", ListenPort: freeTCPPort(t),
		XrayNative: &model.XrayParams{Security: model.XraySecurityTLS, TLS: model.XrayTLS{UsePanelCert: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if iface.Xray.V.Variant != model.XrayVLESS || iface.Xray.V.Transport != model.XrayTCP {
		t.Fatalf("defaults not applied: %+v", iface.Xray.V)
	}
}

// A native xray device is given a VLESS UUID and, like every other device, an
// address from the pool.
func TestBuildAccountNativeXrayGetsUuidAndAddress(t *testing.T) {
	db := testDB(t)
	s := NewClients(db, ipam.NewPools(), quietLog())
	iface := &model.Interface{ID: 7, Protocol: model.ProtocolXrayNative, Subnet: "10.88.0.0/24"}
	client := &model.Client{ID: 1, Name: "Ali"}
	addr := netip.MustParseAddr("10.88.0.2")

	acc, err := s.buildAccount(client, iface, "phone", addr)
	if err != nil {
		t.Fatal(err)
	}
	if !uuidLike(acc.Secret) {
		t.Fatalf("device secret is not a UUID: %q", acc.Secret)
	}
	if acc.IP != "10.88.0.2" {
		t.Fatalf("device address = %q, want the pooled one", acc.IP)
	}
}

func uuidLike(s string) bool {
	return len(s) == 36 && s[8] == '-' && s[13] == '-' && s[14] == '4'
}

// A Trojan device is given a password, not a UUID: trojan authenticates by one.
func TestBuildAccountTrojanGetsAPassword(t *testing.T) {
	db := testDB(t)
	s := NewClients(db, ipam.NewPools(), quietLog())
	iface := &model.Interface{ID: 7, Protocol: model.ProtocolXrayNative, Subnet: "10.88.0.0/24",
		Xray: model.JSON(model.XrayParams{Variant: model.XrayTrojan, Transport: model.XrayTCP, Security: model.XraySecurityTLS})}
	acc, err := s.buildAccount(&model.Client{ID: 1, Name: "Ali"}, iface, "phone", netip.MustParseAddr("10.88.0.2"))
	if err != nil {
		t.Fatal(err)
	}
	if acc.Secret == "" || uuidLike(acc.Secret) {
		t.Fatalf("trojan secret should be a password, not a UUID: %q", acc.Secret)
	}
}

// Editing a native inbound saves its new xray settings and carries the panel's
// drawn Reality keys over, so the inbound stays valid and its customers keep
// connecting. Before this the update path dropped xray changes entirely.
func TestUpdateNativeXrayKeepsDrawnKeys(t *testing.T) {
	svc := newInterfaces(t, testDB(t))
	ctx := context.Background()
	iface, err := svc.Create(ctx, CreateInterfaceInput{
		Name: "xe0", Protocol: model.ProtocolXrayNative,
		Subnet: "10.92.0.0/24", EndpointHost: "vpn.example.com", ListenPort: freeTCPPort(t),
		XrayNative: &model.XrayParams{
			Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityReality,
			Flow:    "xtls-rprx-vision",
			Reality: model.XrayReality{Dest: "www.cloudflare.com:443", ServerNames: []string{"www.cloudflare.com"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	priv, pub := iface.Xray.V.Reality.PrivateKey, iface.Xray.V.Reality.PublicKey
	sid := iface.Xray.V.Reality.ShortIDs

	// Change the borrowed site and turn sniffing on; the form never resends keys.
	edit := &model.XrayParams{
		Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityReality,
		Flow:         "xtls-rprx-vision",
		Reality:      model.XrayReality{Dest: "www.apple.com:443", ServerNames: []string{"www.apple.com"}},
		SniffingOpts: model.XraySniffing{Enabled: true, DestOverride: []string{"tls"}},
	}
	got, err := svc.Update(ctx, iface.ID, UpdateInterfaceInput{XrayNative: edit})
	if err != nil {
		t.Fatal(err)
	}
	r := got.Xray.V.Reality
	if r.PrivateKey != priv || r.PublicKey != pub {
		t.Fatalf("the drawn reality keys were not kept: %q/%q vs %q/%q", r.PrivateKey, r.PublicKey, priv, pub)
	}
	if len(r.ShortIDs) == 0 || r.ShortIDs[0] != sid[0] {
		t.Fatalf("the short id was not kept: %v vs %v", r.ShortIDs, sid)
	}
	if r.Dest != "www.apple.com:443" {
		t.Fatalf("the new site did not save: %q", r.Dest)
	}
	if !got.Xray.V.SniffingOpts.Enabled {
		t.Fatal("the new sniffing policy did not save")
	}
	if err := got.Xray.V.Validate(); err != nil {
		t.Fatalf("the edited inbound is invalid: %v", err)
	}
}

// The xray settings are refused on a tunnel that is not a native inbound,
// rather than silently stored.
func TestUpdateXrayNativeRefusedOnOtherProtocol(t *testing.T) {
	svc := newInterfaces(t, testDB(t))
	ctx := context.Background()
	iface, err := svc.Create(ctx, CreateInterfaceInput{
		Name: "wg9", Protocol: model.ProtocolWireGuard,
		Subnet: "10.93.0.0/24", EndpointHost: "vpn.example.com", ListenPort: freeTCPPort(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Update(ctx, iface.ID, UpdateInterfaceInput{
		XrayNative: &model.XrayParams{Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityReality,
			Reality: model.XrayReality{Dest: "d:443", ServerNames: []string{"d"}}},
	})
	if FieldOf(err) != "xrayNative" {
		t.Fatalf("expected an xrayNative field error, got %v", err)
	}
}
