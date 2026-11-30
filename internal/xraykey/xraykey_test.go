package xraykey

import (
	"encoding/base64"
	"encoding/hex"
	"regexp"
	"testing"
)

var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestNewUUIDIsVersion4AndUnique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		id, err := NewUUID()
		if err != nil {
			t.Fatal(err)
		}
		if !uuidRE.MatchString(id) {
			t.Fatalf("not a v4 UUID: %q", id)
		}
		if seen[id] {
			t.Fatalf("duplicate UUID: %q", id)
		}
		seen[id] = true
	}
}

func TestNewRealityKeysAre32ByteBase64url(t *testing.T) {
	priv, pub, err := NewReality()
	if err != nil {
		t.Fatal(err)
	}
	for name, k := range map[string]string{"private": priv, "public": pub} {
		b, err := base64.RawURLEncoding.DecodeString(k)
		if err != nil {
			t.Fatalf("%s key is not base64url: %v", name, err)
		}
		if len(b) != 32 {
			t.Fatalf("%s key is %d bytes, want 32", name, len(b))
		}
	}
	if priv == pub {
		t.Fatal("private and public key are the same")
	}
}

func TestNewShadowsocksKeyLengthByMethod(t *testing.T) {
	for method, want := range map[string]int{"2022-blake3-aes-128-gcm": 16, "2022-blake3-aes-256-gcm": 32} {
		k, err := NewShadowsocks(method)
		if err != nil {
			t.Fatal(err)
		}
		b, err := base64.StdEncoding.DecodeString(k)
		if err != nil {
			t.Fatalf("%s key not base64: %v", method, err)
		}
		if len(b) != want {
			t.Errorf("%s key is %d bytes, want %d", method, len(b), want)
		}
	}
}

func TestNewShortIDIsHex(t *testing.T) {
	sid, err := NewShortID()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hex.DecodeString(sid); err != nil || len(sid) != 8 {
		t.Fatalf("short id %q is not 8 hex chars: %v", sid, err)
	}
}
