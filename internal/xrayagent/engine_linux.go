//go:build linux

package xrayagent

import (
	"context"
	"fmt"
	"github.com/abolfazl/w-ui/internal/enginekit"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// The engine's places on the machine.
const (
	xrayConfDir  = "/usr/local/etc/wui-xray"
	xrayConf     = xrayConfDir + "/config.json"
	xrayUnit     = "/etc/systemd/system/wui-xray.service"
	xrayService  = "wui-xray.service"
	apiServer    = "127.0.0.1:10085"
	xrayAssetDir = "/usr/local/share/wui-xray"
)

// Geo data: the files a geosite:/geoip: routing rule needs, and where auto mode
// fetches them when the operator has not set a source of their own. The default
// is the community rules set widely used in this region, which carries the
// country and ad/malware categories operators reach for.
const (
	geoipFile      = "geoip.dat"
	geositeFile    = "geosite.dat"
	defaultGeoBase = "https://github.com/Loyalsoldier/v2ray-rules-dat/releases/latest/download/"
	maxGeoBytes    = 100 << 20 // a .dat is a few MB; this is a sane ceiling
	geoStaleAfter  = 7 * 24 * time.Hour
)

// linuxEngine runs the real xray. xray itself runs under systemd, not as a
// child of this agent, so an agent restart -- for an update -- leaves every
// session up; the agent only talks to it. Users are added and removed on the
// live inbound through `xray api adu`/`rmu`, which reach xray's gRPC
// HandlerService on the loopback, so no device change restarts anyone.
type linuxEngine struct {
	log *slog.Logger
	bin string // the xray binary, resolved once
}

// NewEngine is the engine on this machine.
func NewEngine(log *slog.Logger) Engine { return &linuxEngine{log: log} }

func (e *linuxEngine) run(ctx context.Context, timeout time.Duration, stdin, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, tail(out))
	}
	return out, nil
}

func tail(out []byte) string {
	s := strings.TrimSpace(string(out))
	if len(s) > 400 {
		s = "..." + s[len(s)-400:]
	}
	return s
}

// EnsureInstalled finds the xray binary and installs the systemd unit. It does
// not install xray itself: that is the operator's to put on the server, since
// which build and where varies, and the panel says so when it is missing.
func (e *linuxEngine) EnsureInstalled(ctx context.Context) error {
	if e.bin == "" {
		bin, err := exec.LookPath("xray")
		if err != nil {
			for _, p := range []string{"/usr/local/bin/xray", "/usr/bin/xray"} {
				if _, statErr := os.Stat(p); statErr == nil {
					bin, err = p, nil
					break
				}
			}
		}
		if err != nil || bin == "" {
			return fmt.Errorf("xray is not installed; put the xray binary on this server")
		}
		e.bin = bin
	}
	if err := os.MkdirAll(xrayConfDir, 0o750); err != nil {
		return err
	}
	if err := os.MkdirAll(xrayAssetDir, 0o750); err != nil {
		return err
	}
	unit := fmt.Sprintf(`[Unit]
Description=W-UI xray engine
After=network.target

[Service]
Environment=XRAY_LOCATION_ASSET=%s
ExecStart=%s run -c %s
Restart=on-failure
RestartSec=2
LimitNOFILE=1048576

[Install]
WantedBy=multi-user.target
`, xrayAssetDir, e.bin, xrayConf)
	if cur, err := os.ReadFile(xrayUnit); err != nil || string(cur) != unit {
		if err := writeAtomicFile(xrayUnit, unit, 0o644); err != nil {
			return fmt.Errorf("writing the xray unit: %w", err)
		}
		if _, err := e.run(ctx, 30*time.Second, "", "systemctl", "daemon-reload"); err != nil {
			return err
		}
	}
	return nil
}

// Restart writes the config and (re)starts xray on it: the first start and
// whenever the inbound itself changes.
func (e *linuxEngine) Restart(ctx context.Context, config []byte) error {
	if err := writeAtomicFile(xrayConf, string(config), 0o640); err != nil {
		return fmt.Errorf("writing the xray config: %w", err)
	}
	// systemd gives up on a service that failed several times in a row, and then
	// refuses to start it at all until it is told to forget them.
	_, _ = e.run(ctx, 10*time.Second, "", "systemctl", "reset-failed", xrayService)
	if _, err := e.run(ctx, 30*time.Second, "", "systemctl", "restart", xrayService); err != nil {
		return err
	}
	return e.awaitUp(ctx)
}

