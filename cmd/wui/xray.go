package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/abolfazl/w-ui/internal/xrayagent"
)

// xrayAgentInterval is how often the agent looks at what the panel asked for.
const xrayAgentInterval = time.Second

// xrayAgentCommand runs the native xray engine: `wui xray-agent <data dir>`.
// Started by a systemd path unit the moment the panel writes the inbound's
// state file, it writes xray's config, runs xray under systemd, and keeps the
// device set and the usage report in step through `xray api`.
func xrayAgentCommand(args []string) error {
	if len(args) != 1 {
		return errors.New("xray-agent takes the panel's data directory")
	}
	if runtime.GOOS != "linux" {
		return errors.New("xray-agent runs only on Linux")
	}
	if os.Geteuid() != 0 {
		return errors.New("xray-agent runs as root: xray and systemd need it")
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// Stopped by systemd -- for an update, or a restart -- the agent leaves
	// xray running under its own unit, for its next run to adopt.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	files, done, err := xrayagent.OpenFiles(args[0])
	if err != nil {
		return fmt.Errorf("xray-agent: %w", err)
	}
	defer done()

	agent := xrayagent.New(xrayagent.NewEngine(log), files, log)
	log.Info("xray agent started", "version", version, "data", args[0])

	t := time.NewTicker(xrayAgentInterval)
	defer t.Stop()
	for {
		if err := agent.Step(ctx); errors.Is(err, xrayagent.ErrNoInbound) {
			return nil // no inbound here: the agent has taken xray down
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}
