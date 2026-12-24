package service

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/abolfazl/w-ui/internal/capacity"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/operators"
	"github.com/abolfazl/w-ui/internal/scope"
)

// Moving a reseller with their customers under another admin, one rule a
// test, each ending with the ledger summing to every figure.

func (p seatPanel) row(t *testing.T, id uint) model.Admin {
	t.Helper()
	var a model.Admin
	if err := p.db.First(&a, id).Error; err != nil {
		t.Fatal(err)
	}
	return a
}

func (p seatPanel) move(t *testing.T, r *model.Admin, in operators.MoveInput) *operators.MoveResult {
	t.Helper()
	res, err := p.admins.Move(context.Background(), r.ID, in)
	if err != nil {
		t.Fatalf("move %s to %d: %v", r.Username, in.To, err)
	}
	return res
}

// panelState is every row a move could touch, to compare before and after.
func (p seatPanel) panelState(t *testing.T) []any {
	t.Helper()
	var (
		admins   []model.Admin
		clients  []model.Client
		accounts []model.Account
		groups   []model.ClientGroup
		links    []model.AdminInterface
		caps     []model.CapacityAccount
		entries  []model.CapacityEntry
	)
	for _, into := range []any{&admins, &clients, &accounts, &caps, &entries} {
		if err := p.db.Order("id").Find(into).Error; err != nil {
			t.Fatal(err)
		}
	}
	p.db.Order("client_id, name").Find(&groups)
	p.db.Order("admin_id, interface_id").Find(&links)
	return []any{admins, clients, accounts, groups, links, caps, entries}
}

// Between admins and back to the owner: the customers go with the reseller
// untouched but for the admin above them, the seats go back to one admin and
// come from the other, and each admin sees only the tree they have now.
func TestAResellerMovesWithTheirCustomers(t *testing.T) {
	p := newSeatPanel(t)
	a := p.operator(t, "adma", model.RoleAdmin, model.CapacityOpen, 20, nil)
	b := p.operator(t, "admb", model.RoleAdmin, model.CapacityOpen, 20, nil)
	r := p.operator(t, "reza", model.RoleReseller, "", 8, a)
	c1, c2 := p.make(t, asReseller(r, 1), "one", 2), p.make(t, asReseller(r, 1), "two", 1)
	mine := p.make(t, asAdminOf(a), "admins", 1)

	before := map[uint]model.Client{c1.ID: p.owned(t, c1.ID), c2.ID: p.owned(t, c2.ID)}
	var files []model.Account
	p.db.Order("id").Find(&files)

	for _, to := range []uint{b.ID, 0, a.ID} {
		res := p.move(t, r, operators.MoveInput{To: to})
		if res.Customers != 2 {
			t.Fatalf("to %d: %d customers moved", to, res.Customers)
		}
		if got := p.row(t, r.ID).ParentAdminID; got != to {
			t.Fatalf("the reseller is under %d, want %d", got, to)
		}
		for id, was := range before {
			was.AdminID = to
			if now := p.owned(t, id); !reflect.DeepEqual(now, was) {
				t.Fatalf("a customer changed by the move:\n was %+v\n now %+v", was, now)
			}
		}
		if c := p.owned(t, mine.ID); c.OwnerID != a.ID || c.AdminID != a.ID {
			t.Fatal("the old admin's own customer moved too")
		}
		for _, ad := range []*model.Admin{a, b} {
			want := int64(0)
			if ad.ID == to {
				want = 8
			}
			if got := p.acc(t, ad).Handed; got != want {
				t.Fatalf("to %d: %s has handed down %d, want %d", to, ad.Username, got, want)
			}
			ids, err := p.admins.ResellerIDs(context.Background(), ad.ID)
			if err != nil || (len(ids) == 1) != (ad.ID == to) {
				t.Fatalf("%s's resellers: %v %v", ad.Username, ids, err)
			}
		}
		if got := p.acc(t, r); got.Granted != 8 || got.Used != 3 {
			t.Fatalf("the reseller's own users changed: %+v", got)
		}
		p.balanced(t)
	}
	var after []model.Account
	p.db.Order("id").Find(&after)
	if !reflect.DeepEqual(files, after) {
		t.Fatal("a move changed the customers' files")
	}
	// A reseller moved can still be deleted, and gives everything back.
	if err := p.admins.Delete(context.Background(), r.ID, operators.DeleteKeepClients, p.clients); err != nil {
		t.Fatal(err)
	}
	if got := p.acc(t, a).Handed; got != 0 {
		t.Fatalf("after the reseller is deleted their admin still has %d handed", got)
	}
	p.balanced(t)
}

