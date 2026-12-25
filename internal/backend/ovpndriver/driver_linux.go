//go:build linux

package ovpndriver

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/ovpnconf"
)

const (
	// cmdTimeout bounds a management-interface exchange. The reconciler must not
	// stall on a server that has stopped answering.
	cmdTimeout = 10 * time.Second

	// startupGrace is how long the process is given to either bind its port or
	// fail. OpenVPN writes its pid file once it is past that point.
	startupGrace = 5 * time.Second
)

// Driver manages one OpenVPN server process.
type Driver struct {
	log *slog.Logger

	mu     sync.Mutex
	iface  *model.Interface
	layout ovpnconf.Layout
	// byName maps a username to the account it belongs to, so sessions read
	// from the management interface can be attributed without a database query.
	byName map[string]uint
	// bySecret is each username's password, as a fingerprint. A password
	// that changed has to end the session it was logged in with: OpenVPN
	// checks credentials at connect and never again, so an old password
	// stays good for as long as the customer stays connected, which is
	// exactly what rotating it is meant to stop.
	bySecret map[string]string

	// staleSaid is whether the log has been told the status file stopped
	// being written; said once, and again only after it was fresh between.
	staleSaid atomic.Bool
}

// New builds an unopened driver.
func New() *Driver {
	return &Driver{log: slog.Default(), byName: map[string]uint{}, bySecret: map[string]string{}}
}

// secretPrint is what a password is remembered as: never the password.
func secretPrint(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:8])
}

// SetLogger attaches the panel's logger.
func (d *Driver) SetLogger(l *slog.Logger) { d.log = l }

func (d *Driver) Protocol() model.Protocol { return model.ProtocolOpenVPN }

// Open lays out the interface's files and makes sure the server is running.
//
// It is written to be safe on an interface that is already up and carrying
// traffic. The process is only restarted when its configuration actually
// changed, because a restart disconnects every customer on the interface.
func (d *Driver) Open(ctx context.Context, iface *model.Interface) error {
	if iface.Protocol != model.ProtocolOpenVPN {
		return fmt.Errorf("%w: %s is %s", backend.ErrWrongProtocol, iface.Name, iface.Protocol)
	}
	if _, err := exec.LookPath("openvpn"); err != nil {
		return ErrNoBinary
	}
	if _, err := os.Stat("/dev/net/tun"); err != nil {
		return ErrNoTun
	}
	if iface.OpenVPN.V.CACert == "" || iface.OpenVPN.V.ServerKey == "" {
		return fmt.Errorf("ovpndriver: interface %s has no certificates; recreate it", iface.Name)
	}

	layout := ovpnconf.NewLayout(backend.DataDir, iface.Name)

	d.mu.Lock()
	d.iface = iface
	d.layout = layout
	d.mu.Unlock()

	if err := d.writeInterfaceFiles(iface, layout); err != nil {
		return err
	}
	if err := d.ensureRunning(ctx, iface, layout); err != nil {
		return err
	}

	d.log.Info("openvpn interface ready",
		"interface", iface.Name, "port", iface.ListenPort,
		"transport", iface.OpenVPN.V.Transport)
	return nil
}

// writeInterfaceFiles lays down everything that depends on the interface rather
// than on its accounts.
func (d *Driver) writeInterfaceFiles(iface *model.Interface, l ovpnconf.Layout) error {
	// Its own temp directory, on the real filesystem: see Layout.TempDir.
	if err := os.MkdirAll(l.TempDir(), 0o700); err != nil {
		return fmt.Errorf("ovpndriver: temp directory: %w", err)
	}
	if err := os.MkdirAll(l.ClientDir(), 0o700); err != nil {
		return fmt.Errorf("ovpndriver: create %s: %w", l.ClientDir(), err)
	}

	p := iface.OpenVPN.V
	// The server key and the tls-crypt key are both secrets that let the holder
	// impersonate this server, so they are written no wider than the account
	// running the panel.
	files := []struct {
		path string
		body string
		mode os.FileMode
	}{
		{l.CACert(), p.CACert + "\n", 0o644},
		{l.ServerCert(), p.ServerCert + "\n", 0o644},
		{l.ServerKey(), p.ServerKey + "\n", 0o600},
		{l.TLSCryptKey(), strings.TrimSpace(p.TLSCryptKey) + "\n", 0o600},
		{l.AuthScript(), ovpnconf.RenderAuthScript(l), 0o700},
	}
	for _, f := range files {
		if err := writeFileAtomic(f.path, f.body, f.mode); err != nil {
			return err
		}
	}

	conf, err := ovpnconf.RenderServer(iface, l)
	if err != nil {
		return err
	}
	return writeFileAtomic(l.ServerConf(), conf, 0o600)
}

