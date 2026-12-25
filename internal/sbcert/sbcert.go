// Package sbcert draws the self-signed certificate a sing-box inbound presents
// when the operator has not supplied one. These protocols hide behind QUIC or a
// cover handshake rather than a trusted name, so a self-signed pair the panel
// generates on create is the sensible default; the client is told to accept it
// (the share link carries insecure=1). The private key stays on the server,
// stored inline in the interface row, the one place this material lives.
package sbcert

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"strings"
	"time"
)

// SelfSigned draws an ECDSA P-256 certificate and key for serverName, returned
// as PEM. serverName may be a hostname or an IP; an empty name yields a
// certificate with no subject name, which is fine for a cover handshake a client
// does not verify.
func SelfSigned(serverName string) (certPEM, keyPEM string, err error) {
	// An IPv6 endpoint is stored in brackets, which are not part of its address.
	serverName = strings.Trim(strings.TrimSpace(serverName), "[]")
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("sbcert: key: %w", err)
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return "", "", fmt.Errorf("sbcert: serial: %w", err)
	}
	now := time.Now()
	tmpl := x509.Certificate{
		SerialNumber:          serial,
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	if serverName != "" {
		tmpl.Subject = pkix.Name{CommonName: serverName}
		if ip := net.ParseIP(serverName); ip != nil {
			tmpl.IPAddresses = []net.IP{ip}
		} else {
			tmpl.DNSNames = []string{serverName}
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		return "", "", fmt.Errorf("sbcert: certificate: %w", err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return "", "", fmt.Errorf("sbcert: key encode: %w", err)
	}
	certPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	keyPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
	return certPEM, keyPEM, nil
}
