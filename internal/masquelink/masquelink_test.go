package masquelink

import (
	"encoding/json"
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
)

func TestProfileRejectsNonMasque(t *testing.T) {
	iface := &model.Interface{Protocol: model.ProtocolHysteria2, EndpointHost: "h"}
	if _, ok := Profile(iface, &model.Account{}); ok {
		t.Fatal("a non-MASQUE interface should have no MASQUE profile")
	}
}

func TestProfileRejectsNoHost(t *testing.T) {
	iface := &model.Interface{Protocol: model.ProtocolMASQUE}
	if _, ok := Profile(iface, &model.Account{ID: 1}); ok {
		t.Fatal("an interface with no endpoint host should have no profile")
	}
}

func TestProfileCarriesEndpointAndCredentials(t *testing.T) {
	iface := &model.Interface{
		Protocol:     model.ProtocolMASQUE,
		EndpointHost: "vpn.example.com",
		ListenPort:   443,
		DNS:          "1.1.1.1",
		MTU:          1280,
	}
	iface.MASQUE = model.JSON(model.MASQUEParams{TLS: model.MasqueTLS{CertMode: model.MasqueCertSelf, ServerName: "sni.example.com"}})
	acc := &model.Account{ID: 42, DeviceName: "phone", IP: "10.9.0.2", Password: "s3cret"}

	body, ok := Profile(iface, acc)
	if !ok {
		t.Fatal("a MASQUE interface with a host should yield a profile")
	}
	var p map[string]any
	if err := json.Unmarshal(body, &p); err != nil {
		t.Fatalf("profile is not JSON: %v", err)
	}
	if p["server"] != "vpn.example.com" || p["username"] != "acct-42" || p["password"] != "s3cret" {
		t.Errorf("profile endpoint/credentials wrong: %v", p)
	}
	if p["serverName"] != "sni.example.com" || p["insecure"] != true {
		t.Errorf("profile TLS wrong: %v", p)
	}
	if p["address"] != "10.9.0.2" || p["path"] != "/connect-ip" {
		t.Errorf("profile overlay/path wrong: %v", p)
	}
}

func TestProfileRealCertIsNotInsecure(t *testing.T) {
	iface := &model.Interface{Protocol: model.ProtocolMASQUE, EndpointHost: "h", ListenPort: 443}
	iface.MASQUE = model.JSON(model.MASQUEParams{TLS: model.MasqueTLS{CertMode: model.MasqueCertFile}})
	body, ok := Profile(iface, &model.Account{ID: 1})
	if !ok {
		t.Fatal("expected a profile")
	}
	var p map[string]any
	_ = json.Unmarshal(body, &p)
	if _, present := p["insecure"]; present {
		t.Errorf("a file-mode certificate should not be marked insecure: %v", p)
	}
}
