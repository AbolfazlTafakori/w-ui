//go:build linux

package ovpndriver

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The read-only check never restarts a server on a guess.
//
// It is asked about a process the panel did not start and a directory that may
// not be there, and the only answer that costs a customer their connection is
// "read-only". Everything else -- a directory that is writable, one that is
// missing, a pid that has gone -- has to come back false, or a panel restart
// would tear down a server that was working.
func TestReadOnlyCheckOnlyAnswersForAReadOnlyFilesystem(t *testing.T) {
	dir := t.TempDir()
	self := os.Getpid()

	if dirIsReadOnlyFor(self, dir) {
		t.Fatal("a writable directory was reported read-only")
	}
	if dirIsReadOnlyFor(self, dir+"/not-there") {
		t.Fatal("a missing directory was reported read-only")
	}
	// /proc/<pid> for a pid that is not running: the probe cannot be made at
	// all, which is not the same as a read-only filesystem.
	if dirIsReadOnlyFor(1<<22, dir) {
		t.Fatal("a pid that is gone was reported read-only")
	}

	// And it leaves nothing behind in a directory it found writable.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("the probe was left on disk: %v", entries)
	}
}

// A server is known by the configuration it runs, not by a number: after a
// reboot the number in the pid file is another tunnel's server.
func TestAServerIsKnownByItsConfiguration(t *testing.T) {
	proc := t.TempDir()
	run := func(pid string, args ...string) {
		if err := os.MkdirAll(filepath.Join(proc, pid), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(proc, pid, "cmdline"), []byte(strings.Join(args, "\x00")+"\x00"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run("10", "openvpn", "--config", "/d/a/server.conf", "--daemon")
	run("11", "/usr/sbin/openvpn", "--config", "/d/b/server.conf", "--daemon")
	run("12", "openvpn", "--config", "/d/a/server.conf", "--daemon")
	run("13", "tail", "--config", "/d/a/server.conf")
	run("14", "")
	got := serversOf(proc, "/d/a/server.conf")
	slices.Sort(got)
	if !slices.Equal(got, []int{10, 12}) {
		t.Fatalf("servers of a = %v, want 10 and the forgotten 12", got)
	}
}
