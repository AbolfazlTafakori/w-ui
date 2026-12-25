package enginekit

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// ack is what the panel has written, as an agent reads it.
func ack(dir string) string {
	raw, _ := os.ReadFile(filepath.Join(dir, AckFile))
	if len(raw) == 0 {
		return ""
	}
	return string(raw[:len(raw)-1])
}

// Every byte is charged once, whatever the pace of the two sides, and across a
// restart of either.
func TestEveryByteIsChargedOnce(t *testing.T) {
	dir := t.TempDir()
	agent, panel := &Batches{}, &Ledger{}
	rng := rand.New(rand.NewPCG(1, 2))

	type report struct {
		name            string
		sealed, waiting []Carried
	}
	var written report
	var sent, charged [3]uint64
	take := func() {
		got, err := panel.Take(dir, written.name, written.sealed)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range got {
			charged[c.Account] += c.Up + c.Down
		}
	}
	for range 1500 {
		switch rng.IntN(12) {
		case 0:
			panel = &Ledger{}
		case 1:
			agent = &Batches{}
			agent.Restore(written.name, written.sealed, written.waiting)
		case 2, 3, 4:
			take()
		default:
			id, n := uint(1+rng.IntN(2)), uint64(rng.IntN(900))
			agent.Add(id, n, 2*n)
			sent[id] += 3 * n
			written.name, written.sealed, written.waiting = agent.Report(ack(dir))
		}
	}
	for range 3 {
		take()
		written.name, written.sealed, written.waiting = agent.Report(ack(dir))
	}
	if sent != charged || sent[1] == 0 {
		t.Fatalf("carried %v, charged %v", sent, charged)
	}
}

// A batch that cannot be marked as taken is not charged: it is offered again.
func TestAnUnmarkedBatchIsNotCharged(t *testing.T) {
	l := &Ledger{}
	gone := filepath.Join(t.TempDir(), "gone")
	if got, err := l.Take(gone, "a-1", []Carried{{Account: 1, Up: 5}}); err == nil || got != nil {
		t.Fatalf("charged %v with nothing to show for it (%v)", got, err)
	}
	if err := os.Mkdir(gone, 0o750); err != nil {
		t.Fatal(err)
	}
	if got, err := l.Take(gone, "a-1", []Carried{{Account: 1, Up: 5}}); err != nil || len(got) != 1 {
		t.Fatalf("not offered again: %v %v", got, err)
	}
}
