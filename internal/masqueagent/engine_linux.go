//go:build linux

package masqueagent

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	connectip "github.com/quic-go/connect-ip-go"
	"github.com/quic-go/quic-go/http3"
	"github.com/yosida95/uritemplate/v3"
	"golang.org/x/sys/unix"

	"github.com/abolfazl/w-ui/internal/masqueconf"
)

// linuxEngine runs the CONNECT-IP server in this process. Each MASQUE inbound
// gets its own UDP listener, its own tunnel device (named for the interface, so
// the panel's existing NAT and routing cover it like any other overlay tunnel),
// and admits exactly the devices the panel named. Traffic is metered in
// userspace, by counting the bytes that cross each device's session.
type linuxEngine struct {
	log *slog.Logger

	mu      sync.Mutex
	ifaces  map[uint]*ifaceServer // by interface id
	fwdOnce sync.Once
}

// NewEngine is the engine on this machine.
func NewEngine(log *slog.Logger) Engine {
	return &linuxEngine{log: log, ifaces: map[uint]*ifaceServer{}}
}

// inboundTLS is the slice of the panel's MASQUE params this agent needs: the
// server TLS. It mirrors model.MASQUEParams' JSON so the agent need not link the
// database model.
type inboundTLS struct {
	TLS struct {
		ServerName string `json:"serverName"`
		CertMode   string `json:"certMode"`
		CertPath   string `json:"certPath"`
		KeyPath    string `json:"keyPath"`
		Cert       string `json:"cert"`
		Key        string `json:"key"`
	} `json:"tls"`
}

// EnsureInstalled turns on IP forwarding, which a tunnel that routes device
// traffic out to the internet needs. The systemd unit that runs this agent is
// install.sh's; there is no external binary to install.
func (e *linuxEngine) EnsureInstalled(context.Context) error {
	var err error
	e.fwdOnce.Do(func() {
		err = os.WriteFile("/proc/sys/net/ipv4/ip_forward", []byte("1\n"), 0o644)
	})
	if err != nil {
		return fmt.Errorf("enabling ip forwarding: %w", err)
	}
	return nil
}

// Reconcile brings the running servers to want: it stops the inbounds no longer
// wanted, and (re)starts those that are new or whose settings or device set
// changed. An unchanged inbound is left running, so a change to one inbound does
// not disturb another's sessions.
func (e *linuxEngine) Reconcile(ctx context.Context, want *masqueconf.State) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	wanted := map[uint]masqueconf.Iface{}
	for _, iface := range want.Interfaces {
		wanted[iface.ID] = iface
	}

	// Stop the inbounds that are gone.
	for id, srv := range e.ifaces {
		if _, ok := wanted[id]; !ok {
			srv.stop()
			delete(e.ifaces, id)
		}
	}

	// Start or restart the rest.
	var errs []string
	for id, iface := range wanted {
		fp := ifaceFingerprint(iface)
		if cur, ok := e.ifaces[id]; ok && cur.fingerprint == fp {
			continue // unchanged: leave its sessions alone
		}
		if cur, ok := e.ifaces[id]; ok {
			cur.stop()
			delete(e.ifaces, id)
		}
		srv, err := e.startIface(iface, fp)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", iface.Name, err))
			continue
		}
		e.ifaces[id] = srv
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

// Stop tears down every inbound and ends every session.
func (e *linuxEngine) Stop(context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	for id, srv := range e.ifaces {
		srv.stop()
		delete(e.ifaces, id)
	}
	return nil
}

// Running reports whether any inbound is up.
func (e *linuxEngine) Running() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.ifaces) > 0
}

// Usage reads and zeroes each device's byte counters across every inbound, and
// reports which are online with their source addresses.
func (e *linuxEngine) Usage(context.Context) ([]masqueconf.ReportAccount, error) {
	e.mu.Lock()
	servers := make([]*ifaceServer, 0, len(e.ifaces))
	for _, srv := range e.ifaces {
		servers = append(servers, srv)
	}
	e.mu.Unlock()

	var out []masqueconf.ReportAccount
	for _, srv := range servers {
		out = append(out, srv.usage()...)
	}
	return out, nil
}

// ifaceServer is one running MASQUE inbound: its listener, tunnel device and
// admitted devices.
type ifaceServer struct {
	log         *slog.Logger
	id          uint
	name        string
	fingerprint string

	udp  *net.UDPConn
	h3   *http3.Server
	tun  *os.File
	tunW sync.Mutex // one writer at a time to the tunnel device

	// admitted maps a device's Basic username to its account.
	admitted map[string]*account
	// peers maps an assigned overlay address to the live session currently on it,
	// for routing return packets back to the right device.
	mu    sync.RWMutex
	peers map[netip.Addr]*peer

	closeOnce sync.Once
	done      chan struct{}
}

