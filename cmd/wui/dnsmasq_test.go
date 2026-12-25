package main

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Only the dnsmasq that came along with ocserv and that nobody uses is turned
// off; an operator's own is left alone, whichever way it shows.
func TestOnlyAnUntouchedDnsmasqIsTurnedOff(t *testing.T) {
	const off = "systemctl disable --now dnsmasq.service"
	for name, c := range map[string]struct {
		change func(root string, says map[string]string)
		want   bool
	}{
		"as the package left it": {func(string, map[string]string) {}, true},
		"no OpenConnect here":    {func(r string, _ map[string]string) { os.Remove(filepath.Join(r, "usr/sbin/ocserv")) }, false},
		"already off":            {func(_ string, s map[string]string) { s["systemctl is-enabled dnsmasq.service"] = "disabled" }, false},
		"installed by hand":      {func(_ string, s map[string]string) { s["apt-mark showauto dnsmasq"] = "" }, false},
		"its settings changed":   {func(_ string, s map[string]string) { s["dpkg -V dnsmasq"] = "??5?????? c /etc/dnsmasq.conf" }, false},
		"a file of its own": {func(r string, _ map[string]string) {
			os.WriteFile(filepath.Join(r, "etc/dnsmasq.d/lan.conf"), nil, 0o600)
		}, false},
		"the server's resolver": {func(r string, _ map[string]string) {
			os.WriteFile(filepath.Join(r, "etc/resolv.conf"), []byte("nameserver 127.0.0.1\n"), 0o600)
		}, false},
		"not a Debian": {func(_ string, s map[string]string) { delete(s, "apt-mark showauto dnsmasq") }, false},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for f, body := range map[string]string{"usr/sbin/ocserv": "", "etc/dnsmasq.d/README": "", "etc/resolv.conf": "nameserver 127.0.0.53\n"} {
				p := filepath.Join(root, f)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			says := map[string]string{"systemctl is-enabled dnsmasq.service": "enabled\n", "apt-mark showauto dnsmasq": "dnsmasq\n", "dpkg -V dnsmasq": "", off: ""}
			c.change(root, says)
			var ran []string
			parkDnsmasq(root, func(name string, args ...string) (string, error) {
				cmd := strings.Join(append([]string{name}, args...), " ")
				ran = append(ran, cmd)
				out, ok := says[cmd]
				if !ok {
					return "", errors.New("not found")
				}
				return out, nil
			}, slog.New(slog.NewTextHandler(io.Discard, nil)))
			if got := slices.Contains(ran, off); got != c.want {
				t.Errorf("turned off = %v, want %v (ran %v)", got, c.want, ran)
			}
		})
	}
}
