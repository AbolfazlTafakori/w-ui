package service

import (
	"strings"
	"testing"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database/model"
)

func nativeXrayIface() *model.Interface {
	return &model.Interface{
		ID: 7, Name: "xr0", Protocol: model.ProtocolXrayNative,
		EndpointHost: "vpn.example.com", ListenPort: 443,
		Xray: model.JSON(model.XrayParams{
			Variant: model.XrayVLESS, Transport: model.XrayTCP, Security: model.XraySecurityReality,
			Flow:    "xtls-rprx-vision",
			Reality: model.XrayReality{ServerNames: []string{"d"}, PublicKey: "P", ShortIDs: []string{"ab"}},
		}),
	}
}

// A native xray device renders as a vless:// link through the same path every
// other protocol's configuration takes.
func TestNativeXrayRendersAVlessLink(t *testing.T) {
	iface := nativeXrayIface()
	acc := &model.Account{ID: 1, ClientID: 1, InterfaceID: 7, DeviceName: "phone",
		Secret: "11111111-1111-1111-1111-111111111111"}
	owner := &model.Client{ID: 1, Name: "Ali", Accounts: []model.Account{*acc}}

	profiles, err := renderProfiles(owner, acc, iface)
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 1 {
		t.Fatalf("profiles: %d", len(profiles))
	}
	if !strings.HasPrefix(profiles[0].Body, "vless://") {
		t.Fatalf("not a vless link: %q", profiles[0].Body)
	}
	if !strings.Contains(profiles[0].Body, "11111111-1111-1111-1111-111111111111@vpn.example.com:443") {
		t.Fatalf("link missing the device at the inbound: %q", profiles[0].Body)
	}
}

// The subscription's link list includes a native xray device's link, beside a
// 3x-ui node's, as one of the links a proxy app imports.
func TestLinkPartsIncludesNativeXray(t *testing.T) {
	iface := nativeXrayIface()
	byID := map[uint]model.Interface{7: *iface}
	rendered := []RenderedDevice{{
		Account: model.Account{ID: 1, InterfaceID: 7},
		Profile: backend.ClientProfile{MIMEType: "text/plain", Body: []byte("vless://uuid@vpn.example.com:443#xr0")},
	}}
	out := linkParts(rendered, byID)
	if len(out) != 1 || !strings.HasPrefix(string(out[0].Body), "vless://") {
		t.Fatalf("native xray link not carried through: %+v", out)
	}
}
