package service

import (
	"context"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/occonf"
)

// panelCertOf is a panel's certificate for a name, in files as it has it.
func panelCertOf(t *testing.T, name string) PanelCert {
	t.Helper()
	cert, key, err := occonf.NewServerCert([]string{name})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	c := PanelCert{CertFile: filepath.Join(dir, "c.pem"), KeyFile: filepath.Join(dir, "k.pem")}
	for f, body := range map[string]string{c.CertFile: cert, c.KeyFile: key} {
		if err := os.WriteFile(f, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func tlsInbound(name string, port int, serverName string) CreateInterfaceInput {
	return CreateInterfaceInput{
		Name: name, Protocol: model.ProtocolXrayNative, EndpointHost: "vpn.example.com", ListenPort: port,
		XrayNative: &model.XrayParams{Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityTLS,
			TLS: model.XrayTLS{UsePanelCert: true, ServerName: serverName}},
	}
}

// A TLS inbound is given the panel's certificate only when there is one for
// its name; made without, it failed every handshake and said nothing.
func TestATLSInboundNeedsThePanelsCertificateForItsName(t *testing.T) {
	svc := newInterfaces(t, testDB(t))
	ctx := context.Background()
	if _, err := svc.Create(ctx, tlsInbound("x1", freeTCPPort(t), "")); FieldOf(err) != "xrayNative" {
		t.Fatalf("made with no panel certificate: %v", err)
	}
	svc.SetPanelCert(panelCertOf(t, "vpn.example.com"))
	if _, err := svc.Create(ctx, tlsInbound("x1", freeTCPPort(t), "www.speedtest.net")); FieldOf(err) != "xrayNative" {
		t.Fatalf("made with a certificate for another name: %v", err)
	}
	iface, err := svc.Create(ctx, tlsInbound("x1", freeTCPPort(t), ""))
	if err != nil {
		t.Fatal(err)
	}
	// The certificate gone, an edit that does not touch it still saves, and
	// one that asks for another name does not.
	svc.SetPanelCert(PanelCert{})
	p := iface.Xray.V
	p.SniffingOpts.Enabled = true
	if _, err := svc.Update(ctx, iface.ID, UpdateInterfaceInput{XrayNative: &p}); err != nil {
		t.Fatalf("an unrelated edit was refused: %v", err)
	}
	p.TLS.ServerName = "other.example.com"
	if _, err := svc.Update(ctx, iface.ID, UpdateInterfaceInput{XrayNative: &p}); FieldOf(err) != "xrayNative" {
		t.Fatalf("a name with no certificate was taken: %v", err)
	}
}

// Two inbounds share a number when one is TCP and the other UDP, and not
// otherwise -- a change of transport included.
func TestProxyInboundsClashOnTheirOwnNetworkOnly(t *testing.T) {
	svc := newInterfaces(t, testDB(t))
	ctx := context.Background()
	port := freeTCPPort(t)
	reality := func(tr model.XrayTransport) *model.XrayParams {
		p := &model.XrayParams{Variant: model.XrayVLESS, Transport: tr, Security: model.XraySecurityNone}
		return p
	}
	vless, err := svc.Create(ctx, CreateInterfaceInput{Name: "x1", Protocol: model.ProtocolXrayNative,
		EndpointHost: "h.example.com", ListenPort: port, XrayNative: reality(model.XrayTCP)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, CreateInterfaceInput{Name: "hy1", Protocol: model.ProtocolHysteria2,
		EndpointHost: "h.example.com", ListenPort: port, Hysteria2: &model.Hysteria2Params{}}); err != nil {
		t.Fatalf("Hysteria2 on UDP beside VLESS on TCP was refused: %v", err)
	}
	if _, err := svc.Create(ctx, CreateInterfaceInput{Name: "any1", Protocol: model.ProtocolAnyTLS,
		EndpointHost: "h.example.com", ListenPort: port, AnyTLS: &model.AnyTLSParams{}}); FieldOf(err) != "listenPort" {
		t.Fatalf("AnyTLS was put on VLESS's TCP port: %v", err)
	}
	if _, err := svc.Update(ctx, vless.ID, UpdateInterfaceInput{XrayNative: reality(model.XrayKCP)}); FieldOf(err) != "listenPort" {
		t.Fatalf("mKCP was moved onto Hysteria2's UDP port: %v", err)
	}
}

// Every proxy device has a file in the panel's own dialogs: one without failed
// the whole customer's.
func TestEveryProxyDeviceHasAProfile(t *testing.T) {
	shadow := model.Interface{Protocol: model.ProtocolShadowTLS}
	shadow.ShadowTLS = model.JSON(model.ShadowTLSParams{CoverPassword: "c", ServerKey: "k", Method: "2022-blake3-aes-128-gcm"})
	for _, tc := range []struct {
		iface model.Interface
		want  string
	}{
		{model.Interface{Protocol: model.ProtocolHysteria2}, "hysteria2://"},
		{model.Interface{Protocol: model.ProtocolTUIC}, "tuic://"},
		{model.Interface{Protocol: model.ProtocolAnyTLS}, "anytls://"},
		{shadow, `"type": "shadowtls"`},
		{model.Interface{Protocol: model.ProtocolMASQUE}, `"password": "the-secret"`},
	} {
		tc.iface.ID, tc.iface.Name, tc.iface.EndpointHost, tc.iface.ListenPort = 3, "p0", "h.example.com", 443
		acc := &model.Account{ID: 1, InterfaceID: 3, DeviceName: "phone", Secret: "the-secret"}
		got, err := renderProfiles(&model.Client{ID: 1, Name: "Ali", Accounts: []model.Account{*acc}}, acc, &tc.iface)
		if err != nil || len(got) != 1 {
			t.Fatalf("%s: %d profiles, %v", tc.iface.Protocol, len(got), err)
		}
		if !strings.Contains(got[0].Body, tc.want) || got[0].Filename == "" {
			t.Errorf("%s: %q as %q", tc.iface.Protocol, got[0].Body, got[0].Filename)
		}
	}
}

// A proxy app's list carries the sing-box links, each host by its name, and
// leaves out the files that are no link.
func TestTheLinkListCarriesSingboxLinks(t *testing.T) {
	byID := map[uint]model.Interface{
		1: {ID: 1, Name: "hy0", Protocol: model.ProtocolHysteria2},
		2: {ID: 2, Name: "st0", Protocol: model.ProtocolShadowTLS},
		3: {ID: 3, Name: "mq0", Protocol: model.ProtocolMASQUE},
	}
	dev := func(id uint, body string, h *model.Host) RenderedDevice {
		return RenderedDevice{Account: model.Account{InterfaceID: id}, Profile: backend.ClientProfile{Body: []byte(body)}, Host: h}
	}
	out := linkParts([]RenderedDevice{
		dev(1, "hysteria2://pw@h:443?insecure=1#hy0", nil),
		dev(1, "hysteria2://pw@e:443?insecure=1#hy0", &model.Host{Name: "edge"}),
		dev(2, `{"outbounds": []}`, nil),
		dev(3, `{"protocol": "masque"}`, nil),
	}, byID)
	if len(out) != 2 {
		t.Fatalf("%d links: %+v", len(out), out)
	}
	if string(out[0].Body) != "hysteria2://pw@h:443?insecure=1#hy0" {
		t.Errorf("first: %s", out[0].Body)
	}
	if !strings.HasPrefix(string(out[1].Body), "hysteria2://pw@e:443?insecure=1#hy0%20") || !strings.HasSuffix(string(out[1].Body), "edge") {
		t.Errorf("second is not named after its host: %s", out[1].Body)
	}
}

// The form is shown a pasted certificate without its key, and sends it back so:
// the key stays, and another certificate still has to bring its own.
func TestAnEditKeepsTheKeyItIsNotShown(t *testing.T) {
	svc := newInterfaces(t, testDB(t))
	ctx := context.Background()
	cert, key, err := occonf.NewServerCert([]string{"h.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	hy, err := svc.Create(ctx, CreateInterfaceInput{Name: "hy1", Protocol: model.ProtocolHysteria2,
		EndpointHost: "h.example.com", ListenPort: freeTCPPort(t),
		Hysteria2: &model.Hysteria2Params{TLS: model.SingboxTLS{CertMode: model.SingboxCertInline, Cert: cert, Key: key}}})
	if err != nil {
		t.Fatal(err)
	}
	shown := *hy
	shown.RedactProxyKeys()
	p := shown.Hysteria2.V
	if p.TLS.Key != "" || hy.Hysteria2.V.TLS.Key == "" {
		t.Fatal("redaction left the key, or took it from the stored inbound")
	}
	p.UpMbps = 10
	got, err := svc.Update(ctx, hy.ID, UpdateInterfaceInput{Hysteria2: &p})
	if err != nil {
		t.Fatal(err)
	}
	if got.Hysteria2.V.TLS.Key != key || got.Hysteria2.V.UpMbps != 10 {
		t.Fatal("the edit lost the key or was not saved")
	}
	p.TLS.Cert = "another certificate"
	if _, err := svc.Update(ctx, hy.ID, UpdateInterfaceInput{Hysteria2: &p}); FieldOf(err) != "hysteria2" {
		t.Fatalf("a new certificate was taken without its key: %v", err)
	}
}

// A customer out of traffic is let back on by an allowance that covers what they
// used, and by none at all.
func TestMoreTrafficOrNoLimitLetsACustomerBackOn(t *testing.T) {
	const gib = uint64(1) << 30
	p := newSeatPanel(t)
	ctx := context.Background()
	for quota, want := range map[uint64]model.ClientStatus{0: model.StatusActive, 5 * gib: model.StatusActive, 1: model.StatusExhausted} {
		c, err := p.clients.Create(ctx, CreateInput{Name: fmt.Sprintf("c%d", quota), InterfaceIDs: []uint{1}, DeviceLimit: 1, QuotaBytes: gib})
		if err != nil {
			t.Fatal(err)
		}
		if err := p.db.Model(&model.Client{}).Where("id = ?", c.ID).Updates(map[string]any{"used_bytes": gib, "status": model.StatusExhausted}).Error; err != nil {
			t.Fatal(err)
		}
		if _, err := p.clients.Update(ctx, c.ID, UpdateInput{QuotaBytes: &quota}); err != nil {
			t.Fatal(err)
		}
		if got := reload(t, p.db, c.ID); got.Status != want {
			t.Errorf("an allowance of %d left them %s, want %s", quota, got.Status, want)
		}
	}
}

// A proxy gives its devices no address, so the range on its row must not cap
// how many it takes; one made when that was 253 is widened, keeping everyone.
func TestAProxyInboundIsNotCappedByAnInternalRange(t *testing.T) {
	db := testDB(t)
	svc := newInterfaces(t, db)
	ctx := context.Background()
	mk := func(name, subnet string) *model.Interface {
		t.Helper()
		iface, err := svc.Create(ctx, CreateInterfaceInput{
			Name: name, Protocol: model.ProtocolXrayNative, EndpointHost: "vpn.example.com", ListenPort: freeTCPPort(t), Subnet: subnet,
			XrayNative: &model.XrayParams{Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityNone}})
		if err != nil {
			t.Fatal(err)
		}
		return iface
	}
	old, next := mk("old", "100.64.0.0/24"), mk("next", "100.64.1.0/24")
	clients := NewClients(db, svc.pools, quietLog())
	var kept []uint
	for i := range 20 {
		c, err := clients.Create(ctx, CreateInput{Name: fmt.Sprintf("c%d", i), InterfaceIDs: []uint{old.ID, next.ID}})
		if err != nil {
			t.Fatal(err)
		}
		kept = append(kept, c.ID)
	}
	svc.WidenProxySubnets(ctx)

	seen := map[string]bool{}
	for _, iface := range []*model.Interface{old, next, mk("fresh", "")} {
		var row model.Interface
		if err := db.First(&row, iface.ID).Error; err != nil {
			t.Fatal(err)
		}
		pfx, err := netip.ParsePrefix(row.Subnet)
		if err != nil || pfx.Bits() != 16 || seen[row.Subnet] {
			t.Errorf("%s has %s, want a /16 of its own", row.Name, row.Subnet)
		}
		seen[row.Subnet] = true
		var accs []model.Account
		if err := db.Where("interface_id = ?", row.ID).Find(&accs).Error; err != nil {
			t.Fatal(err)
		}
		for _, a := range accs {
			if ip, err := netip.ParseAddr(a.IP); err != nil || !pfx.Contains(ip) {
				t.Errorf("a device of %s has %s, outside %s", row.Name, a.IP, row.Subnet)
			}
		}
		if iface.Name != "fresh" && len(accs) != len(kept) {
			t.Errorf("%s has %d devices, want %d", row.Name, len(accs), len(kept))
		}
	}
	// And the pool in use follows: room for more than 253.
	if _, release, err := clients.reserve(ctx, old.ID, 400); err != nil {
		t.Errorf("400 more devices: %v", err)
	} else {
		release()
	}
}
