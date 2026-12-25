package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/abolfazl/w-ui/internal/fwsync"
)

// firewallSyncCommand lets the tunnels' ports through the server's own
// firewall, ufw or firewalld, as the panel last wrote them; run as root by
// wui-firewall.service whenever it does. With neither on, it does nothing.
func firewallSyncCommand(args []string) error {
	if len(args) != 1 {
		return errors.New("firewall-sync takes the panel's data directory")
	}
	if os.Geteuid() != 0 {
		return errors.New("firewall-sync runs as root: the firewall is root's")
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	parkDnsmasq("/", runQuiet, log)
	file := filepath.Join(args[0], fwsync.DesiredFile)
	return syncUntilSettled(file, func(want []fwsync.Rule) error {
		return fwsync.Sync(want, fwsync.Active(), log)
	})
}

// syncUntilSettled hands sync the rules in file, and again for as long as the
// file changed meanwhile. ufw takes a second or more over a few rules, and
// systemd starts nothing for a change that comes while the service is running:
// tunnels made one after another stayed shut.
func syncUntilSettled(file string, sync func([]fwsync.Rule) error) error {
	raw, err := readDesired(file)
	for range 20 {
		if err != nil {
			return err
		}
		var want []fwsync.Rule // none described: whatever the helper opened is closed
		if raw != nil {
			if want, err = fwsync.Decode(raw); err != nil {
				return fmt.Errorf("firewall-sync: %w", err)
			}
		}
		if err := sync(want); err != nil {
			return err
		}
		done := raw
		if raw, err = readDesired(file); err == nil && bytes.Equal(raw, done) {
			return nil
		}
	}
	return err
}

// readDesired is the ports file, nil when there is none.
func readDesired(file string) ([]byte, error) {
	raw, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return raw, err
}