// Everything that refuses a move leaves every row as it was, and so does a
// preview, which still says what it would do.
func TestARefusedOrPreviewedMoveChangesNothing(t *testing.T) {
	p := newSeatPanel(t)
	ctx := context.Background()
	a := p.operator(t, "adma", model.RoleAdmin, model.CapacityOpen, 20, nil)
	b := p.operator(t, "admb", model.RoleAdmin, model.CapacityOpen, 20, nil)
	small := p.operator(t, "small", model.RoleAdmin, model.CapacityOpen, 5, nil)
	off := p.operator(t, "off", model.RoleAdmin, model.CapacityOpen, 20, nil)
	nearly := p.operator(t, "nearly", model.RoleAdmin, model.CapacityOpen, 20, nil)
	r := p.operator(t, "reza", model.RoleReseller, "", 8, a)
	free := p.operator(t, "free", model.RoleReseller, model.CapacityOpen, 0, nil)
	p.make(t, asReseller(r, 1), "one", 2)
	p.db.Model(&model.Admin{}).Where("id = ?", off.ID).Update("enabled", false)
	p.db.Model(&model.Admin{}).Where("id = ?", nearly.ID).Updates(map[string]any{"quota_bytes": 1000, "used_bytes": 600})
	p.db.Model(&model.Admin{}).Where("id = ?", r.ID).Update("used_bytes", 400)

	was := p.panelState(t)
	for what, c := range map[string]struct {
		ctx context.Context
		id  uint
		in  operators.MoveInput
	}{
		"to an admin without the users free":    {ctx, r.ID, operators.MoveInput{To: small.ID}},
		"to a paused admin":                     {ctx, r.ID, operators.MoveInput{To: off.ID}},
		"carrying past what the admin has left": {ctx, r.ID, operators.MoveInput{To: nearly.ID, CarryUsage: true}},
		"to where they are":                     {ctx, r.ID, operators.MoveInput{To: a.ID}},
		"under a reseller":                      {ctx, r.ID, operators.MoveInput{To: free.ID}},
		"under themselves":                      {ctx, r.ID, operators.MoveInput{To: r.ID}},
		"to nobody":                             {ctx, r.ID, operators.MoveInput{To: 999}},
		"an admin":                              {ctx, a.ID, operators.MoveInput{To: b.ID}},
		"one with no ceiling to one with":       {ctx, free.ID, operators.MoveInput{To: b.ID}},
		"by the admin they are under":           {asAdminOf(a, r), r.ID, operators.MoveInput{To: b.ID}},
		"by an admin taking another's":          {asAdminOf(b), r.ID, operators.MoveInput{To: b.ID}},
		"a reseller moving themselves":          {operators.WithCaller(asReseller(r, 1), r), r.ID, operators.MoveInput{To: b.ID}},
	} {
		if _, err := p.admins.Move(c.ctx, c.id, c.in); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v, want a refusal", what, err)
		}
		if !reflect.DeepEqual(was, p.panelState(t)) {
			t.Fatalf("%s: refused, and something changed", what)
		}
	}
	if _, err := p.admins.Move(ctx, 999, operators.MoveInput{To: b.ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a reseller who is not there: %v", err)
	}
	res := p.move(t, r, operators.MoveInput{To: b.ID, CarryUsage: true, DryRun: true})
	if res.Customers != 1 || res.UnitsTaken != 8 || res.UnitsReturned != 8 || res.CarriedBytes != 400 {
		t.Fatalf("the preview says %+v", res)
	}
	if !reflect.DeepEqual(was, p.panelState(t)) {
		t.Fatal("a preview changed something")
	}
}

// Consumable: a spent unit never comes back, so the old admin gets only what
// the reseller had not spent, and the new one hands down the whole figure.
func TestMovingAConsumableResellerReturnsOnlyTheUnspent(t *testing.T) {
	p := newSeatPanel(t)
	a := p.operator(t, "adma", model.RoleAdmin, model.CapacityConsumable, 20, nil)
	b := p.operator(t, "admb", model.RoleAdmin, model.CapacityConsumable, 20, nil)
	r := p.operator(t, "reza", model.RoleReseller, "", 8, a)
	p.make(t, asReseller(r, 1), "one", 3)
	res := p.move(t, r, operators.MoveInput{To: b.ID})
	if res.UnitsReturned != 5 || res.UnitsTaken != 8 || p.acc(t, a).Handed != 3 || p.acc(t, b).Handed != 8 {
		t.Fatalf("%+v; old handed %d, new handed %d", res, p.acc(t, a).Handed, p.acc(t, b).Handed)
	}
	if got := p.acc(t, r); got.Granted != 8 || got.Used != 3 {
		t.Fatalf("the reseller's own: %+v", got)
	}
	p.balanced(t)
}

