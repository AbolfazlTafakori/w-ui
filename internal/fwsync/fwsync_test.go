package fwsync

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
)

func iface(p model.Protocol, port int) model.Interface {
	return model.Interface{Protocol: p, ListenPort: port, Enabled: true}
}

// Each tunnel is let in on what it is reached by, and on nothing else.
func TestEachTunnelIsLetInOnItsOwnPorts(t *testing.T) {
	tcpOVPN := iface(model.ProtocolOpenVPN, 443)
	tcpOVPN.OpenVPN.V.Transport = "tcp"
	oc := iface(model.ProtocolOpenConnect, 8443)
	oc.OpenConnect.V.DTLS = true
	plain := iface(model.ProtocolL2TP, 41701) // its own port is redirected to 1701 first
	plain.L2TP.V.AllowPlain = true
	off := iface(model.ProtocolWireGuard, 9999)
	off.Enabled = false
	hidden := iface(model.ProtocolWireGuard, 51821) // with veil beside it
	hidden.Stealth.V = model.StealthParams{Transport: model.TransportVeil, Port: 2096}
	awg := iface(model.ProtocolWireGuard, 51822) // which veil does not read
	awg.Mode, awg.Stealth.V = model.ModeAmnezia, model.StealthParams{Transport: model.TransportVeil, Port: 2097}
	wsLocal := iface(model.ProtocolWireGuard, 51823) // drift behind a web server on this machine
	wsLocal.Stealth.V = model.StealthParams{Transport: model.TransportDrift, Port: 8081}
	wsCDN := iface(model.ProtocolWireGuard, 51824) // drift a CDN reaches
	wsCDN.Stealth.V = model.StealthParams{Transport: model.TransportDrift, Port: 8082, Proxies: "198.51.100.0/24"}
	plainLocal := iface(model.ProtocolWireGuard, 51825) // bare behind a web server on this machine
	plainLocal.Stealth.V = model.StealthParams{Transport: model.TransportBare, Port: 8083}
	plainCDN := iface(model.ProtocolWireGuard, 51826) // bare a front elsewhere reaches
	plainCDN.Stealth.V = model.StealthParams{Transport: model.TransportBare, Port: 8084, Proxies: "198.51.100.0/24"}
	pollLocal := iface(model.ProtocolWireGuard, 51828) // relay behind a web server on this machine
	pollLocal.Stealth.V = model.StealthParams{Transport: model.TransportRelay, Port: 8085}
	pollCDN := iface(model.ProtocolWireGuard, 51829) // relay a CDN reaches
	pollCDN.Stealth.V = model.StealthParams{Transport: model.TransportRelay, Port: 8086, Proxies: "198.51.100.0/24"}
	direct := iface(model.ProtocolWireGuard, 51827) // anchor, the server itself
	direct.Stealth.V = model.StealthParams{Transport: model.TransportAnchor, Port: 2053}
	got := ForInterfaces([]model.Interface{
		iface(model.ProtocolWireGuard, 51820), iface(model.ProtocolOpenVPN, 1194), tcpOVPN, oc, plain,
		iface(model.ProtocolIKEv2, 41500), iface(model.ProtocolPPTP, 41723), off, hidden, awg, wsLocal, wsCDN,
		plainLocal, plainCDN, direct, pollLocal, pollCDN,
	})
	var s []string
	for _, r := range got {
		s = append(s, r.String())
	}
	want := "esp gre 443/tcp 1723/tcp 2053/tcp 8082/tcp 8084/tcp 8086/tcp 8443/tcp 500/udp 1194/udp 1701/udp 2096/udp 4500/udp 8443/udp 51820/udp 51821/udp 51822/udp 51823/udp 51824/udp 51825/udp 51826/udp 51827/udp 51828/udp 51829/udp"
	if strings.Join(s, " ") != want {
		t.Fatalf("got  %s\nwant %s", strings.Join(s, " "), want)
	}
	back, err := Decode(Encode(got))
	if err != nil || len(back) != len(got) {
		t.Fatalf("round trip: %v %v", back, err)
	}
}

