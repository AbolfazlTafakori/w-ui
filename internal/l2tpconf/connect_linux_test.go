package l2tpconf

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestL2TPClientConnects proves the configuration the panel renders for an
// L2TP/IPsec tunnel carries real traffic. It renders the server's IPsec
// connection (Swanctl), xl2tpd config (XL2TPD), pppd options (PPPOptions),
// chap-secrets (ChapSecrets) and tunnel secret (TunnelSecrets) through the
// production path, stands the full server stack up in one netns -- a stock
// charon doing IKEv1 transport IPsec, xl2tpd as the LNS, pppd per session --
// and a matching client stack (IPsec initiator + xl2tpd LAC + pppd) in another
// over a veth underlay, then pulls 2MB through the ppp tunnel.
//
// Each side runs stock charon in its own mount namespace with a private tmpfs
// /run, giving it its own vici and xl2tpd control sockets (a custom
// STRONGSWAN_CONF aborts on this build). Needs root, strongSwan, xl2tpd and
// pppd; skipped otherwise.
//
//	go test -c ./internal/l2tpconf/ && sudo ./l2tpconf.test -test.run TestL2TPClientConnects -test.v
func TestL2TPClientConnects(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root for network namespaces and ppp")
	}
	charon := "/usr/lib/ipsec/charon"
	if _, err := os.Stat(charon); err != nil {
		t.Skip("strongSwan charon not installed")
	}
	for _, b := range []string{"swanctl", "xl2tpd", "pppd"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skipf("%s not installed", b)
		}
	}

	const (
		srvUnder = "10.90.0.1"
		cliUnder = "10.90.0.2"
		gateway  = "10.55.0.1"
		clientIP = "10.55.0.2"
		originIP = "10.56.0.1"
		httpPort = "8899"
		username = "l2tpuser"
		password = "l2tppass123"
		psk      = "l2tptestpsk"
	)

	state := &State{Protocol: ProtocolL2TP, Interface: Iface{
		ID: 1, Name: "l2tp0",
		Subnet:     "10.55.0.0/24",
		Gateway:    gateway,
		MTU:        1400,
		PSK:        psk,
		Accounts:   []Account{{ID: 1, Username: username, Secret: password, IP: clientIP}},
		ListenAddr: srvUnder,
	}}

	// Server pieces, from the production renderers.
	serverIPsec := Swanctl(state)
	xl2tpdConf := XL2TPD(state)
	pppOptions := PPPOptions(state)
	tunnelSecrets := TunnelSecrets(state)

	// chap-secrets is a shared system file; append the panel's fenced block and
	// restore it afterwards.
	const chapPath = "/etc/ppp/chap-secrets"
	origChap, _ := os.ReadFile(chapPath)
	os.MkdirAll("/etc/ppp", 0o755)
	if err := os.WriteFile(chapPath, []byte(ChapSecrets(string(origChap), ProtocolL2TP, state)), 0o600); err != nil {
		t.Fatal(err)
	}
	defer os.WriteFile(chapPath, origChap, 0o600)

	// The server IPsec connection (from Swanctl) and a client IPsec initiator,
	// both in the shared swanctl dir; each charon loads both, harmlessly.
	clientIPsec := `connections {
    l2c {
        version = 1
        remote_addrs = ` + srvUnder + `
        proposals = default
        local { auth = psk }
        remote { auth = psk }
        children {
            l2c {
                mode = transport
                local_ts = dynamic[17]
                remote_ts = ` + srvUnder + `[17/1701]
                # No PFS group, matching the panel's phone-compatible ESP
                # proposals; strongSwan's "default" would offer PFS and the
                # server (correctly) rejects it, as a real L2TP client's would.
                esp_proposals = aes128gcm16
                start_action = trap
            }
        }
    }
}
secrets {
    ike-l2c { secret = "` + psk + `" }
}
`
	var written []string
	writeConf := func(name, body string) {
		p := filepath.Join("/etc/swanctl/conf.d", name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
		written = append(written, p)
	}
	os.MkdirAll("/etc/swanctl/conf.d", 0o700)
	writeConf("zz-l2s.conf", serverIPsec)
	writeConf("zz-l2c.conf", clientIPsec)

	// Rendered server run-files, placed on the host so the server namespace can
	// copy them into the paths xl2tpd reads (RunDir in its private /run).
	tmp := t.TempDir()
	optHost := filepath.Join(tmp, "options")
	xlHost := filepath.Join(tmp, "xl2tpd.conf")
	tsHost := filepath.Join(tmp, "l2tp-secrets")
	os.WriteFile(optHost, []byte(pppOptions), 0o600)
	os.WriteFile(xlHost, []byte(xl2tpdConf), 0o600)
	os.WriteFile(tsHost, []byte(tunnelSecrets), 0o600)
	blob := filepath.Join(tmp, "l2tpblob")
	os.WriteFile(blob, make([]byte, 2_000_000), 0o644)

	run := func(t *testing.T, name string, args ...string) {
		t.Helper()
		if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
		}
	}
	try := func(name string, args ...string) { _ = exec.Command(name, args...).Run() }

	try("systemctl", "stop", "strongswan", "xl2tpd")
	try("pkill", "-f", charon)
	try("pkill", "xl2tpd")
	time.Sleep(time.Second)
	defer func() {
		for _, p := range written {
			os.Remove(p)
		}
		try("pkill", "-f", charon)
		try("pkill", "xl2tpd")
		try("ip", "netns", "del", "l2s")
		try("ip", "netns", "del", "l2c")
	}()
	try("ip", "netns", "del", "l2s")
	try("ip", "netns", "del", "l2c")

	run(t, "ip", "netns", "add", "l2s")
	run(t, "ip", "netns", "add", "l2c")
	run(t, "ip", "link", "add", "vs", "type", "veth", "peer", "name", "vc")
	run(t, "ip", "link", "set", "vs", "netns", "l2s")
	run(t, "ip", "link", "set", "vc", "netns", "l2c")
	run(t, "ip", "-n", "l2s", "addr", "add", srvUnder+"/24", "dev", "vs")
	run(t, "ip", "-n", "l2c", "addr", "add", cliUnder+"/24", "dev", "vc")
	run(t, "ip", "-n", "l2s", "link", "set", "vs", "up")
	run(t, "ip", "-n", "l2c", "link", "set", "vc", "up")
	run(t, "ip", "-n", "l2s", "link", "set", "lo", "up")
	run(t, "ip", "-n", "l2c", "link", "set", "lo", "up")
	run(t, "ip", "-n", "l2s", "addr", "add", originIP+"/32", "dev", "lo")

	serverScript := `set -e
mount -t tmpfs none /run
mkdir -p ` + RunDir + ` /run/xl2tpd
cp ` + optHost + ` ` + RunDir + `/options
cp ` + xlHost + ` ` + RunDir + `/xl2tpd.conf
cp ` + tsHost + ` ` + RunDir + `/l2tp-secrets
` + charon + ` >/tmp/l2s.charon 2>&1 &
sleep 3
swanctl --load-all >/tmp/l2s.load 2>&1
python3 -m http.server ` + httpPort + ` --bind ` + originIP + ` --directory ` + tmp + ` >/dev/null 2>&1 &
xl2tpd -D -c ` + RunDir + `/xl2tpd.conf -C /run/xl2tpd/ctl >/tmp/l2s.xl2tpd 2>&1 &
sleep 300
`
	srv := exec.Command("ip", "netns", "exec", "l2s", "unshare", "--mount", "--propagation", "private", "bash", "-c", serverScript)
	if err := srv.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer func() { srv.Process.Kill(); srv.Wait() }()
	time.Sleep(6 * time.Second)

	clientScript := `set -e
mount -t tmpfs none /run
mkdir -p /run/l2c /run/xl2tpd
cat > /run/l2c/options <<P
noauth
refuse-eap
user ` + username + `
noccp
nodefaultroute
noipdefault
mtu 1400
mru 1400
P
cat > /run/l2c/xl2tpd.conf <<X
[global]
port = 0
[lac wui]
lns = ` + srvUnder + `
require chap = yes
refuse pap = yes
require authentication = yes
name = ` + username + `
pppoptfile = /run/l2c/options
X
` + charon + ` >/tmp/l2c.charon 2>&1 &
sleep 3
swanctl --load-all >/tmp/l2c.load 2>&1
swanctl --initiate --child l2c >/tmp/l2c.init 2>&1 || true
sleep 1
xl2tpd -D -c /run/l2c/xl2tpd.conf -C /run/xl2tpd/ctl >/tmp/l2c.xl2tpd 2>&1 &
sleep 2
echo "c wui" > /run/xl2tpd/ctl
for i in $(seq 1 25); do
  if ip -4 addr show ppp0 2>/dev/null | grep -q inet; then break; fi
  sleep 1
done
ip route add ` + originIP + `/32 dev ppp0 2>/dev/null || true
curl --max-time 20 -s -o /dev/null -w "BYTES=%{size_download}" http://` + originIP + `:` + httpPort + `/l2tpblob
`
	out, err := exec.Command("ip", "netns", "exec", "l2c", "unshare", "--mount", "--propagation", "private", "bash", "-c", clientScript).CombinedOutput()
	if err != nil {
		xl, _ := os.ReadFile("/tmp/l2c.xl2tpd")
		t.Fatalf("client side: %v\n%s\n--- client xl2tpd ---\n%s", err, out, xl)
	}
	if !strings.Contains(string(out), "BYTES=2000000") {
		xl, _ := os.ReadFile("/tmp/l2c.xl2tpd")
		init, _ := os.ReadFile("/tmp/l2c.init")
		t.Fatalf("tunnel did not carry 2MB: %q\n--- xl2tpd ---\n%s\n--- init ---\n%s", string(out), xl, init)
	}
	t.Logf("pulled 2000000 bytes through a real L2TP/IPsec tunnel on the panel's rendered config")
}
