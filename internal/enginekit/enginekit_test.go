package enginekit

import (
	"errors"
	"net"
	"reflect"
	"slices"
	"testing"
)

func self(i uint) uint { return i }

func TestOnlyTheRefusedInboundIsLeftOut(t *testing.T) {
	tries := 0
	keep, refused, err := Split([]uint{1, 2, 3}, self, func(in []uint) error {
		tries++
		if slices.Contains(in, 2) {
			return errors.New("no such mask")
		}
		return nil
	})
	if err != nil || !reflect.DeepEqual(keep, []uint{1, 3}) || !reflect.DeepEqual(refused, map[uint]string{2: "no such mask"}) {
		t.Fatalf("kept %v, refused %v, %v", keep, refused, err)
	}
	tries = 0
	if _, _, err := Split([]uint{1, 2, 3}, self, func([]uint) error { tries++; return nil }); err != nil || tries != 1 {
		t.Fatalf("a good configuration was tried %d times: %v", tries, err)
	}
}

func TestNothingBetterThanWhatRunsIsAnError(t *testing.T) {
	bad := errors.New("bad")
	if _, _, err := Split([]uint{1, 2}, self, func([]uint) error { return bad }); err == nil {
		t.Fatal("every inbound refused, and no error")
	}
	// Refused together, fine alone: nobody can be blamed.
	if _, _, err := Split([]uint{1, 2}, self, func(in []uint) error {
		if len(in) > 1 {
			return bad
		}
		return nil
	}); !errors.Is(err, bad) {
		t.Fatalf("got %v", err)
	}
}

func TestAPortAnotherProgramHolds(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	if PortHeld("127.0.0.1", port, []string{"tcp"}) == "" {
		t.Error("a port in use was called free")
	}
	_ = l.Close()
	if why := PortHeld("127.0.0.1", port, []string{"tcp"}); why != "" {
		t.Errorf("a free port was called held: %s", why)
	}
}
