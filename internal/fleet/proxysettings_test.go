package fleet

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/handover"
)

// A proxy inbound reaches the node that serves it, and the panel that takes it
// over, with its settings and keys whole.
func TestAProxyInboundTravelsWithItsSettings(t *testing.T) {
	xray := model.Interface{Protocol: model.ProtocolXrayNative}
	xray.Xray = model.JSON(model.XrayParams{Variant: model.XrayVLESS, Reality: model.XrayReality{PrivateKey: "priv", PublicKey: "pub"}})
	hy := model.Interface{Protocol: model.ProtocolHysteria2}
	hy.Hysteria2 = model.JSON(model.Hysteria2Params{TLS: model.SingboxTLS{Cert: "c", Key: "k"}})
	tuic := model.Interface{Protocol: model.ProtocolTUIC}
	tuic.TUIC = model.JSON(model.TUICParams{CongestionControl: "bbr"})
	any := model.Interface{Protocol: model.ProtocolAnyTLS}
	any.AnyTLS = model.JSON(model.AnyTLSParams{PaddingScheme: []string{"stop=8"}})
	stls := model.Interface{Protocol: model.ProtocolShadowTLS}
	stls.ShadowTLS = model.JSON(model.ShadowTLSParams{CoverPassword: "c", ServerKey: "s"})
	masque := model.Interface{Protocol: model.ProtocolMASQUE}
	masque.MASQUE = model.JSON(model.MASQUEParams{TLS: model.MasqueTLS{Cert: "c", Key: "k"}})

	for _, want := range []model.Interface{xray, hy, tuic, any, stls, masque} {
		raw, err := json.Marshal(NodeInterface{Protocol: want.Protocol, ProxySettings: model.ProxySettingsOf(want)})
		if err != nil {
			t.Fatal(err)
		}
		var pushed NodeInterface
		if err := json.Unmarshal(raw, &pushed); err != nil {
			t.Fatal(err)
		}
		got := model.Interface{Protocol: want.Protocol}
		pushed.ProxySettings.Put(&got)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s pushed to a node:\n got %+v\nwant %+v", want.Protocol, model.ProxySettingsOf(got), model.ProxySettingsOf(want))
		}

		raw, err = json.Marshal(handoverTunnel(want))
		if err != nil {
			t.Fatal(err)
		}
		var handed handover.Tunnel
		if err := json.Unmarshal(raw, &handed); err != nil {
			t.Fatal(err)
		}
		got = model.Interface{Protocol: want.Protocol}
		handed.ProxySettings.Put(&got)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s handed over lost its settings", want.Protocol)
		}
	}
	// A WireGuard tunnel's push is what it was.
	raw, _ := json.Marshal(model.ProxySettingsOf(model.Interface{Protocol: model.ProtocolWireGuard}))
	if string(raw) != "{}" {
		t.Errorf("a WireGuard tunnel carries %s", raw)
	}
}
