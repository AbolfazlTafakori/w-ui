package model

import (
	"fmt"
	"slices"
	"strings"
)

// MasqueName is a device's stable identity in the MASQUE engine, derived from
// its account id so it never collides and never has to be stored. It is the
// HTTP Basic username a device signs in with; the password is the account's
// Secret. The agent reads usage against this name. It is not an address.
func MasqueName(accountID uint) string { return fmt.Sprintf("acct-%d", accountID) }

// MasqueCertMode is where a MASQUE server's TLS certificate comes from. MASQUE
// speaks HTTP/3 over QUIC, so the server always presents a certificate; by
// default the panel draws a self-signed one, since a MASQUE client trusts the
// endpoint out of band rather than by a public certificate chain.
type MasqueCertMode string

const (
	// MasqueCertSelf is a self-signed certificate the panel draws on create for
	// the server name. The neutral default.
	MasqueCertSelf MasqueCertMode = "self"
	// MasqueCertFile points the server at certificate and key files on disk.
	MasqueCertFile MasqueCertMode = "file"
	// MasqueCertInline carries the certificate and key as PEM in the inbound.
	MasqueCertInline MasqueCertMode = "inline"
)

var masqueCertModes = []MasqueCertMode{MasqueCertSelf, MasqueCertFile, MasqueCertInline}

// MasqueTLS is the server-side TLS the MASQUE endpoint presents on its QUIC
// listener. It is the MASQUE engine's own type, independent of any other
// engine: the engine owns its whole shape. The certificate is the panel's to
// draw on create in the self mode; the operator supplies it in the file or
// inline modes.
type MasqueTLS struct {
	// ServerName is the name the certificate is for and the SNI clients send.
	ServerName string `json:"serverName,omitempty"`
	// CertMode is where the certificate comes from.
	CertMode MasqueCertMode `json:"certMode,omitempty"`
	// CertPath and KeyPath are the files, in the file mode.
	CertPath string `json:"certPath,omitempty"`
	KeyPath  string `json:"keyPath,omitempty"`
	// Cert and Key are PEM, in the inline mode and where the panel has drawn a
	// self-signed pair for the self mode.
	Cert string `json:"cert,omitempty"`
	Key  string `json:"key,omitempty"`
}

// normalize settles the mode and trims the server name's companions. It does
// not draw the self-signed pair -- that is the create path's, which has the
// panel's key material.
func (t *MasqueTLS) normalize() {
	if t.CertMode == "" {
		t.CertMode = MasqueCertSelf
	}
	t.ServerName = strings.TrimSpace(t.ServerName)
	t.CertPath = strings.TrimSpace(t.CertPath)
	t.KeyPath = strings.TrimSpace(t.KeyPath)
}

// validateShape checks the TLS block except the certificate the panel draws on
// create: the mode is known, and the file and inline modes have their material.
func (t MasqueTLS) validateShape() error {
	if t.CertMode != "" && !slices.Contains(masqueCertModes, t.CertMode) {
		return fmt.Errorf("tls: unknown certificate mode %q", t.CertMode)
	}
	switch t.CertMode {
	case MasqueCertFile:
		if t.CertPath == "" || t.KeyPath == "" {
			return fmt.Errorf("tls: the file mode needs a certificate and a key path")
		}
	case MasqueCertInline:
		if strings.TrimSpace(t.Cert) == "" || strings.TrimSpace(t.Key) == "" {
			return fmt.Errorf("tls: the inline mode needs a certificate and a key")
		}
	}
	return nil
}

// NeedsDrawnCert reports whether the create path must draw a self-signed
// certificate for this TLS block: the self mode with nothing drawn yet.
func (t MasqueTLS) NeedsDrawnCert() bool {
	return (t.CertMode == "" || t.CertMode == MasqueCertSelf) && strings.TrimSpace(t.Cert) == ""
}

// MASQUEParams is a MASQUE (CONNECT-IP over HTTP/3) inbound. The interface's
// own overlay subnet, MTU and DNS address the tunnel the way they do for
// WireGuard -- each device is handed an address from that subnet -- while the
// engine meters each device in userspace, since the QUIC session terminates in
// the engine and the kernel cannot count it. A device signs in with HTTP Basic
// credentials: its MasqueName and its account's Secret. Every field is
// omitempty/omitzero so an untouched inbound carries none of it and generates a
// minimal config.
type MASQUEParams struct {
	TLS MasqueTLS `json:"tls,omitzero"`
}

// Normalize settles defaults so an untouched inbound is served the plain way.
func (p *MASQUEParams) Normalize() {
	p.TLS.normalize()
}

// ValidateShape checks everything except the self-signed certificate the panel
// draws on create.
func (p MASQUEParams) ValidateShape() error {
	if err := p.TLS.validateShape(); err != nil {
		return fmt.Errorf("masque: %w", err)
	}
	return nil
}

// NeedsDrawnCert reports whether the create path must draw a self-signed
// certificate for this inbound.
func (p MASQUEParams) NeedsDrawnCert() bool { return p.TLS.NeedsDrawnCert() }