// startWait is how long a started xray has to answer. Reading the geo files is
// most of it.
const startWait = 15 * time.Second

// awaitUp waits for xray's own API to answer. "systemctl restart" succeeds the
// moment the process exists, and one that ends a moment later over a port in use
// was reported as running.
func (e *linuxEngine) awaitUp(ctx context.Context) error {
	deadline := time.Now().Add(startWait)
	for {
		if c, err := net.DialTimeout("tcp", apiServer, time.Second); err == nil {
			_ = c.Close()
			return nil
		}
		out, _ := exec.CommandContext(ctx, "systemctl", "show", "-p", "ActiveState,Result", "--value", xrayService).CombinedOutput()
		if s := string(out); strings.Contains(s, "failed") || strings.Contains(s, "exit-code") || time.Now().After(deadline) {
			// Stopped, so its ports are free to be asked about.
			_, _ = e.run(ctx, 30*time.Second, "", "systemctl", "stop", xrayService)
			why, _ := exec.CommandContext(ctx, "journalctl", "-u", xrayService, "-n", "3", "-o", "cat", "--no-pager").CombinedOutput()
			return fmt.Errorf("xray did not stay up: %s", tail(why))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// Check has xray read a config, from a file of its own beside the real one.
func (e *linuxEngine) Check(ctx context.Context, config []byte) error {
	path := filepath.Join(xrayConfDir, "check.json")
	if err := writeAtomicFile(path, string(config), 0o600); err != nil {
		return fmt.Errorf("writing the xray config to check: %w", err)
	}
	defer os.Remove(path)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, e.bin, "run", "-test", "-c", path)
	cmd.Env = append(os.Environ(), "XRAY_LOCATION_ASSET="+xrayAssetDir)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("xray refused the config: %s", refusal(out))
	}
	return nil
}

// refusal is the reason out of what xray prints when it will not read a config:
// the last link of its chain of errors, after the lines of warnings.
func refusal(out []byte) string {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	last := lines[len(lines)-1]
	if i := strings.Index(last, "failed to build inbound config"); i >= 0 {
		if _, why, ok := strings.Cut(last[i:], " > "); ok {
			last = why
		}
	}
	return tail([]byte(last))
}

// Save writes the config without a restart.
func (e *linuxEngine) Save(config []byte) error {
	return writeAtomicFile(xrayConf, string(config), 0o640)
}

// Current is the config last written, nil when there is none.
func (e *linuxEngine) Current() []byte {
	b, err := os.ReadFile(xrayConf)
	if err != nil {
		return nil
	}
	return b
}

// PortHeld says why an inbound cannot take its port.
func (e *linuxEngine) PortHeld(listen string, port int, networks []string) string {
	return enginekit.PortHeld(listen, port, networks)
}

// Stop ends xray and every session on it.
func (e *linuxEngine) Stop(ctx context.Context) error {
	_, err := e.run(ctx, 30*time.Second, "", "systemctl", "stop", xrayService)
	return err
}

// Running reports whether the xray service is active.
func (e *linuxEngine) Running() bool {
	out, _ := exec.Command("systemctl", "is-active", xrayService).CombinedOutput()
	return strings.TrimSpace(string(out)) == "active"
}

// AddUser adds one device to the live inbound through `xray api adu`, which
// reaches xray's HandlerService -- no restart. adu takes a file, and builds the
// whole inbound detour from it, so doc is the served inbound carrying the one
// device (the agent built it); a bare user list fails its validation.
func (e *linuxEngine) AddUser(ctx context.Context, doc []byte) error {
	f, err := os.CreateTemp("", "wui-adu-*.json")
	if err != nil {
		return fmt.Errorf("xrayagent: adu temp: %w", err)
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err := f.Write(doc); err != nil {
		f.Close()
		return fmt.Errorf("xrayagent: adu temp: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("xrayagent: adu temp: %w", err)
	}
	_, err = e.run(ctx, 15*time.Second, "", e.bin, "api", "adu", "--server="+apiServer, name)
	return err
}

// RemoveUser removes one device from the live inbound by its email through
// `xray api rmu -tag`, which takes the tag and the email as arguments -- no
// restart.
func (e *linuxEngine) RemoveUser(ctx context.Context, tag, email string) error {
	_, err := e.run(ctx, 15*time.Second, "", e.bin, "api", "rmu", "--server="+apiServer, "-tag="+tag, email)
	return err
}

// StatsQuery is `xray api statsquery --reset`: every counter's name and value,
// read-and-zeroed, as JSON.
func (e *linuxEngine) StatsQuery(ctx context.Context) ([]byte, error) {
	return e.run(ctx, 15*time.Second, "", e.bin, "api", "statsquery", "--server="+apiServer, "-reset")
}

// OnlineIPs maps each online device's email to the source addresses it is live
// from. `xray api statsgetallonlineusers` names the online devices in one call;
// each one's addresses then come from `xray api statsonlineiplist`. Best-effort:
// a build or policy without online tracking reports nobody, and the report
// simply carries no addresses that pass.
func (e *linuxEngine) OnlineIPs(ctx context.Context) (map[string][]string, error) {
	out, err := e.run(ctx, 15*time.Second, "", e.bin, "api", "statsgetallonlineusers", "--server="+apiServer)
	if err != nil {
		return nil, nil
	}
	emails := parseOnlineUsers(out)
	if len(emails) == 0 {
		return nil, nil
	}
	online := make(map[string][]string, len(emails))
	for _, email := range emails {
		ipOut, err := e.run(ctx, 15*time.Second, "", e.bin, "api", "statsonlineiplist", "--server="+apiServer, "-email="+email)
		if err != nil {
			continue
		}
		if ips := parseOnlineIPs(ipOut); len(ips) > 0 {
			online[email] = ips
		}
	}
	return online, nil
}

// EnsureGeo makes geoip.dat and geosite.dat available to xray in the asset
// directory the unit points at. See the Engine interface for the contract.
//
//   - manual (mode "" or "manual"): the operator provides the files. The engine
//     only checks, and only when a rule needs geo data: a missing file is a
//     refusal, so the caller leaves the running config in place rather than
//     restart xray into one it would reject.
//   - auto: each file missing or older than the staleness window is fetched. A
//     fetch that fails is fatal only when the file is needed and still absent;
//     otherwise the stale-or-absent file becomes a notice and the pass goes on.
func (e *linuxEngine) EnsureGeo(ctx context.Context, mode, source string, need bool) (string, error) {
	if err := os.MkdirAll(xrayAssetDir, 0o750); err != nil {
		return "", err
	}
	files := []string{geoipFile, geositeFile}

	if mode != "auto" {
		if !need {
			return "", nil
		}
		var missing []string
		for _, f := range files {
			if !fileThere(filepath.Join(xrayAssetDir, f)) {
				missing = append(missing, f)
			}
		}
		if len(missing) > 0 {
			return "", fmt.Errorf("a geosite/geoip rule is set but %s is not in %s; place it there or set geo data to automatic",
				strings.Join(missing, " and "), xrayAssetDir)
		}
		return "", nil
	}

	base := strings.TrimSpace(source)
	if base == "" {
		base = defaultGeoBase
	}
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	var notices []string
	for _, f := range files {
		dest := filepath.Join(xrayAssetDir, f)
		if geoFresh(dest) {
			continue
		}
		if err := e.downloadGeo(ctx, base+f, dest); err != nil {
			if need && !fileThere(dest) {
				return "", fmt.Errorf("fetching %s: %w", f, err)
			}
			notices = append(notices, fmt.Sprintf("could not update %s (%v)", f, err))
		}
	}
	if len(notices) > 0 {
		return strings.Join(notices, "; "), nil
	}
	return "", nil
}

// fileThere reports whether a path exists.
func fileThere(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// geoFresh reports whether a geo file is present, non-empty, and newer than the
// staleness window, so auto mode leaves a recent file alone.
func geoFresh(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	}
	return fi.Size() > 0 && time.Since(fi.ModTime()) < geoStaleAfter
}

// downloadGeo fetches one geo file to dest, atomically and bounded in both time
// and size, so a slow or oversized response cannot hang or fill the disk.
func (e *linuxEngine) downloadGeo(ctx context.Context, url, dest string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxGeoBytes+1))
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return fmt.Errorf("the download was empty")
	}
	if len(body) > maxGeoBytes {
		return fmt.Errorf("the file is larger than the %d-byte ceiling", maxGeoBytes)
	}
	return writeAtomicFile(dest, string(body), 0o644)
}

// writeAtomicFile writes through a temporary file renamed into place.
func writeAtomicFile(path, body string, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".wui-xray-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.WriteString(body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
