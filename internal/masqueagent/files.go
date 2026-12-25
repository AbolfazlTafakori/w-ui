package masqueagent

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/abolfazl/w-ui/internal/masqueconf"

	"github.com/abolfazl/w-ui/internal/enginekit"
)

// osFiles is the agent's access to the panel's MASQUE directory, through an
// os.Root so a symlink planted in that directory -- which the panel's
// unprivileged user owns -- cannot lead the root agent to a file outside it.
type osFiles struct {
	root *os.Root
}

// OpenFiles opens the MASQUE directory under the panel's data directory. The
// returned close releases the root.
func OpenFiles(dataDir string) (Files, func() error, error) {
	paths := masqueconf.NewPaths(dataDir)
	if err := os.MkdirAll(paths.Dir, 0o750); err != nil {
		return nil, nil, fmt.Errorf("masqueagent: %w", err)
	}
	root, err := os.OpenRoot(paths.Dir)
	if err != nil {
		return nil, nil, fmt.Errorf("masqueagent: %w", err)
	}
	return &osFiles{root: root}, root.Close, nil
}

const (
	stateName  = "state.json"
	reportName = "report.json"
)

// ReadState returns the state the panel wrote, or ok false when there is none.
func (f *osFiles) ReadState() ([]byte, bool, error) {
	file, err := f.root.Open(stateName)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("masqueagent: open state: %w", err)
	}
	defer file.Close()
	raw, err := io.ReadAll(file)
	if err != nil {
		return nil, false, fmt.Errorf("masqueagent: read state: %w", err)
	}
	return raw, true, nil
}

// WriteReport replaces the report, written through a temporary file renamed into
// place so a reader never sees half of one.
func (f *osFiles) WriteReport(r *masqueconf.Report) error {
	body, err := masqueconf.EncodeReport(r)
	if err != nil {
		return err
	}
	const tmp = reportName + ".tmp"
	// 0o644: the agent writes this as root, but the panel reads it as its own
	// unprivileged service user. The report carries counters, online state and
	// source IPs, never a credential, so it is safe to let the panel read it.
	w, err := f.root.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("masqueagent: write report: %w", err)
	}
	if _, err := w.Write(body); err != nil {
		w.Close()
		return fmt.Errorf("masqueagent: write report: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("masqueagent: write report: %w", err)
	}
	if err := f.root.Rename(tmp, reportName); err != nil {
		return fmt.Errorf("masqueagent: place report: %w", err)
	}
	return nil
}

// RemoveReport takes the report away, when no inbound is left.
func (f *osFiles) RemoveReport() error {
	if err := f.root.Remove(reportName); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("masqueagent: remove report: %w", err)
	}
	return nil
}

// Ack is the batch of usage the panel says it took last, "" when it says none.
func (f *osFiles) Ack() string {
	file, err := f.root.Open(enginekit.AckFile)
	if err != nil {
		return ""
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 256))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

// LastReport is the report of the agent that ran before this one, nil when there
// is none to read.
func (f *osFiles) LastReport() *masqueconf.Report {
	file, err := f.root.Open(reportName)
	if err != nil {
		return nil
	}
	defer file.Close()
	raw, err := io.ReadAll(file)
	if err != nil {
		return nil
	}
	r, err := masqueconf.DecodeReport(raw)
	if err != nil {
		return nil
	}
	return r
}
