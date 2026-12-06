package masqueconf

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
)

func TestPaths(t *testing.T) {
	p := NewPaths("/data")
	if got, want := p.Dir, filepath.Join("/data", "masque"); got != want {
		t.Errorf("Dir = %q, want %q", got, want)
	}
	if got, want := p.State(), filepath.Join("/data", "masque", "state.json"); got != want {
		t.Errorf("State = %q, want %q", got, want)
	}
	if got, want := p.Report(), filepath.Join("/data", "masque", "report.json"); got != want {
		t.Errorf("Report = %q, want %q", got, want)
	}
}

func TestStateRoundTrip(t *testing.T) {
	in := &State{
		Interfaces: []Iface{{
			ID:      7,
			Name:    "masque",
			Port:    8443,
			Subnet:  "10.9.0.0/24",
			MTU:     1280,
			DNS:     "1.1.1.1",
			NAT:     "eth0",
			Inbound: json.RawMessage(`{"tls":{"serverName":"vpn.example.com"}}`),
			Accounts: []Account{
				{ID: 1, Name: "acct-1", Secret: "pw1", Address: "10.9.0.2"},
				{ID: 2, Name: "acct-2", Secret: "pw2", Address: "10.9.0.3"},
			},
		}},
	}
	raw, err := EncodeState(in)
	if err != nil {
		t.Fatalf("EncodeState: %v", err)
	}
	if in.Version != SchemaVersion {
		t.Errorf("EncodeState left Version = %d, want %d", in.Version, SchemaVersion)
	}
	out, err := DecodeState(raw)
	if err != nil {
		t.Fatalf("DecodeState: %v", err)
	}
	if len(out.Interfaces) != 1 || out.Interfaces[0].Subnet != "10.9.0.0/24" {
		t.Fatalf("round trip lost the interface: %+v", out.Interfaces)
	}
	a := out.Interfaces[0].Accounts
	if len(a) != 2 || a[1].Secret != "pw2" || a[1].Address != "10.9.0.3" {
		t.Errorf("round trip lost an account: %+v", a)
	}
}

func TestDecodeStateRejectsWrongVersion(t *testing.T) {
	_, err := DecodeState([]byte(`{"version":99,"interfaces":[]}`))
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
}

func TestDecodeStateRejectsNonJSON(t *testing.T) {
	_, err := DecodeState([]byte(`not json`))
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
}

func TestReportRoundTrip(t *testing.T) {
	in := &Report{
		At:    123,
		State: StateRunning,
		Accounts: []ReportAccount{
			{Account: 1, Up: 10, Down: 20, Online: true, IPs: []string{"1.2.3.4"}},
		},
	}
	raw, err := EncodeReport(in)
	if err != nil {
		t.Fatalf("EncodeReport: %v", err)
	}
	out, err := DecodeReport(raw)
	if err != nil {
		t.Fatalf("DecodeReport: %v", err)
	}
	if len(out.Accounts) != 1 || out.Accounts[0].Up != 10 || out.Accounts[0].Down != 20 {
		t.Errorf("round trip lost usage: %+v", out.Accounts)
	}
	if !out.Accounts[0].Online || len(out.Accounts[0].IPs) != 1 {
		t.Errorf("round trip lost liveness: %+v", out.Accounts[0])
	}
}

func TestDecodeReportRejectsWrongVersion(t *testing.T) {
	_, err := DecodeReport([]byte(`{"version":2}`))
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
}
