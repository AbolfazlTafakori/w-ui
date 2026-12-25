//go:build !linux

package masqueagent

import (
	"context"
	"errors"
	"log/slog"

	"github.com/abolfazl/w-ui/internal/masqueconf"
)

// errNotLinux is returned by every engine call off Linux: the MASQUE engine
// opens a tunnel device and sets up NAT, which are the server's, not a
// developer's laptop.
var errNotLinux = errors.New("masqueagent: the MASQUE engine runs only on Linux")

type otherEngine struct{}

// NewEngine off Linux is a stand-in whose every call fails, so the one wui
// binary still builds for every platform while the agent runs only on the
// server.
func NewEngine(*slog.Logger) Engine { return otherEngine{} }

func (otherEngine) EnsureInstalled(context.Context) error { return errNotLinux }
func (otherEngine) Reconcile(context.Context, *masqueconf.State) (map[uint]string, error) {
	return nil, errNotLinux
}
func (otherEngine) Stop(context.Context) error { return errNotLinux }
func (otherEngine) Running() bool              { return false }
func (otherEngine) Usage(context.Context) ([]masqueconf.ReportAccount, error) {
	return nil, errNotLinux
}
