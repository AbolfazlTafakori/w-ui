package reconciler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/enforce"
)

// fakeEnforcer records what it was told and lets a test hand back counters,
// standing in for the kernel so the loop's behaviour can be checked anywhere.
type fakeEnforcer struct {
	*enforce.Noop
	applied []enforce.Rule
	drain   []enforce.Usage
	drains  int
	// fullDrains counts DrainCounters alone: every counter read at once.
	fullDrains int
	spent      map[string]uint64 // quotas the kernel holds spent, with what each used
	quotas     []enforce.Usage   // each quota's tally, as the kernel would say
	// applyErr is what Apply fails with, when set.
	applyErr error
	// drainErr is what DrainCounters and DrainFiles fail with, when set, so a
	// test can make collect fail without touching the database.
	drainErr error
}

func (f *fakeEnforcer) Usage(context.Context) ([]enforce.Usage, error) { return f.quotas, nil }

func (f *fakeEnforcer) QuotaSpent(_ context.Context, keys []string) (map[string]uint64, error) {
	out := map[string]uint64{}
	for _, k := range keys {
		if used, ok := f.spent[k]; ok {
			out[k] = used
		}
	}
	return out, nil
}

func newFakeEnforcer() *fakeEnforcer {
	return &fakeEnforcer{Noop: enforce.NewNoop()}
}

func (f *fakeEnforcer) Apply(ctx context.Context, rules []enforce.Rule) error {
	if f.applyErr != nil {
		return f.applyErr
	}
	f.applied = rules
	return f.Noop.Apply(ctx, rules)
}

func (f *fakeEnforcer) DrainCounters(context.Context) ([]enforce.Usage, error) {
	f.drains++
	f.fullDrains++
	if f.drainErr != nil {
		return nil, f.drainErr
	}
	out := f.drain
	f.drain = nil // draining is read-and-zero
	return out, nil
}

// DrainFiles drains the asked files alone, as the kernel does: what the
// other files hold stays in their counters for a later drain.
func (f *fakeEnforcer) DrainFiles(_ context.Context, files []enforce.FileRef) ([]enforce.Usage, error) {
	f.drains++
	if f.drainErr != nil {
		return nil, f.drainErr
	}
	want := make(map[uint]bool, len(files))
	keys := make(map[string]bool, len(files))
	for _, fr := range files {
		want[fr.Account] = true
		keys[fr.Key] = true
	}
	var out, left []enforce.Usage
	for _, u := range f.drain {
		took, kept := enforce.Usage{Key: u.Key}, enforce.Usage{Key: u.Key}
		for _, fu := range u.Files {
			dst := &kept
			if want[fu.Account] {
				dst = &took
			}
			dst.Files = append(dst.Files, fu)
			dst.Up, dst.Down, dst.Bytes = dst.Up+fu.Up, dst.Down+fu.Down, dst.Bytes+fu.Up+fu.Down
		}
		if len(u.Files) == 0 {
			// A test's usage given by customer alone: it goes with any of
			// that customer's files asked for.
			took, kept = enforce.Usage{}, u
			if keys[u.Key] {
				took, kept = u, enforce.Usage{}
			}
		}
		if took.Bytes > 0 || len(took.Files) > 0 {
			out = append(out, took)
		}
		if kept.Bytes > 0 || len(kept.Files) > 0 {
			left = append(left, kept)
		}
	}
	f.drain = left
	return out, nil
}

// add counts traffic into the fake kernel's counters as the kernel does:
// onto what they already hold, until a drain takes it.
func (f *fakeEnforcer) add(u enforce.Usage) {
	for i := range f.drain {
		if f.drain[i].Key != u.Key {
			continue
		}
		d := &f.drain[i]
		d.Bytes, d.Up, d.Down = d.Bytes+u.Bytes, d.Up+u.Up, d.Down+u.Down
		for _, fu := range u.Files {
			merged := false
			for j := range d.Files {
				if d.Files[j].Account == fu.Account {
					d.Files[j].Up += fu.Up
					d.Files[j].Down += fu.Down
					merged = true
				}
			}
			if !merged {
				d.Files = append(d.Files, fu)
			}
		}
		return
	}
	f.drain = append(f.drain, u)
}