// A reseller is counted as their admin is: moved under one counted the other
// way, they are switched, and the customers they serve hold seats or none.
func TestAMovedResellerIsCountedAsTheirNewAdminIs(t *testing.T) {
	p := newSeatPanel(t)
	open := p.operator(t, "open", model.RoleAdmin, model.CapacityOpen, 20, nil)
	spend := p.operator(t, "spend", model.RoleAdmin, model.CapacityConsumable, 20, nil)
	r := p.operator(t, "reza", model.RoleReseller, model.CapacityOpen, 8, nil)
	p.make(t, asReseller(r, 1), "one", 3)
	for _, c := range []struct {
		to   *model.Admin
		used int64
	}{{spend, 0}, {open, 3}} {
		res := p.move(t, r, operators.MoveInput{To: c.to.ID})
		mode := p.acc(t, c.to).Mode
		if got := p.acc(t, r); got.Mode != mode || got.Used != c.used || res.UserMode != mode {
			t.Fatalf("under %s: %+v, said %q", c.to.Username, got, res.UserMode)
		}
		p.balanced(t)
	}
}

// An admin given a ceiling after they already had a reseller has nothing
// recorded as handed down; losing that reseller is not refused for it.
func TestMovingFromAnAdminWhoNeverHandedTheUsersDown(t *testing.T) {
	p := newSeatPanel(t)
	a := p.operator(t, "adma", model.RoleAdmin, model.CapacityOpen, 0, nil)
	b := p.operator(t, "admb", model.RoleAdmin, model.CapacityOpen, 20, nil)
	r := p.operator(t, "reza", model.RoleReseller, model.CapacityOpen, 8, a)
	n := 10
	if _, err := p.admins.Update(context.Background(), a.ID, operators.AdminInput{ClientLimit: &n}); err != nil {
		t.Fatal(err)
	}
	if res := p.move(t, r, operators.MoveInput{To: b.ID}); res.UnitsReturned != 0 || res.UnitsTaken != 8 {
		t.Fatalf("%+v", res)
	}
	p.balanced(t)
}

// Past traffic is counted to the new admin only when asked, once, and never
// taken off the old one.
func TestMovingAResellersPastTraffic(t *testing.T) {
	p := newSeatPanel(t)
	a := p.operator(t, "adma", model.RoleAdmin, model.CapacityOpen, 20, nil)
	b := p.operator(t, "admb", model.RoleAdmin, model.CapacityOpen, 20, nil)
	r := p.operator(t, "reza", model.RoleReseller, "", 5, a)
	for id, n := range map[uint]int{a.ID: 900, b.ID: 100, r.ID: 700} {
		p.db.Model(&model.Admin{}).Where("id = ?", id).Update("used_bytes", n)
	}
	p.move(t, r, operators.MoveInput{To: b.ID})
	if p.usedBytes(t, b) != 100 {
		t.Fatal("past traffic counted without being asked for")
	}
	p.move(t, r, operators.MoveInput{To: 0})
	p.move(t, r, operators.MoveInput{To: b.ID, CarryUsage: true})
	if p.usedBytes(t, a) != 900 || p.usedBytes(t, b) != 800 || p.usedBytes(t, r) != 700 {
		t.Fatalf("used: old %d, new %d, reseller %d", p.usedBytes(t, a), p.usedBytes(t, b), p.usedBytes(t, r))
	}
}

