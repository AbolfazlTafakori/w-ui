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

	"github.com/abolfazl/w-ui/internal/singboxagent"
)

// singboxAgentInterval is how often the agent looks at what the panel asked for.
const singboxAgentInterval = time.Second

// singboxAgentCommand runs the sing-box engine: `wui singbox-agent <data dir>`.
// Started by a systemd path unit the moment the panel writes the sing-box state
// file, it writes sing-box's config, runs sing-box under systemd, and keeps the
// usage report in step through sing-box's V2Ray stats. One sing-box carries
// every sing-box inbound on the server.
func singboxAgentCommand(args []string) error {
	if len(args) != 1 {
		return errors.New("singbox-agent takes the panel's data directory")
	}
	if runtime.GOOS != "linux" {
		return errors.New("singbox-agent runs only on Linux")
	}
	if os.Geteuid() != 0 {
		return errors.New("singbox-agent runs as root: sing-box and systemd need it")
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// Stopped by systemd -- for an update, or a restart -- the agent leaves
	// sing-box running under its own unit, for its next run to adopt.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	files, done, err := singboxagent.OpenFiles(args[0])
	if err != nil {
		return fmt.Errorf("singbox-agent: %w", err)
	}
	defer done()

	agent := singboxagent.New(singboxagent.NewEngine(log), files, log)
	log.Info("sing-box agent started", "version", version, "data", args[0])

	t := time.NewTicker(singboxAgentInterval)
	defer t.Stop()
	for {
		if err := agent.Step(ctx); errors.Is(err, singboxagent.ErrNoInbound) {
			return nil // no inbound here: the agent has taken sing-box down
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}
