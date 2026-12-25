package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/abolfazl/w-ui/internal/enginekit"
	"github.com/abolfazl/w-ui/internal/fwsync"
	"github.com/abolfazl/w-ui/internal/l2tpagent"
	"github.com/abolfazl/w-ui/internal/l2tpconf"
	"github.com/abolfazl/w-ui/internal/update"
)

// setupUnits is what a setup request to the update helper does, in this
// build: the units of the L2TP agent, the proxy agents and the firewall helper,
// and the proxy agents brought onto this build. Handed to the helper's run and
// to a panel that is root already and does it itself.
func setupUnits(dataDir, binary string) error {
	systemctl := func(args ...string) (string, error) { return runQuiet("systemctl", args...) }
	err := errors.Join(
		l2tpagent.InstallUnits(binary, dataDir),
		fwsync.InstallUnits(binary, dataDir),
		enginekit.InstallUnits(systemdDir, binary, dataDir, systemctl),
	)
	restarted, stale := enginekit.RestartStale("/proc", binary, systemctl)
	if len(restarted) > 0 {
		fmt.Println("apply-update: brought onto this build:", strings.Join(restarted, ", "))
	}
	return errors.Join(err, stale)
}

const systemdDir = "/etc/systemd/system"

// l2tpAgentInterval is how often the agent looks at what the panel asked for
// and reports back: faster than the panel's collection tick, so a device the
// panel cuts off is gone within a tick of the decision.
const l2tpAgentInterval = time.Second

// l2tpAgentCommand is the root half of the L2TP/IPsec tunnel. The panel runs
// unprivileged and cannot run pppd; it describes the tunnel in its data
// directory, and wui-l2tp.service runs this, as root, for as long as that
// description exists.
func l2tpAgentCommand(args []string) error {
	if len(args) != 1 {
		return errors.New("l2tp-agent takes the panel's data directory")
	}
	if os.Geteuid() != 0 {
		return errors.New("l2tp-agent runs as root: pppd and xl2tpd will not start otherwise")
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// Stopped by systemd -- for an update, or a restart -- the agent leaves
	// xl2tpd, pptpd and every session running, for its next run to adopt.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	sys := l2tpagent.NewSystem(log)
	var agents []l2tpagent.Stepper
	for _, p := range []string{l2tpconf.ProtocolL2TP, l2tpconf.ProtocolPPTP} {
		files, done, err := l2tpagent.OpenFiles(args[0], p)
		if err != nil {
			return fmt.Errorf("l2tp-agent: %w", err)
		}
		defer done()
		agents = append(agents, l2tpagent.New(p, sys, files, log))
	}
	// IKEv2 beside them, in the strongSwan L2TP's IPsec runs in.
	ikeFiles, ikeDone, err := l2tpagent.OpenFiles(args[0], l2tpconf.ProtocolIKEv2)
	if err != nil {
		return fmt.Errorf("l2tp-agent: %w", err)
	}
	defer ikeDone()
	agents = append(agents, l2tpagent.NewIKEv2(l2tpagent.NewIPsecSystem(log), ikeFiles, log))
	// OpenConnect too: ocserv, run from the agent's own files.
	ocFiles, ocDone, err := l2tpagent.OpenFiles(args[0], l2tpconf.ProtocolOpenConnect)
	if err != nil {
		return fmt.Errorf("l2tp-agent: %w", err)
	}
	defer ocDone()
	agents = append(agents, l2tpagent.NewOpenConnect(l2tpagent.NewOCSystem(log), ocFiles, log))
	log.Info("ppp agent started", "version", version, "data", args[0])
	return l2tpagent.Run(ctx, l2tpAgentInterval, agents...)
}

// ensureUnits puts the agents' systemd units in place when they are missing or
// are not what this build writes, and brings the agents onto this build.
//
// The installer writes them. A server updated from the panel's own button or
// from the menu ran no installer, and the release that did the updating knew
// only its own agents, so the panel asks the update helper, the root channel it
// already has, to have this binary see to them. Once for each build, at its
// first start, and only where systemd runs.
func ensureUnits(ctx context.Context, log *slog.Logger, dataDir string) {
	if runtime.GOOS != "linux" {
		return
	}
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return
	}
	self, err := os.Executable()
	if err == nil {
		self, err = filepath.EvalSymlinks(self)
	}
	if err != nil {
		return
	}
	if dir, err := filepath.Abs(dataDir); err == nil {
		dataDir = dir
	}
	inPlace := l2tpagent.UnitsInPlace(self, dataDir) && fwsync.UnitsInPlace(systemdDir, self, dataDir) &&
		enginekit.UnitsInPlace(systemdDir, self, dataDir)
	mark := filepath.Join(dataDir, "update", "units-for")
	build := ""
	if st, err := os.Stat(self); err == nil {
		build = fmt.Sprintf("%s %d %d\n", version, st.Size(), st.ModTime().Unix())
	}
	if done, err := os.ReadFile(mark); inPlace && err == nil && string(done) == build {
		return
	}
	if err := update.RequestSetup(ctx, dataDir, setupUnits); err != nil {
		if inPlace {
			log.Warn("the engines' agents could not be checked after an update; restart them if they run an older version: "+
				"systemctl try-restart wui-xray-agent wui-singbox-agent wui-masque", "error", err)
			return
		}
		log.Warn("the engines' services are not in place; L2TP, IKEv2, OpenConnect and proxy inbounds may not start "+
			"until the installer has been run once on this server", "error", err)
		return
	}
	if err := os.WriteFile(mark, []byte(build), 0o600); err != nil {
		log.Warn("could not note that the engines' services are in place; they are looked at again at the next start", "error", err)
	}
	log.Info("the engines' services are in place, on this build")
}
