//go:build !linux

package singboxagent

import (
	"context"
	"errors"
	"log/slog"
)

// errNotLinux is returned by every engine call off Linux: the sing-box engine
// runs sing-box and systemd, which are the server's, not a developer's laptop.
var errNotLinux = errors.New("singboxagent: the sing-box engine runs only on Linux")

type otherEngine struct{}

// NewEngine off Linux is a stand-in whose every call fails, so the one wui
// binary still builds for every platform while the agent runs only on the
// server.
func NewEngine(*slog.Logger) Engine { return otherEngine{} }

func (otherEngine) EnsureInstalled(context.Context) error           { return errNotLinux }
func (otherEngine) Restart(context.Context, []byte) error           { return errNotLinux }
func (otherEngine) Check(context.Context, []byte) error             { return errNotLinux }
func (otherEngine) Current() []byte                                 { return nil }
func (otherEngine) PortHeld(int, []string) string                   { return "" }
func (otherEngine) Stop(context.Context) error                      { return errNotLinux }
func (otherEngine) Running() bool                                   { return false }
func (otherEngine) Stats(context.Context) (map[string]int64, error) { return nil, errNotLinux }
