//go:build !linux

package xrayagent

import (
	"context"
	"errors"
	"log/slog"
)

// errNotLinux is returned by every engine call off Linux: the xray engine runs
// xray and systemd, which are the server's, not a developer's laptop.
var errNotLinux = errors.New("xrayagent: the xray engine runs only on Linux")

type otherEngine struct{}

// NewEngine off Linux is a stand-in whose every call fails, so the one wui
// binary still builds for every platform while the agent runs only on the
// server.
func NewEngine(*slog.Logger) Engine { return otherEngine{} }

func (otherEngine) EnsureInstalled(context.Context) error { return errNotLinux }
func (otherEngine) EnsureGeo(context.Context, string, string, bool) (string, error) {
	return "", errNotLinux
}
func (otherEngine) Restart(context.Context, []byte) error                  { return errNotLinux }
func (otherEngine) Check(context.Context, []byte) error                    { return errNotLinux }
func (otherEngine) Save([]byte) error                                      { return errNotLinux }
func (otherEngine) Current() []byte                                        { return nil }
func (otherEngine) PortHeld(string, int, []string) string                  { return "" }
func (otherEngine) Stop(context.Context) error                             { return errNotLinux }
func (otherEngine) Running() bool                                          { return false }
func (otherEngine) AddUsers(context.Context, []byte) error                 { return errNotLinux }
func (otherEngine) RemoveUsers(context.Context, string, []string) error    { return errNotLinux }
func (otherEngine) Stats(context.Context) (map[string]int64, error)        { return nil, errNotLinux }
func (otherEngine) OnlineIPs(context.Context) (map[string][]string, error) { return nil, errNotLinux }
func (otherEngine) Drop(context.Context, int, []string) error              { return errNotLinux }
