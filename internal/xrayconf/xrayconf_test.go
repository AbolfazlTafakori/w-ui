package xrayconf

import (
	"encoding/json"
	"testing"
)

func TestStateRoundTrips(t *testing.T) {
	in := &State{Interface: Iface{
		ID: 7, Name: "xr0", Port: 443,
		Inbound:  json.RawMessage(`{"variant":"vless","security":"reality"}`),
		Accounts: []Account{{ID: 1, Secret: "uuid-1", Email: "acct-1@wui", Flow: "xtls-rprx-vision"}},
	}}
	body, err := EncodeState(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := DecodeState(body)
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != SchemaVersion || out.Interface.ID != 7 || len(out.Interface.Accounts) != 1 ||
		out.Interface.Accounts[0].Email != "acct-1@wui" || string(out.Interface.Inbound) != `{"variant":"vless","security":"reality"}` {
		t.Fatalf("round-trip lost data: %+v", out.Interface)
	}
}

func TestReportRoundTrips(t *testing.T) {
	in := &Report{At: 123, State: StateRunning, Accounts: []ReportAccount{{Account: 1, Up: 10, Down: 20, Online: true, IPs: []string{"203.0.113.7"}}}}
	body, err := EncodeReport(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := DecodeReport(body)
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != SchemaVersion || out.State != StateRunning || len(out.Accounts) != 1 || out.Accounts[0].Up != 10 {
		t.Fatalf("round-trip lost data: %+v", out)
	}
}

// A state or report of another schema is refused, not read as if its fields
// meant what this build expects.
func TestWrongSchemaIsRefused(t *testing.T) {
	if _, err := DecodeState([]byte(`{"version":99}`)); err == nil {
		t.Error("a state of another version was accepted")
	}
	if _, err := DecodeReport([]byte(`{"version":99}`)); err == nil {
		t.Error("a report of another version was accepted")
	}
}