// ensureRunning starts the server, adopts an already-running one, or restarts it
// if its configuration changed.
func (d *Driver) ensureRunning(ctx context.Context, iface *model.Interface, l ovpnconf.Layout) error {
	want, err := configFingerprint(l.ServerConf())
	if err != nil {
		return err
	}
	stampPath := filepath.Join(l.Dir, "config.fingerprint")

	pid, alive := runningPID(l)
	if alive {
		// A file that may not be there yet: missing is the empty case handled below.
		have, _ := os.ReadFile(stampPath)
		switch {
		case strings.TrimSpace(string(have)) != want:
			d.log.Info("openvpn configuration changed; restarting",
				"interface", iface.Name, "pid", pid)
		case dirIsReadOnlyFor(pid, l.TempDir()):
			d.log.Warn("the running openvpn server can no longer write its own "+
				"directory, so every login would fail; restarting",
				"interface", iface.Name, "pid", pid)
		default:
			// Already running the configuration we want. Leaving it alone is
			// the difference between a panel restart being invisible and it
			// disconnecting every customer on the interface.
			d.log.Info("adopted the running openvpn server",
				"interface", iface.Name, "pid", pid)
			return nil
		}
	}
	// The one recorded, and any other: a server the panel lost track of holds
	// the device, and each one started beside it exits at once.
	for _, pid := range serversOf("/proc", l.ServerConf()) {
		stop(pid)
	}

	if err := d.start(ctx, iface, l); err != nil {
		return err
	}
	return writeFileAtomic(stampPath, want+"\n", 0o600)
}

// start launches the server detached from the panel.
//
// Setsid puts it in its own session, so it survives the panel exiting. That is
// deliberate: upgrading or restarting the panel should not disconnect paying
// customers, and the pid file lets the next run adopt the process it left.
func (d *Driver) start(ctx context.Context, iface *model.Interface, l ovpnconf.Layout) error {
	// Cleanup on the way out: nothing is left to do if it fails, and the error that brought us here is the one reported.
	_ = os.Remove(l.Management())

	cmd := exec.Command("openvpn",
		"--config", l.ServerConf(),
		"--daemon",
		"--writepid", l.PIDFile(),
	)
	cmd.Dir = l.Dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s: %v: %s",
			ErrStartFailed, iface.Name, err, strings.TrimSpace(string(out)))
	}

	// --daemon returns as soon as it has forked, which is before the port is
	// bound. Waiting for the management socket means a failure to bind is
	// reported here rather than as a customer who cannot connect.
	deadline := time.Now().Add(startupGrace)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(l.Management()); err == nil {
			pid, _ := runningPID(l)
			d.log.Info("started openvpn", "interface", iface.Name, "pid", pid)
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}

	tail := lastLines(l.LogFile(), 5)
	return fmt.Errorf("%w: %s did not come up within %s: %s",
		ErrStartFailed, iface.Name, startupGrace, tail)
}

// Sync makes the server hold exactly the given accounts.
func (d *Driver) Sync(ctx context.Context, desired []backend.DesiredAccount) (backend.SyncReport, error) {
	d.mu.Lock()
	iface := d.iface
	l := d.layout
	d.mu.Unlock()

	if iface == nil {
		return backend.SyncReport{}, backend.ErrNotOpen
	}

	want := toAccountSet(desired)

	have, err := d.currentAssignments(l)
	if err != nil {
		return backend.SyncReport{}, err
	}
	dd := computeDiff(want, have)

	added := 0
	for _, a := range dd.write {
		if _, existed := have[a.Username]; !existed {
			added++
		}
	}
	unchanged := len(want) - len(dd.write)

	// The credential file is written whole. It is small, it is read on every
	// login rather than held open, and rewriting it entirely means a removed
	// customer cannot survive as a stale line.
	credentials := ovpnconf.RenderCredentials(toRenderAccounts(want))
	if err := writeFileIfChanged(l.Credentials(), credentials, 0o600); err != nil {
		return backend.SyncReport{}, err
	}

	for _, a := range dd.write {
		body, err := ovpnconf.RenderClientConfig(a, iface.Subnet)
		if err != nil {
			d.log.Warn("skipping an account with an unusable address",
				"username", a.Username, "error", err)
			continue
		}
		if err := writeFileAtomic(filepath.Join(l.ClientDir(), a.Username), body, 0o600); err != nil {
			return backend.SyncReport{}, err
		}
	}

	for _, username := range dd.remove {
		if err := os.Remove(filepath.Join(l.ClientDir(), username)); err != nil && !os.IsNotExist(err) {
			return backend.SyncReport{}, fmt.Errorf("ovpndriver: remove %s: %w", username, err)
		}
	}

	// Removing the credential only stops the next login. A customer who is
	// already connected stays connected until their session is cut, which for a
	// customer who has just run out of data is the whole point.
	//
	// The same goes for a password that changed: the session it opened is
	// ended too, so a rotated password takes effect now rather than at the
	// customer's next reconnect.
	cut := append([]string{}, dd.remove...)
	d.mu.Lock()
	for username, a := range want {
		if was, ok := d.bySecret[username]; ok && was != secretPrint(a.Secret) {
			cut = append(cut, username)
		}
	}
	d.mu.Unlock()
	for _, username := range cut {
		if err := d.kill(ctx, l, username); err != nil {
			d.log.Warn("could not disconnect an account",
				"username", username, "error", err)
		}
	}

	d.rememberNames(want)
	return dd.report(unchanged, added), nil
}

