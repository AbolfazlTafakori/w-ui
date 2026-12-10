package reconciler

import (
	"context"
	"testing"
	"time"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// The boundaries a plan renews on: counted from its anchor, one period at a
// time, so a renewal noticed late -- or after the panel was down for weeks --
// keeps the plan's own day rather than drifting.
// An hourly plan whose anchor is years back is resolved by one division, not by
// stepping once per elapsed hour. This checks the fast path lands on exactly the
// boundary the stepped loop would have, and within the last hour before now.
func TestHourlyRenewalWithAnOldAnchorMatchesStepping(t *testing.T) {
	anchor := time.Date(2020, 1, 1, 0, 30, 0, 0, time.UTC)
	now := time.Date(2026, 12, 10, 9, 45, 0, 0, time.UTC)

	got, due := dueRenewal(model.ResetHourly, anchor, now)
	if !due {
		t.Fatal("an hourly plan years past its anchor should be due")
	}
	ref := anchor.Add(time.Hour)
	for !ref.Add(time.Hour).After(now) {
		ref = ref.Add(time.Hour)
	}
	if !got.Equal(ref) {
		t.Errorf("hourly boundary = %s, want %s (the stepped result)", got, ref)
	}
	if d := now.Sub(got); d < 0 || d >= time.Hour {
		t.Errorf("boundary %s is not within the hour before %s", got, now)
	}
}

func TestRenewalsFallOnThePlansOwnBoundaries(t *testing.T) {
	jan31 := time.Date(2026, 1, 31, 10, 0, 0, 0, time.UTC)
	day := time.Date(2026, 5, 10, 8, 0, 0, 0, time.UTC)
	for name, c := range map[string]struct {
		cycle  model.ResetCycle
		anchor time.Time
		now    time.Time
		want   time.Time
		due    bool
	}{
		"hourly, not an hour yet":  {model.ResetHourly, day, day.Add(59 * time.Minute), time.Time{}, false},
		"hourly, an hour":          {model.ResetHourly, day, day.Add(time.Hour), day.Add(time.Hour), true},
		"hourly, three hours late": {model.ResetHourly, day, day.Add(3*time.Hour + 20*time.Minute), day.Add(3 * time.Hour), true},
		"daily, not a day yet":     {model.ResetDaily, day, day.Add(23 * time.Hour), time.Time{}, false},
		"daily, a day":             {model.ResetDaily, day, day.Add(24 * time.Hour), day.Add(24 * time.Hour), true},
		"daily, three days late":   {model.ResetDaily, day, day.Add(75 * time.Hour), day.Add(72 * time.Hour), true},
		"weekly, six days":         {model.ResetWeekly, day, day.AddDate(0, 0, 6), time.Time{}, false},
		"weekly, nine days":        {model.ResetWeekly, day, day.AddDate(0, 0, 9), day.AddDate(0, 0, 7), true},
		"monthly, a month":         {model.ResetMonthly, day, day.AddDate(0, 1, 0), day.AddDate(0, 1, 0), true},
		"monthly, the day before":  {model.ResetMonthly, day, day.AddDate(0, 1, -1), time.Time{}, false},
		"monthly, after a long outage": {model.ResetMonthly, day, day.AddDate(0, 3, 5),
			day.AddDate(0, 3, 0), true},
		"monthly from the 31st": {model.ResetMonthly, jan31, time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC),
			jan31.AddDate(0, 1, 0), true},
		"never renews": {model.ResetNone, day, day.AddDate(1, 0, 0), time.Time{}, false},
	} {
		got, due := dueRenewal(c.cycle, c.anchor, c.now)
		if due != c.due || !got.Equal(c.want) {
			t.Errorf("%s: due=%v at %s, want due=%v at %s", name, due, got, c.due, c.want)
		}
	}
}

