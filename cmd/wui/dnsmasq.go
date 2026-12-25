package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// parkDnsmasq turns off the dnsmasq that came with ocserv. On Debian and Ubuntu
// its service takes port 53 on every address from the boot after OpenConnect was
// installed, and the panel's resolver has none left to answer customers on;
// releases up to 3.4.4 left it on.
//
// Done here because this runs as root at every boot and after every kind of
// update, the panel's own included. Only a dnsmasq nobody asked for or touched,
// and that this server does not look names up through, is turned off.
func parkDnsmasq(root string, run func(name string, args ...string) (string, error), log *slog.Logger) {
	if _, err := os.Stat(filepath.Join(root, "usr/sbin/ocserv")); err != nil {
		return
	}
	if out, err := run("systemctl", "is-enabled", "dnsmasq.service"); err != nil || strings.TrimSpace(out) != "enabled" {
		return
	}
	if out, err := run("apt-mark", "showauto", "dnsmasq"); err != nil || strings.TrimSpace(out) != "dnsmasq" {
		return
	}
	// It names each file that is not as the package made it, and fails.
	if out, err := run("dpkg", "-V", "dnsmasq"); err != nil || strings.TrimSpace(out) != "" {
		return
	}
	added, err := os.ReadDir(filepath.Join(root, "etc/dnsmasq.d"))
	if err != nil && !os.IsNotExist(err) {
		return
	}
	for _, f := range added {
		if f.Name() != "README" {
			return
		}
	}
	resolv, err := os.ReadFile(filepath.Join(root, "etc/resolv.conf"))
	if err != nil {
		return
	}
	for line := range strings.Lines(string(resolv)) {
		if f := strings.Fields(line); len(f) > 1 && f[0] == "nameserver" && (f[1] == "127.0.0.1" || f[1] == "::1") {
			return
		}
	}
	if out, err := run("systemctl", "disable", "--now", "dnsmasq.service"); err != nil {
		log.Warn("could not turn off dnsmasq, which holds port 53 from the panel's resolver", "error", err, "output", strings.TrimSpace(out))
		return
	}
	log.Info("turned off dnsmasq, which came with ocserv and held port 53 from the panel's resolver")
}

// runQuiet runs a command and returns what it printed, and what it complained of
// when it failed.
func runQuiet(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		out = append(out, failed.Stderr...)
	}
	return string(out), err
}
