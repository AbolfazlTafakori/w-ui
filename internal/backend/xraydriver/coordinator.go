package xraydriver

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"sync"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/backend/agentkit"
	"github.com/abolfazl/w-ui/internal/xrayconf"
)

// One xray carries every native xray inbound on the server, so the drivers --
// one per interface -- share a single state file, the way the sing-box drivers
// do. The coordinator owns that file: each driver registers its own inbound,
// and the coordinator writes the merged state the agent reads. Without it, each
// driver writing its own interface would drop the others, and a server with two
// native inbounds would serve only the last one written -- its other inbounds
// left with no users, rejecting every client.
//
// It is a package singleton because there is one state file per server, keyed by
// the panel's data directory, which every driver shares.
var coord = &coordinator{ifaces: map[uint]xrayconf.Iface{}}

type coordinator struct {
	mu     sync.Mutex
	once   sync.Once
	ifaces map[uint]xrayconf.Iface
}

func (c *coordinator) paths() xrayconf.Paths { return xrayconf.NewPaths(backend.DataDir) }

// load seeds the in-memory set from the state file on disk, once, so a panel
// restart does not drop the inbounds whose drivers have not opened yet: their
// entries are kept until their driver refreshes or removes them.
func (c *coordinator) load() {
	c.once.Do(func() {
		raw, err := os.ReadFile(c.paths().State())
		if err != nil {
			return
		}
		st, err := xrayconf.DecodeState(raw)
		if err != nil {
			return
		}
		for _, i := range st.Interfaces {
			c.ifaces[i.ID] = i
		}
	})
}

// open upserts an inbound's settings, keeping whatever accounts it already
// carried (or none, when new) so opening never cuts anyone off before the first
// Sync. It returns whether this is the first state ever written (which starts
// the agent).
func (c *coordinator) open(meta xrayconf.Iface) (started bool, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.load()
	if prev, ok := c.ifaces[meta.ID]; ok {
		meta.Accounts = prev.Accounts
	}
	c.ifaces[meta.ID] = meta
	return c.flush()
}

// sync sets an inbound's settings and account set together and returns the
// accounts it carried before, for the caller's diff. Unlike sing-box, the
// inbound is refreshed here too: the panel's own routing can be overlaid onto a
// native inbound set to global routing, and that overlay is recomputed on every
// sync, so a change to the panel's routing reaches xray without a reopen.
func (c *coordinator) sync(meta xrayconf.Iface) (before []xrayconf.Account, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.load()
	before = c.ifaces[meta.ID].Accounts
	c.ifaces[meta.ID] = meta
	_, err = c.flush()
	return before, err
}

// accountsOf is the accounts an inbound already carries in the shared state, for
// a driver to seed what it bills before its first Sync.
func (c *coordinator) accountsOf(id uint) []xrayconf.Account {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.load()
	return c.ifaces[id].Accounts
}

// remove takes an inbound out of the shared state. When it was the last, the
// state file is removed, so the agent sees none and stops xray.
func (c *coordinator) remove(id uint) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.load()
	delete(c.ifaces, id)
	if len(c.ifaces) == 0 {
		if err := os.Remove(c.paths().State()); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("xraydriver: %w", err)
		}
		return nil
	}
	_, err := c.flush()
	return err
}

// flush writes the merged state to disk if it changed, and reports whether this
// was the first write (no state file was there). The caller holds c.mu.
func (c *coordinator) flush() (started bool, err error) {
	paths := c.paths()
	if err := os.MkdirAll(paths.Dir, 0o750); err != nil {
		return false, fmt.Errorf("xraydriver: %w", err)
	}
	ids := make([]uint, 0, len(c.ifaces))
	for id := range c.ifaces {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	st := &xrayconf.State{Version: xrayconf.SchemaVersion}
	for _, id := range ids {
		st.Interfaces = append(st.Interfaces, c.ifaces[id])
	}
	body, err := xrayconf.EncodeState(st)
	if err != nil {
		return false, err
	}
	existing, readErr := os.ReadFile(paths.State())
	started = errors.Is(readErr, fs.ErrNotExist)
	if readErr == nil && string(existing) == string(body) {
		return false, nil
	}
	if err := agentkit.WriteAtomic(paths.State(), body, 0o640); err != nil {
		return false, err
	}
	return started, nil
}
