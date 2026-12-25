package service

import (
	"context"
	"testing"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// A WireGuard PostUp/PostDown runs a shell on the server. A request made with a
// machine token (Scope.Machine) must not set one, however it comes in: on a
// create, on an update, or copied onto a clone -- while a token may still manage
// tunnels that carry no hook, and a signed-in person sets them as before.
func TestAMachineTokenCannotSetWireGuardHooks(t *testing.T) {
	db := testDB(t)
	svc := newInterfaces(t, db)
	ports := freeUDPPorts(t, 6)
	owner := context.Background() // no scope: the owner, unrestricted
	machine := WithScope(context.Background(), Scope{Machine: true})

	wg := func(name string, port int, subnet string) CreateInterfaceInput {
		return CreateInterfaceInput{
			Name: name, Protocol: model.ProtocolWireGuard, ListenPort: port,
			Subnet: subnet, EndpointHost: "vpn.example.com", NATInterface: "eth0",
		}
	}
	hooked := func(in CreateInterfaceInput) CreateInterfaceInput {
		in.WGAdvanced = &model.WGAdvancedParams{PostUp: "id > /tmp/x", PostDown: "echo bye"}
		return in
	}

	// The owner sets hooks: this is the feature, and it still works.
	src, err := svc.Create(owner, hooked(wg("wgown", ports[0], "10.90.0.0/24")))
	if err != nil {
		t.Fatalf("the owner could not set a hook: %v", err)
	}
	if src.WGAdvanced.V.PostUp == "" {
		t.Fatal("the owner's hook was dropped")
	}

	// A machine token cannot, on create.
	if _, err := svc.Create(machine, hooked(wg("wgm", ports[1], "10.91.0.0/24"))); FieldOf(err) != "wgAdvanced.postUp" {
		t.Fatalf("a machine token set a PostUp hook on create: %v", err)
	}
	// Only PostDown is enough to refuse.
	down := wg("wgd", ports[2], "10.92.0.0/24")
	down.WGAdvanced = &model.WGAdvancedParams{PostDown: "id"}
	if _, err := svc.Create(machine, down); FieldOf(err) != "wgAdvanced.postUp" {
		t.Fatalf("a machine token set a PostDown hook on create: %v", err)
	}

	// A machine token still manages a tunnel with no hook.
	plain, err := svc.Create(machine, wg("wgplain", ports[3], "10.93.0.0/24"))
	if err != nil {
		t.Fatalf("a machine token was refused a plain tunnel: %v", err)
	}

	// And cannot graft a hook onto it by an update.
	if _, err := svc.Update(machine, plain.ID, UpdateInterfaceInput{
		WGAdvanced: &model.WGAdvancedParams{PostUp: "id > /tmp/y"},
	}); FieldOf(err) != "wgAdvanced.postUp" {
		t.Fatalf("a machine token set a hook by update: %v", err)
	}

	// Cloning the owner's hooked tunnel with a machine token is refused: the
	// clone carries the source's hook into a create, which comes back here.
	if _, err := svc.Clone(machine, src.ID, CloneInput{
		Name: "wgclone", ListenPort: ports[4], Subnet: "10.94.0.0/24",
	}); FieldOf(err) != "wgAdvanced.postUp" {
		t.Fatalf("a machine token cloned a hooked tunnel: %v", err)
	}
	// The owner may clone it.
	if _, err := svc.Clone(owner, src.ID, CloneInput{
		Name: "wgclone2", ListenPort: ports[5], Subnet: "10.95.0.0/24",
	}); err != nil {
		t.Fatalf("the owner could not clone a hooked tunnel: %v", err)
	}
}
