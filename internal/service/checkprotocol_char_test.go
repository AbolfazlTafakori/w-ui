package service

import (
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// This pins the behaviour of checkProtocolSettings before it was split into
// per-family helpers: for each protocol and each cross-field guard, whether it
// is accepted, whether the tunnel is a shared one (IKEv2), and what the port
// defaults to. A diff here is a validation change and must be deliberate.
type protoCase struct {
	name       string
	in         CreateInterfaceInput
	wantShared bool
	wantErr    bool
	wantPort   int
}

func protoCases() []protoCase {
	sn := "10.66.0.0/16"
	return []protoCase{
		{"wireguard", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn}, false, false, 0},
		{"openvpn", CreateInterfaceInput{Protocol: model.ProtocolOpenVPN, Subnet: sn}, false, false, 0},
		{"l2tp", CreateInterfaceInput{Protocol: model.ProtocolL2TP, Subnet: sn}, false, false, 1701},
		{"l2tp-badpsk", CreateInterfaceInput{Protocol: model.ProtocolL2TP, Subnet: sn, PSK: "a b"}, false, true, 1701},
		{"pptp", CreateInterfaceInput{Protocol: model.ProtocolPPTP, Subnet: sn}, false, false, 1723},
		{"ikev2", CreateInterfaceInput{Protocol: model.ProtocolIKEv2, Subnet: sn}, true, false, 500},
		{"openconnect", CreateInterfaceInput{Protocol: model.ProtocolOpenConnect, Subnet: sn}, false, false, 443},
		{"xraynative", CreateInterfaceInput{Protocol: model.ProtocolXrayNative, Subnet: sn}, false, true, 443},
		{"hysteria2", CreateInterfaceInput{Protocol: model.ProtocolHysteria2, Subnet: sn}, false, false, 443},
		{"tuic", CreateInterfaceInput{Protocol: model.ProtocolTUIC, Subnet: sn}, false, false, 443},
		{"anytls", CreateInterfaceInput{Protocol: model.ProtocolAnyTLS, Subnet: sn}, false, false, 443},
		{"shadowtls", CreateInterfaceInput{Protocol: model.ProtocolShadowTLS, Subnet: sn}, false, false, 443},
		{"masque", CreateInterfaceInput{Protocol: model.ProtocolMASQUE, Subnet: sn}, false, false, 443},
		// cross-field guards: a setting on the wrong protocol is refused.
		{"psk-on-wg", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn, PSK: "secretsecret"}, false, true, 0},
		{"l2tpplain-on-wg", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn, L2TPPlain: true}, false, true, 0},
		{"ikev2modes-on-wg", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn, IKEv2Modes: []string{"eap"}}, false, true, 0},
		{"openconnect-on-wg", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn, OpenConnect: &OpenConnectInput{}}, false, true, 0},
		{"xraynative-on-wg", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn, XrayNative: &model.XrayParams{}}, false, true, 0},
		{"hysteria2-on-wg", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn, Hysteria2: &model.Hysteria2Params{}}, false, true, 0},
		{"tuic-on-wg", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn, TUIC: &model.TUICParams{}}, false, true, 0},
		{"anytls-on-wg", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn, AnyTLS: &model.AnyTLSParams{}}, false, true, 0},
		{"shadowtls-on-wg", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn, ShadowTLS: &model.ShadowTLSParams{}}, false, true, 0},
		{"masque-on-wg", CreateInterfaceInput{Protocol: model.ProtocolWireGuard, Subnet: sn, MASQUE: &model.MASQUEParams{}}, false, true, 0},
	}
}

func TestCheckProtocolSettingsCharacterization(t *testing.T) {
	for _, c := range protoCases() {
		in := c.in
		shared, err := checkProtocolSettings(&in)
		if shared != c.wantShared {
			t.Errorf("%s: shared = %v, want %v", c.name, shared, c.wantShared)
		}
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, want error: %v", c.name, err, c.wantErr)
		}
		if in.ListenPort != c.wantPort {
			t.Errorf("%s: port = %d, want %d", c.name, in.ListenPort, c.wantPort)
		}
	}
}
