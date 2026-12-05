package sbcert

import (
	"crypto/tls"
	"net"
	"testing"
)

func TestSelfSignedLoadsAsKeyPair(t *testing.T) {
	cert, key, err := SelfSigned("vpn.example")
	if err != nil {
		t.Fatal(err)
	}
	pair, err := tls.X509KeyPair([]byte(cert), []byte(key))
	if err != nil {
		t.Fatalf("the drawn pair does not load: %v", err)
	}
	if len(pair.Certificate) == 0 {
		t.Error("no certificate in the pair")
	}
}

func TestSelfSignedIP(t *testing.T) {
	cert, _, err := SelfSigned("203.0.113.9")
	if err != nil {
		t.Fatal(err)
	}
	if cert == "" {
		t.Fatal("no certificate")
	}
	// An IP server name must not be dialed as a hostname; just confirm it drew.
	if net.ParseIP("203.0.113.9") == nil {
		t.Fatal("test IP invalid")
	}
}

func TestSelfSignedEmptyName(t *testing.T) {
	cert, key, err := SelfSigned("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tls.X509KeyPair([]byte(cert), []byte(key)); err != nil {
		t.Fatalf("empty-name pair does not load: %v", err)
	}
}
