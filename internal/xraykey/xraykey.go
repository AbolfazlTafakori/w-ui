// Package xraykey makes the identities a native xray inbound needs: a device's
// UUID, and a Reality inbound's x25519 key pair and short id. It is crypto on
// the standard library alone, so it adds no dependency and matches what
// `xray x25519` and `xray uuid` produce: base64url keys with no padding, a
// version-4 UUID.
package xraykey

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// NewUUID is a random version-4 UUID, the identity a VLESS or VMess device
// carries.
func NewUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("xraykey: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// NewReality makes a Reality inbound's x25519 key pair. The private key stays
// on the server; the public key is what a client is given. Both are base64url
// without padding, as xray reads and writes them.
func NewReality() (private, public string, err error) {
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("xraykey: %w", err)
	}
	enc := base64.RawURLEncoding
	return enc.EncodeToString(priv.Bytes()), enc.EncodeToString(priv.PublicKey().Bytes()), nil
}

// NewShortID is a Reality short id: eight random hex characters, one of the
// lengths xray accepts.
func NewShortID() (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("xraykey: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// NewShadowsocks is a Shadowsocks 2022 key for the given method: random bytes
// of the method's key length, base64 (standard, padded) as xray reads them.
// The length is 16 bytes for aes-128 and 32 for aes-256.
func NewShadowsocks(method string) (string, error) {
	n := 32
	if method == "2022-blake3-aes-128-gcm" {
		n = 16
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("xraykey: %w", err)
	}
	return base64.StdEncoding.EncodeToString(b), nil
}
