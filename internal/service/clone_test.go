package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/ipam"
)

func newInterfaces(t *testing.T, db *gorm.DB) *Interfaces {
	t.Helper()
	// Every interface belongs to a node, and creating one resolves this panel's
	// own entry. A fresh test database has no rows at all.
	if err := db.Create(&model.Node{Name: "local", Kind: model.KindLocal}).Error; err != nil {
		t.Fatal(err)
	}
	return NewInterfaces(db, ipam.NewPools(), quietLog())
}

// seedAmnezia makes the kind of tunnel worth copying: obfuscated, with a dozen
// settings nobody wants to retype; and gives a free port for its copy.
func seedAmnezia(t *testing.T, db *gorm.DB) (*Interfaces, *model.Interface, int) {
	t.Helper()
	ports := freeUDPPorts(t, 2)

	svc := newInterfaces(t, db)
	iface, err := svc.Create(context.Background(), CreateInterfaceInput{
		Name:         "wg0",
		Protocol:     model.ProtocolWireGuard,
		ListenPort:   ports[0],
		Subnet:       "10.66.0.0/24",
		EndpointHost: "vpn.example.com",
		MTU:          1380,
		DNS:          "1.1.1.1",
		NATInterface: "eth0",
		Mode:         model.ModeAmnezia,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return svc, iface, ports[1]
}

// The point of copying: the settings that make the tunnel behave as it does
// come across, so the copy is not subtly different from the original in a way
// found later by a customer who cannot connect.
func TestACopyKeepsHowTheTunnelBehaves(t *testing.T) {
	db := testDB(t)
	svc, src, copyPort := seedAmnezia(t, db)

	copy, err := svc.Clone(context.Background(), src.ID, CloneInput{
		Name: "wg1", ListenPort: copyPort, Subnet: "10.67.0.0/24",
	})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}

	if copy.Protocol != src.Protocol {
		t.Errorf("protocol = %v, want %v", copy.Protocol, src.Protocol)
	}
	if copy.MTU != src.MTU {
		t.Errorf("mtu = %d, want %d", copy.MTU, src.MTU)
	}
	if copy.DNS != src.DNS {
		t.Errorf("dns = %q, want %q", copy.DNS, src.DNS)
	}
	if copy.NATInterface != src.NATInterface {
		t.Errorf("nat interface = %q, want %q", copy.NATInterface, src.NATInterface)
	}
	if copy.Mode != src.Mode {
		t.Errorf("mode = %v, want %v", copy.Mode, src.Mode)
	}
	// Not asked for, so it comes from the original: a copy made to sit beside
	// it is reached at the same address.
	if copy.EndpointHost != src.EndpointHost {
		t.Errorf("endpoint = %q, want %q", copy.EndpointHost, src.EndpointHost)
	}
}

// Identity is never copied. Two tunnels sharing a server key would be two
// servers a customer cannot tell apart, and two sharing a subnet would hand the
// same address to two people.
func TestACopyGetsItsOwnIdentity(t *testing.T) {
	db := testDB(t)
	svc, src, copyPort := seedAmnezia(t, db)

	copy, err := svc.Clone(context.Background(), src.ID, CloneInput{
		Name: "wg1", ListenPort: copyPort, Subnet: "10.67.0.0/24",
	})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}

	if copy.ID == src.ID {
		t.Fatal("the copy is the original")
	}
	if copy.PublicKey == src.PublicKey || copy.PrivateKey == src.PrivateKey {
		t.Error("the copy shares the original's server key")
	}
	if copy.Subnet == src.Subnet {
		t.Error("the copy shares the original's address range")
	}
	if copy.ListenPort == src.ListenPort {
		t.Error("the copy shares the original's port")
	}
	if copy.Name == src.Name {
		t.Error("the copy shares the original's name")
	}
}

