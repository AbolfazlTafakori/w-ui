package reconciler

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/abolfazl/w-ui/internal/database"
	"github.com/abolfazl/w-ui/internal/database/model"
)

// newTestPG is a migrated, empty schema of its own in the PostgreSQL named by
// WUI_TEST_PG_DSN, dropped when the test ends. Never the public one: other
// packages' tests run on the same server at the same time and use it. It
// skips when the DSN is not set, so the suite still runs with only SQLite.
func newTestPG(t *testing.T, name string) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("WUI_TEST_PG_DSN")
	if dsn == "" {
		t.Skip("WUI_TEST_PG_DSN not set")
	}
	open := func(dsn string) *gorm.DB {
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: gormlogger.Discard})
		if err != nil {
			t.Fatalf("open postgres: %v", err)
		}
		t.Cleanup(func() {
			if sql, err := db.DB(); err == nil {
				_ = sql.Close()
			}
		})
		return db
	}
	admin := open(dsn)
	schema := fmt.Sprintf("%s_%d", name, time.Now().UnixNano())
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() { admin.Exec("DROP SCHEMA " + schema + " CASCADE") })
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	db := open(dsn + sep + "search_path=" + schema)
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// TestRecordEndpointsIncrementsHitsOnPostgres pins the fix for the ambiguous
// "hits" column (issue #16). Seeing the same address twice must upsert the row
// and raise its hit count, with the increment reading from the existing row.
//
// Before the fix the DoUpdates assignment was a bare "hits + 1", which
// PostgreSQL refuses inside ON CONFLICT ... DO UPDATE with
//
//	column reference "hits" is ambiguous (SQLSTATE 42702)
//
// because both the stored row and the proposed (EXCLUDED) row carry a "hits".
// This test fails on that error on PostgreSQL; SQLite never reproduced it, so
// the SQLite suite alone could not have caught the regression.
func TestRecordEndpointsIncrementsHitsOnPostgres(t *testing.T) {
	db := newTestPG(t, "sharing")
	ctx := context.Background()
	// Truncated to microseconds: PostgreSQL's timestamp keeps microseconds, so
	// an untruncated time.Now would not compare equal after the round-trip.
	now := time.Now().UTC().Truncate(time.Microsecond)
	seedSharing(t, db, now)

	const addr = "203.0.113.7:51820"

	// First sighting inserts the row.
	if err := recordEndpoints(ctx, db, map[uint]string{1: addr}, nil, now); err != nil {
		t.Fatalf("first record: %v", err)
	}
	// Second sighting of the same host must take the upsert branch and would
	// have tripped the ambiguous-column error before the fix.
	later := now.Add(time.Minute)
	if err := recordEndpoints(ctx, db, map[uint]string{1: addr}, nil, later); err != nil {
		t.Fatalf("second record (the upsert that issue #16 was about): %v", err)
	}

	var row model.AccountEndpoint
	if err := db.Where("account_id = ? AND addr = ?", 1, "203.0.113.7").First(&row).Error; err != nil {
		t.Fatalf("load endpoint: %v", err)
	}
	if row.Hits != 2 {
		t.Errorf("hits = %d, want 2 (the increment did not land)", row.Hits)
	}
	// FirstSeen is kept, LastSeen moves on.
	if !row.FirstSeen.Equal(now) {
		t.Errorf("first_seen = %v, want %v (it must not be refreshed)", row.FirstSeen, now)
	}
	if !row.LastSeen.Equal(later) {
		t.Errorf("last_seen = %v, want %v", row.LastSeen, later)
	}
}