// A proxy inbound is let in on the network it listens on: before, none was,
// and one made on a server with ufw on was reachable by nobody.
func TestAProxyInboundIsLetInOnItsOwnNetwork(t *testing.T) {
	xray := func(port int, p model.XrayParams) model.Interface {
		i := iface(model.ProtocolXrayNative, port)
		i.Xray = model.JSON(p)
		return i
	}
	off := iface(model.ProtocolHysteria2, 9999)
	off.Enabled = false
	got := ForInterfaces([]model.Interface{
		xray(1001, model.XrayParams{Variant: model.XrayVLESS, Transport: model.XrayTCP}),
		xray(1002, model.XrayParams{Variant: model.XrayVMess, Transport: model.XrayKCP}),
		xray(1003, model.XrayParams{Variant: model.XrayShadowsocks, Transport: model.XrayTCP}),
		xray(1004, model.XrayParams{Variant: model.XrayShadowsocks, Transport: model.XrayTCP, SSNetwork: "tcp"}),
		xray(1005, model.XrayParams{Variant: model.XrayVLESS, Transport: model.XrayXHTTP, Security: model.XraySecurityTLS, TLS: model.XrayTLS{ALPN: []string{"h3"}}}),
		xray(1006, model.XrayParams{Variant: model.XrayVLESS, Transport: model.XrayWS, Listen: "127.0.0.1"}), // behind a web server here
		iface(model.ProtocolHysteria2, 1011), iface(model.ProtocolTUIC, 1012), iface(model.ProtocolMASQUE, 1013),
		iface(model.ProtocolAnyTLS, 1014), iface(model.ProtocolShadowTLS, 1015), off,
	})
	var s []string
	for _, r := range got {
		s = append(s, r.String())
	}
	want := "1001/tcp 1003/tcp 1004/tcp 1014/tcp 1015/tcp 1002/udp 1003/udp 1005/udp 1011/udp 1012/udp 1013/udp"
	if strings.Join(s, " ") != want {
		t.Fatalf("got  %s\nwant %s", strings.Join(s, " "), want)
	}
}

// What a tunnel's customers send on, and what they ask the resolver on their
// gateway, is let through for its range; a proxy inbound has no such traffic,
// and one switched off has none now.
func TestATunnelsCustomersArePassedOn(t *testing.T) {
	wg, mq := iface(model.ProtocolWireGuard, 51820), iface(model.ProtocolMASQUE, 443)
	wg.Subnet, mq.Subnet = "10.66.0.1/16", "10.95.0.0/16"
	off, vless := iface(model.ProtocolOpenVPN, 1194), iface(model.ProtocolXrayNative, 8443)
	off.Subnet, off.Enabled, vless.Subnet = "10.8.0.0/16", false, "100.64.0.0/24"
	var s []string
	for _, r := range ForInterfaces([]model.Interface{wg, mq, off, vless}) {
		if r.From != "" {
			s = append(s, r.String())
		}
	}
	want := "dns from 10.66.0.0/16, dns from 10.95.0.0/16, route from 10.66.0.0/16, route from 10.95.0.0/16"
	if strings.Join(s, ", ") != want {
		t.Fatalf("got  %s\nwant %s", strings.Join(s, ", "), want)
	}
	if gw := (Rule{Proto: "dns", From: "10.66.0.0/16"}).gateway(); gw != "10.66.0.1" {
		t.Fatalf("the gateway is %s", gw)
	}
}

// Root acts on the file; one that is not the panel's is refused whole.
func TestAFileThePanelWouldNotWriteIsRefused(t *testing.T) {
	for _, bad := range []string{
		`{"version":2,"open":[]}`,
		`{"version":1,"open":[{"proto":"tcp","port":0}]}`,
		`{"version":1,"open":[{"proto":"tcp","port":70000}]}`,
		`{"version":1,"open":[{"proto":"icmp"}]}`,
		`{"version":1,"open":[{"proto":"gre","port":22}]}`,
		`{"version":1,"open":[{"proto":"tcp; reboot","port":22}]}`,
		`{"version":1,"open":[{"proto":"route"}]}`,
		`{"version":1,"open":[{"proto":"route","from":"0.0.0.0/0"}]}`,
		`{"version":1,"open":[{"proto":"route","from":"10.66.0.0/16 to any"}]}`,
		`{"version":1,"open":[{"proto":"tcp","port":22,"from":"10.66.0.0/16"}]}`,
		`not json`,
	} {
		if _, err := Decode([]byte(bad)); err == nil {
			t.Errorf("taken: %s", bad)
		}
	}
}

