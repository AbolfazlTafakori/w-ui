package reconciler

import (
	"context"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/enforce"
)

// meteredDriver is a stub xray: a driver that meters itself, standing in for a
// userspace proxy whose accounts have no tunnel address for the kernel to
// count. It reports whatever usage a test hands it, read-and-zero, and is an
// ordinary in-memory driver in every other respect.
type meteredDriver struct {
	*backend.Memory
	mu    sync.Mutex
	queue []backend.AccountUsage
}

func (d *meteredDriver) Usage(context.Context) ([]backend.AccountUsage, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	u := d.queue
	d.queue = nil
	return u, nil
}

// report queues usage for the next Usage call, as a tick's stats collection
// would read it from a real xray.
func (d *meteredDriver) report(u ...backend.AccountUsage) {
	d.mu.Lock()
	d.queue = append(d.queue, u...)
	d.mu.Unlock()
}

// newSelfMeteredRig mirrors newRig but puts a self-metered driver on the
// interface instead of a kernel-metered one. Its accounts carry no address:
// xray identifies a device by an L7 key, not by a place in the tunnel subnet,
// so the kernel has nothing to meter and the driver reports the bytes itself.
func newSelfMeteredRig(t *testing.T) (*Reconciler, *gorm.DB, *fakeEnforcer, *meteredDriver) {
	t.Helper()
	db := newTestDB(t)
	enf := newFakeEnforcer()
	iface := &model.Interface{
		ID: 1, NodeID: 1, Name: "xr0", Protocol: model.ProtocolWireGuard,
		Enabled: true, ListenPort: 443, Subnet: "10.66.0.0/16",
		EndpointHost: "vpn.example.com", MTU: 1420,
	}
	if err := db.Create(iface).Error; err != nil {
		t.Fatalf("seed interface: %v", err)
	}
	drv := &meteredDriver{Memory: backend.NewMemory(model.ProtocolWireGuard)}
	if err := drv.Open(context.Background(), iface); err != nil {
		t.Fatalf("open driver: %v", err)
	}
	r := New(Options{
		DB:       db,
		Enforcer: enf,
		Pool:     testPool(iface, drv),
		Interval: time.Second,
		Log:      quietLog(),
	})
	return r, db, enf, drv
}

// A self-metered driver's bytes are billed to the customer through the same
// path the kernel's counters use, and reach the kernel's metering not at all:
// the account has no address, so its enforcement rule carries no file for the
// kernel to count, and the customer's usage comes entirely from what the
// driver reported.
func TestSelfMeteredUsageIsBilledWithoutTheKernel(t *testing.T) {
	r, db, enf, drv := newSelfMeteredRig(t)
	ctx := context.Background()
	// No address: an xray device is a key, not a place in the subnet.
	id := seed(t, db, model.Client{Name: "Ali", QuotaBytes: 1 << 30}, "")
	acc := fileOf(t, r, id)

	drv.report(backend.AccountUsage{Account: acc, Up: 300, Down: 700})
	r.Tick(ctx)

	if got := used(t, r, id); got != 1000 {
		t.Fatalf("self-metered usage was not billed to the customer: used %d, want 1000", got)
	}

	// The kernel metered nothing for this account, because it has no address to
	// key a counter on. enforce is never involved in a self-metered customer's
	// usage.
	rule, ok := enf.ruleFor(enforce.Key(id))
	if ok && len(rule.Files) != 0 {
		t.Fatalf("a self-metered account reached the kernel metering path: the rule carries %d files", len(rule.Files))
	}

	// The device's own row in the per-user table was measured too, split by
	// direction.
	var a model.Account
	if err := db.First(&a, acc).Error; err != nil {
		t.Fatal(err)
	}
	if a.UpBytes != 300 || a.DownBytes != 700 {
		t.Fatalf("the device's usage: up %d down %d, want 300 and 700", a.UpBytes, a.DownBytes)
	}
}

// closedDB is a database handle whose connection is shut: every query on it
// returns an error, so a test can make a read fail without racing anything.
func closedDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := newTestDB(t)
	raw, err := db.DB()
	if err != nil {
		t.Fatalf("underlying db: %v", err)
	}
	if err := raw.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}
	return db
}

// Self-metered usage is read-and-zero: once a driver reports it, those bytes
// are gone from the driver and cannot be re-read. So if the account->client
// read fails on the tick they arrive, they must be held and charged on a later
// tick, never dropped -- or a customer could run traffic a database hiccup
// leaves uncharged, past their quota, uncut.
func TestSelfMeteredUsageIsCarriedWhenTheClientReadFails(t *testing.T) {
	r, db, _, drv := newSelfMeteredRig(t)
	ctx := context.Background()
	id := seed(t, db, model.Client{Name: "Ali", QuotaBytes: 1 << 30}, "")
	acc := fileOf(t, r, id)

	drv.report(backend.AccountUsage{Account: acc, Up: 300, Down: 700})

	// Tick 1: the account->client read fails. The driver has already zeroed the
	// bytes, so dropping them would lose them for good.
	good := r.db
	r.db = closedDB(t)
	r.Tick(ctx)
	r.db = good

	if got := used(t, r, id); got != 0 {
		t.Fatalf("usage charged despite a failed client read: used %d, want 0", got)
	}
	if len(r.pendingSM) == 0 {
		t.Fatal("self-metered usage was dropped instead of held for the next tick")
	}

	// Tick 2: the read succeeds and the held bytes are charged -- none lost.
	r.Tick(ctx)
	r.writer.flush(ctx)
	if got := used(t, r, id); got != 1000 {
		t.Fatalf("held self-metered usage was not charged on recovery: used %d, want 1000", got)
	}
	if len(r.pendingSM) != 0 {
		t.Errorf("pending buffer not cleared after charging: %d entries", len(r.pendingSM))
	}
}

// A customer who reaches their allowance on a self-metered protocol is cut off
// by the same sweep that cuts off everyone else: the driver's reported bytes
// raise their stored usage to meet the quota, the exhausted sweep marks them,
// and a marked customer is left out of the desired set so the driver removes
// them. No enforcement code of xray's own is needed for the cutoff.
func TestSelfMeteredCustomerIsExhaustedLikeAnyOther(t *testing.T) {
	r, db, _, drv := newSelfMeteredRig(t)
	ctx := context.Background()
	id := seed(t, db, model.Client{Name: "Sara", QuotaBytes: 1000}, "")
	acc := fileOf(t, r, id)

	drv.report(backend.AccountUsage{Account: acc, Up: 600, Down: 600}) // 1200 > 1000
	r.Tick(ctx)                                                        // collect bills the 1200
	r.writer.flush(ctx)                                                // persist it, so the sweep sees it
	r.Tick(ctx)                                                        // evaluate finds the customer over their allowance

	var c model.Client
	if err := db.First(&c, id).Error; err != nil {
		t.Fatal(err)
	}
	if c.Status != model.StatusExhausted {
		t.Fatalf("an over-allowance self-metered customer was not cut off: status %q, used %d", c.Status, c.UsedBytes)
	}
}
