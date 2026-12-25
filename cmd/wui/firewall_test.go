package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/abolfazl/w-ui/internal/fwsync"
)

// A tunnel made while the helper is busy with the one before is opened too:
// systemd does not start the service again for it.
func TestTheFirewallHelperTakesAChangeThatCameWhileItRan(t *testing.T) {
	file := filepath.Join(t.TempDir(), "ports.json")
	write := func(ports ...int) {
		var rules []fwsync.Rule
		for _, p := range ports {
			rules = append(rules, fwsync.Rule{Proto: "udp", Port: p})
		}
		if err := os.WriteFile(file, fwsync.Encode(rules), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(1000)
	var seen []int
	err := syncUntilSettled(file, func(want []fwsync.Rule) error {
		seen = append(seen, len(want))
		if len(seen) == 1 {
			write(1000, 1001)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || seen[1] != 2 {
		t.Fatalf("rules handed over per pass = %v, want the later change taken in a second pass", seen)
	}

	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	seen = nil
	if err := syncUntilSettled(file, func(want []fwsync.Rule) error { seen = append(seen, len(want)); return nil }); err != nil || len(seen) != 1 || seen[0] != 0 {
		t.Fatalf("with no file: %v, %v; want one pass that closes everything", seen, err)
	}
}