// moved is a tunnel moving traffic on these files: the driver's own counts
// go up, as they do whenever the kernel's counters do.
func moved(drv *backend.Memory, accounts ...uint) {
	for _, acc := range accounts {
		s := drv.StatOf(acc)
		s.AccountID = acc
		s.RX++
		drv.SetStat(s)
	}
}

func (f *fakeEnforcer) ruleFor(key string) (enforce.Rule, bool) {
	for _, r := range f.applied {
		if r.Key == key {
			return r, true
		}
	}
	return enforce.Rule{}, false
}

// newTestDB gives the calling test a database of its own.
//
// The plain "file::memory:" DSN is one database shared by every connection in
// the process, so tests saw each other's rows and each other's autoincrement
// counters. Naming it after the test isolates them, and removes the need for a
// cleanup list that had to be extended by hand whenever a table was added — the
// kind of list that is always one table out of date.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	name := strings.NewReplacer("/", "_", " ", "_", "#", "_").Replace(t.Name())
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", name)

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: gormlogger.Discard,
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.AutoMigrate(model.AllModels()...); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// The database lives as long as a connection to it does, so the pool is
	// held open for the test and closed with it.
	t.Cleanup(func() {
		if sql, err := db.DB(); err == nil {
			_ = sql.Close()
		}
	})
	return db
}

func quietLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
}

// seed inserts a client with one device and returns its id.
func seed(t *testing.T, db *gorm.DB, c model.Client, ip string) uint {
	t.Helper()
	if c.Status == "" {
		c.Status = model.StatusActive
	}
	if c.DeviceLimit == 0 {
		c.DeviceLimit = 1
	}
	if err := db.Create(&c).Error; err != nil {
		t.Fatalf("seed client: %v", err)
	}
	acc := model.Account{
		ClientID:    c.ID,
		InterfaceID: 1,
		NodeID:      1,
		DeviceName:  "device-1",
		IP:          ip,
		PublicKey:   "pk-" + ip,
		Enabled:     true,
	}
	if err := db.Create(&acc).Error; err != nil {
		t.Fatalf("seed account: %v", err)
	}
	return c.ID
}