// fake is a firewall in memory; pre is what was in it before the helper.
type fake struct {
	name  string
	rules map[Rule]bool
}

func (f *fake) Name() string { return f.name }
func (f *fake) Allow(r Rule) (bool, error) {
	if f.rules[r] {
		return false, nil
	}
	f.rules[r] = true
	return true, nil
}
func (f *fake) Has(r Rule) (bool, error) { return f.rules[r], nil }
func (f *fake) Remove(r Rule) error      { delete(f.rules, r); return nil }

// What the helper opened it closes when no tunnel wants it; what was there
// before -- the operator's SSH, a port they opened themselves -- it never
// touches, even when a tunnel used it and went.
func TestOnlyTheHelpersOwnRulesAreClosed(t *testing.T) {
	RecordDir = filepath.Join(t.TempDir(), "rec")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	ssh, theirs := Rule{Proto: "tcp", Port: 22}, Rule{Proto: "udp", Port: 51820}
	fw := &fake{name: "ufw", rules: map[Rule]bool{ssh: true, theirs: true}}

	wg, ike := Rule{Proto: "udp", Port: 51820}, Rule{Proto: "udp", Port: 500}
	if err := Sync([]Rule{wg, ike, {Proto: "esp"}}, []Firewall{fw}, log); err != nil {
		t.Fatal(err)
	}
	if !fw.rules[ike] || !fw.rules[Rule{Proto: "esp"}] || !fw.rules[wg] {
		t.Fatalf("not opened: %v", fw.rules)
	}
	// Something took the helper's rule away: it is put back.
	delete(fw.rules, ike)
	if err := Sync([]Rule{wg, ike, {Proto: "esp"}}, []Firewall{fw}, log); err != nil {
		t.Fatal(err)
	}
	if !fw.rules[ike] {
		t.Fatal("the helper's rule was not put back")
	}
	// Every tunnel gone.
	if err := Sync(nil, []Firewall{fw}, log); err != nil {
		t.Fatal(err)
	}
	if fw.rules[ike] || fw.rules[Rule{Proto: "esp"}] {
		t.Fatalf("the helper's rules stayed: %v", fw.rules)
	}
	if !fw.rules[ssh] || !fw.rules[theirs] {
		t.Fatalf("an operator's rule was closed: %v", fw.rules)
	}
	if info, err := os.Stat(RecordDir); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
		t.Fatalf("the record is not root's alone: %v %v", info, err)
	}
}

// The installer writes the same units.
func TestTheUnitsAreTheInstallersOwn(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	script := strings.ReplaceAll(string(raw), "\r\n", "\n")
	service, watch, err := Units("/usr/local/bin/wui", "/var/lib/wui")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{ServiceUnit: service, PathUnit: watch} {
		re := regexp.MustCompile(`(?s)cat >/etc/systemd/system/` + regexp.QuoteMeta(name) + ` <<HELPER\n(.*?)\nHELPER\n`)
		m := re.FindStringSubmatch(script)
		if m == nil {
			t.Fatalf("install.sh writes no %s", name)
		}
		got := strings.NewReplacer("$BIN_PATH", "/usr/local/bin/wui", "$DATA_DIR", "/var/lib/wui").Replace(m[1] + "\n")
		if got != want {
			t.Errorf("%s differs from the installer's:\n--- here\n%s\n--- install.sh\n%s", name, want, got)
		}
	}
	if _, _, err := Units("/usr/local/bin/wui", "/var/lib/wui dir"); err == nil {
		t.Fatal("a path a unit cannot carry was taken")
	}
}

// What comes out of IPsec meets the firewall again as L2TP: with 1701 shut the
// phone's IPsec came up and nothing answered inside it.
func TestL2TPIsLetThroughOnceItIsOutOfIPsec(t *testing.T) {
	if got := ForInterfaces([]model.Interface{iface(model.ProtocolL2TP, 1701)}); !slices.Contains(got, Rule{Proto: "udp", Port: 1701}) {
		t.Fatalf("rules %v, want 1701/udp among them", got)
	}
	if got := ForInterfaces([]model.Interface{iface(model.ProtocolIKEv2, 500)}); slices.Contains(got, Rule{Proto: "udp", Port: 1701}) {
		t.Fatalf("rules %v open L2TP for IKEv2", got)
	}
}
