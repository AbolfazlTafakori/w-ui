package model

import (
	"testing"
	"time"
)

// An inbound is over its cap only once it has a cap and has reached it; an
// uncapped inbound (the default) never is.
func TestInterfaceOverCap(t *testing.T) {
	for name, c := range map[string]struct {
		limit, used uint64
		want        bool
	}{
		"uncapped, used nothing": {0, 0, false},
		"uncapped, used plenty":  {0, 100, false},
		"under the cap":          {100, 99, false},
		"at the cap":             {100, 100, true},
		"over the cap":           {100, 150, true},
	} {
		i := Interface{DataLimitBytes: c.limit, UsedBytes: c.used}
		if got := i.OverCap(); got != c.want {
			t.Errorf("%s: OverCap()=%v, want %v", name, got, c.want)
		}
	}
}

// An inbound expires once its expiry is at or before now; a nil expiry never
// does.
func TestInterfaceExpired(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Second)
	future := now.Add(time.Second)
	for name, c := range map[string]struct {
		at   *time.Time
		want bool
	}{
		"never":          {nil, false},
		"a second ago":   {&past, true},
		"right now":      {&now, true},
		"a second to go": {&future, false},
	} {
		i := Interface{ExpiresAt: c.at}
		if got := i.InboundExpired(now); got != c.want {
			t.Errorf("%s: InboundExpired()=%v, want %v", name, got, c.want)
		}
	}
}

// Valid accepts the empty string (the default, "never") and the known cycles,
// and refuses anything else, so the service can reject a bad value before it
// reaches the database.
func TestResetCycleValid(t *testing.T) {
	for _, c := range []ResetCycle{"", ResetNone, ResetHourly, ResetDaily, ResetWeekly, ResetMonthly} {
		if !c.Valid() {
			t.Errorf("%q should be a valid reset cycle", c)
		}
	}
	for _, c := range []ResetCycle{"yearly", "Monthly", "none ", "hour"} {
		if ResetCycle(c).Valid() {
			t.Errorf("%q should not be a valid reset cycle", c)
		}
	}
}
