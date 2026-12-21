package xrayconf

import (
	"encoding/json"
	"testing"
)

func TestStateRoundTrips(t *testing.T) {
	in := &State{Interfaces: []Iface{
		{
			ID: 7, Name: "xr0", Port: 443,
			Inbound:  json.RawMessage(`{"variant":"vless","security":"reality"}`),
			Accounts: []Account{{ID: 1, Secret: "uuid-1", Email: "acct-1@wui", Flow: "xtls-rprx-vision"}},
		},
		{
			ID: 9, Name: "xr1", Port: 8443,
			Inbound:  json.RawMessage(`{"variant":"vmess","security":"tls"}`),
			Accounts: []Account{{ID: 2, Secret: "uuid-2", Email: "acct-2@wui"}},
		},
	}}
	body, err := EncodeState(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := DecodeState(body)
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != SchemaVersion || len(out.Interfaces) != 2 {
		t.Fatalf("round-trip lost interfaces: %+v", out)
	}
	if out.Interfaces[0].ID != 7 || len(out.Interfaces[0].Accounts) != 1 ||
		out.Interfaces[0].Accounts[0].Email != "acct-1@wui" || string(out.Interfaces[0].Inbound) != `{"variant":"vless","security":"reality"}` {
		t.Fatalf("round-trip lost data on the first inbound: %+v", out.Interfaces[0])
	}
	if out.Interfaces[1].ID != 9 || out.Interfaces[1].Port != 8443 {
		t.Fatalf("round-trip lost the second inbound: %+v", out.Interfaces[1])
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

// A state the previous release wrote -- one inbound under "interface", version
// 1 -- is migrated to the list this build reads, so an upgrade keeps serving
// that inbound rather than dropping every device on it.
func TestV1StateMigratesToV2(t *testing.T) {
	v1 := []byte(`{"version":1,"interface":{"id":7,"name":"xr0","port":443,"inbound":{"variant":"vless"},"accounts":[{"id":1,"secret":"uuid-1","email":"acct-1@wui","flow":"xtls-rprx-vision"}]}}`)
	st, err := DecodeState(v1)
	if err != nil {
		t.Fatalf("a v1 state should migrate, got: %v", err)
	}
	if st.Version != SchemaVersion || len(st.Interfaces) != 1 {
		t.Fatalf("not migrated to the current schema: %+v", st)
	}
	i := st.Interfaces[0]
	if i.ID != 7 || i.Port != 443 || len(i.Accounts) != 1 || i.Accounts[0].Secret != "uuid-1" || i.Accounts[0].Flow != "xtls-rprx-vision" {
		t.Fatalf("migration lost data: %+v", i)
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
