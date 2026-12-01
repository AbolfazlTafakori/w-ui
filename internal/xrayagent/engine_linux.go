//go:build linux

package xrayagent

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// The engine's places on the machine.
const (
	xrayConfDir = "/usr/local/etc/wui-xray"
	xrayConf    = xrayConfDir + "/config.json"
	xrayUnit    = "/etc/systemd/system/wui-xray.service"
	xrayService = "wui-xray.service"
	apiServer   = "127.0.0.1:10085"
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
	unit := fmt.Sprintf(`[Unit]
Description=W-UI xray engine
After=network.target

[Service]
ExecStart=%s run -c %s
Restart=on-failure
RestartSec=2
LimitNOFILE=1048576

[Install]
WantedBy=multi-user.target
`, e.bin, xrayConf)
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
	_, err := e.run(ctx, 30*time.Second, "", "systemctl", "restart", xrayService)
	return err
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
