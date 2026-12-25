package enginekit

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// How a customer's bytes get from an engine to their bill.
//
// The agent reads the engine's counters and zeroes them, and the panel reads the
// agent's report. The two run at their own pace: a report written over before the
// panel had read it was traffic nobody was charged for -- more than half of it,
// with the agent twice as quick -- and one read twice was charged twice.
//
// So the agent hands bytes over in batches. A batch is written into every report
// until the panel has said, in a file of its own, that it took it; only then is
// the next one made, of everything counted meanwhile. The panel takes a batch
// once, by its name.

// AckFile is where, in an engine's directory, the panel names the batch it took
// last.
const AckFile = "metered"

// Carried is what one device carried.
type Carried struct {
	Account uint   `json:"account"`
	Up      uint64 `json:"up"`
	Down    uint64 `json:"down"`
}

type bytesOf struct{ up, down uint64 }

// Batches is the agent's side.
type Batches struct {
	open, sealed map[uint]bytesOf
	name         string
	epoch        string
	n            int
}

// Add counts what a device carried.
func (b *Batches) Add(account uint, up, down uint64) {
	if up == 0 && down == 0 {
		return
	}
	if b.open == nil {
		b.open = map[uint]bytesOf{}
	}
	c := b.open[account]
	b.open[account] = bytesOf{c.up + up, c.down + down}
}

// Restore takes up what the report of the agent before this one held: the batch
// the panel may not have taken yet, and what waited behind it.
func (b *Batches) Restore(name string, sealed, waiting []Carried) {
	b.name = name
	b.sealed = map[uint]bytesOf{}
	for _, c := range sealed {
		b.sealed[c.Account] = bytesOf{c.Up, c.Down}
	}
	for _, c := range waiting {
		b.Add(c.Account, c.Up, c.Down)
	}
}

// Report is what goes into the next report, given the batch the panel says it
// took last: the batch to take, and what waits for the one after it.
func (b *Batches) Report(acked string) (name string, sealed, waiting []Carried) {
	if len(b.sealed) == 0 || acked == b.name {
		b.sealed, b.open = b.open, nil
		if len(b.sealed) > 0 {
			if b.epoch == "" {
				b.epoch = newEpoch()
			}
			b.n++
			b.name = fmt.Sprintf("%s-%d", b.epoch, b.n)
		}
	}
	return b.name, lines(b.sealed), lines(b.open)
}

// newEpoch tells one run of an agent's batches from another's.
func newEpoch() string {
	var raw [8]byte
	_, _ = rand.Read(raw[:]) // crypto/rand does not fail
	return hex.EncodeToString(raw[:])
}

func lines(m map[uint]bytesOf) []Carried {
	out := make([]Carried, 0, len(m))
	for id, c := range m {
		out = append(out, Carried{Account: id, Up: c.up, Down: c.down})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Account < out[j].Account })
	return out
}

// Ledger is the panel's side: which batch it took last, of each engine.
type Ledger struct {
	mu   sync.Mutex
	last map[string]string // by the engine's directory
}

// Take is a report's batch, once: whoever asks first is given all of it, for
// every inbound of the engine, and nobody after. It is named as taken before it
// is handed out. When that cannot be written it is not handed out either: the
// agent keeps it, and it is asked for again.
func (l *Ledger) Take(dir, batch string, carried []Carried) ([]Carried, error) {
	if batch == "" {
		return nil, nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.last == nil {
		l.last = map[string]string{}
	}
	path := filepath.Join(dir, AckFile)
	last, known := l.last[dir]
	if !known {
		raw, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("read which usage was counted last: %w", err)
		}
		last = strings.TrimSpace(string(raw))
	}
	if last == batch {
		l.last[dir] = last
		return nil, nil
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(batch+"\n"), 0o640); err != nil {
		return nil, fmt.Errorf("record which usage was counted: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return nil, fmt.Errorf("record which usage was counted: %w", err)
	}
	l.last[dir] = batch
	return carried, nil
}
