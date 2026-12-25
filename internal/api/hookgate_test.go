package api

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/abolfazl/w-ui/internal/backend/wgdriver"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/enforce"
	"github.com/abolfazl/w-ui/internal/i18n"
	"github.com/abolfazl/w-ui/internal/ipam"
	"github.com/abolfazl/w-ui/internal/panelconf"
	"github.com/abolfazl/w-ui/internal/scope"
	"github.com/abolfazl/w-ui/internal/service"
)

// hookGateServer is a panel with the interface service wired in, and a machine
// token it issued, so a request can be driven the whole way to the service.
func hookGateServer(t *testing.T) (http.Handler, string) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "wui.db")), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(model.AllModels()...); err != nil {
		t.Fatal(err)
	}
	if err := scope.Register(db); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Node{Name: "local", Kind: model.KindLocal}).Error; err != nil {
		t.Fatal(err)
	}
	// So that creating a WireGuard tunnel passes the "is this protocol served
	// here" check; nothing is opened (the server has no pool). Once for the
	// package, the way the other tests here register it.
	registerWG.Do(wgdriver.Register)
	catalog, err := i18n.Load()
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := New(Options{
		DB: db, Logger: log, Catalog: catalog, Enforcer: enforce.NewNoop(),
		Settings:   panelconf.NewSettings(db, "en"),
		Interfaces: service.NewInterfaces(db, ipam.NewPools(), log),
		JWTSecret:  []byte("hookgate-test-secret-0123456789ab"), Version: "test",
	})
	issued, err := s.nodes.IssueToken(t.Context(), "managing panel")
	if err != nil {
		t.Fatal(err)
	}
	return s.Routes(), issued.Token
}

func freeUDP(t *testing.T) int {
	t.Helper()
	c, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).Port
}

// The real vulnerability, end to end: a machine token reaches the interface
// routes (they are not owner-only, so a token can manage tunnels as a node),
// but the shell-running PostUp field is refused all the same -- while a tunnel
// with no hook is created as before, so ordinary token management still works.
func TestAMachineTokenIsRefusedWireGuardHooksOverTheAPI(t *testing.T) {
	h, token := hookGateServer(t)

	withHook := fmt.Sprintf(`{"name":"wgx","protocol":"wireguard","listenPort":%d,`+
		`"subnet":"10.90.0.0/24","endpointHost":"vpn.example.com","natInterface":"eth0",`+
		`"wgAdvanced":{"postUp":"id > /tmp/pwned"}}`, freeUDP(t))
	rec := call(h, token, "POST", "/api/interfaces", withHook)
	// Refused as a field the token may not set: no interface is made, and the
	// shell never runs. (A field error is a 400 carrying the field, not a 403.)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"field":"wgAdvanced.postUp"`) {
		t.Fatalf("a machine token set a PostUp hook: %d %s", rec.Code, rec.Body)
	}

	plain := fmt.Sprintf(`{"name":"wgok","protocol":"wireguard","listenPort":%d,`+
		`"subnet":"10.91.0.0/24","endpointHost":"vpn.example.com","natInterface":"eth0"}`, freeUDP(t))
	if rec := call(h, token, "POST", "/api/interfaces", plain); rec.Code != http.StatusCreated {
		t.Fatalf("a machine token could not make a plain tunnel: %d %s", rec.Code, rec.Body)
	}
}
