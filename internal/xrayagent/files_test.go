package xrayagent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/abolfazl/w-ui/internal/xrayconf"
)

func TestFilesReadStateWriteAndRemoveReport(t *testing.T) {
	dir := t.TempDir()
	files, done, err := OpenFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer done()

	// No state yet.
	if _, ok, err := files.ReadState(); err != nil || ok {
		t.Fatalf("expected no state, got ok=%v err=%v", ok, err)
	}

	// The panel writes a state; the agent reads it back.
	st, err := xrayconf.EncodeState(&xrayconf.State{Interfaces: []xrayconf.Iface{{ID: 7, Name: "xr0", Port: 443}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "xray", stateName), st, 0o640); err != nil {
		t.Fatal(err)
	}
	raw, ok, err := files.ReadState()
	if err != nil || !ok {
		t.Fatalf("read state: ok=%v err=%v", ok, err)
	}
	if s, err := xrayconf.DecodeState(raw); err != nil || len(s.Interfaces) != 1 || s.Interfaces[0].ID != 7 {
		t.Fatalf("decoded state wrong: %v %v", s, err)
	}

	// The agent writes a report, then removes it.
	if err := files.WriteReport(&xrayconf.Report{At: 1, State: xrayconf.StateRunning}); err != nil {
		t.Fatal(err)
	}
	reportPath := filepath.Join(dir, "xray", reportName)
	if _, err := os.Stat(reportPath); err != nil {
		t.Fatalf("report not written: %v", err)
	}
	if err := files.RemoveReport(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(reportPath); !os.IsNotExist(err) {
		t.Fatalf("report not removed: %v", err)
	}
	// Removing an absent report is not an error.
	if err := files.RemoveReport(); err != nil {
		t.Fatalf("removing an absent report errored: %v", err)
	}
}
