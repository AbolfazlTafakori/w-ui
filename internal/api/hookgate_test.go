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
func hookGateServer(t *testing.T) (http.Handler, string, *gorm.DB) {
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
	return s.Routes(), issued.Token, db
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

// Both fixes, end to end.
//
// Option A: the interface mutation routes are the owner's (Operator), so a
// machine token is refused them outright -- the shell-running PostUp field can
// never be reached there to begin with.
//
// Option B: the clone route is not owner-only -- a token still reaches it to
// manage tunnels -- and there the copied PostUp is refused all the same, while a
// hookless clone is made as before, so ordinary token tunnel-management works.
func TestAMachineTokenIsRefusedInterfaceHooksOverTheAPI(t *testing.T) {
	h, token, db := hookGateServer(t)

	// A: a machine token cannot create a tunnel at all now.
	create := fmt.Sprintf(`{"name":"wgx","protocol":"wireguard","listenPort":%d,`+
		`"subnet":"10.90.0.0/24","endpointHost":"vpn.example.com","natInterface":"eth0"}`, freeUDP(t))
	if rec := call(h, token, "POST", "/api/interfaces", create); rec.Code != http.StatusForbidden {
		t.Fatalf("a machine token reached POST /api/interfaces: %d %s", rec.Code, rec.Body)
	}

	// Two tunnels the owner made: one carries a PostUp hook, one does not.
	hooked := model.Interface{
		Name: "wghook", Protocol: model.ProtocolWireGuard, ListenPort: freeUDP(t),
		Subnet: "10.91.0.0/24", EndpointHost: "vpn.example.com", NATInterface: "eth0",
		NodeID: 1, Enabled: true,
		WGAdvanced: model.JSON(model.WGAdvancedParams{PostUp: "id > /tmp/pwned"}),
	}
	plain := model.Interface{
		Name: "wgplain", Protocol: model.ProtocolWireGuard, ListenPort: freeUDP(t),
		Subnet: "10.92.0.0/24", EndpointHost: "vpn.example.com", NATInterface: "eth0",
		NodeID: 1, Enabled: true,
	}
	for _, f := range []*model.Interface{&hooked, &plain} {
		if err := db.Create(f).Error; err != nil {
			t.Fatal(err)
		}
	}

	// B: cloning the hooked tunnel with a machine token is refused -- the clone
	// carries its PostUp into a create, which comes back through the gate.
	cloneHooked := fmt.Sprintf(`{"name":"wgc1","listenPort":%d,"subnet":"10.93.0.0/24"}`, freeUDP(t))
	rec := call(h, token, "POST", fmt.Sprintf("/api/interfaces/%d/clone", hooked.ID), cloneHooked)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"field":"wgAdvanced.postUp"`) {
		t.Fatalf("a machine token cloned a hooked tunnel: %d %s", rec.Code, rec.Body)
	}

	// But a token still clones a hookless tunnel: ordinary management works.
	clonePlain := fmt.Sprintf(`{"name":"wgc2","listenPort":%d,"subnet":"10.94.0.0/24"}`, freeUDP(t))
	if rec := call(h, token, "POST", fmt.Sprintf("/api/interfaces/%d/clone", plain.ID), clonePlain); rec.Code != http.StatusCreated {
		t.Fatalf("a machine token could not clone a plain tunnel: %d %s", rec.Code, rec.Body)
	}
}
