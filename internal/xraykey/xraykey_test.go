package xraykey

import (
	"bytes"
	"crypto/mldsa"
	"encoding/base64"
	"encoding/binary"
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

// TestNewRealityMLDSA65 checks the post-quantum pair: the seed is 32 base64url
// bytes, the verify key is the 1952-byte ML-DSA-65 public key, and the two
// belong together -- deriving the key from the seed reproduces the verify bytes.
func TestNewRealityMLDSA65(t *testing.T) {
	seed, verify, err := NewRealityMLDSA65()
	if err != nil {
		t.Fatal(err)
	}
	sb, err := base64.RawURLEncoding.DecodeString(seed)
	if err != nil {
		t.Fatalf("seed is not base64url: %v", err)
	}
	if len(sb) != mldsa.PrivateKeySize {
		t.Fatalf("seed is %d bytes, want %d", len(sb), mldsa.PrivateKeySize)
	}
	vb, err := base64.RawURLEncoding.DecodeString(verify)
	if err != nil {
		t.Fatalf("verify is not base64url: %v", err)
	}
	// The pair belongs together: the verify key is exactly what the seed grows.
	sk, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), sb)
	if err != nil {
		t.Fatal(err)
	}
	if got := sk.PublicKey().Bytes(); !bytes.Equal(got, vb) {
		t.Fatalf("verify key does not match the seed's public key (%d vs %d bytes)", len(vb), len(got))
	}
	if seed == verify {
		t.Fatal("seed and verify are the same")
	}
}

// TestNewECHIsTheWireFormat checks the ECH bytes are the TLS ECH wire format
// xray reads: the config list is one draft-13 ECHConfig carrying the public
// name and an X25519 key, and the server keys hold a 32-byte private key then
// that same config list, so the two halves belong to one key.
func TestNewECHIsTheWireFormat(t *testing.T) {
	const name = "cover.example.com"
	list, keys, err := NewECH(name)
	if err != nil {
		t.Fatal(err)
	}
	lb, err := base64.StdEncoding.DecodeString(list)
	if err != nil {
		t.Fatalf("config list is not base64: %v", err)
	}
	kb, err := base64.StdEncoding.DecodeString(keys)
	if err != nil {
		t.Fatalf("server keys are not base64: %v", err)
	}

	// ECHConfigList: a 2-byte length then one ECHConfig that begins with the
	// draft-13 version.
	if got := int(binary.BigEndian.Uint16(lb)); got != len(lb)-2 {
		t.Fatalf("config list length %d, want %d", got, len(lb)-2)
	}
	if ver := binary.BigEndian.Uint16(lb[2:]); ver != 0xfe0d {
		t.Fatalf("ech version %#04x, want 0xfe0d", ver)
	}
	// The public name travels in the clear and must be exactly what was asked.
	if !containsBytes(lb, []byte(name)) {
		t.Fatalf("public name %q not in config list", name)
	}

	// Server keys: a 2-byte length, a 32-byte X25519 private key, then the very
	// config list a client is given.
	if plen := int(binary.BigEndian.Uint16(kb)); plen != 32 {
		t.Fatalf("private key length %d, want 32", plen)
	}
	if string(kb[2+32:]) != string(lb) {
		t.Fatal("server keys do not carry the client's config list")
	}
}

func containsBytes(hay, needle []byte) bool {
	for i := 0; i+len(needle) <= len(hay); i++ {
		if string(hay[i:i+len(needle)]) == string(needle) {
			return true
		}
	}
	return false
}

func TestNewECHRejectsEmptyName(t *testing.T) {
	if _, _, err := NewECH(""); err == nil {
		t.Fatal("empty public name was accepted")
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