// account is one admitted device.
type account struct {
	id     uint
	name   string
	secret string
	addr   netip.Addr

	up      atomic.Uint64
	down    atomic.Uint64
	active  atomic.Int32 // live sessions on this device
	ipMu    sync.Mutex
	lastIPs map[string]struct{}
}

// peer is one live CONNECT-IP session.
type peer struct {
	conn *connectip.Conn
	acct *account
}

// startIface brings up one inbound.
func (e *linuxEngine) startIface(iface masqueconf.Iface, fp string) (*ifaceServer, error) {
	prefix, err := netip.ParsePrefix(iface.Subnet)
	if err != nil {
		return nil, fmt.Errorf("subnet %q: %w", iface.Subnet, err)
	}
	gw := prefix.Masked().Addr().Next() // first host is the tunnel's gateway
	if !gw.IsValid() {
		return nil, fmt.Errorf("subnet %q has no host address", iface.Subnet)
	}

	var in inboundTLS
	if err := json.Unmarshal(iface.Inbound, &in); err != nil {
		return nil, fmt.Errorf("reading inbound: %w", err)
	}
	tlsConf, err := serverTLS(in)
	if err != nil {
		return nil, err
	}

	// The tunnel device is named for the interface so the panel's NAT and
	// routing, which key on the interface name and subnet, cover it unchanged.
	tun, err := openTUN(iface.Name)
	if err != nil {
		return nil, fmt.Errorf("opening the tunnel device: %w", err)
	}
	mtu := iface.MTU
	if mtu <= 0 {
		mtu = 1280
	}
	if err := configureLink(iface.Name, gw, prefix.Bits(), mtu); err != nil {
		tun.Close()
		return nil, err
	}

	udp, err := net.ListenUDP("udp", &net.UDPAddr{Port: iface.Port})
	if err != nil {
		tun.Close()
		return nil, fmt.Errorf("listening on udp %d: %w", iface.Port, err)
	}

	srv := &ifaceServer{
		log:         e.log.With("iface", iface.Name),
		id:          iface.ID,
		name:        iface.Name,
		fingerprint: fp,
		udp:         udp,
		tun:         tun,
		admitted:    map[string]*account{},
		peers:       map[netip.Addr]*peer{},
		done:        make(chan struct{}),
	}
	for _, a := range iface.Accounts {
		addr, err := netip.ParseAddr(a.Address)
		if err != nil {
			srv.log.Warn("a device has no valid overlay address; skipped", "device", a.Name, "address", a.Address)
			continue
		}
		srv.admitted[a.Name] = &account{id: a.ID, name: a.Name, secret: a.Secret, addr: addr, lastIPs: map[string]struct{}{}}
	}

	template := uritemplate.MustNew("https://" + udpHost(iface.Port) + masqueconf.ConnectPath)
	mux := http.NewServeMux()
	mux.HandleFunc(masqueconf.ConnectPath, srv.handle(template, iface))

	srv.h3 = &http3.Server{
		Handler:         mux,
		EnableDatagrams: true,
		TLSConfig:       tlsConf,
	}

	go func() {
		if err := srv.h3.Serve(udp); err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
			srv.log.Warn("the MASQUE listener stopped", "error", err)
		}
	}()
	go srv.pumpDown() // tunnel device -> the right device's session

	return srv, nil
}

// handle serves one CONNECT-IP request: it authenticates the device by HTTP
// Basic, proxies it, hands it its overlay address, and pumps its uplink.
func (s *ifaceServer) handle(template *uritemplate.Template, _ masqueconf.Iface) http.HandlerFunc {
	proxy := &connectip.Proxy{}
	return func(w http.ResponseWriter, r *http.Request) {
		acct, ok := s.authenticate(r)
		if !ok {
			w.Header().Set("Proxy-Authenticate", `Basic realm="masque"`)
			http.Error(w, "unauthorized", http.StatusProxyAuthRequired)
			return
		}
		req, err := connectip.ParseProxyRequest(r, template)
		if err != nil {
			http.Error(w, "bad connect-ip request", http.StatusBadRequest)
			return
		}
		conn, err := proxy.Proxy(w, req)
		if err != nil {
			s.log.Warn("could not proxy a device", "device", acct.name, "error", err)
			return
		}
		defer conn.Close()

		if err := conn.AssignAddresses([]netip.Prefix{netip.PrefixFrom(acct.addr, acct.addr.BitLen())}); err != nil {
			s.log.Warn("could not assign an address", "device", acct.name, "error", err)
			return
		}
		if err := conn.AdvertiseRoute([]connectip.IPRoute{allRoute(acct.addr.Is6())}); err != nil {
			s.log.Warn("could not advertise the route", "device", acct.name, "error", err)
			return
		}

		p := &peer{conn: conn, acct: acct}
		s.addPeer(acct.addr, p)
		acct.active.Add(1)
		acct.noteIP(r.RemoteAddr)
		defer func() {
			acct.active.Add(-1)
			s.removePeer(acct.addr, p)
		}()

		s.pumpUp(conn, acct)
	}
}

