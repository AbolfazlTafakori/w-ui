package service

import (
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// TestDrawSingboxSecretsDrawsObfsPassword guards the fix for a config sing-box
// rejects: both obfuscators, salamander and gecko, are gated by a password
// sing-box requires, so the create path must draw one for whichever is on. An
// earlier version drew it for salamander only, so a gecko inbound generated a
// config sing-box refused with "missing obfs password".
func TestDrawSingboxSecretsDrawsObfsPassword(t *testing.T) {
	cases := []struct {
		name string
		typ  model.Hysteria2ObfsType
		want bool
	}{
		{"gecko draws a password", model.Hysteria2ObfsGecko, true},
		{"salamander draws a password", model.Hysteria2ObfsSalamander, true},
		{"no obfs draws none", model.Hysteria2ObfsNone, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := &model.Hysteria2Params{Obfs: model.Hysteria2Obfs{Type: c.typ}}
			if err := drawSingboxSecrets(p, "vpn.example"); err != nil {
				t.Fatal(err)
			}
			got := p.Obfs.Password != ""
			if got != c.want {
				t.Fatalf("obfs %q: password drawn = %v, want %v", c.typ, got, c.want)
			}
		})
	}

	// An obfs password already present (an edit that carried it over) is kept.
	p := &model.Hysteria2Params{Obfs: model.Hysteria2Obfs{Type: model.Hysteria2ObfsGecko, Password: "kept"}}
	if err := drawSingboxSecrets(p, "vpn.example"); err != nil {
		t.Fatal(err)
	}
	if p.Obfs.Password != "kept" {
		t.Fatalf("existing obfs password overwritten: %q", p.Obfs.Password)
	}
}