// The obfuscation profile is deliberately fresh.
//
// Copying it looks helpful and is the opposite: the reason for a second tunnel
// is that the first is being blocked, and two tunnels with the same S1-S4 and
// H1-H4 look identical to whatever is doing the blocking. A shared profile
// means both blocked by the same rule on the same day.
func TestACopyIsNotBlockedByTheSameRuleAsTheOriginal(t *testing.T) {
	db := testDB(t)
	svc, src, copyPort := seedAmnezia(t, db)

	copy, err := svc.Clone(context.Background(), src.ID, CloneInput{
		Name: "wg1", ListenPort: copyPort, Subnet: "10.67.0.0/24",
	})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}

	a, b := src.AWG.V, copy.AWG.V
	if a == (model.AWGParams{}) {
		t.Fatal("the original has no obfuscation profile, so this proves nothing")
	}
	if a == b {
		t.Error("the copy carries the original's obfuscation profile; " +
			"one rule would block both, which is what the copy exists to avoid")
	}
}

// Customers are not copied. A copy is an empty tunnel that behaves like the
// original; giving it the original's customers would double every allocation
// without anybody asking.
func TestACopyStartsEmpty(t *testing.T) {
	db := testDB(t)
	svc, src, copyPort := seedAmnezia(t, db)

	copy, err := svc.Clone(context.Background(), src.ID, CloneInput{
		Name: "wg1", ListenPort: copyPort, Subnet: "10.67.0.0/24",
	})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}

	var accounts int64
	if err := db.Model(&model.Account{}).Where("interface_id = ?", copy.ID).
		Count(&accounts).Error; err != nil {
		t.Fatal(err)
	}
	if accounts != 0 {
		t.Errorf("the copy came with %d devices on it", accounts)
	}
}

// A tunnel this panel does not own is one the central panel would overwrite on
// its next sync, so a copy of it would be a tunnel nobody manages.
func TestATunnelBelongingToAnotherPanelIsNotCopied(t *testing.T) {
	db := testDB(t)
	svc := newInterfaces(t, db)

	managed := model.Interface{
		Name: "wg9", Protocol: model.ProtocolWireGuard, Enabled: true, ListenPort: 51829,
		Subnet: "10.69.0.0/24", EndpointHost: "vpn.example.com", MTU: 1420,
		Managed: true, OriginID: 4,
	}
	if err := db.Create(&managed).Error; err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Clone(context.Background(), managed.ID, CloneInput{
		Name: "wg10", ListenPort: 51830, Subnet: "10.70.0.0/24",
	}); err == nil {
		t.Fatal("a tunnel owned by another panel was copied")
	}
}

// Resetting a tunnel is for traffic nobody should have been charged for — a
// test, a misconfiguration, a month being written off. The customers themselves
// must come through it untouched: their allowance, their date and their
// standing are not what was wrong.
func TestResettingATunnelClearsUsageAndNothingElse(t *testing.T) {
	db := testDB(t)
	svc, src, _ := seedAmnezia(t, db)

	expires := time.Now().Add(72 * time.Hour).UTC()
	c := model.Client{
		Name: "Roya", Protocol: model.ProtocolWireGuard, Status: model.StatusActive,
		QuotaBytes: 10 << 30, UsedBytes: 6 << 30, UpBytes: 2 << 30, DownBytes: 4 << 30,
		ExpiresAt: &expires, DeviceLimit: 2,
	}
	if err := db.Create(&c).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Account{
		ClientID: c.ID, InterfaceID: src.ID, DeviceName: "phone", IP: "10.66.0.2",
	}).Error; err != nil {
		t.Fatal(err)
	}

	n, err := svc.ResetTunnelUsage(context.Background(), src.ID)
	if err != nil {
		t.Fatalf("ResetTunnelUsage: %v", err)
	}
	if n != 1 {
		t.Errorf("reset %d customers, want 1", n)
	}

	var got model.Client
	if err := db.First(&got, c.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.UsedBytes != 0 || got.UpBytes != 0 || got.DownBytes != 0 {
		t.Errorf("usage was not cleared: used=%d up=%d down=%d",
			got.UsedBytes, got.UpBytes, got.DownBytes)
	}
	if got.QuotaBytes != 10<<30 {
		t.Errorf("the allowance was changed: %d", got.QuotaBytes)
	}
	if got.Status != model.StatusActive {
		t.Errorf("the customer's standing was changed: %s", got.Status)
	}
	if got.ExpiresAt == nil || !got.ExpiresAt.Equal(expires) {
		t.Errorf("the expiry date was changed: %v", got.ExpiresAt)
	}
}