// currentAssignments reads the address directory back.
func (d *Driver) currentAssignments(l ovpnconf.Layout) (map[string]string, error) {
	entries, err := os.ReadDir(l.ClientDir())
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("ovpndriver: read %s: %w", l.ClientDir(), err)
	}

	files := make(map[string]string, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		body, err := os.ReadFile(filepath.Join(l.ClientDir(), e.Name()))
		if err != nil {
			continue
		}
		files[e.Name()] = string(body)
	}
	return parseClientConfigs(files), nil
}

func (d *Driver) rememberNames(want accountSet) {
	names := make(map[string]uint, len(want))
	secrets := make(map[string]string, len(want))
	for username, a := range want {
		names[username] = a.ID
		secrets[username] = secretPrint(a.Secret)
	}
	d.mu.Lock()
	d.byName = names
	d.bySecret = secrets
	d.mu.Unlock()
}

// Stats reports what the management interface says about connected clients.
//
// These counters are per session and reset on reconnect. They are used for
// presence and for the sharing detector, not for billing: billing is done from
// the nftables counters attached to each account's address, which survive
// reconnects and cannot be reset by the customer.
func (d *Driver) Stats(ctx context.Context) ([]backend.Stat, error) {
	d.mu.Lock()
	l := d.layout
	names := make(map[string]uint, len(d.byName))
	for k, v := range d.byName {
		names[k] = v
	}
	open := d.iface != nil
	d.mu.Unlock()

	if !open {
		return nil, backend.ErrNotOpen
	}

	raw, err := d.sessionReport(ctx, l)
	if err != nil {
		return nil, err
	}

	sessions := parseStatus(raw)
	out := make([]backend.Stat, 0, len(sessions))
	for _, s := range sessions {
		id, known := names[s.Username]
		if !known {
			// A session for a credential the panel does not recognise. It is
			// reported rather than silently dropped, because the next Sync
			// removing it is the correct outcome and worth being able to see.
			d.log.Warn("connected session for an unknown account", "username", s.Username)
			continue
		}
		out = append(out, backend.Stat{
			AccountID: id,
			RX:        s.RX,
			TX:        s.TX,
			// OpenVPN has real sessions, so presence is known rather than
			// inferred. Reporting connection time as the last handshake lets
			// the panel treat both protocols the same way.
			LastHandshake: time.Unix(s.Since, 0),
			Endpoint:      s.RealIP,
		})
	}
	return out, nil
}

// Kick disconnects an account's session.
func (d *Driver) Kick(ctx context.Context, accountID uint) error {
	d.mu.Lock()
	l := d.layout
	open := d.iface != nil
	var username string
	for name, id := range d.byName {
		if id == accountID {
			username = name
			break
		}
	}
	d.mu.Unlock()

	if !open {
		return backend.ErrNotOpen
	}
	if username == "" {
		return backend.ErrUnknownAcct
	}
	return d.kill(ctx, l, username)
}

func (d *Driver) kill(ctx context.Context, l ovpnconf.Layout, username string) error {
	cmd, err := killCommand(username)
	if err != nil {
		return err
	}
	_, err = d.management(ctx, l, cmd)
	return err
}

// Render produces the customer's .ovpn file.
func (d *Driver) Render(_ context.Context, acc *model.Account, iface *model.Interface) (backend.ClientProfile, error) {
	return backend.ClientProfile{
		Filename: fmt.Sprintf("%s.ovpn", acc.DeviceName),
		MIMEType: "application/x-openvpn-profile",
		Body:     []byte(ovpnconf.RenderClient(acc, iface)),
	}, nil
}

