package backup

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
)

// The whole backup machinery, on Postgres, at a high customer count.
//
// The rest of the suite proves the archive format on a few thousand SQLite
// rows, and the database package proves WriteDump/LoadDump round-trip
// byte-for-byte on Postgres. Neither drives the backup layer that sits
// between them -- partWriter cutting the dump into tar entries, the seal
// encrypting as it is written, dumpChecker reading the parts back through a
// pipe, joinDumpParts stitching them, LoadDump restoring into Postgres -- at
// a scale a real panel reaches. This does, sealed, end to end:
//
//	WriteDump(pg) -> parts -> gzip -> seal   (Create)
//	           -> unseal -> gzip -> tar -> dumpChecker   (Check)
//	           -> unpack -> join -> LoadDump(pg2)   (restore)
//
// and holds every table's row count and SHA-256 identical across all three,
// so a sealed Postgres backup of fifty thousand customers restores exactly.
//
//	WUI_TEST_PG_DSN='postgres://wui:wui@127.0.0.1:55432/wui?sslmode=disable' \
//	  WUI_BACKUP_SCALE=50000 go test ./internal/backup/ \
//	  -run TestSealedPostgresArchiveRoundTripsAtScale -v -timeout 60m

func pgBackupSchema(t *testing.T, name string) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("WUI_TEST_PG_DSN")
	if dsn == "" {
		t.Skip("WUI_TEST_PG_DSN not set")
	}
	schemaName := fmt.Sprintf("bk_%s_%d", name, time.Now().UnixNano())
	admin, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if err := admin.Exec("CREATE SCHEMA " + schemaName).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		admin.Exec("DROP SCHEMA " + schemaName + " CASCADE")
		if raw, err := admin.DB(); err == nil {
			_ = raw.Close()
		}
	})
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	db, err := gorm.Open(postgres.Open(dsn+sep+"search_path="+schemaName), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if raw, err := db.DB(); err == nil {
			_ = raw.Close()
		}
	})
	return db
}

// uniqueSecret is a value planted on the last customer, looked for in the
// sealed bytes to prove the archive is never on disk in the clear.
const uniqueSecret = "SCALE-SEAL-CANARY-9f3a2c7e"

// fillPanel puts one interface, one owner and n customers with a device each
// into db -- varied, FK-consistent rows, enough bytes that the dump is many
// parts. The last customer carries uniqueSecret.
func fillPanel(t *testing.T, db *gorm.DB, n int) {
	t.Helper()
	iface := model.Interface{Name: "wg0", Protocol: model.ProtocolWireGuard, ListenPort: 51820, Subnet: "10.64.0.0/12", EndpointHost: "vpn.example.com", Enabled: true}
	if err := db.Create(&iface).Error; err != nil {
		t.Fatal(err)
	}
	owner := model.Admin{Username: "scaleowner", PasswordHash: "x", Role: model.RoleReseller, Enabled: true, ClientLimit: 100_000_000}
	if err := db.Create(&owner).Error; err != nil {
		t.Fatal(err)
	}

	const batch = 500
	clients := make([]model.Client, 0, batch)
	for i := 0; i < n; i++ {
		secret := fmt.Sprintf("tok%08d", i)
		if i == n-1 {
			secret = uniqueSecret
		}
		clients = append(clients, model.Client{
			Name:            fmt.Sprintf("customer-%07d-سارا-张", i),
			SubToken:        fmt.Sprintf("sub%08d", i),
			OwnerID:         owner.ID,
			Note:            secret,
			UsedBytes:       uint64(i) * 1_000_003,
			StartOnFirstUse: i%7 != 0,
		})
		if len(clients) == batch || i == n-1 {
			if err := db.Select("*").CreateInBatches(clients, batch).Error; err != nil {
				t.Fatalf("fill clients at %d: %v", i, err)
			}
			clients = clients[:0]
		}
	}

	accounts := make([]model.Account, 0, batch)
	for i := 0; i < n; i++ {
		// A unique IP per device inside the interface's /12.
		ip := fmt.Sprintf("10.%d.%d.%d", 64+(i>>16)&0x0f, (i>>8)&0xff, i&0xff)
		accounts = append(accounts, model.Account{
			ClientID:    uint(i + 1),
			InterfaceID: iface.ID,
			NodeID:      1,
			DeviceName:  fmt.Sprintf("device-%07d", i),
			IP:          ip,
			PrivateKey:  fmt.Sprintf("priv%08d", i),
			PublicKey:   fmt.Sprintf("pub%08d", i),
		})
		if len(accounts) == batch || i == n-1 {
			if err := db.Select("*").CreateInBatches(accounts, batch).Error; err != nil {
				t.Fatalf("fill accounts at %d: %v", i, err)
			}
			accounts = accounts[:0]
		}
	}
}