func newRig(t *testing.T) (*Reconciler, *gorm.DB, *fakeEnforcer, *backend.Memory) {
	t.Helper()
	db := newTestDB(t)
	enf := newFakeEnforcer()
	// The interface has to exist in the database as well as in the driver. The
	// reconciler brings the open drivers in line with what the database says,
	// so accounts on an interface that is not there would have their driver
	// closed underneath them -- which is correct, and is what this fixture was
	// quietly relying on not happening.
	iface := &model.Interface{
		ID: 1, NodeID: 1, Name: "wg0", Protocol: model.ProtocolWireGuard,
		Enabled: true, ListenPort: 51820, Subnet: "10.66.0.0/16",
		EndpointHost: "vpn.example.com", MTU: 1420,
	}
	if err := db.Create(iface).Error; err != nil {
		t.Fatalf("seed interface: %v", err)
	}

	drv := backend.NewMemory(model.ProtocolWireGuard)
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

// testPool holds the in-memory driver the rig already opened, without asking
// the registry for a real one.
func testPool(iface *model.Interface, drv backend.Backend) *backend.Pool {
	p := backend.NewPool(quietLog())
	p.Put(iface, drv)
	return p
}

func TestActiveClientReachesBothKernelAndDriver(t *testing.T) {
	r, db, enf, drv := newRig(t)
	id := seed(t, db, model.Client{Name: "Ali", QuotaBytes: 1000}, "10.66.0.2")

	r.Tick(context.Background())

	rule, ok := enf.ruleFor(enforce.Key(id))
	if !ok {
		t.Fatal("no enforcement rule was written for an active client")
	}
	if rule.Blocked {
		t.Error("an active client was pushed to the kernel as blocked")
	}
	if len(drv.Accounts()) != 1 {
		t.Errorf("driver holds %d peers, want 1", len(drv.Accounts()))
	}
}

func TestUsageIsAccumulatedFromDrainedCounters(t *testing.T) {
	r, db, enf, _ := newRig(t)
	id := seed(t, db, model.Client{Name: "Ali", QuotaBytes: 10_000}, "10.66.0.2")

	enf.drain = []enforce.Usage{{Key: enforce.Key(id), Bytes: 400}}
	r.Tick(context.Background())
	r.writer.flush(context.Background())

	var got model.Client
	db.First(&got, id)
	if got.UsedBytes != 400 {
		t.Fatalf("used = %d, want 400", got.UsedBytes)
	}

	// A second drain must add to the first. Draining is read-and-zero, so the
	// value returned is the delta and never needs reset detection.
	enf.drain = []enforce.Usage{{Key: enforce.Key(id), Bytes: 350}}
	r.Tick(context.Background())
	r.writer.flush(context.Background())

	db.First(&got, id)
	if got.UsedBytes != 750 {
		t.Errorf("used = %d, want 750 (400 + 350)", got.UsedBytes)
	}
}

// TestApplyRunsWhenCollectFails guards the decoupling in reconcile: a transient
// collect failure (the kernel counters cannot be drained) must not skip apply.
// apply is the only step that carries expiry and suspension down into the data
// plane, so skipping it would let an already-expired customer keep their peer
// and keep connecting until collect recovered -- "enforcement dies silently".
func TestApplyRunsWhenCollectFails(t *testing.T) {
	r, db, enf, drv := newRig(t)
	id := seed(t, db, model.Client{Name: "Ali", QuotaBytes: 1000}, "10.66.0.2")

	// A healthy tick first: the active client's peer is on the driver.
	r.Tick(context.Background())
	if len(drv.Accounts()) != 1 {
		t.Fatalf("driver holds %d peers after a healthy tick, want 1", len(drv.Accounts()))
	}

	// The customer is cut off (flipped on an earlier tick), and now the kernel
	// counters cannot be drained, so collect fails.
	if err := db.Model(&model.Client{}).Where("id = ?", id).
		Update("status", model.StatusExpired).Error; err != nil {
		t.Fatalf("expire client: %v", err)
	}
	enf.drainErr = errors.New("nft: counters unavailable")

	r.Tick(context.Background())

	// apply still ran: the expired customer's peer is gone from the driver.
	if n := len(drv.Accounts()); n != 0 {
		t.Errorf("expired client's peer survived a tick whose collect failed: driver holds %d peers, want 0", n)
	}
	// And the failure was surfaced, not swallowed.
	if le := r.Health().LastError; !strings.Contains(le, "collect") {
		t.Errorf("collect failure not reported: LastError = %q", le)
	}
}

// TestDriversSyncWhenTheEnforcerFails guards the second half of the same
// decoupling: an enforcer (nftables) failure must not skip the driver sync.
// The kernel drop is the fast cutoff, but removing the peer is the thorough one
// and is independent of the kernel ruleset, so skipping it when the enforcer
// fails would leave an expired customer connected at exactly the wrong moment.
func TestDriversSyncWhenTheEnforcerFails(t *testing.T) {
	r, db, enf, drv := newRig(t)
	id := seed(t, db, model.Client{Name: "Ali", QuotaBytes: 1000}, "10.66.0.2")

	r.Tick(context.Background())
	if len(drv.Accounts()) != 1 {
		t.Fatalf("driver holds %d peers after a healthy tick, want 1", len(drv.Accounts()))
	}

	// The customer is cut off, and now the kernel ruleset cannot be written.
	if err := db.Model(&model.Client{}).Where("id = ?", id).
		Update("status", model.StatusExpired).Error; err != nil {
		t.Fatalf("expire client: %v", err)
	}
	enf.applyErr = errors.New("nft: Could not process rule: No such file or directory")

	r.Tick(context.Background())

	// The driver removed the expired peer even though the enforcer failed.
	if n := len(drv.Accounts()); n != 0 {
		t.Errorf("expired peer survived an enforcer failure: driver holds %d peers, want 0", n)
	}
	// And the failure was surfaced.
	if le := r.Health().LastError; !strings.Contains(le, "enforcer") {
		t.Errorf("enforcer failure not reported: LastError = %q", le)
	}
}

func TestClientOverQuotaIsCutOffInTheSameTick(t *testing.T) {
	r, db, enf, drv := newRig(t)
	id := seed(t, db, model.Client{Name: "Ali", QuotaBytes: 1000}, "10.66.0.2")

	// Counting happens before evaluation, so the client that runs out during
	// this interval is cut off now rather than a tick later.
	enf.drain = []enforce.Usage{{Key: enforce.Key(id), Bytes: 1200}}
	r.Tick(context.Background())
	r.writer.flush(context.Background())
	r.Tick(context.Background())

	var got model.Client
	db.First(&got, id)
	if got.Status != model.StatusExhausted {
		t.Fatalf("status = %q, want exhausted", got.Status)
	}

	rule, ok := enf.ruleFor(enforce.Key(id))
	if !ok {
		t.Fatal("the cut-off client lost its rule entirely")
	}
	// The rule must survive as a drop: it is what refuses their packets in the
	// gap between the cut-off and the peer being removed.
	if !rule.Blocked {
		t.Error("an exhausted client is still allowed through the kernel")
	}
	if len(drv.Accounts()) != 0 {
		t.Error("the peer of an exhausted client was left in the driver")
	}
}

func TestExpiredClientIsRemoved(t *testing.T) {
	r, db, enf, drv := newRig(t)
	past := time.Now().Add(-time.Hour)
	id := seed(t, db, model.Client{Name: "Sara", ExpiresAt: &past}, "10.66.0.3")

	r.Tick(context.Background())

	var got model.Client
	db.First(&got, id)
	if got.Status != model.StatusExpired {
		t.Fatalf("status = %q, want expired", got.Status)
	}
	if len(drv.Accounts()) != 0 {
		t.Error("an expired client kept its peer")
	}
	if rule, _ := enf.ruleFor(enforce.Key(id)); !rule.Blocked {
		t.Error("an expired client is not blocked in the kernel")
	}
}

func TestDisabledClientIsBlockedButNotDeleted(t *testing.T) {
	r, db, enf, drv := newRig(t)
	id := seed(t, db, model.Client{
		Name: "Reza", QuotaBytes: 5000, Status: model.StatusDisabled,
	}, "10.66.0.4")

	r.Tick(context.Background())

	if len(drv.Accounts()) != 0 {
		t.Error("a disabled client kept its peer")
	}
	rule, ok := enf.ruleFor(enforce.Key(id))
	if !ok || !rule.Blocked {
		t.Error("a disabled client should still carry a blocking rule")
	}

	// Re-enabling must bring them straight back without any other action.
	db.Model(&model.Client{}).Where("id = ?", id).Update("status", model.StatusActive)
	r.Tick(context.Background())

	if len(drv.Accounts()) != 1 {
		t.Error("re-enabling did not restore the peer")
	}
	if rule, _ := enf.ruleFor(enforce.Key(id)); rule.Blocked {
		t.Error("the kernel still blocks a re-enabled client")
	}
}

func TestReconcileIsIdempotent(t *testing.T) {
	r, db, _, drv := newRig(t)
	seed(t, db, model.Client{Name: "Ali", QuotaBytes: 1000}, "10.66.0.2")

	for i := 0; i < 5; i++ {
		r.Tick(context.Background())
	}

	// Running the same tick repeatedly must converge, not accumulate.
	if got := len(drv.Accounts()); got != 1 {
		t.Errorf("driver holds %d peers after five ticks, want 1", got)
	}
	if r.Stats().Ticks != 5 {
		t.Errorf("ticks = %d, want 5", r.Stats().Ticks)
	}
}

func TestKernelStateIsRebuiltFromTheDatabase(t *testing.T) {
	r, db, _, drv := newRig(t)
	seed(t, db, model.Client{Name: "Ali", QuotaBytes: 1000}, "10.66.0.2")
	r.Tick(context.Background())

	// Simulate a reboot: the kernel has lost everything, the database has not.
	drv.Close()
	if err := drv.Open(context.Background(), &model.Interface{
		ID: 1, Name: "wg0", Protocol: model.ProtocolWireGuard,
	}); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if len(drv.Accounts()) != 0 {
		t.Fatal("the simulated reboot did not clear driver state")
	}

	r.Tick(context.Background())

	if len(drv.Accounts()) != 1 {
		t.Error("the loop did not rebuild kernel state from the database")
	}
}

func TestStoredUsageSeedsTheKernelQuota(t *testing.T) {
	r, db, enf, _ := newRig(t)
	id := seed(t, db, model.Client{
		Name: "Ali", QuotaBytes: 1000, UsedBytes: 600,
	}, "10.66.0.2")

	r.Tick(context.Background())

	rule, _ := enf.ruleFor(enforce.Key(id))
	// Without seeding, a restart would hand the customer their allowance back.
	if rule.UsedBytes != 600 {
		t.Errorf("seeded usage = %d, want 600", rule.UsedBytes)
	}
	if rule.QuotaBytes != 1000 {
		t.Errorf("quota = %d, want 1000", rule.QuotaBytes)
	}
}

func TestMultiDeviceClientCarriesEveryAddress(t *testing.T) {
	r, db, enf, drv := newRig(t)
	c := model.Client{Name: "Ali", QuotaBytes: 5000, DeviceLimit: 3}
	id := seed(t, db, c, "10.66.0.2")
	for i, ip := range []string{"10.66.0.3", "10.66.0.4"} {
		if err := db.Create(&model.Account{
			ClientID: id, InterfaceID: 1, NodeID: 1,
			DeviceName: "extra", IP: ip, PublicKey: "pk", Enabled: true,
		}).Error; err != nil {
			t.Fatalf("seed device %d: %v", i, err)
		}
	}

	r.Tick(context.Background())

	rule, _ := enf.ruleFor(enforce.Key(id))
	// One rule, three addresses: the allowance belongs to the customer, not to
	// each of their devices.
	if len(rule.Files) != 3 {
		t.Errorf("rule carries %d files, want 3", len(rule.Files))
	}
	if len(drv.Accounts()) != 3 {
		t.Errorf("driver holds %d peers, want 3", len(drv.Accounts()))
	}
}

func TestHandshakesAreRecorded(t *testing.T) {
	r, db, _, drv := newRig(t)
	seed(t, db, model.Client{Name: "Ali", QuotaBytes: 1000}, "10.66.0.2")
	r.Tick(context.Background())

	accounts := drv.Accounts()
	shook := time.Now().Add(-30 * time.Second).UTC().Truncate(time.Second)
	drv.SetStat(backend.Stat{
		AccountID:     accounts[0],
		LastHandshake: shook,
		Endpoint:      "203.0.113.9:51820",
	})

	r.Tick(context.Background())
	r.writer.flush(context.Background())

	var acc model.Account
	db.First(&acc, accounts[0])
	if acc.LastHandshake == nil {
		t.Fatal("handshake was not recorded; the online indicator would never light")
	}
	if acc.LastEndpoint != "203.0.113.9:51820" {
		t.Errorf("endpoint = %q, want the observed one", acc.LastEndpoint)
	}
}

func TestIdleClientsAreNotWritten(t *testing.T) {
	r, db, enf, _ := newRig(t)
	id := seed(t, db, model.Client{Name: "Ali", QuotaBytes: 1000}, "10.66.0.2")

	// A zero-byte reading must not produce a write. With ten thousand mostly
	// idle clients this is the difference between a handful of rows a second
	// and thousands.
	enf.drain = []enforce.Usage{{Key: enforce.Key(id), Bytes: 0}}
	r.Tick(context.Background())

	r.writer.mu.Lock()
	pending := len(r.writer.usage)
	r.writer.mu.Unlock()

	if pending != 0 {
		t.Errorf("%d idle clients were queued for writing", pending)
	}
}

func TestClientWithNoDevicesIsSkipped(t *testing.T) {
	r, db, enf, _ := newRig(t)
	c := model.Client{Name: "Empty", QuotaBytes: 1000, Status: model.StatusActive, DeviceLimit: 1}
	if err := db.Create(&c).Error; err != nil {
		t.Fatalf("seed: %v", err)
	}

	r.Tick(context.Background())

	// A rule with no addresses would be dead weight in the kernel.
	if _, ok := enf.ruleFor(enforce.Key(c.ID)); ok {
		t.Error("a client with no devices produced an enforcement rule")
	}
}

func TestKeyRoundTrip(t *testing.T) {
	for _, id := range []uint{1, 42, 99999} {
		key := keyFromClientID(id)
		got, ok := clientIDFromKey(key)
		if !ok || got != id {
			t.Errorf("round trip of %d through %q gave (%d, %v)", id, key, got, ok)
		}
	}
	if _, ok := clientIDFromKey("nonsense"); ok {
		t.Error("a foreign key was decoded as a client id")
	}
}

// The bug this pair exists to prevent: interfaces used to be opened once, at
// startup, into a map nothing could add to. Creating one from the panel
// produced a database row and nothing else, and there was no sign of it until
// somebody restarted the whole panel.
func TestAnInterfaceCreatedWhileRunningGetsADriver(t *testing.T) {
	r, db, _, _ := newRig(t)

	// A second interface, created after the panel is already up.
	second := model.Interface{
		ID: 2, NodeID: 1, Name: "wg1", Protocol: model.ProtocolWireGuard,
		Enabled: true, ListenPort: 51821, Subnet: "10.70.0.0/16",
		EndpointHost: "vpn.example.com", MTU: 1420,
	}
	if err := db.Create(&second).Error; err != nil {
		t.Fatal(err)
	}

	if _, open := r.pool.Get(second.ID); open {
		t.Fatal("the new interface already had a driver before any tick")
	}

	r.Tick(context.Background())

	// The memory driver is not in the registry, so opening genuinely fails
	// here. What matters is that the attempt was made and recorded, rather
	// than the interface being ignored until a restart.
	if err := r.pool.ErrorFor(second.ID); err == nil {
		if _, open := r.pool.Get(second.ID); !open {
			t.Fatal("a tick neither opened the new interface nor recorded why not")
		}
	}
}

func TestAnInterfaceSwitchedOffIsTakenDown(t *testing.T) {
	// A disabled interface should stop carrying traffic, not keep a live device
	// that the panel no longer believes in. Dropping it from the desired set
	// only closes the driver, and a close leaves the kernel device up so a panel
	// restart keeps customers connected -- so the disable has to take the device
	// down itself, or the tunnel keeps running while the panel shows it off.
	r, db, _, drv := newRig(t)
	r.Tick(context.Background())

	if _, open := r.pool.Get(1); !open {
		t.Fatal("the seeded interface had no driver to begin with")
	}

	if err := db.Model(&model.Interface{}).Where("id = ?", 1).
		Update("enabled", false).Error; err != nil {
		t.Fatal(err)
	}
	r.Tick(context.Background())

	if _, open := r.pool.Get(1); open {
		t.Fatal("a disabled interface kept its driver open")
	}
	if !drv.Destroyed() {
		t.Fatal("a disabled interface only lost its driver; its device was left up")
	}
}

// An inbound over its own allowance, or past its expiry, is taken down the same
// way a disabled one is: the reconciler moves it to the disabled set, so the
// pool closes its driver and the device comes down. It stays in the database,
// to come back when the allowance resets or the operator lifts the cap.
func TestAnInterfaceOverItsAllowanceOrExpiredIsTakenDown(t *testing.T) {
	for name, set := range map[string]map[string]any{
		"over its data cap": {"data_limit_bytes": uint64(10 << 30), "used_bytes": uint64(10 << 30)},
		"past its expiry":   {"expires_at": time.Now().UTC().Add(-time.Hour)},
	} {
		t.Run(name, func(t *testing.T) {
			r, db, _, drv := newRig(t)
			r.Tick(context.Background())
			if _, open := r.pool.Get(1); !open {
				t.Fatal("the seeded interface had no driver to begin with")
			}
			if err := db.Model(&model.Interface{}).Where("id = ?", 1).Updates(set).Error; err != nil {
				t.Fatal(err)
			}
			r.Tick(context.Background())
			if _, open := r.pool.Get(1); open {
				t.Fatalf("an interface %s kept its driver open", name)
			}
			if !drv.Destroyed() {
				t.Fatalf("an interface %s only lost its driver; its device was left up", name)
			}
			var still model.Interface
			if err := db.First(&still, 1).Error; err != nil {
				t.Fatalf("an interface %s was removed from the database: %v", name, err)
			}
		})
	}
}

// A pass that is already running is not joined by another: the loop's timer
// and an operator's button (tickNow) both call Tick, and two at once would
// race over the same kernel and counters. The second returns without running
// the body -- which, on a reconciler with nothing behind it, would panic.
func TestTickSkipsWhileAnotherIsRunning(t *testing.T) {
	r := &Reconciler{}
	r.ticking.Store(true)

	done := make(chan struct{})
	go func() {
		defer close(done)
		r.Tick(context.Background())
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("an overlapping Tick did not return")
	}
	if r.stats.Ticks != 0 {
		t.Fatalf("the overlapping Tick ran its body (%d ticks)", r.stats.Ticks)
	}
	if !r.ticking.Load() {
		t.Fatal("the skipped Tick cleared the running pass's flag")
	}
}