// Health reports whether the server process is answering.
func (d *Driver) Health(ctx context.Context) error {
	d.mu.Lock()
	l := d.layout
	open := d.iface != nil
	d.mu.Unlock()

	if !open {
		return backend.ErrNotOpen
	}
	if pid, alive := runningPID(l); !alive {
		return fmt.Errorf("ovpndriver: the server process is not running (last pid %d)", pid)
	}
	_, err := d.management(ctx, l, "pid\n")
	return err
}

// Close releases driver resources. The server keeps running: customers should
// not be disconnected because the panel is restarting.
func (d *Driver) Close() error {
	d.mu.Lock()
	d.iface = nil
	d.mu.Unlock()
	return nil
}

// sessionReport returns the same thing `status 2` does, from the file OpenVPN
// already writes.
//
// The server is told to write its status on a timer, in the same format the
// management command replies with, so asking over the socket was asking a
// second time for something already on disk. It was not free: at verb 3 every
// management connection logs three lines, the collector runs every two
// seconds, and this one call had written 17.8MB of "Client connected / CMD
// status 2 / Client disconnected" in twenty hours on a server with no
// customers on it -- around 8GB a year of noise on a 37GB disk, burying
// anything that would have been worth reading.
//
// The socket stays as the fallback. A server that has only just started has
// not written the file yet, and answering "no sessions" then would look like
// every customer had dropped at once.
func (d *Driver) sessionReport(ctx context.Context, l ovpnconf.Layout) (string, error) {
	raw, err := os.ReadFile(l.StatusFile())
	if err == nil && strings.Contains(string(raw), "END") {
		if statusFresh(string(raw), time.Now()) {
			d.staleSaid.Store(false)
			return string(raw), nil
		}
		if !d.staleSaid.Swap(true) {
			d.log.Warn("the OpenVPN status file is no longer being written; reading sessions from the management socket instead",
				"file", l.StatusFile(), "why", "it was likely replaced while the daemon ran, which then writes to the deleted file; restarting the tunnel makes it write here again")
		}
	}
	return d.management(ctx, l, "status 2\n")
}

// management runs one command against the management socket and returns the
// reply.
func (d *Driver) management(ctx context.Context, l ovpnconf.Layout, command string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, cmdTimeout)
	defer cancel()

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", l.Management())
	if err != nil {
		return "", fmt.Errorf("ovpndriver: management socket: %w", err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		// A socket option: a socket that will not take it fails on its next read or write, where that error is handled.
		_ = conn.SetDeadline(deadline)
	}

	if _, err := conn.Write([]byte(command)); err != nil {
		return "", fmt.Errorf("ovpndriver: write %q: %w", strings.TrimSpace(command), err)
	}

	// The management protocol has no length prefix and no single terminator:
	// each command ends with its own marker. Reading until one of them appears
	// avoids blocking until the deadline on every call.
	var b strings.Builder
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		b.WriteString(line)
		b.WriteByte('\n')

		if strings.HasPrefix(line, "END") ||
			strings.HasPrefix(line, "SUCCESS:") ||
			strings.HasPrefix(line, "ERROR:") {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return b.String(), fmt.Errorf("ovpndriver: read reply: %w", err)
	}
	return b.String(), nil
}

// runningPID is the server recorded for a tunnel, and whether it is alive.
func runningPID(l ovpnconf.Layout) (int, bool) {
	raw, err := os.ReadFile(l.PIDFile())
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pid <= 0 {
		return 0, false
	}
	// Alive is not enough. The file outlives a reboot, after which the number is
	// somebody else's -- another tunnel's server, as they start side by side --
	// and that was adopted in this one's place, or stopped.
	return pid, slices.Contains(serversOf("/proc", l.ServerConf()), pid)
}

// serversOf is every OpenVPN process running a configuration.
func serversOf(proc, conf string) []int {
	files, _ := filepath.Glob(filepath.Join(proc, "[0-9]*", "cmdline"))
	var out []int
	for _, f := range files {
		// One that ended meanwhile, or is not ours to look at, is not ours.
		raw, _ := os.ReadFile(f)
		args := strings.Split(string(raw), "\x00")
		if i := slices.Index(args, "--config"); i < 1 || i+1 >= len(args) || args[i+1] != conf || filepath.Base(args[0]) != "openvpn" {
			continue
		}
		if pid, err := strconv.Atoi(filepath.Base(filepath.Dir(f))); err == nil {
			out = append(out, pid)
		}
	}
	return out
}

