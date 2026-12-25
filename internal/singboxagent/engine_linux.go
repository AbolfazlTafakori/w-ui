//go:build linux

package singboxagent

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/abolfazl/w-ui/internal/enginekit"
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
	log   *slog.Logger
	bin   string // the sing-box binary, resolved once
	stats *enginekit.Stats
}

// NewEngine is the engine on this machine.
func NewEngine(log *slog.Logger) Engine {
	return &linuxEngine{log: log, stats: enginekit.NewStats(singboxgen.StatsAddr, statsService)}
}

const statsService = "v2ray.core.app.stats.command.StatsService"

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
	if err := writeAtomicFile(sbConf, string(config), 0o640); err != nil {
		return fmt.Errorf("writing the sing-box config: %w", err)
	}
	// systemd gives up on a service that failed several times in a row, and then
	// refuses to start it at all until it is told to forget them.
	_, _ = e.run(ctx, 10*time.Second, "systemctl", "reset-failed", sbService)
	if _, err := e.run(ctx, 30*time.Second, "systemctl", "restart", sbService); err != nil {
		return err
	}
	return e.awaitUp(ctx)
}

// startWait is how long a started sing-box has to answer.
const startWait = 15 * time.Second

// awaitUp waits for sing-box's stats service to answer. "systemctl restart"
// succeeds the moment the process exists, and one that ends a moment later over a
// port in use was reported as running.
func (e *linuxEngine) awaitUp(ctx context.Context) error {
	deadline := time.Now().Add(startWait)
	for {
		if c, err := net.DialTimeout("tcp", singboxgen.StatsAddr, time.Second); err == nil {
			_ = c.Close()
			// It answers there before its inbounds are up; one that cannot take
			// its port ends it now.
			time.Sleep(300 * time.Millisecond)
			if e.Running() {
				return nil
			}
		}
		out, _ := exec.CommandContext(ctx, "systemctl", "show", "-p", "ActiveState,Result", "--value", sbService).CombinedOutput()
		if s := string(out); strings.Contains(s, "failed") || strings.Contains(s, "exit-code") || time.Now().After(deadline) {
			// Stopped, so its ports are free to be asked about.
			_, _ = e.run(ctx, 30*time.Second, "systemctl", "stop", sbService)
			why, _ := exec.CommandContext(ctx, "journalctl", "-u", sbService, "-n", "3", "-o", "cat", "--no-pager").CombinedOutput()
			return fmt.Errorf("sing-box did not stay up: %s", tail(why))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// Check has sing-box read a config, from a file of its own beside the real one.
func (e *linuxEngine) Check(ctx context.Context, config []byte) error {
	path := filepath.Join(sbConfDir, "check.json")
	if err := writeAtomicFile(path, string(config), 0o600); err != nil {
		return fmt.Errorf("writing the sing-box config to check: %w", err)
	}
	defer os.Remove(path)
	if out, err := e.run(ctx, 15*time.Second, e.bin, "check", "--disable-color", "-c", path); err != nil {
		return fmt.Errorf("sing-box refused the config: %s", tail(out))
	}
	return nil
}

// Current is the config last written, nil when there is none.
func (e *linuxEngine) Current() []byte {
	b, err := os.ReadFile(sbConf)
	if err != nil {
		return nil
	}
	return b
}

// PortHeld says why an inbound cannot take its port.
func (e *linuxEngine) PortHeld(port int, networks []string) string {
	return enginekit.PortHeld("", port, networks)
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
	return e.stats.Take(ctx)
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