// authenticate reads the HTTP Basic credentials and returns the admitted device,
// matching the password in constant time is not attempted here: the secret is a
// high-entropy token drawn by the panel, not a user-chosen password.
func (s *ifaceServer) authenticate(r *http.Request) (*account, bool) {
	user, pass, ok := basicAuth(r.Header.Get("Proxy-Authorization"))
	if !ok {
		user, pass, ok = r.BasicAuth()
	}
	if !ok {
		return nil, false
	}
	acct, ok := s.admitted[user]
	if !ok || acct.secret == "" || acct.secret != pass {
		return nil, false
	}
	return acct, true
}

// pumpUp copies packets the device sends up the tunnel out to the kernel through
// the tunnel device, counting them against the device, and drops any whose
// source is not the device's own address.
func (s *ifaceServer) pumpUp(conn *connectip.Conn, acct *account) {
	buf := make([]byte, 1500)
	for {
		n, err := conn.ReadPacket(buf)
		if err != nil {
			return
		}
		pkt := buf[:n]
		src, ok := packetSource(pkt)
		if !ok || src != acct.addr {
			continue // anti-spoof: a device may only send as its own address
		}
		s.tunW.Lock()
		_, werr := s.tun.Write(pkt)
		s.tunW.Unlock()
		if werr != nil {
			return
		}
		acct.up.Add(uint64(n))
	}
}

// pumpDown reads packets the kernel routes into the tunnel device and sends each
// to the device whose overlay address is its destination, counting them.
func (s *ifaceServer) pumpDown() {
	buf := make([]byte, 1500)
	for {
		select {
		case <-s.done:
			return
		default:
		}
		n, err := s.tun.Read(buf)
		if err != nil {
			return
		}
		pkt := buf[:n]
		dst, ok := packetDest(pkt)
		if !ok {
			continue
		}
		s.mu.RLock()
		p := s.peers[dst]
		s.mu.RUnlock()
		if p == nil {
			continue // nobody is on that address
		}
		if _, err := p.conn.WritePacket(pkt); err != nil {
			continue
		}
		p.acct.down.Add(uint64(n))
	}
}

func (s *ifaceServer) addPeer(addr netip.Addr, p *peer) {
	s.mu.Lock()
	s.peers[addr] = p
	s.mu.Unlock()
}

func (s *ifaceServer) removePeer(addr netip.Addr, p *peer) {
	s.mu.Lock()
	if s.peers[addr] == p {
		delete(s.peers, addr)
	}
	s.mu.Unlock()
}

// usage snapshots and zeroes every device's counters.
func (s *ifaceServer) usage() []masqueconf.ReportAccount {
	out := make([]masqueconf.ReportAccount, 0, len(s.admitted))
	for _, a := range s.admitted {
		up := a.up.Swap(0)
		down := a.down.Swap(0)
		online := a.active.Load() > 0
		if up == 0 && down == 0 && !online {
			continue
		}
		out = append(out, masqueconf.ReportAccount{
			Account: a.id,
			Up:      up,
			Down:    down,
			Online:  online,
			IPs:     a.ips(),
		})
	}
	return out
}

// stop ends the inbound: it closes the listener, the tunnel device and every
// session.
func (s *ifaceServer) stop() {
	s.closeOnce.Do(func() {
		close(s.done)
		if s.h3 != nil {
			_ = s.h3.Close()
		}
		if s.udp != nil {
			_ = s.udp.Close()
		}
		if s.tun != nil {
			_ = s.tun.Close()
		}
	})
}

// noteIP records a device's current source address.
func (a *account) noteIP(remote string) {
	host := remote
	if h, _, err := net.SplitHostPort(remote); err == nil {
		host = h
	}
	a.ipMu.Lock()
	a.lastIPs[host] = struct{}{}
	a.ipMu.Unlock()
}

// ips returns and clears the device's recorded source addresses.
func (a *account) ips() []string {
	a.ipMu.Lock()
	defer a.ipMu.Unlock()
	if len(a.lastIPs) == 0 {
		return nil
	}
	out := make([]string, 0, len(a.lastIPs))
	for ip := range a.lastIPs {
		out = append(out, ip)
	}
	a.lastIPs = map[string]struct{}{}
	return out
}

// --- helpers -----------------------------------------------------------------

// ifaceFingerprint changes whenever anything the engine must act on changes, so
// an unchanged inbound is left running.
func ifaceFingerprint(iface masqueconf.Iface) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d|%s|%d|%s|%d|%s|%s\n", iface.ID, iface.Name, iface.Port, iface.Subnet, iface.MTU, iface.DNS, string(iface.Inbound))
	for _, a := range iface.Accounts {
		fmt.Fprintf(&b, "%d:%s:%s:%s\n", a.ID, a.Name, a.Secret, a.Address)
	}
	return b.String()
}

