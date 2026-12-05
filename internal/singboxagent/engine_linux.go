//go:build linux

package singboxagent

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/abolfazl/w-ui/internal/singboxgen"
)

// The engine's places on the machine.
const (
	sbConfDir = "/usr/local/etc/wui-singbox"
	sbConf    = sbConfDir + "/config.json"
	sbUnit    = "/etc/systemd/system/wui-singbox.service"
	sbService = "wui-singbox.service"
)

// linuxEngine runs the real sing-box. sing-box runs under systemd, not as a
// child of this agent, so an agent restart -- for an update -- leaves sessions
// up until the config actually changes. Because sing-box has no live user API,
// every state change rewrites the config and reloads the service.
type linuxEngine struct {
	log *slog.Logger
	bin string // the sing-box binary, resolved once
}

// NewEngine is the engine on this machine.
func NewEngine(log *slog.Logger) Engine { return &linuxEngine{log: log} }

func (e *linuxEngine) run(ctx context.Context, timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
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

// EnsureInstalled finds the sing-box binary and installs the systemd unit. It
// does not download sing-box: install.sh puts it on the server, and the panel
// says so when it is missing.
func (e *linuxEngine) EnsureInstalled(ctx context.Context) error {
	if e.bin == "" {
		bin, err := exec.LookPath("sing-box")
		if err != nil {
			for _, p := range []string{"/usr/local/bin/sing-box", "/usr/bin/sing-box"} {
				if _, statErr := os.Stat(p); statErr == nil {
					bin, err = p, nil
					break
				}
			}
		}
		if err != nil || bin == "" {
			return fmt.Errorf("sing-box is not installed; put the sing-box binary on this server")
		}
		e.bin = bin
	}
	if err := os.MkdirAll(sbConfDir, 0o750); err != nil {
		return err
	}
	unit := fmt.Sprintf(`[Unit]
Description=W-UI sing-box engine
After=network.target

[Service]
ExecStart=%s run -c %s
Restart=on-failure
RestartSec=2
LimitNOFILE=1048576

[Install]
WantedBy=multi-user.target
`, e.bin, sbConf)
	if cur, err := os.ReadFile(sbUnit); err != nil || string(cur) != unit {
		if err := writeAtomicFile(sbUnit, unit, 0o644); err != nil {
			return fmt.Errorf("writing the sing-box unit: %w", err)
		}
		if _, err := e.run(ctx, 30*time.Second, "systemctl", "daemon-reload"); err != nil {
			return err
		}
	}
	return nil
}

// Restart writes the config and (re)starts sing-box on it.
func (e *linuxEngine) Restart(ctx context.Context, config []byte) error {
	// Fail before touching the running service if sing-box itself rejects the
	// config, so a bad generation does not take every inbound down.
	if err := writeAtomicFile(sbConf, string(config), 0o640); err != nil {
		return fmt.Errorf("writing the sing-box config: %w", err)
	}
	if out, err := e.run(ctx, 15*time.Second, e.bin, "check", "-c", sbConf); err != nil {
		return fmt.Errorf("sing-box refused the config: %s", tail(out))
	}
	_, err := e.run(ctx, 30*time.Second, "systemctl", "restart", sbService)
	return err
}

// Stop ends sing-box and every session on it.
func (e *linuxEngine) Stop(ctx context.Context) error {
	_, err := e.run(ctx, 30*time.Second, "systemctl", "stop", sbService)
	return err
}

// Running reports whether the sing-box service is active.
func (e *linuxEngine) Running() bool {
	out, _ := exec.Command("systemctl", "is-active", sbService).CombinedOutput()
	return strings.TrimSpace(string(out)) == "active"
}

// Stats reads every counter from sing-box's V2Ray stats service, read-and-
// zeroed, over the loopback gRPC the generated config always carries.
func (e *linuxEngine) Stats(ctx context.Context) (map[string]int64, error) {
	return queryStats(ctx, singboxgen.StatsAddr)
}

// writeAtomicFile writes through a temporary file renamed into place.
func writeAtomicFile(path, body string, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".wui-singbox-*")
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
