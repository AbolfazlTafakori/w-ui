package backend

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/database/model"
)

const raceProto = model.Protocol("racetest")

var raceOpening, raceOpened, raceOverlap atomic.Int32

type raceDriver struct{ downDriver }

func (d *raceDriver) Protocol() model.Protocol { return raceProto }
func (d *raceDriver) Open(context.Context, *model.Interface) error {
	if raceOpening.Add(1) > 1 {
		raceOverlap.Add(1)
	}
	time.Sleep(20 * time.Millisecond)
	raceOpening.Add(-1)
	raceOpened.Add(1)
	return nil
}

// The operator who makes a tunnel and the pass that wakes for it do not both
// bring it up at once.
func TestATunnelIsBroughtUpByOneAtATime(t *testing.T) {
	Register(raceProto, func() Backend { return &raceDriver{} })
	p := NewPool(slog.New(slog.NewTextHandler(io.Discard, nil)))
	iface := model.Interface{ID: 5, Name: "ov", Protocol: raceProto, Enabled: true, CreatedAt: time.Now()}
	var wg sync.WaitGroup
	wg.Go(func() {
		if err := p.Open(context.Background(), &iface); err != nil {
			t.Error(err)
		}
	})
	time.Sleep(5 * time.Millisecond)
	for range 3 {
		wg.Go(func() { p.Sync(context.Background(), []model.Interface{iface}) })
	}
	wg.Wait()
	if raceOverlap.Load() != 0 {
		t.Error("it was being brought up twice at once")
	}
	if n := raceOpened.Load(); n != 1 {
		t.Errorf("it was opened %d times, want once", n)
	}
	if _, open := p.Get(5); !open {
		t.Error("it is not open")
	}
}
