package enginekit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The systemd units of the proxy agents.
//
// The installer writes them. A server updated from the panel's button or from
// the menu runs no installer: coming from a release that had no such agent, its
// proxy inbounds never started, and coming from one that had, the agents went on
// running the old release, with its faults, until the next reboot. So this build
// can see to both, through the update helper, which is root. The text is the
// installer's own: a test holds it to that.

// agentUnits are the agents; each has a .path beside its .service.
var agentUnits = []string{"wui-singbox-agent", "wui-xray-agent", "wui-masque"}

// unitPath is what a path in a unit may be: absolute, and nothing systemd would
// read as a separator, a specifier or the end of the line.
var unitPath = regexp.MustCompile(`^/[A-Za-z0-9._/-]+$`)

// ErrUnitPath is a binary or data directory a unit cannot name as it is.
var ErrUnitPath = errors.New("enginekit: a path the units would carry is not a plain absolute path")

// Units renders every unit, by file name.
func Units(binary, dataDir string) (map[string]string, error) {
	if !unitPath.MatchString(binary) || !unitPath.MatchString(dataDir) {
		return nil, fmt.Errorf("%w: %q, %q", ErrUnitPath, binary, dataDir)
	}
	return map[string]string{
		"wui-singbox-agent.service": `[Unit]
Description=W-UI — sing-box agent: runs the Hysteria2/TUIC/AnyTLS/ShadowTLS inbounds the panel describes
After=network-online.target
Wants=network-online.target
# Started by wui-singbox-agent.path while the panel describes an inbound. An
# agent that fails is tried again for as long as it fails.
StartLimitIntervalSec=0

[Service]
Type=simple
ExecStart=` + binary + ` singbox-agent ` + dataDir + `
# Only the agent is stopped, never the sing-box it supervises under its own
# unit: a restart, an update's included, must not disconnect anyone. The next
# run adopts it.
KillMode=process
Restart=on-failure
RestartSec=5
`,
		"wui-singbox-agent.path": `[Unit]
Description=W-UI — start the sing-box agent while the panel describes a sing-box inbound

[Path]
PathExists=` + dataDir + `/singbox/state.json
Unit=wui-singbox-agent.service

[Install]
WantedBy=multi-user.target
`,
		"wui-xray-agent.service": `[Unit]
Description=W-UI — xray agent: runs the VLESS/VMess/Trojan/Shadowsocks inbounds the panel describes
After=network-online.target
Wants=network-online.target
# Started by wui-xray-agent.path while the panel describes an inbound. An agent
# that fails is tried again for as long as it fails.
StartLimitIntervalSec=0

[Service]
Type=simple
ExecStart=` + binary + ` xray-agent ` + dataDir + `
# Only the agent is stopped, never the xray it supervises under its own unit:
# a restart, an update's included, must not disconnect anyone. The next run
# adopts it.
KillMode=process
Restart=on-failure
RestartSec=5
`,
		"wui-xray-agent.path": `[Unit]
Description=W-UI — start the xray agent while the panel describes an xray inbound

[Path]
PathExists=` + dataDir + `/xray/state.json
Unit=wui-xray-agent.service

[Install]
WantedBy=multi-user.target
`,
		"wui-masque.service": `[Unit]
Description=W-UI — MASQUE agent: runs the CONNECT-IP tunnels the panel describes
After=network-online.target
Wants=network-online.target
# Started by wui-masque.path while the panel describes an inbound. An agent that
# fails is tried again for as long as it fails.
StartLimitIntervalSec=0

[Service]
Type=simple
ExecStart=` + binary + ` masque-agent ` + dataDir + `
Restart=on-failure
RestartSec=5
`,
		"wui-masque.path": `[Unit]
Description=W-UI — start the MASQUE agent while the panel describes a MASQUE inbound

[Path]
PathExists=` + dataDir + `/masque/state.json
Unit=wui-masque.service

[Install]
WantedBy=multi-user.target
`,
	}, nil
}

// UnitsInPlace reports whether every unit is in dir as Units renders it.
func UnitsInPlace(dir, binary, dataDir string) bool {
	units, err := Units(binary, dataDir)
	if err != nil {
		return false
	}
	for name, want := range units {
		if got, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(got) != want {
			return false
		}
	}
	return true
}

// InstallUnits writes the units into dir and has systemd watch for the inbounds.
func InstallUnits(dir, binary, dataDir string, systemctl func(args ...string) (string, error)) error {
	units, err := Units(binary, dataDir)
	if err != nil {
		return err
	}
	// Up to 3.4.2 the sing-box agent answered to its engine's name, and restarted
	// itself to death.
	old := filepath.Join(dir, "wui-singbox.path")
	changed := false
	if _, err := os.Stat(old); err == nil {
		_, _ = systemctl("disable", "--now", "wui-singbox.path")
		if err := os.Remove(old); err != nil {
			return fmt.Errorf("enginekit: removing %s: %w", old, err)
		}
		changed = true
	}
	for name, body := range units {
		file := filepath.Join(dir, name)
		if cur, err := os.ReadFile(file); err == nil && string(cur) == body {
			continue
		}
		tmp := file + ".tmp"
		if err := os.WriteFile(tmp, []byte(body), 0o644); err != nil {
			return fmt.Errorf("enginekit: writing %s: %w", name, err)
		}
		if err := os.Rename(tmp, file); err != nil {
			return fmt.Errorf("enginekit: writing %s: %w", name, err)
		}
		changed = true
	}
	if changed {
		if out, err := systemctl("daemon-reload"); err != nil {
			return fmt.Errorf("systemctl daemon-reload: %w: %s", err, strings.TrimSpace(out))
		}
	}
	var failed error
	for _, u := range agentUnits {
		if out, err := systemctl("enable", "--now", u+".path"); err != nil {
			failed = errors.Join(failed, fmt.Errorf("systemctl enable %s.path: %w: %s", u, err, strings.TrimSpace(out)))
		}
	}
	return failed
}

// RestartStale restarts the agents running from another build than the one
// installed, and names them. xray and sing-box have units of their own and keep
// their sessions; MASQUE is its agent, and its devices reconnect.
func RestartStale(proc, binary string, systemctl func(args ...string) (string, error)) ([]string, error) {
	now, err := os.Stat(binary)
	if err != nil {
		return nil, err
	}
	var restarted []string
	var failed error
	for _, u := range agentUnits {
		out, err := systemctl("show", "-p", "MainPID", "--value", u+".service")
		pid := strings.TrimSpace(out)
		if err != nil || pid == "" || pid == "0" {
			continue
		}
		// It names the file the process was started from, though that has been
		// replaced since.
		if was, err := os.Stat(filepath.Join(proc, pid, "exe")); err != nil || os.SameFile(was, now) {
			continue
		}
		if out, err := systemctl("try-restart", u+".service"); err != nil {
			failed = errors.Join(failed, fmt.Errorf("systemctl try-restart %s.service: %w: %s", u, err, strings.TrimSpace(out)))
			continue
		}
		restarted = append(restarted, u)
	}
	slices.Sort(restarted)
	return restarted, failed
}
