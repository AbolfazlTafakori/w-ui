package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/abolfazl/w-ui/internal/database/model"
)

// Making another tunnel like an existing one.
//
// A second tunnel is rarely a new decision. It is the same protocol, the same
// MTU, the same DNS and the same obfuscation settings on another port, because
// the reason for it is a port being filtered rather than anything about how the
// tunnel should work. Retyping all of that is how the copy ends up subtly
// different from the original, and the difference is found later by a customer
// whose configuration does not connect.
//
// What is deliberately not copied is identity. A clone gets its own name, its
// own port, its own subnet and its own keys — two tunnels sharing a server key
// would mean two servers a customer cannot tell apart, and two sharing a subnet
// would hand the same address to two people.

// CloneInput is what the operator chooses about the copy.
type CloneInput struct {
	Name       string `json:"name"`
	ListenPort int    `json:"listenPort"`
	Subnet     string `json:"subnet"`

	// EndpointHost is optional: a clone made to sit beside the original on the
	// same machine is reached at the same address, so it defaults to it.
	EndpointHost string `json:"endpointHost"`
}

// Clone copies an interface's settings into a new one.
//
// Customers are not copied. A clone is an empty tunnel that behaves like the
// original, and giving it the original's customers would double every
// allocation without anybody asking.
func (s *Interfaces) Clone(ctx context.Context, id uint, in CloneInput) (*model.Interface, error) {
	var src model.Interface
	if err := s.db.WithContext(ctx).First(&src, id).Error; err != nil {
		return nil, fmt.Errorf("%w: no interface %d", ErrNotFound, id)
	}
	// A tunnel this panel does not own is one the central panel would overwrite
	// on its next sync, and a copy of it would be a tunnel nobody manages.
	if src.Managed {
		return nil, fmt.Errorf("%w: %s belongs to another panel and cannot be copied here",
			ErrInvalid, src.Name)
	}

	in.Name = strings.TrimSpace(in.Name)
	in.Subnet = strings.TrimSpace(in.Subnet)
	in.EndpointHost = strings.TrimSpace(in.EndpointHost)
	if in.EndpointHost == "" {
		in.EndpointHost = src.EndpointHost
	}

	create := CreateInterfaceInput{
		Name:         in.Name,
		Protocol:     src.Protocol,
		NodeID:       src.NodeID,
		ListenPort:   in.ListenPort,
		Subnet:       in.Subnet,
		EndpointHost: in.EndpointHost,

		// Everything about how the tunnel behaves, which is the whole reason
		// for copying rather than creating.
		MTU:          src.MTU,
		DNS:          src.DNS,
		NATInterface: src.NATInterface,
		Mode:         src.Mode,
	}

	// The client-config overrides are behaviour, not identity, so unlike the
	// obfuscation profile they are copied: a clone keeps the same keepalive,
	// AllowedIPs and client MTU the operator set on the original.
	if wga := src.WGAdvanced.V; wga != (model.WGAdvancedParams{}) {
		create.WGAdvanced = &wga
	}

	if ovpn := src.OpenVPN.V; ovpn.Transport != "" {
		create.Transport = string(ovpn.Transport)
	}

	switch src.Protocol {
	case model.ProtocolL2TP:
		create.L2TPPlain = src.L2TP.V.AllowPlain
	case model.ProtocolIKEv2:
		create.IKEv2Modes = ikev2ModesOf(src.IKEv2.V)
	case model.ProtocolOpenConnect:
		oc := src.OpenConnect.V
		create.OpenConnect = &OpenConnectInput{DTLS: &oc.DTLS, Camouflage: &oc.Camouflage, UsePanelCert: &oc.UsePanelCert}
	}
	cloneProxy(&src, &create)

	// The obfuscation profile is deliberately not copied.
	//
	// Copying it looks like the helpful thing and is the opposite: the reason
	// for a second tunnel is that the first one is being blocked, and two
	// tunnels with the same S1-S4 and H1-H4 look identical to whatever is doing
	// the blocking. A clone that shared them would be blocked by the same rule,
	// the same day, which is the one outcome it exists to avoid. Create()
	// generates a fresh profile for the copy.

	if src.Mode == model.ModeAmnezia && !src.AWG.V.UsesAWG2() {
		create.AWGLevel = AWGClassic
	}
	out, err := s.Create(ctx, create)
	if err != nil {
		return nil, err
	}

	s.log.Info("interface copied", "from", src.Name, "to", out.Name,
		"protocol", out.Protocol, "port", out.ListenPort)
	return out, nil
}

// cloneProxy copies a proxy inbound's settings, less what is the original's own:
// its keys and its passwords, and the certificate the panel drew for it. Create
// draws the copy's.
func cloneProxy(src *model.Interface, create *CreateInterfaceInput) {
	if !src.Protocol.Overlay() {
		// Bookkeeping, which Create settles itself. The dialog's guess at the
		// next range is no better.
		create.Subnet = ""
	}
	ownTLS := func(t *model.SingboxTLS) {
		if t.CertMode == model.SingboxCertSelf || t.CertMode == "" {
			t.Cert, t.Key = "", ""
		}
	}
	switch src.Protocol {
	case model.ProtocolXrayNative:
		p := src.Xray.V
		r := &p.Reality
		r.PrivateKey, r.PublicKey, r.ShortIDs = "", "", nil
		r.MLDSA65Seed, r.MLDSA65Verify = "", ""
		p.SSPassword = ""
		p.VlessEnc.PrivateKey, p.VlessEnc.PublicKey = "", ""
		p.TLS.ECH.ConfigList, p.TLS.ECH.ServerKeys = "", ""
		create.XrayNative = &p
	case model.ProtocolHysteria2:
		p := src.Hysteria2.V
		p.Obfs.Password = ""
		ownTLS(&p.TLS)
		create.Hysteria2 = &p
	case model.ProtocolTUIC:
		p := src.TUIC.V
		ownTLS(&p.TLS)
		create.TUIC = &p
	case model.ProtocolAnyTLS:
		p := src.AnyTLS.V
		ownTLS(&p.TLS)
		create.AnyTLS = &p
	case model.ProtocolShadowTLS:
		p := src.ShadowTLS.V
		p.CoverPassword, p.ServerKey = "", ""
		create.ShadowTLS = &p
	case model.ProtocolMASQUE:
		p := src.MASQUE.V
		if p.TLS.CertMode == model.MasqueCertSelf || p.TLS.CertMode == "" {
			p.TLS.Cert, p.TLS.Key = "", ""
		}
		create.MASQUE = &p
	}
}

func ikev2ModesOf(p model.IKEv2Params) []string {
	var out []string
	for _, m := range []struct {
		on   bool
		name string
	}{{p.MSCHAPv2, "mschapv2"}, {p.PSK, "psk"}, {p.RSA, "rsa"}, {p.EAPTLS, "eap-tls"}} {
		if m.on {
			out = append(out, m.name)
		}
	}
	return out
}
