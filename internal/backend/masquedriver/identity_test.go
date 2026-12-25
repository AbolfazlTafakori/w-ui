package masquedriver

import (
	"encoding/json"
	"net/netip"
	"testing"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/masquelink"
)

// On a node a device has another id than on the panel its customer is on, and
// their file was written there: the node admits it by the name in the file, and
// counts it under its own id.
func TestANodeAdmitsTheNameInTheCustomersFile(t *testing.T) {
	iface := &model.Interface{Protocol: model.ProtocolMASQUE, EndpointHost: "node.example.com", ListenPort: 443}
	raw, ok := masquelink.Profile(iface, &model.Account{ID: 14, Secret: "s", IP: "10.96.0.2"})
	if !ok {
		t.Fatal("no file")
	}
	var file struct{ Username, Password string }
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	got, ok := accountFor(backend.DesiredAccount{ID: 3, OriginID: 14, Secret: "s", IP: netip.MustParseAddr("10.96.0.2")})
	if !ok || got.Name != file.Username || got.Secret != file.Password || got.ID != 3 {
		t.Fatalf("the node admits %+v, the file says %+v", got, file)
	}
	if own, _ := accountFor(backend.DesiredAccount{ID: 5, Secret: "s", IP: netip.MustParseAddr("10.96.0.3")}); own.Name != model.MasqueName(5) {
		t.Fatalf("a device of the panel's own is admitted as %q", own.Name)
	}
}
