// Package masquelink renders a MASQUE inbound and a device as the client profile
// a MASQUE (CONNECT-IP over HTTP/3) client imports. MASQUE has no single-line
// share URI the way Hysteria2 or TUIC do, so the profile is a small JSON
// document carrying the endpoint, the device's HTTP Basic credentials, the TLS
// face and the overlay address the engine hands the device.
package masquelink

import (
	"encoding/json"
	"strings"

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/masqueconf"
)

// Profile is the client profile JSON for a device on a MASQUE inbound, and ok
// false when the inbound is not a usable MASQUE inbound. The password is the
// device's Secret, shown only where the panel has read one customer's secret.
type profile struct {
	Protocol string `json:"protocol"`
	Server   string `json:"server"`
	Port     int    `json:"port"`
	// Path is the CONNECT-IP request path the endpoint answers on.
	Path string `json:"path"`
	// Username and Password are the device's HTTP Basic credentials.
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	// ServerName is the SNI the client sends and the name the certificate is for.
	ServerName string `json:"serverName,omitempty"`
	// Insecure tells the client to accept the self-signed certificate the panel
	// drew, since a MASQUE endpoint is trusted out of band, not by a public chain.
	Insecure bool `json:"insecure,omitempty"`
	// Address is the overlay address the engine hands this device inside the
	// tunnel, and DNS/MTU the tunnel's, for a client that wants them stated.
	Address string `json:"address,omitempty"`
	DNS     string `json:"dns,omitempty"`
	MTU     int    `json:"mtu,omitempty"`
}

// Profile renders the profile. It returns ok false for a non-MASQUE interface.
func Profile(iface *model.Interface, acc *model.Account) ([]byte, bool) {
	if iface == nil || acc == nil || iface.Protocol != model.ProtocolMASQUE {
		return nil, false
	}
	// Bare: the brackets an IPv6 endpoint is stored in are not the address.
	host := strings.Trim(strings.TrimSpace(iface.EndpointHost), "[]")
	if host == "" {
		return nil, false
	}
	tls := iface.MASQUE.V.TLS
	sni := strings.TrimSpace(tls.ServerName)
	if sni == "" {
		sni = host
	}
	// The self mode is a self-signed certificate the client cannot chain to a
	// public root; file and inline modes may carry a real one.
	insecure := tls.CertMode == "" || tls.CertMode == model.MasqueCertSelf

	p := profile{
		Protocol: string(model.ProtocolMASQUE),
		Server:   host,
		Port:     iface.ListenPort,
		Path:     masqueconf.ConnectPath,
		Username: model.MasqueName(acc.ID),
		// The Secret is what the engine checks. Password is only filled for
		// the operator's own dialog, and the file went out without one.
		Password:   acc.Secret,
		ServerName: sni,
		Insecure:   insecure,
		Address:    acc.IP,
		DNS:        strings.TrimSpace(iface.DNS),
		MTU:        iface.MTU,
	}
	body, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, false
	}
	return body, true
}