// Servers and traffic the new admin could not have given stay the
// reseller's, and the new admin can still save the reseller's form, which
// sends them back; what the reseller does not have is refused as ever.
func TestTheNewAdminCanEditAResellerHoldingMoreThanTheyHave(t *testing.T) {
	p := newSeatPanel(t)
	ctx := context.Background()
	b := p.operator(t, "admb", model.RoleAdmin, model.CapacityOpen, 20, nil) // server 1
	r := p.operator(t, "reza", model.RoleReseller, model.CapacityOpen, 5, nil)
	bq, rq := uint64(100), uint64(500)
	if _, err := p.admins.Update(ctx, b.ID, operators.AdminInput{QuotaBytes: &bq}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.admins.Update(ctx, r.ID, operators.AdminInput{QuotaBytes: &rq, InterfaceIDs: []uint{2}}); err != nil {
		t.Fatal(err)
	}
	if res := p.move(t, r, operators.MoveInput{To: b.ID}); res.ServersOutside != 1 {
		t.Fatalf("servers the admin has not: %d", res.ServersOutside)
	}
	now := p.row(t, b.ID)
	as := asAdminOf(&now, r)
	note := "edited"
	got, err := p.admins.Update(as, r.ID, operators.AdminInput{Note: &note, QuotaBytes: &rq, InterfaceIDs: []uint{1, 2}})
	if err != nil {
		t.Fatalf("the new admin saving the reseller's form: %v", err)
	}
	if len(got.InterfaceIDs) != 2 {
		t.Fatalf("servers %v", got.InterfaceIDs)
	}
	more := rq + 1
	if _, err := p.admins.Update(as, r.ID, operators.AdminInput{QuotaBytes: &more}); err == nil {
		t.Fatal("an admin raised a quota past their own")
	}
	if _, err := p.admins.Update(ctx, r.ID, operators.AdminInput{InterfaceIDs: []uint{1}}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.admins.Update(as, r.ID, operators.AdminInput{InterfaceIDs: []uint{2}}); err == nil {
		t.Fatal("an admin handed down a server neither has")
	}
}

// A request that began before the move carries the admin the reseller was
// under then; what it makes is still recorded under the one they have now.
func TestACustomerMadeDuringAMoveIsUnderTheNewAdmin(t *testing.T) {
	p := newSeatPanel(t)
	a := p.operator(t, "adma", model.RoleAdmin, model.CapacityOpen, 20, nil)
	b := p.operator(t, "admb", model.RoleAdmin, model.CapacityOpen, 20, nil)
	r := p.operator(t, "reza", model.RoleReseller, "", 5, a)
	old := asReseller(r, 1) // read before the move
	p.move(t, r, operators.MoveInput{To: b.ID})
	c := p.make(t, old, "late", 1)
	if got := p.owned(t, c.ID); got.OwnerID != r.ID || got.AdminID != b.ID {
		t.Fatalf("owner %d admin %d, want %d %d", got.OwnerID, got.AdminID, r.ID, b.ID)
	}
	p.balanced(t)
}

// Customers being made and the reseller being moved to and fro at once: every
// customer ends under the reseller's admin and no seat is lost.
func TestMovingWhileCustomersAreMade(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) {
		// The panel's own settings (internal/database): a file, writers
		// queued, several connections.
		db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "move.db")+
			"?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(15000)&_txlock=immediate"),
			&gorm.Config{Logger: gormlogger.Discard})
		if err != nil {
			t.Fatal(err)
		}
		sqlDB, err := db.DB()
		if err != nil {
			t.Fatal(err)
		}
		sqlDB.SetMaxOpenConns(8)
		t.Cleanup(func() { sqlDB.Close() })
		if err := db.AutoMigrate(model.AllModels()...); err != nil {
			t.Fatal(err)
		}
		if err := scope.Register(db); err != nil {
			t.Fatal(err)
		}
		moveWhileMaking(t, db)
	})
	t.Run("postgres", func(t *testing.T) { moveWhileMaking(t, openPGSchema(t, "move")) })
}

func moveWhileMaking(t *testing.T, db *gorm.DB) {
	db, clients, admins := resellerDBOn(t, db)
	p := seatPanel{db, clients, admins}
	a := p.operator(t, "adma", model.RoleAdmin, model.CapacityOpen, 100, nil)
	b := p.operator(t, "admb", model.RoleAdmin, model.CapacityOpen, 100, nil)
	r := p.operator(t, "reza", model.RoleReseller, "", 60, a)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 6; i++ {
				now, err := p.admins.Get(context.Background(), r.ID)
				if err != nil {
					t.Error(err)
					return
				}
				at := time.Now().UTC().Add(48 * time.Hour)
				if _, err := p.clients.Create(asReseller(now, 1), CreateInput{Name: string(rune('a'+w)) + string(rune('a'+i)),
					InterfaceIDs: []uint{1}, DeviceLimit: 1, ExpiresAt: &at}); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	for i := 0; i < 9; i++ {
		p.move(t, r, operators.MoveInput{To: []uint{b.ID, a.ID}[i%2]})
	}
	wg.Wait()
	var stray int64
	p.db.Model(&model.Client{}).Where("owner_id = ? AND admin_id <> ?", r.ID, b.ID).Count(&stray)
	if stray != 0 || p.acc(t, r).Used != 24 || p.acc(t, a).Handed != 0 || p.acc(t, b).Handed != 60 {
		t.Fatalf("stray %d, used %d, handed %d and %d", stray, p.acc(t, r).Used, p.acc(t, a).Handed, p.acc(t, b).Handed)
	}
	if bad, err := capacity.Balanced(p.db); err != nil || len(bad) > 0 {
		t.Fatalf("ledger: %v %v", bad, err)
	}
}