// serverTLS builds the listener's TLS from the inbound's certificate material.
func serverTLS(in inboundTLS) (*tls.Config, error) {
	var cert tls.Certificate
	var err error
	switch in.TLS.CertMode {
	case "file":
		cert, err = tls.LoadX509KeyPair(in.TLS.CertPath, in.TLS.KeyPath)
	default: // self or inline: the PEM is carried in the inbound
		if in.TLS.Cert == "" || in.TLS.Key == "" {
			return nil, errors.New("the inbound carries no certificate")
		}
		cert, err = tls.X509KeyPair([]byte(in.TLS.Cert), []byte(in.TLS.Key))
	}
	if err != nil {
		return nil, fmt.Errorf("loading the certificate: %w", err)
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{http3.NextProtoH3},
		MinVersion:   tls.VersionTLS13,
	}, nil
}

// allRoute is the route advertised to a device: everything, so the device sends
// all its traffic through the tunnel.
func allRoute(v6 bool) connectip.IPRoute {
	if v6 {
		return connectip.IPRoute{StartIP: netip.IPv6Unspecified(), EndIP: netip.MustParseAddr("ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff")}
	}
	return connectip.IPRoute{StartIP: netip.IPv4Unspecified(), EndIP: netip.MustParseAddr("255.255.255.255")}
}

// udpHost is the authority the request template matches; the host is not checked
// against the certificate here, so a placeholder with the port is enough.
func udpHost(port int) string { return fmt.Sprintf("0.0.0.0:%d", port) }

// basicAuth parses a "Basic base64(user:pass)" header value.
func basicAuth(header string) (user, pass string, ok bool) {
	const prefix = "Basic "
	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", "", false
	}
	raw, err := base64.StdEncoding.DecodeString(header[len(prefix):])
	if err != nil {
		return "", "", false
	}
	user, pass, found := strings.Cut(string(raw), ":")
	if !found {
		return "", "", false
	}
	return user, pass, true
}

// packetSource and packetDest read the addresses from an IPv4 or IPv6 header.
func packetSource(pkt []byte) (netip.Addr, bool) { return ipAddr(pkt, true) }
func packetDest(pkt []byte) (netip.Addr, bool)   { return ipAddr(pkt, false) }

func ipAddr(pkt []byte, source bool) (netip.Addr, bool) {
	if len(pkt) < 1 {
		return netip.Addr{}, false
	}
	switch pkt[0] >> 4 {
	case 4:
		if len(pkt) < 20 {
			return netip.Addr{}, false
		}
		off := 12
		if !source {
			off = 16
		}
		return netip.AddrFrom4([4]byte(pkt[off : off+4])), true
	case 6:
		if len(pkt) < 40 {
			return netip.Addr{}, false
		}
		off := 8
		if !source {
			off = 24
		}
		return netip.AddrFrom16([16]byte(pkt[off : off+16])), true
	}
	return netip.Addr{}, false
}

// openTUN opens a plain layer-3 tunnel device by name: whole IP packets, no
// packet-info prefix, so Read and Write carry one IP packet each.
func openTUN(name string) (*os.File, error) {
	const (
		cIFF_TUN   = 0x0001
		cIFF_NO_PI = 0x1000
	)
	fd, err := unix.Open("/dev/net/tun", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	var req struct {
		name  [16]byte
		flags uint16
		_     [22]byte
	}
	copy(req.name[:15], name)
	req.flags = cIFF_TUN | cIFF_NO_PI
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(unix.TUNSETIFF), uintptr(unsafe.Pointer(&req))); errno != 0 {
		unix.Close(fd)
		return nil, fmt.Errorf("TUNSETIFF %q: %w", name, errno)
	}
	return os.NewFile(uintptr(fd), "/dev/net/tun/"+name), nil
}

// configureLink gives the tunnel device its gateway address, MTU and up state.
// It shells out to ip, as the other engines shell out to systemctl, so the steps
// are plain in the logs and need no netlink of our own.
func configureLink(name string, gw netip.Addr, bits, mtu int) error {
	steps := [][]string{
		{"link", "set", "dev", name, "mtu", fmt.Sprintf("%d", mtu)},
		{"addr", "add", fmt.Sprintf("%s/%d", gw.String(), bits), "dev", name},
		{"link", "set", "dev", name, "up"},
	}
	for _, args := range steps {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		out, err := exec.CommandContext(ctx, "ip", args...).CombinedOutput()
		cancel()
		// Adding an address that is already there is not a failure worth undoing
		// the device for.
		if err != nil && !strings.Contains(string(out), "File exists") {
			return fmt.Errorf("ip %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}
