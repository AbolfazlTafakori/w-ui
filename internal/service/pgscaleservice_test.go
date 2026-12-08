package service

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/abolfazl/w-ui/internal/config"
	"github.com/abolfazl/w-ui/internal/database"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/ipam"
	"github.com/abolfazl/w-ui/internal/scope"
)

// openPGSchema opens WUI_TEST_PG_DSN inside a fresh, isolated schema so the test
// neither sees nor leaves other data, and migrates it. The DSN must be URL form
// (postgres://...), matching the reconciler tests.
func openPGSchema(t *testing.T, name string) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("WUI_TEST_PG_DSN")
	if dsn == "" {
		t.Skip("WUI_TEST_PG_DSN not set")
	}
	schemaName := fmt.Sprintf("svc_%s_%d", name, time.Now().UnixNano())
	admin, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if err := admin.Exec("CREATE SCHEMA " + schemaName).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec("DROP SCHEMA " + schemaName + " CASCADE") })
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	db, err := gorm.Open(postgres.Open(dsn+sep+"search_path="+schemaName), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(model.AllModels()...); err != nil {
		t.Fatal(err)
	}
	if err := scope.Register(db); err != nil {
		t.Fatal(err)
	}
	return db
}

// TestServiceAtHighUserCountOnPostgres drives the real client service against a
// real Postgres at a high customer count -- the layer the rest of the suite
// only exercises on SQLite -- and then takes and restores a backup of it. It
// shakes out Postgres-specific service bugs that scale with the customer count:
// paginated listing, the overview aggregates, and the dump/restore round-trip.
//
//	WUI_TEST_PG_DSN='postgres://wui:wui@127.0.0.1:5434/wui?sslmode=disable' WUI_SVC_SCALE=20000 \
//	  go test ./internal/service/ -run TestServiceAtHighUserCountOnPostgres -v -timeout 40m
func TestServiceAtHighUserCountOnPostgres(t *testing.T) {
	if testing.Short() {
		t.Skip("builds tens of thousands of customers; skipped under -short (the race run)")
	}
	db := openPGSchema(t, "scale")

	n := 20000
	if v := os.Getenv("WUI_SVC_SCALE"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			n = parsed
		}
	}

	iface := model.Interface{Name: "wg0", Protocol: model.ProtocolWireGuard, ListenPort: 51820, Subnet: "10.64.0.0/12", EndpointHost: "vpn.example.com", Enabled: true}
	if err := db.Create(&iface).Error; err != nil {
		t.Fatal(err)
	}
	owner := model.Admin{Username: "scaleowner", PasswordHash: "x", Role: model.RoleReseller, Enabled: true, ClientLimit: 10_000_000}
	if err := db.Create(&owner).Error; err != nil {
		t.Fatal(err)
	}
	pools := ipam.NewPools()
	if _, err := pools.Add(iface.ID, iface.Subnet); err != nil {
		t.Fatal(err)
	}
	svc := NewClients(db, pools, quietLog())
	ctx := WithScope(context.Background(), Scope{AdminID: owner.ID, Owners: []uint{owner.ID}, Restricted: true,
		Interfaces: map[uint]bool{iface.ID: true}, ClientLimit: owner.ClientLimit})

	t.Logf("creating %d customers on Postgres...", n)
	start := time.Now()
	for i := 0; i < n; i++ {
		if _, err := svc.Create(ctx, CreateInput{Name: fmt.Sprintf("c%07d", i), InterfaceIDs: []uint{iface.ID}, DeviceLimit: 2}); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}
	t.Logf("created %d customers in %s (%.0f/s)", n, time.Since(start).Round(time.Millisecond), float64(n)/time.Since(start).Seconds())

	// Every customer is listable through all pages, and the page total agrees
	// with the count. This walks the paginated query the panel runs.
	var clientsCount, accountsCount int64
	db.Model(&model.Client{}).Count(&clientsCount)
	db.Model(&model.Account{}).Count(&accountsCount)
	if clientsCount != int64(n) {
		t.Fatalf("clients row count = %d, want %d", clientsCount, n)
	}
	t.Logf("rows: clients=%d accounts=%d", clientsCount, accountsCount)

	seen := 0
	for page := 1; ; page++ {
		p, err := svc.List(ctx, ListFilter{Page: page, PerPage: 200})
		if err != nil {
			t.Fatalf("list page %d: %v", page, err)
		}
		if page == 1 && p.Total != int64(n) {
			t.Fatalf("list total = %d, want %d", p.Total, n)
		}
		if len(p.Items) == 0 {
			break
		}
		seen += len(p.Items)
	}
	if seen != n {
		t.Fatalf("walked %d customers across pages, want %d", seen, n)
	}
	t.Logf("paginated listing walked all %d customers", seen)

	// A filtered page (by protocol) runs its IN query on Postgres.
	fp, err := svc.List(ctx, ListFilter{Page: 1, PerPage: 50, Protocols: []model.Protocol{model.ProtocolWireGuard}})
	if err != nil {
		t.Fatalf("filtered list: %v", err)
	}
	if fp.Total != int64(n) {
		t.Fatalf("filtered total = %d, want %d", fp.Total, n)
	}

	// The overview aggregates (SUM over every customer) run on Postgres.
	ov, err := svc.Overview(ctx)
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	t.Logf("overview totalUsed=%d totalQuota=%d", ov.TotalUsed, ov.TotalQuota)

	// Back the whole thing up and restore it into a second Postgres schema,
	// exactly -- the restore path at a high row count on Postgres. Backup and
	// restore are system operations: they run on an unscoped context, as the
	// panel does (cmd/wui backup/restore use context.Background()), not under a
	// restricted operator's scope.
	sysCtx := context.Background()
	var buf bytes.Buffer
	sum, err := database.WriteDump(sysCtx, db, config.DriverPostgres, "9.9.9", &buf)
	if err != nil {
		t.Fatalf("dump: %v", err)
	}
	t.Logf("dump: %d tables, %d rows, %d bytes", len(sum.Tables), sum.Rows, buf.Len())

	dst := openPGSchema(t, "restore")
	lsum, err := database.LoadDump(sysCtx, dst, config.DriverPostgres, &buf, quietLog())
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	var rc, ac int64
	dst.Model(&model.Client{}).Count(&rc)
	dst.Model(&model.Account{}).Count(&ac)
	if rc != int64(n) || ac != accountsCount {
		t.Fatalf("restored clients=%d accounts=%d, want %d/%d", rc, ac, n, accountsCount)
	}
	// The per-table row counts and SHA-256s the dump carries must match on both
	// sides -- a byte-exact restore at this row count on Postgres.
	loaded := map[string]database.DumpTable{}
	for _, l := range lsum.Tables {
		loaded[l.Name] = l
	}
	for _, d := range sum.Tables {
		l, ok := loaded[d.Name]
		if !ok {
			t.Errorf("table %s missing from restore summary", d.Name)
			continue
		}
		if l.Rows != d.Rows || l.SHA256 != d.SHA256 {
			t.Errorf("table %s differs after restore: rows %d/%d sha %s/%s", d.Name, d.Rows, l.Rows, d.SHA256, l.SHA256)
		}
	}
	t.Logf("restored and verified %d customers / %d devices on Postgres", rc, ac)
}