// A tunnel nobody is on resets to nothing rather than failing.
func TestResettingAnEmptyTunnelIsNotAnError(t *testing.T) {
	db := testDB(t)
	svc, src, _ := seedAmnezia(t, db)

	n, err := svc.ResetTunnelUsage(context.Background(), src.ID)
	if err != nil {
		t.Fatalf("ResetTunnelUsage on an empty tunnel: %v", err)
	}
	if n != 0 {
		t.Errorf("reset %d customers on an empty tunnel", n)
	}
}

// A customer cut off for running out of traffic is back once the tunnel's
// usage is reset, as with resetting them alone: left stopped at zero used,
// the reset would have changed nothing they could notice. One whose date has
// passed, or who was switched off, stays as they are.
func TestResettingATunnelBringsBackWhoRanOut(t *testing.T) {
	db := testDB(t)
	svc, src, _ := seedAmnezia(t, db)

	past := time.Now().Add(-time.Hour).UTC()
	out := model.Client{Name: "out", Protocol: model.ProtocolWireGuard, Status: model.StatusExhausted, QuotaBytes: 1 << 30, UsedBytes: 1 << 30}
	ended := model.Client{Name: "ended", Protocol: model.ProtocolWireGuard, Status: model.StatusExpired, ExpiresAt: &past}
	off := model.Client{Name: "off", Protocol: model.ProtocolWireGuard, Status: model.StatusDisabled}
	for i, c := range []*model.Client{&out, &ended, &off} {
		if err := db.Create(c).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Create(&model.Account{ClientID: c.ID, InterfaceID: src.ID, DeviceName: "phone", IP: fmt.Sprintf("10.66.0.%d", i+2)}).Error; err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.ResetTunnelUsage(context.Background(), src.ID); err != nil {
		t.Fatal(err)
	}
	for c, want := range map[*model.Client]model.ClientStatus{&out: model.StatusActive, &ended: model.StatusExpired, &off: model.StatusDisabled} {
		var got model.Client
		if err := db.First(&got, c.ID).Error; err != nil {
			t.Fatal(err)
		}
		if got.Status != want {
			t.Errorf("%s is %s after the reset, want %s", c.Name, got.Status, want)
		}
	}
}

// Copying a proxy was refused outright, for want of the settings it is made of.
// The copy behaves the same and shares no key with the original.
func TestAProxyInboundIsCopiedWithItsSettingsAndNotItsKeys(t *testing.T) {
	svc := newInterfaces(t, testDB(t))
	ctx := context.Background()
	inputs := map[string]CreateInterfaceInput{
		"reality": {Protocol: model.ProtocolXrayNative, XrayNative: &model.XrayParams{Variant: model.XrayVLESS, Transport: model.XrayTCP,
			Security: model.XraySecurityReality, Flow: "xtls-rprx-vision",
			Reality: model.XrayReality{Dest: "www.speedtest.net:443", ServerNames: []string{"www.speedtest.net"}}}},
		"ss":     {Protocol: model.ProtocolXrayNative, XrayNative: &model.XrayParams{Variant: model.XrayShadowsocks, Method: "2022-blake3-aes-128-gcm"}},
		"hy":     {Protocol: model.ProtocolHysteria2, Hysteria2: &model.Hysteria2Params{UpMbps: 77, Obfs: model.Hysteria2Obfs{Type: model.Hysteria2ObfsSalamander}}},
		"tuic":   {Protocol: model.ProtocolTUIC, TUIC: &model.TUICParams{HeartbeatSeconds: 7}},
		"anytls": {Protocol: model.ProtocolAnyTLS, AnyTLS: &model.AnyTLSParams{}},
		"stls": {Protocol: model.ProtocolShadowTLS, ShadowTLS: &model.ShadowTLSParams{
			Handshake: model.ShadowTLSHandshake{Server: "www.speedtest.net", Port: 443}}},
		"masque": {Protocol: model.ProtocolMASQUE, Subnet: "10.95.0.0/16", MASQUE: &model.MASQUEParams{TLS: model.MasqueTLS{ServerName: "cdn.example.com"}}},
	}
	for name, in := range inputs {
		t.Run(name, func(t *testing.T) {
			in.Name, in.EndpointHost, in.ListenPort = name, "vpn.example.com", freeTCPPort(t)
			src, err := svc.Create(ctx, in)
			if err != nil {
				t.Fatal(err)
			}
			subnet := "100.64.77.0/24" // the dialog's guess
			if name == "masque" {
				subnet = "10.96.0.0/16"
			}
			c, err := svc.Clone(ctx, src.ID, CloneInput{Name: name + "2", ListenPort: freeTCPPort(t), Subnet: subnet})
			if err != nil {
				t.Fatal(err)
			}
			a, b := src, c
			for what, same := range map[string]bool{
				"reality key":    a.Xray.V.Reality.PrivateKey != "" && a.Xray.V.Reality.PrivateKey == b.Xray.V.Reality.PrivateKey,
				"ss key":         a.Xray.V.SSPassword != "" && a.Xray.V.SSPassword == b.Xray.V.SSPassword,
				"obfs password":  a.Hysteria2.V.Obfs.Password != "" && a.Hysteria2.V.Obfs.Password == b.Hysteria2.V.Obfs.Password,
				"hy2 key":        a.Hysteria2.V.TLS.Key != "" && a.Hysteria2.V.TLS.Key == b.Hysteria2.V.TLS.Key,
				"tuic key":       a.TUIC.V.TLS.Key != "" && a.TUIC.V.TLS.Key == b.TUIC.V.TLS.Key,
				"anytls key":     a.AnyTLS.V.TLS.Key != "" && a.AnyTLS.V.TLS.Key == b.AnyTLS.V.TLS.Key,
				"shadowtls key":  a.ShadowTLS.V.ServerKey != "" && a.ShadowTLS.V.ServerKey == b.ShadowTLS.V.ServerKey,
				"cover password": a.ShadowTLS.V.CoverPassword != "" && a.ShadowTLS.V.CoverPassword == b.ShadowTLS.V.CoverPassword,
				"masque key":     a.MASQUE.V.TLS.Key != "" && a.MASQUE.V.TLS.Key == b.MASQUE.V.TLS.Key,
			} {
				if same {
					t.Errorf("the copy has the original's %s", what)
				}
			}
			if b.Xray.V.Security != a.Xray.V.Security || b.Xray.V.Flow != a.Xray.V.Flow || b.Xray.V.Method != a.Xray.V.Method || b.Xray.V.Reality.Dest != a.Xray.V.Reality.Dest ||
				b.Hysteria2.V.UpMbps != a.Hysteria2.V.UpMbps || b.TUIC.V.HeartbeatSeconds != a.TUIC.V.HeartbeatSeconds ||
				b.ShadowTLS.V.Handshake != a.ShadowTLS.V.Handshake || b.MASQUE.V.TLS.ServerName != a.MASQUE.V.TLS.ServerName {
				t.Error("the copy does not behave as the original does")
			}
		})
	}
}
