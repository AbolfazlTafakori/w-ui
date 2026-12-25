package backend

import (
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// An edit of a proxy inbound's settings reopens its driver, whichever protocol
// it is; without it the engine served the old ones until the panel restarted.
// The same settings read again do not.
func TestAnEditOfAProxyInboundReopensIt(t *testing.T) {
	edits := map[model.Protocol]func(*model.Interface, string){
		model.ProtocolXrayNative: func(i *model.Interface, v string) {
			i.Xray = model.JSON(model.XrayParams{Reality: model.XrayReality{Dest: v}})
		},
		model.ProtocolHysteria2: func(i *model.Interface, v string) {
			i.Hysteria2 = model.JSON(model.Hysteria2Params{Obfs: model.Hysteria2Obfs{Password: v}})
		},
		model.ProtocolTUIC: func(i *model.Interface, v string) {
			i.TUIC = model.JSON(model.TUICParams{CongestionControl: v})
		},
		model.ProtocolAnyTLS: func(i *model.Interface, v string) {
			i.AnyTLS = model.JSON(model.AnyTLSParams{PaddingScheme: []string{v}})
		},
		model.ProtocolShadowTLS: func(i *model.Interface, v string) {
			i.ShadowTLS = model.JSON(model.ShadowTLSParams{CoverPassword: v})
		},
		model.ProtocolMASQUE: func(i *model.Interface, v string) {
			i.MASQUE = model.JSON(model.MASQUEParams{TLS: model.MasqueTLS{ServerName: v}})
		},
	}
	for p, edit := range edits {
		a, same, b := model.Interface{Protocol: p}, model.Interface{Protocol: p}, model.Interface{Protocol: p}
		edit(&a, "one")
		edit(&same, "one")
		edit(&b, "two")
		if fingerprint(&a) != fingerprint(&same) {
			t.Errorf("%s: unchanged settings reopen it", p)
		}
		if fingerprint(&a) == fingerprint(&b) {
			t.Errorf("%s: an edit does not reopen it", p)
		}
	}
}
