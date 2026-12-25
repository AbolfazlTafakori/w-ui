package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// unitFile is the installed panel's service, which says how it is run.
var unitFile = "/etc/systemd/system/wui.service"

// useInstalledPanel gives a command run by hand the environment the installed
// panel runs with, from its own service: where its data is, which database.
//
// systemd gives those to the panel alone. A command typed in a terminal had
// none, took ./data for its data directory, made an empty database there and
// reported success: "wui admin reset", which the installer tells people to
// run, reset the password of a panel that did not exist.
//
// Nothing is done where any of it is set already -- the installer, the menu and
// the panel's own helpers say which panel they mean -- or where no panel is
// installed.
func useInstalledPanel() error {
	for _, k := range []string{"WUI_DATA_DIR", "WUI_DB_SOURCE", "WUI_DB_DRIVER"} {
		if os.Getenv(k) != "" {
			return nil
		}
	}
	unit, err := os.ReadFile(unitFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the installed panel's service: %w", err)
	}
	env := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(string(unit)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if v, ok := strings.CutPrefix(line, "Environment="); ok {
			addEnv(env, v)
			continue
		}
		file, ok := strings.CutPrefix(line, "EnvironmentFile=")
		if !ok {
			continue
		}
		file, optional := strings.CutPrefix(file, "-")
		raw, err := os.ReadFile(file)
		switch {
		case optional && errors.Is(err, fs.ErrNotExist):
		case errors.Is(err, fs.ErrPermission):
			return fmt.Errorf("the installed panel's settings (%s) are root's to read; run this with sudo", file)
		case err != nil:
			return fmt.Errorf("read the installed panel's settings: %w", err)
		default:
			for _, l := range strings.Split(string(raw), "\n") {
				addEnv(env, l)
			}
		}
	}
	for k, v := range env {
		// What was set by hand for this one command stays.
		if os.Getenv(k) == "" {
			if err := os.Setenv(k, v); err != nil {
				return err
			}
		}
	}
	return nil
}

// addEnv reads one KEY=value of the panel's own, as systemd does: quotes around
// the whole or around the value are not part of it.
func addEnv(env map[string]string, line string) {
	line = unquote(strings.TrimSpace(line))
	k, v, ok := strings.Cut(line, "=")
	if ok && strings.HasPrefix(k, "WUI_") {
		env[k] = unquote(v)
	}
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}
