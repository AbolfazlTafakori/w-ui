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

	"github.com/abolfazl/w-ui/internal/masqueagent"
)

// masqueAgentInterval is how often the agent looks at what the panel asked for.
const masqueAgentInterval = time.Second

// masqueAgentCommand runs the MASQUE engine: `wui masque-agent <data dir>`.
// Started by a systemd path unit the moment the panel writes the MASQUE state
// file, it runs a CONNECT-IP server (HTTP/3 over QUIC) in this process, opens a
// tunnel device per inbound, forwards IP packets, and keeps the usage report in
// step from the bytes it counts in userspace. One server carries every MASQUE
// inbound on the server.
func masqueAgentCommand(args []string) error {
	if len(args) != 1 {
		return errors.New("masque-agent takes the panel's data directory")
	}
	if runtime.GOOS != "linux" {
		return errors.New("masque-agent runs only on Linux")
	}
	if os.Geteuid() != 0 {
		return errors.New("masque-agent runs as root: the tunnel device and NAT need it")
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// Stopped by systemd -- for an update, or a restart -- the agent ends its
	// sessions; devices reconnect when it comes back.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	files, done, err := masqueagent.OpenFiles(args[0])
	if err != nil {
		return fmt.Errorf("masque-agent: %w", err)
	}
	defer done()

	engine := masqueagent.NewEngine(log)
	agent := masqueagent.New(engine, files, log)
	log.Info("MASQUE agent started", "version", version, "data", args[0])

	t := time.NewTicker(masqueAgentInterval)
	defer t.Stop()
	for {
		if err := agent.Step(ctx); errors.Is(err, masqueagent.ErrNoInbound) {
			_ = engine.Stop(ctx)
			return nil // no inbound here: the agent has taken the server down
		}
		select {
		case <-ctx.Done():
			_ = engine.Stop(ctx)
			return nil
		case <-t.C:
		}
	}
}