// A plan that renews gets its traffic back when its period comes round: used
// goes to zero and one cut off for running out is back on. Its allowance, its
// date and its switch are its own and stay. A plan whose period has not come,
// one that does not renew, one switched off and one still waiting for its
// first connection are each left as they are -- the switched-off one still
// renews, since what it used is the period's, but stays off.
func TestPlansRenewWhenTheirPeriodComes(t *testing.T) {
	db := newTestDB(t)
	r := &Reconciler{db: db, log: quietLog()}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	monthAgo := now.AddDate(0, -1, 0).Add(-time.Hour)
	hourAgo := now.Add(-time.Hour)
	ends := now.AddDate(0, 2, 0)

	mk := func(c model.Client) model.Client {
		t.Helper()
		if err := db.Create(&c).Error; err != nil {
			t.Fatal(err)
		}
		// CreatedAt is set by the database; the test's clock is not "now".
		if err := db.Model(&model.Client{}).Where("id = ?", c.ID).Update("created_at", c.CreatedAt).Error; err != nil {
			t.Fatal(err)
		}
		return c
	}
	out := mk(model.Client{Name: "out", Status: model.StatusExhausted, ResetCycle: model.ResetMonthly,
		QuotaBytes: 50 << 30, UsedBytes: 50 << 30, UpBytes: 10 << 30, DownBytes: 40 << 30, ExpiresAt: &ends, CreatedAt: monthAgo})
	running := mk(model.Client{Name: "running", Status: model.StatusActive, ResetCycle: model.ResetMonthly,
		QuotaBytes: 50 << 30, UsedBytes: 20 << 30, CreatedAt: monthAgo})
	notYet := mk(model.Client{Name: "not-yet", Status: model.StatusActive, ResetCycle: model.ResetMonthly,
		QuotaBytes: 50 << 30, UsedBytes: 20 << 30, CreatedAt: hourAgo})
	never := mk(model.Client{Name: "never", Status: model.StatusExhausted, ResetCycle: model.ResetNone,
		QuotaBytes: 50 << 30, UsedBytes: 50 << 30, CreatedAt: monthAgo})
	off := mk(model.Client{Name: "off", Status: model.StatusDisabled, ResetCycle: model.ResetMonthly,
		QuotaBytes: 50 << 30, UsedBytes: 30 << 30, CreatedAt: monthAgo})
	waiting := mk(model.Client{Name: "waiting", Status: model.StatusActive, ResetCycle: model.ResetDaily,
		StartOnFirstUse: true, DurationDays: 30, CreatedAt: monthAgo})

	n, err := r.renew(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("renewed %d plans, want 3: out, running and off", n)
	}

	get := func(c model.Client) model.Client {
		t.Helper()
		var got model.Client
		if err := db.First(&got, c.ID).Error; err != nil {
			t.Fatal(err)
		}
		return got
	}
	if g := get(out); g.UsedBytes != 0 || g.UpBytes != 0 || g.DownBytes != 0 || g.Status != model.StatusActive ||
		g.QuotaBytes != 50<<30 || g.ExpiresAt == nil || !g.ExpiresAt.Equal(ends) {
		t.Errorf("the plan that ran out: %+v", g)
	}
	if g := get(out); g.LastResetAt == nil || !g.LastResetAt.Equal(monthAgo.AddDate(0, 1, 0)) {
		t.Errorf("renewed at %v, want the boundary %s, not the moment it was noticed", g.LastResetAt, monthAgo.AddDate(0, 1, 0))
	}
	if g := get(running); g.UsedBytes != 0 || g.Status != model.StatusActive {
		t.Errorf("the running plan: used=%d status=%s", g.UsedBytes, g.Status)
	}
	if g := get(notYet); g.UsedBytes != 20<<30 || g.LastResetAt != nil {
		t.Errorf("a plan an hour into its month was renewed: %+v", g)
	}
	if g := get(never); g.UsedBytes != 50<<30 || g.Status != model.StatusExhausted {
		t.Errorf("a plan that does not renew was: %+v", g)
	}
	if g := get(off); g.UsedBytes != 0 || g.Status != model.StatusDisabled {
		t.Errorf("a switched-off plan: used=%d status=%s, want renewed and still off", g.UsedBytes, g.Status)
	}
	if g := get(waiting); g.LastResetAt != nil {
		t.Errorf("a plan waiting for its first connection was renewed: %+v", g)
	}

	// Asked again at once, nothing more is due.
	if n, err := r.renew(context.Background(), now); err != nil || n != 0 {
		t.Errorf("a second look renewed %d (%v), want none", n, err)
	}
	// A reset made by hand after the boundary is not undone by it.
	manual := now.Add(-10 * time.Minute)
	if err := db.Model(&model.Client{}).Where("id = ?", running.ID).
		Updates(map[string]any{"used_bytes": 5 << 30, "last_reset_at": manual}).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := r.renew(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if g := get(running); g.UsedBytes != 5<<30 {
		t.Errorf("a renewal undid a reset made by hand: used=%d", g.UsedBytes)
	}
}

// An inbound whose cycle comes round gets its running total back to zero and, a
// capped one, is served again; each device's own figures go with it unless the
// inbound keeps them. One whose period has not come and one that does not reset
// are left alone, and a second look finds nothing more due.
func TestInterfacesResetWhenTheirCycleComes(t *testing.T) {
	db := newTestDB(t)
	r := &Reconciler{db: db, log: quietLog()}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	monthAgo := now.AddDate(0, -1, 0).Add(-time.Hour)
	hourAgo := now.Add(-time.Hour)

	mk := func(i model.Interface) model.Interface {
		t.Helper()
		if err := db.Create(&i).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&model.Interface{}).Where("id = ?", i.ID).Update("created_at", i.CreatedAt).Error; err != nil {
			t.Fatal(err)
		}
		return i
	}
	// A device on an inbound, so a reset's effect on device figures shows.
	dev := func(ifaceID uint, up, down uint64) uint {
		t.Helper()
		a := model.Account{InterfaceID: ifaceID, NodeID: 1, DeviceName: "d", IP: "10.0.0.2", UpBytes: up, DownBytes: down}
		if err := db.Create(&a).Error; err != nil {
			t.Fatal(err)
		}
		return a.ID
	}

	due := mk(model.Interface{Name: "due", Protocol: model.ProtocolXrayNative, ListenPort: 443, NodeID: 1,
		DataLimitBytes: 50 << 30, UsedBytes: 50 << 30, ResetCycle: model.ResetMonthly, CreatedAt: monthAgo})
	dueDev := dev(due.ID, 10<<30, 40<<30)
	keep := mk(model.Interface{Name: "keep", Protocol: model.ProtocolXrayNative, ListenPort: 444, NodeID: 1,
		DataLimitBytes: 50 << 30, UsedBytes: 50 << 30, ResetCycle: model.ResetMonthly, PreserveClientTraffic: true, CreatedAt: monthAgo})
	keepDev := dev(keep.ID, 10<<30, 40<<30)
	notYet := mk(model.Interface{Name: "not-yet", Protocol: model.ProtocolXrayNative, ListenPort: 445, NodeID: 1,
		DataLimitBytes: 50 << 30, UsedBytes: 20 << 30, ResetCycle: model.ResetMonthly, CreatedAt: hourAgo})
	never := mk(model.Interface{Name: "never", Protocol: model.ProtocolXrayNative, ListenPort: 446, NodeID: 1,
		DataLimitBytes: 50 << 30, UsedBytes: 50 << 30, ResetCycle: model.ResetNone, CreatedAt: monthAgo})

	if err := r.renewInterfaces(context.Background(), now); err != nil {
		t.Fatal(err)
	}

	get := func(i model.Interface) model.Interface {
		t.Helper()
		var got model.Interface
		if err := db.First(&got, i.ID).Error; err != nil {
			t.Fatal(err)
		}
		return got
	}
	acct := func(id uint) model.Account {
		t.Helper()
		var a model.Account
		if err := db.First(&a, id).Error; err != nil {
			t.Fatal(err)
		}
		return a
	}
	if g := get(due); g.UsedBytes != 0 || g.LastResetAt == nil || !g.LastResetAt.Equal(monthAgo.AddDate(0, 1, 0)) {
		t.Errorf("the inbound that was due: used=%d reset=%v, want 0 at the boundary", g.UsedBytes, g.LastResetAt)
	}
	if a := acct(dueDev); a.UpBytes != 0 || a.DownBytes != 0 {
		t.Errorf("a device's figures were not reset with its inbound: up=%d down=%d", a.UpBytes, a.DownBytes)
	}
	if g := get(keep); g.UsedBytes != 0 {
		t.Errorf("the keep-usage inbound did not reset its own total: used=%d", g.UsedBytes)
	}
	if a := acct(keepDev); a.UpBytes != 10<<30 || a.DownBytes != 40<<30 {
		t.Errorf("a kept device's figures were reset: up=%d down=%d", a.UpBytes, a.DownBytes)
	}
	if g := get(notYet); g.UsedBytes != 20<<30 || g.LastResetAt != nil {
		t.Errorf("an inbound an hour into its month was reset: %+v", g)
	}
	if g := get(never); g.UsedBytes != 50<<30 {
		t.Errorf("an inbound that does not reset was: used=%d", g.UsedBytes)
	}

	// A second look at once finds nothing more due.
	if err := r.renewInterfaces(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	// A reset made by hand after the boundary is not undone by it.
	manual := now.Add(-10 * time.Minute)
	if err := db.Model(&model.Interface{}).Where("id = ?", due.ID).
		Updates(map[string]any{"used_bytes": 3 << 30, "last_reset_at": manual}).Error; err != nil {
		t.Fatal(err)
	}
	if err := r.renewInterfaces(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if g := get(due); g.UsedBytes != 3<<30 {
		t.Errorf("a reset undid one made by hand: used=%d", g.UsedBytes)
	}
}
