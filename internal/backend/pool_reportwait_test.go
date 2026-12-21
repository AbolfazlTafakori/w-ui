package backend

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/database/model"
)

const waitProto = model.Protocol("waittest")

// errNeverReports is an engine that was started and never answered.
var errNeverReports = errors.New("the engine is not answering")

// waitingDriver stands in for an engine driver whose agent never writes its
// report: Open waits for it, as the real ones do, unless told nobody is
// watching, and then fails.
type waitingDriver struct {
	downDriver
	wait   time.Duration
	opens  *atomic.Int32
	nowait *atomic.Int32
}

func (d *waitingDriver) Protocol() model.Protocol { return waitProto }

func (d *waitingDriver) Open(ctx context.Context, _ *model.Interface) error {
	d.opens.Add(1)
	if ReportWaitDisabled(ctx) {
		d.nowait.Add(1)
	} else {
		select {
		case <-ctx.Done():
		case <-time.After(d.wait):
		}
	}
	return errNeverReports
}

func waitingPool(t *testing.T, wait time.Duration) (p *Pool, opens, nowait *atomic.Int32) {
	t.Helper()
	opens, nowait = new(atomic.Int32), new(atomic.Int32)
	Register(waitProto, func() Backend {
		return &waitingDriver{wait: wait, opens: opens, nowait: nowait}
	})
	t.Cleanup(func() {
		regMu.Lock()
		delete(registry, waitProto)
		regMu.Unlock()
	})
	return NewPool(slog.New(slog.NewTextHandler(io.Discard, nil))), opens, nowait
}

func failingIfaces(n int) []model.Interface {
	out := make([]model.Interface, n)
	for i := range out {
		out[i] = model.Interface{ID: uint(i + 1), Name: "x", Protocol: waitProto, Enabled: true,
			CreatedAt: time.Now().Add(-time.Hour)}
	}
	return out
}

// The reconciler's pass is not an operator: an engine that never reports must
// not cost it its wait, on this tick or on any later one, however many such
// interfaces there are. Seen on a panel with one: every tick took ten seconds.
func TestSyncDoesNotWaitOnEnginesThatNeverReport(t *testing.T) {
	const n = 5
	p, opens, nowait := waitingPool(t, 2*time.Second)
	ifaces := failingIfaces(n)

	start := time.Now()
	for pass := 0; pass < 3; pass++ {
		p.Sync(context.Background(), ifaces)
	}
	if took := time.Since(start); took > time.Second {
		t.Fatalf("3 passes over %d failing engines took %v; each Open must not wait", n, took)
	}
	if got := opens.Load(); got != 3*n {
		t.Fatalf("opens = %d, want %d: a failed interface is retried every pass", got, 3*n)
	}
	if nowait.Load() != opens.Load() {
		t.Fatalf("%d of %d opens were made without the no-wait mark", opens.Load()-nowait.Load(), opens.Load())
	}
	for _, i := range ifaces {
		if !errors.Is(p.ErrorFor(i.ID), errNeverReports) {
			t.Fatalf("interface %d: error not recorded: %v", i.ID, p.ErrorFor(i.ID))
		}
	}
}

// An operator opening one is still told what happened, so it still waits --
// and the wait is the caller's to bound through the context.
func TestAnOperatorsOpenStillWaitsAndIsBoundedByItsContext(t *testing.T) {
	p, _, nowait := waitingPool(t, 300*time.Millisecond)
	iface := failingIfaces(1)[0]

	start := time.Now()
	if err := p.Open(context.Background(), &iface); !errors.Is(err, errNeverReports) {
		t.Fatalf("Open = %v", err)
	}
	if took := time.Since(start); took < 250*time.Millisecond {
		t.Fatalf("an operator's open returned in %v without waiting", took)
	}
	if nowait.Load() != 0 {
		t.Fatal("an operator's open was marked as not waiting")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start = time.Now()
	_ = p.Open(ctx, &iface)
	if took := time.Since(start); took > 200*time.Millisecond {
		t.Fatalf("a bounded open took %v", took)
	}
}
