//go:build linux

package xrayagent

import (
	"context"
	"encoding/json"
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
// reaches xray's HandlerService -- no restart. The input is the standard
// inbound-and-clients shape adu reads the users out of; email is required, or
// adu silently skips the row. The client is shaped by the inbound's protocol:
// a UUID for vless and vmess, a password for trojan.
func (e *linuxEngine) AddUser(ctx context.Context, tag string, u User) error {
	protocol := variantOrVless(u.Variant)
	client := map[string]any{"email": u.Email}
	switch protocol {
	case "trojan", "shadowsocks":
		client["password"] = u.Secret
	default:
		client["id"] = u.Secret
		if protocol == "vless" && u.Flow != "" {
			client["flow"] = u.Flow
		}
	}
	doc := userDoc(tag, protocol, client)
	_, err := e.run(ctx, 15*time.Second, doc, e.bin, "api", "adu", "--server="+apiServer)
	return err
}

// RemoveUser removes one device from the live inbound by its email through
// `xray api rmu` -- no restart. rmu matches on the email, so the protocol here
// need only be a valid one.
func (e *linuxEngine) RemoveUser(ctx context.Context, tag, email string) error {
	doc := userDoc(tag, "vless", map[string]any{"email": email})
	_, err := e.run(ctx, 15*time.Second, doc, e.bin, "api", "rmu", "--server="+apiServer)
	return err
}

// variantOrVless is the inbound's protocol, or vless when none was carried.
func variantOrVless(v string) string {
	switch v {
	case "vmess", "trojan", "shadowsocks":
		return v
	default:
		return "vless"
	}
}

// userDoc is the inbounds-and-clients document `xray api adu`/`rmu` read a
// user out of.
func userDoc(tag, protocol string, client map[string]any) string {
	doc := map[string]any{"inbounds": []any{map[string]any{
		"tag":      tag,
		"protocol": protocol,
		"settings": map[string]any{"clients": []any{client}},
	}}}
	b, _ := json.Marshal(doc)
	return string(b)
}

// StatsQuery is `xray api statsquery --reset`: every counter's name and value,
// read-and-zeroed, as JSON.
func (e *linuxEngine) StatsQuery(ctx context.Context) ([]byte, error) {
	return e.run(ctx, 15*time.Second, "", e.bin, "api", "statsquery", "--server="+apiServer, "-reset")
}

// OnlineEmails is who has a live session, from the online stats. Best-effort:
// a build without the online stat, or with none set, reports nobody, and the
// report simply carries no one online that pass.
func (e *linuxEngine) OnlineEmails(ctx context.Context) ([]string, error) {
	out, err := e.run(ctx, 15*time.Second, "", e.bin, "api", "statsquery", "--server="+apiServer, "online")
	if err != nil {
		return nil, nil
	}
	var doc struct {
		Stat []struct {
			Name  string      `json:"name"`
			Value json.Number `json:"value"`
		} `json:"stat"`
	}
	if json.Unmarshal(out, &doc) != nil {
		return nil, nil
	}
	var online []string
	for _, s := range doc.Stat {
		parts := strings.Split(s.Name, ">>>")
		if len(parts) == 3 && parts[0] == "user" && parts[2] == "online" && string(s.Value) != "0" && s.Value != "" {
			online = append(online, parts[1])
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
