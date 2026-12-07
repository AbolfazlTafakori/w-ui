// Package xraykey makes the identities a native xray inbound needs: a device's
// UUID, and a Reality inbound's x25519 key pair and short id. It is crypto on
// the standard library alone, so it adds no dependency and matches what
// `xray x25519` and `xray uuid` produce: base64url keys with no padding, a
// version-4 UUID.
package xraykey

import (
	"crypto/ecdh"
	"crypto/mldsa"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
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

// NewRealityMLDSA65 makes a Reality inbound's post-quantum signature pair:
// ML-DSA-65 (FIPS 204). The seed is the server's -- the 32 random bytes the
// signing key is grown from -- and the verify key is the public one a client
// checks a handshake against. Both are base64url without padding, the encoding
// xray's own `xray mldsa65` writes and reads, matching NewReality's x25519 keys.
func NewRealityMLDSA65() (seed, verify string, err error) {
	s := make([]byte, mldsa.PrivateKeySize) // 32: the seed is the private key
	if _, err := rand.Read(s); err != nil {
		return "", "", fmt.Errorf("xraykey: %w", err)
	}
	sk, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), s)
	if err != nil {
		return "", "", fmt.Errorf("xraykey: %w", err)
	}
	enc := base64.RawURLEncoding
	return enc.EncodeToString(s), enc.EncodeToString(sk.PublicKey().Bytes()), nil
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

// NewECH makes an Encrypted Client Hello key for a TLS inbound. It returns the
// base64 ECHConfigList a client needs (public, carried in links) and the base64
// ECH keys the inbound decrypts with (private, kept on the server). publicName
// is the cover SNI a client shows in the clear.
//
// The bytes are the TLS ECH wire format (draft-ietf-tls-esni) so xray reads
// them as its own `xray tls ech` output does: an X25519 HPKE key, the nine
// HKDF-SHA256/384/512 x AES-128/256-GCM/ChaCha20 suites, and no padding or
// extensions.
func NewECH(publicName string) (configList, serverKeys string, err error) {
	if publicName == "" || len(publicName) > 255 {
		return "", "", fmt.Errorf("xraykey: ech public name must be 1..255 bytes")
	}
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("xraykey: %w", err)
	}
	var cfgID [1]byte
	if _, err := rand.Read(cfgID[:]); err != nil {
		return "", "", fmt.Errorf("xraykey: %w", err)
	}

	// HpkeKeyConfig: config_id, kem_id, public_key, cipher_suites.
	var key []byte
	key = append(key, cfgID[0])
	key = be16(key, 0x0020) // DHKEM(X25519, HKDF-SHA256)
	key = be16(key, uint16(len(priv.PublicKey().Bytes())))
	key = append(key, priv.PublicKey().Bytes()...)
	var suites []byte
	for kdf := uint16(1); kdf <= 3; kdf++ { // HKDF-SHA256/384/512
		for aead := uint16(1); aead <= 3; aead++ { // AES-128-GCM, AES-256-GCM, ChaCha20Poly1305
			suites = be16(suites, kdf)
			suites = be16(suites, aead)
		}
	}
	key = be16(key, uint16(len(suites)))
	key = append(key, suites...)

	// ECHConfigContents: the key config, maximum_name_length, public_name, no
	// extensions.
	var contents []byte
	contents = append(contents, key...)
	contents = append(contents, 0) // maximum_name_length
	contents = append(contents, byte(len(publicName)))
	contents = append(contents, publicName...)
	contents = be16(contents, 0) // extensions

	// ECHConfig: version, length, contents.
	var cfg []byte
	cfg = be16(cfg, 0xfe0d) // draft-13
	cfg = be16(cfg, uint16(len(contents)))
	cfg = append(cfg, contents...)

	// ECHConfigList: a 2-byte length then the configs.
	var list []byte
	list = be16(list, uint16(len(cfg)))
	list = append(list, cfg...)

	// ECH keys: a 2-byte length, the private key, then the config list.
	var keys []byte
	keys = be16(keys, uint16(len(priv.Bytes())))
	keys = append(keys, priv.Bytes()...)
	keys = append(keys, list...)

	enc := base64.StdEncoding
	return enc.EncodeToString(list), enc.EncodeToString(keys), nil
}

// be16 appends a big-endian uint16 to b.
func be16(b []byte, v uint16) []byte {
	return binary.BigEndian.AppendUint16(b, v)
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