// dirIsReadOnlyFor reports whether the process holding pid sees dir as a
// read-only filesystem.
//
// A server the panel adopts was started by an earlier run of the panel, and it
// kept that run's mount namespace. The unit makes everything but the data
// directory read-only, so a server carried across an upgrade that changed which
// paths are writable ends up with a read-only view of its own directory. It
// still listens, and its configuration fingerprint still matches, so the panel
// adopts it for ever -- but OpenVPN writes a deferred-authentication file for
// every login, and it cannot. Every customer is refused with AUTH_FAILED, and
// the server cannot even write the log line that says why.
//
// /proc/<pid>/root is that process's own view of the filesystem, so a probe
// written through it meets exactly the restriction OpenVPN would meet. Only a
// read-only filesystem is taken as an answer: anything else -- no such
// directory, no permission to look -- is left to the checks that follow, rather
// than restarting a server that is carrying traffic on a guess.
func dirIsReadOnlyFor(pid int, dir string) bool {
	probe := filepath.Join("/proc", strconv.Itoa(pid), "root", dir, ".writable")
	f, err := os.OpenFile(probe, os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		// Cleanup on the way out: nothing is left to do if it fails, and the error that brought us here is the one reported.
		_ = f.Close()
		// Cleanup on the way out: nothing is left to do if it fails, and the error that brought us here is the one reported.
		_ = os.Remove(probe)
		return false
	}
	return errors.Is(err, syscall.EROFS)
}

// stop ends a running server and waits for it to go.
func stop(pid int) {
	if pid <= 0 {
		return
	}
	// Stopping a process that may already be gone: its being gone is the goal.
	_ = syscall.Kill(pid, syscall.SIGTERM)

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); err != nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	// Stopping a process that may already be gone: its being gone is the goal.
	_ = syscall.Kill(pid, syscall.SIGKILL)
}

// configFingerprint hashes the server configuration, so a restart happens when
// the configuration actually changed and not merely because it was rewritten.
func configFingerprint(path string) (string, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("ovpndriver: fingerprint %s: %w", path, err)
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), nil
}

// writeFileAtomic writes through a temporary file and renames it into place, so
// a reader never sees a half-written file. OpenVPN reads several of these while
// running.
func writeFileAtomic(path, body string, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("ovpndriver: create %s: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".wui-*")
	if err != nil {
		return fmt.Errorf("ovpndriver: temp file in %s: %w", dir, err)
	}
	defer os.Remove(tmp.Name())

	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return fmt.Errorf("ovpndriver: chmod %s: %w", tmp.Name(), err)
	}
	if _, err := tmp.WriteString(body); err != nil {
		tmp.Close()
		return fmt.Errorf("ovpndriver: write %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("ovpndriver: close %s: %w", tmp.Name(), err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("ovpndriver: install %s: %w", path, err)
	}
	return nil
}

// writeFileIfChanged avoids rewriting a file whose contents already match.
func writeFileIfChanged(path, body string, mode os.FileMode) error {
	if existing, err := os.ReadFile(path); err == nil && string(existing) == body {
		return nil
	}
	return writeFileAtomic(path, body, mode)
}

// lastLines returns the tail of a log file, for error messages that would
// otherwise say only that something failed.
func lastLines(path string, n int) string {
	body, err := os.ReadFile(path)
	if err != nil {
		return "(no log)"
	}
	lines := strings.Split(strings.TrimRight(string(body), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}

// Destroy stops the server process; the tun device goes with it.
func (d *Driver) Destroy(ctx context.Context) error {
	d.mu.Lock()
	iface := d.iface
	d.mu.Unlock()
	if iface == nil {
		return nil
	}
	return StopServer(ctx, iface)
}

// StopServer ends the OpenVPN process for a tunnel by name, and removes a
// tun device of that name if one is left behind.
func StopServer(ctx context.Context, iface *model.Interface) error {
	l := ovpnconf.NewLayout(backend.DataDir, iface.Name)
	for _, pid := range serversOf("/proc", l.ServerConf()) {
		stop(pid)
	}
	if exec.CommandContext(ctx, "ip", "link", "show", "dev", iface.Name).Run() == nil {
		// A best-effort system step (tear down, probe or package housekeeping): the step after it checks what matters and reports it.
		_ = exec.CommandContext(ctx, "ip", "link", "del", "dev", iface.Name).Run()
	}
	// The directory goes with the tunnel. Everything in it is written again
	// from the record when a tunnel of this name next comes up -- the keys
	// live in the database -- and one left behind shows up in the status
	// menu as a tunnel that is "not running" long after it was deleted.
	if err := os.RemoveAll(l.Dir); err != nil {
		return fmt.Errorf("ovpndriver: remove %s: %w", l.Dir, err)
	}
	return nil
}

func init() {
	backend.RegisterRemover(model.ProtocolOpenVPN, StopServer)
}
