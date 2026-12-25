package masqueagent

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"testing"

	"github.com/abolfazl/w-ui/internal/masqueconf"
	"github.com/abolfazl/w-ui/internal/sbcert"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func server() *ifaceServer {
	return &ifaceServer{log: quiet(), admitted: map[string]*account{}, peers: map[netip.Addr]*peer{}, done: make(chan struct{})}
}

func dev(id uint, name, secret, addr string) masqueconf.Account {
	return masqueconf.Account{ID: id, Name: name, Secret: secret, Address: addr}
}

// A change of the devices leaves those that did not change as they are, count
// included; what one that is gone carried last is reported, once.
func TestADeviceChangeKeepsTheOthers(t *testing.T) {
	s := server()
	s.setAccounts([]masqueconf.Account{dev(1, "a", "x", "10.95.0.2"), dev(2, "b", "y", "10.95.0.3")})
	a, b := s.admitted["a"], s.admitted["b"]
	a.up.Add(10)
	b.up.Add(20)

	s.setAccounts([]masqueconf.Account{dev(1, "a", "x", "10.95.0.2"), dev(3, "c", "z", "10.95.0.4")})
	if s.admitted["a"] != a {
		t.Fatal("an unchanged device was replaced")
	}
	if s.addPeer(b.addr, &peer{acct: b}) {
		t.Fatal("a device cut off while connecting got its session")
	}
	got := map[uint]uint64{}
	for _, u := range s.usage() {
		got[u.Account] += u.Up
	}
	if got[1] != 10 || got[2] != 20 {
		t.Fatalf("usage lost: %v", got)
	}
	if left := s.usage(); len(left) != 0 {
		t.Fatalf("reported twice: %+v", left)
	}
	// Another password is another device's worth of trust.
	s.setAccounts([]masqueconf.Account{dev(1, "a", "new", "10.95.0.2")})
	if s.admitted["a"] == a {
		t.Fatal("a changed password kept the old device")
	}
}

func TestUsageLeftFromAStoppedServerIsAddedOnce(t *testing.T) {
	got := mergeUsage(
		[]masqueconf.ReportAccount{{Account: 1, Up: 1, Online: true}},
		[]masqueconf.ReportAccount{{Account: 1, Up: 2, Down: 3}, {Account: 2, Down: 4}})
	if len(got) != 2 || got[0].Up != 3 || got[0].Down != 3 || !got[0].Online || got[1].Down != 4 {
		t.Fatalf("merged: %+v", got)
	}
}

// An inbound restarted for new settings takes its tunnel device again at once.
// Its old reader used to hold it, and the inbound stayed down as "busy".
func TestARestartTakesTheTunnelDeviceAgain(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root for a tunnel device")
	}
	if _, err := os.Stat("/dev/net/tun"); err != nil {
		t.Skip("no /dev/net/tun here")
	}
	if _, err := exec.LookPath("ip"); err != nil {
		t.Skip("no ip command here")
	}
	cert, key, err := sbcert.SelfSigned("h.example.com")
	if err != nil {
		t.Fatal(err)
	}
	inbound, _ := json.Marshal(map[string]any{"tls": map[string]any{"certMode": "self", "cert": cert, "key": key}})
	u, err := net.ListenPacket("udp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	port := u.LocalAddr().(*net.UDPAddr).Port
	u.Close()
	state := func(mtu int) *masqueconf.State {
		return &masqueconf.State{Interfaces: []masqueconf.Iface{{ID: 1, Name: "wuimqtest", Port: port, Subnet: "10.213.0.0/24", MTU: mtu, Inbound: inbound,
			Accounts: []masqueconf.Account{dev(1, "a", "x", "10.213.0.2")}}}}
	}
	e := NewEngine(quiet())
	defer func() { _ = e.Stop(context.Background()) }()
	for i := range 5 {
		if refused, err := e.Reconcile(context.Background(), state(1280+i)); err != nil || len(refused) > 0 {
			t.Fatalf("restart %d: %v %v", i, refused, err)
		}
	}
}