func TestSealedPostgresArchiveRoundTripsAtScale(t *testing.T) {
	n := 3000
	if v := os.Getenv("WUI_BACKUP_SCALE"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			n = parsed
		}
	}

	src := pgBackupSchema(t, "src")
	t.Logf("filling %d customers on Postgres...", n)
	start := time.Now()
	fillPanel(t, src, n)
	t.Logf("filled in %s", time.Since(start).Round(time.Millisecond))

	// A PostgreSQL-style panel: no SQLite file, the dump is the database.
	data := t.TempDir()
	s := New(Options{DataDir: data, Log: quiet(), Dump: func(ctx context.Context, w io.Writer) error {
		_, err := database.WriteDump(ctx, src, config.DriverPostgres, "9.9.9", w)
		return err
	}})
	if err := s.SetPassword("a scale test password"); err != nil {
		t.Fatal(err)
	}

	// Create the sealed archive.
	start = time.Now()
	a, err := s.Create(context.Background())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	path := filepath.Join(s.Dir(), a.Name)
	info, _ := os.Stat(path)
	t.Logf("sealed archive %s (%d bytes) in %s", a.Name, info.Size(), time.Since(start).Round(time.Millisecond))
	if !a.Encrypted || !strings.HasSuffix(a.Name, fileSuffix+sealedSuffix) {
		t.Fatalf("archive not sealed: %+v", a)
	}

	// The seal is real: the canary is in the database but not in the bytes.
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte(uniqueSecret)) {
		t.Fatal("the sealed archive carries a secret in the clear")
	}

	// Check reads the sealed archive through: unseal, gunzip, the dump's parts
	// in order through the pipe, every table's count and checksum.
	start = time.Now()
	sum, err := s.Check(path)
	if err != nil {
		t.Fatalf("check a good sealed archive: %v", err)
	}
	if sum == nil {
		t.Fatal("check returned no database summary")
	}
	t.Logf("checked %d tables / %d rows in %s", len(sum.Tables), sum.Rows, time.Since(start).Round(time.Millisecond))

	var clientCount, acctCount int64
	src.Model(&model.Client{}).Count(&clientCount)
	src.Model(&model.Account{}).Count(&acctCount)
	if clientCount != int64(n) || acctCount != int64(n) {
		t.Fatalf("source rows clients=%d accounts=%d, want %d/%d", clientCount, acctCount, n, n)
	}

	// Restore as ApplyPending's dump path does: unpack (which unseals), then
	// join and load into a second Postgres schema.
	staging := t.TempDir()
	written, err := s.unpack(path, staging)
	if err != nil {
		t.Fatalf("unpack: %v", err)
	}

	// The archive went in as several parts, none over the part size.
	parts := []string{}
	for _, name := range written {
		if isDumpPart(name) {
			parts = append(parts, name)
			if fi, err := os.Stat(filepath.Join(staging, filepath.FromSlash(name))); err == nil && fi.Size() > dumpPartSize {
				t.Fatalf("%s is %d bytes, over the part size", name, fi.Size())
			}
		}
	}
	if len(parts) == 0 {
		t.Fatal("the archive carries no dump parts")
	}
	t.Logf("dump carried in %d parts", len(parts))

	restoreData := t.TempDir()
	if err := joinDumpParts(staging, restoreData, parts); err != nil {
		t.Fatalf("join: %v", err)
	}
	joined := filepath.Join(restoreData, PendingDumpFile)
	if fi, err := os.Stat(joined); err == nil && fi.Size() > dumpPartSize && len(parts) < 2 {
		t.Fatalf("the dump is %d bytes but went in as %d part(s); partWriter did not split it", fi.Size(), len(parts))
	}
	f, err := os.Open(joined)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	dst := pgBackupSchema(t, "dst")
	start = time.Now()
	lsum, err := database.LoadDump(context.Background(), dst, config.DriverPostgres, f, quiet())
	if err != nil {
		t.Fatalf("restore load: %v", err)
	}
	t.Logf("restored %d rows in %s", lsum.Rows, time.Since(start).Round(time.Millisecond))

	// Every table identical across source dump, archive check, and restore.
	byName := map[string]database.DumpTable{}
	for _, l := range lsum.Tables {
		byName[l.Name] = l
	}
	if len(sum.Tables) != len(lsum.Tables) {
		t.Fatalf("archive has %d tables, restore %d", len(sum.Tables), len(lsum.Tables))
	}
	for _, d := range sum.Tables {
		l, ok := byName[d.Name]
		if !ok {
			t.Errorf("table %s missing after restore", d.Name)
			continue
		}
		if l.Rows != d.Rows || l.SHA256 != d.SHA256 {
			t.Errorf("table %s differs: archive rows=%d sha=%s, restore rows=%d sha=%s", d.Name, d.Rows, d.SHA256, l.Rows, l.SHA256)
		}
	}

	// The restored Postgres panel accepts new rows: its id sequences were
	// moved past the restored ids.
	if err := dst.Create(&model.Client{Name: "after-restore"}).Error; err != nil {
		t.Fatalf("insert after restore (sequence not reset?): %v", err)
	}
	var rc, ac int64
	dst.Model(&model.Client{}).Count(&rc)
	dst.Model(&model.Account{}).Count(&ac)
	if rc != int64(n)+1 || ac != int64(n) {
		t.Fatalf("restored clients=%d accounts=%d, want %d/%d", rc, ac, n+1, n)
	}
	t.Logf("sealed Postgres archive of %d customers restored byte-identical across %d tables", n, len(sum.Tables))
}
