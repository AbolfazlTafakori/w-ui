// Package service holds the panel's business logic: everything the API does
// beyond decoding a request.
//
// Nothing here talks to the kernel. Services write the desired state to the
// database; the reconciler is what carries that state down to the data plane.
// That split is why a failed kernel call can never leave the panel's records
// disagreeing with what a customer was sold.
package service

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/fault"
	"github.com/abolfazl/w-ui/internal/ipam"
	"github.com/abolfazl/w-ui/internal/l2tpconf"
	"github.com/abolfazl/w-ui/internal/occonf"
	"github.com/abolfazl/w-ui/internal/ovpnconf"
	"github.com/abolfazl/w-ui/internal/sbcert"
	"github.com/abolfazl/w-ui/internal/scope"
	"github.com/abolfazl/w-ui/internal/wgconf"
	"github.com/abolfazl/w-ui/internal/wgkey"
	"github.com/abolfazl/w-ui/internal/xraykey"
)

// Validation errors. The API maps these to 400 rather than 500.
var (
	ErrInvalid       = fault.ErrInvalid
	ErrNotFound      = fault.ErrNotFound
	ErrDeviceLimit   = errors.New("service: device limit reached")
	ErrPoolExhausted = errors.New("service: no addresses left on this interface")
)

// Interfaces manages server-side listening endpoints.
type Interfaces struct {
	db    *gorm.DB
	pools *ipam.Pools

	// Teardown takes a tunnel's live device down, for a deletion and for a
	// change that has to bring it up again as new. Set by the panel; a CLI
	// or a test that has no data plane leaves it nil.
	Teardown func(ctx context.Context, iface *model.Interface)
	log      *slog.Logger

	// live is what each file is moving now (SetLive); nil for a CLI.
	live Live
	// remote is the panels used as nodes (SetRemote); nil for a CLI.
	remote RemotePanels
	// panelCert is the panel's own certificate (SetPanelCert).
	panelCert PanelCert
}

// NewInterfaces builds the interface service.
func NewInterfaces(db *gorm.DB, pools *ipam.Pools, log *slog.Logger) *Interfaces {
	return &Interfaces{db: db, pools: pools, log: log}
}

// CreateInterfaceInput describes a new interface.
type CreateInterfaceInput struct {
	// Xray is the inbound to make on a 3x-ui or Pasarguard node, which is
	// all a tunnel on one of those is.
	Xray *XrayInboundInput `json:"xray,omitempty"`

	// XrayNative is a native xray inbound this panel serves itself, for a
	// ProtocolXrayNative tunnel. Distinct from Xray above, which is a foreign
	// node's inbound.
	XrayNative *model.XrayParams `json:"xrayNative,omitempty"`

	// Hysteria2 is a Hysteria2 inbound this panel serves through its own
	// sing-box engine, for a ProtocolHysteria2 tunnel.
	Hysteria2 *model.Hysteria2Params `json:"hysteria2,omitempty"`

	// TUIC is a TUIC inbound this panel serves through its own sing-box engine,
	// for a ProtocolTUIC tunnel.
	TUIC *model.TUICParams `json:"tuic,omitempty"`

	// AnyTLS is an AnyTLS inbound this panel serves through its own sing-box
	// engine, for a ProtocolAnyTLS tunnel.
	AnyTLS *model.AnyTLSParams `json:"anytls,omitempty"`

	// ShadowTLS is a ShadowTLS inbound this panel serves through its own
	// sing-box engine, for a ProtocolShadowTLS tunnel.
	ShadowTLS *model.ShadowTLSParams `json:"shadowtls,omitempty"`

	// MASQUE is a MASQUE inbound this panel serves through its own MASQUE
	// engine, for a ProtocolMASQUE tunnel.
	MASQUE *model.MASQUEParams `json:"masque,omitempty"`

	Name         string              `json:"name"`
	Protocol     model.Protocol      `json:"protocol"`
	ListenPort   int                 `json:"listenPort"`
	Subnet       string              `json:"subnet"`
	EndpointHost string              `json:"endpointHost"`
	MTU          int                 `json:"mtu"`
	DNS          string              `json:"dns"`
	NATInterface string              `json:"natInterface"`
	Mode         model.InterfaceMode `json:"mode"`

	// NodeID is the server this tunnel runs on. Zero means this one.
	//
	// A tunnel on another node is programmed by the panel running there, not by
	// this one: this panel pushes it the interface and the peers, and that
	// panel's own reconciler takes them to its kernel.
	NodeID uint `json:"nodeId"`

	// Transport is udp or tcp for OpenVPN, and udp, veil, anchor,
	// drift, relay or bare for WireGuard. A WireGuard tunnel stays on plain UDP at its port whatever
	// it is; a stealth transport adds a second way to it, on TransportPort.
	//
	// It is worth exposing because TCP on 443 is what gets through a network
	// that inspects traffic and drops what it does not recognise: to anything
	// watching, the connection is a machine talking HTTPS to a web server.
	// It costs throughput, which is why UDP stays the default, and it is the
	// answer only when UDP is being blocked.
	Transport string `json:"transport"`

	// Enabled lets a tunnel be created switched off, so it can be prepared
	// before anyone is put on it. Absent means enabled, which is what someone
	// filling in this form almost always wants.
	Enabled *bool `json:"enabled"`

	// DataLimitBytes caps the inbound's own total transfer; ResetCycle renews
	// that cap by the period; ExpiresAtMs ends the inbound's life (a Unix
	// millisecond stamp, 0 for never); and PreserveClientTraffic keeps each
	// device's figures across a reset. All zero/empty leave the tunnel uncapped
	// and unexpiring, as every tunnel was before these existed. Interface-level,
	// but surfaced in the form only for the native xray inbound for now.
	DataLimitBytes        uint64           `json:"dataLimitBytes"`
	ResetCycle            model.ResetCycle `json:"resetCycle"`
	ExpiresAtMs           int64            `json:"expiresAtMs"`
	PreserveClientTraffic bool             `json:"preserveClientTraffic"`

	// PSK is an L2TP tunnel's IPsec pre-shared key. Left empty, one is
	// generated.
	PSK string `json:"psk"`

	// L2TPPlain also accepts L2TP without IPsec on an L2TP tunnel, for
	// routers whose client has none.
	L2TPPlain bool `json:"l2tpPlain"`

	// IKEv2Modes are the ways into an IKEv2 tunnel: mschapv2, psk, rsa and
	// eap-tls. None given is all four.
	IKEv2Modes []string `json:"ikev2Modes"`

	// OpenConnect is an OpenConnect tunnel's own settings.
	OpenConnect *OpenConnectInput `json:"openconnect"`

	// AWG is an AmneziaWG tunnel's obfuscation profile as the form shows it,
	// drawn by the panel (DrawAWG) and perhaps changed by the operator. None
	// given, one is drawn here, of AWGLevel: modern (the default) or classic.
	AWG      *model.AWGParams `json:"awg"`
	AWGLevel string           `json:"awgLevel"`

	// WGAdvanced is a WireGuard tunnel's optional client-config overrides:
	// keepalive, AllowedIPs and a separate client MTU. Omitted leaves every
	// client on the defaults.
	WGAdvanced *model.WGAdvancedParams `json:"wgAdvanced"`

	// TransportPort is where a WireGuard tunnel's stealth transport listens.
	TransportPort int `json:"transportPort"`
	// TransportWS is anchor's, drift's, relay's or bare's name,
	// path and decoy, when Transport is one of them.
	TransportWS *WSSettings `json:"transportWs"`
}

// Create validates and stores a new interface, generating the server key pair
// for WireGuard and an obfuscation profile when the mode calls for one.
// panelName is what a node of another panel is called to an operator.
func panelName(k model.NodeKind) string {
	if k == model.KindPG {
		return "Pasarguard"
	}
	return "3x-ui"
}

func (s *Interfaces) Create(ctx context.Context, in CreateInterfaceInput) (*model.Interface, error) {
	if err := refuseMachineHooks(ctx, in.WGAdvanced); err != nil {
		return nil, err
	}
	node, err := s.resolveNode(ctx, in.NodeID)
	if err != nil {
		return nil, err
	}
	if node.Kind == model.KindXUI || node.Kind == model.KindPG {
		return s.createXray(ctx, node, in)
	}
	// A port check asks this machine what is listening on it. That answer says
	// nothing about another server, so on a remote node it is skipped rather
	// than being a check that looks like one and is not.
	// A native xray inbound has no overlay the operator cares about: xray meters
	// each device by its email, not an address, so the subnet, MTU, DNS and NAT
	// device are internal bookkeeping. The panel fills them itself and the form
	// never shows them, unlike a WireGuard or OpenVPN tunnel where they matter.
	if err := s.assignXrayAddressing(ctx, node.ID, &in); err != nil {
		return nil, err
	}
	if err := s.validate(&in, node.Kind == model.KindLocal); err != nil {
		return nil, err
	}
	nodeID := node.ID

	// A name already used on this node is a mistake somebody can fix, and until
	// now it reached the database and came back as "constraint failed: UNIQUE
	// constraint failed: interfaces.node_id, interfaces.name (2067)" — reported
	// to the operator as an internal error, which is both alarming and useless.
	var clash int64
	if err := s.db.WithContext(ctx).Model(&model.Interface{}).
		Where("node_id = ? AND name = ?", nodeID, in.Name).Count(&clash).Error; err != nil {
		return nil, fmt.Errorf("service: check interface name: %w", err)
	}
	if clash > 0 {
		return nil, invalidField("name", "a tunnel called %q already exists on %s",
			in.Name, node.Name)
	}
	if err := s.checkSubnetFree(ctx, nodeID, 0, in.Subnet); err != nil {
		return nil, err
	}
	if in.Protocol.ByAgent() {
		if err := s.checkPPPPlace(ctx, node, in.Protocol, 0); err != nil {
			return nil, err
		}
	}
	if err := s.checkPortClash(ctx, nodeID, 0, in.ListenPort, in.networks()); err != nil {
		return nil, err
	}

	var stealthParams model.StealthParams
	if in.Protocol == model.ProtocolWireGuard {
		want := model.StealthParams{Transport: in.Transport, Port: in.TransportPort}
		if in.TransportWS != nil {
			in.TransportWS.apply(&want)
		}
		if stealthParams, err = s.checkStealth(ctx, nodeID, 0, in.Mode, in.ListenPort, want, 0, node.Kind == model.KindLocal); err != nil {
			return nil, err
		}
	} else if in.TransportPort != 0 {
		return nil, invalidField("transportPort", "only a WireGuard tunnel's stealth transport takes a port of its own")
	}

	iface := model.Interface{
		Name:         in.Name,
		NodeID:       nodeID,
		Protocol:     in.Protocol,
		ListenPort:   in.ListenPort,
		Subnet:       in.Subnet,
		EndpointHost: in.EndpointHost,
		MTU:          in.MTU,
		DNS:          in.DNS,
		NATInterface: in.NATInterface,
		Mode:         in.Mode,
		Enabled:      in.Enabled == nil || *in.Enabled,
		Stealth:      model.JSON(stealthParams),

		DataLimitBytes:        in.DataLimitBytes,
		ResetCycle:            in.ResetCycle,
		PreserveClientTraffic: in.PreserveClientTraffic,
	}
	if iface.ResetCycle == "" {
		iface.ResetCycle = model.ResetNone
	}
	if !iface.ResetCycle.Valid() {
		return nil, invalidField("resetCycle", "unknown traffic reset cycle %q", iface.ResetCycle)
	}
	if in.ExpiresAtMs > 0 {
		t := time.UnixMilli(in.ExpiresAtMs).UTC()
		iface.ExpiresAt = &t
	}

	if in.Protocol == model.ProtocolWireGuard {
		pair, err := wgkey.NewPair()
		if err != nil {
			return nil, err
		}
		iface.PrivateKey = pair.Private.String()
		iface.PublicKey = pair.Public.String()

		if in.Mode == model.ModeAmnezia {
			p, err := s.awgForNew(ctx, node, in)
			if err != nil {
				return nil, err
			}
			iface.AWG = model.JSON(p)
		}
		if in.WGAdvanced != nil {
			iface.WGAdvanced = model.JSON(*in.WGAdvanced)
		}
	} else if in.Protocol == model.ProtocolL2TP {
		// The key every device types in beside its own sign-in. Handed to
		// every customer, so it opens the IPsec half for them and nothing
		// more: who they are is their username and password.
		psk := in.PSK
		if psk == "" {
			var err error
			if psk, err = ovpnconf.NewSecret(24); err != nil {
				return nil, err
			}
		}
		iface.L2TP = model.JSON(model.L2TPParams{PSK: psk, AllowPlain: in.L2TPPlain})
		if in.L2TPPlain {
			s.log.Warn("L2TP without IPsec is accepted on this tunnel; those sessions are not encrypted",
				"interface", in.Name)
		}
	} else if in.Protocol == model.ProtocolOpenConnect {
		// The certificate is made or taken here, so the tunnel opens with
		// one; the reconciler's pass keeps it current.
		p, err := newOpenConnectParams(in.EndpointHost, in.OpenConnect, node.Kind == model.KindLocal, s.panelCert)
		if err != nil {
			return nil, err
		}
		iface.OpenConnect = model.JSON(p)
	} else if in.Protocol == model.ProtocolIKEv2 {
		// Its own authority and the server's certificate, made here; each
		// device's is issued on the reconciler's pass (EnsureIKEv2Certs).
		p, err := newIKEv2Params(in.Name, in.EndpointHost, in.IKEv2Modes)
		if err != nil {
			return nil, err
		}
		iface.IKEv2 = model.JSON(p)
	} else if in.Protocol == model.ProtocolPPTP {
		// Nothing of its own: a sign-in per device, and pppd's MPPE.
		s.log.Warn("a PPTP tunnel was made; its encryption has been broken for years",
			"interface", in.Name)
	} else if in.Protocol == model.ProtocolXrayNative {
		// The inbound was shaped and checked in validate; here the panel fills
		// what only it can: a Reality inbound's x25519 key pair and a short id.
		// The private key stays on the server; the public key goes to clients.
		p := *in.XrayNative
		if err := drawXrayKeys(&p); err != nil {
			return nil, err
		}
		if err := p.Validate(); err != nil {
			return nil, invalidField("xrayNative", "%s", err)
		}
		if err := s.checkXrayPanelCert(p, in.EndpointHost, node.Kind == model.KindLocal); err != nil {
			return nil, err
		}
		iface.Xray = model.JSON(p)
	} else if in.Protocol == model.ProtocolHysteria2 {
		// The inbound was shaped and checked in validate; here the panel fills
		// what only it can: a self-signed certificate for the TLS face, and the
		// salamander obfs password when that layer is on.
		p := *in.Hysteria2
		if err := drawSingboxSecrets(&p, iface.EndpointHost); err != nil {
			return nil, err
		}
		iface.Hysteria2 = model.JSON(p)
	} else if in.Protocol == model.ProtocolTUIC {
		// The inbound was shaped and checked in validate; here the panel draws
		// the self-signed certificate for the TLS face. A device's UUID and its
		// derived password are per-account, drawn when the device is made.
		p := *in.TUIC
		if err := drawSingboxCert(&p.TLS, iface.EndpointHost); err != nil {
			return nil, err
		}
		iface.TUIC = model.JSON(p)
	} else if in.Protocol == model.ProtocolAnyTLS {
		// The inbound was shaped and checked in validate; here the panel draws
		// the self-signed certificate for the TLS face. A device's password is
		// per-account, drawn when the device is made.
		p := *in.AnyTLS
		if err := drawSingboxCert(&p.TLS, iface.EndpointHost); err != nil {
			return nil, err
		}
		iface.AnyTLS = model.JSON(p)
	} else if in.Protocol == model.ProtocolShadowTLS {
		// The inbound was shaped and checked in validate; here the panel draws
		// the shared cover password and the inner Shadowsocks server key. A
		// device's inner key is per-account, drawn when the device is made.
		p := *in.ShadowTLS
		if err := drawShadowTLSSecrets(&p); err != nil {
			return nil, err
		}
		iface.ShadowTLS = model.JSON(p)
	} else if in.Protocol == model.ProtocolMASQUE {
		// The inbound was shaped and checked in validate; here the panel draws
		// the self-signed certificate for the HTTP/3 face. A device's Basic-auth
		// credentials are per-account: its MasqueName and its account's Secret,
		// drawn when the device is made.
		p := *in.MASQUE
		if err := drawMasqueCert(&p.TLS, iface.EndpointHost); err != nil {
			return nil, err
		}
		iface.MASQUE = model.JSON(p)
	} else {
		// Every interface gets its own certificate authority, generated here
		// rather than by easy-rsa so that the interface row is the only place
		// this material is stored. Leaving duplicate-cn off is what makes one
		// credential mean one session: a second login evicts the first, so the
		// device limit is enforced by the protocol rather than policed after
		// the fact.
		params, err := ovpnconf.NewPKI(iface.Name)
		if err != nil {
			return nil, err
		}
		if in.Transport != "" {
			params.Transport = in.Transport
		}
		iface.OpenVPN = model.JSON(params)
	}

	enabled := iface.Enabled
	if err := database.CreateKeepingSwitch(s.db.WithContext(ctx), &iface, enabled); err != nil {
		return nil, fmt.Errorf("service: create interface: %w", err)
	}
	iface.Enabled = enabled
	if _, err := s.pools.Add(iface.ID, iface.Subnet); err != nil {
		return nil, err
	}

	s.log.Info("interface created",
		"name", iface.Name, "protocol", iface.Protocol,
		"port", iface.ListenPort, "subnet", iface.Subnet, "mode", iface.Mode)
	return &iface, nil
}

// resolveNode finds the server a tunnel is being created on.
//
// Zero means this one, which is what every caller that predates nodes sends and
// what the form sends when there is only one server to choose from.
func (s *Interfaces) resolveNode(ctx context.Context, id uint) (*model.Node, error) {
	if id == 0 {
		var local model.Node
		if err := s.db.WithContext(ctx).Where("kind = ?", model.KindLocal).
			Order("id").First(&local).Error; err != nil {
			return nil, fmt.Errorf("service: load the local node: %w", err)
		}
		return &local, nil
	}

	var node model.Node
	if err := s.db.WithContext(ctx).First(&node, id).Error; err != nil {
		return nil, invalidField("nodeId", "there is no server with id %d", id)
	}
	if !node.Enabled {
		return nil, invalidField("nodeId",
			"%s is switched off; turn it on before putting a tunnel on it", node.Name)
	}
	// Deliberately not a reachability check. A node that is briefly down should
	// not stop an operator preparing a tunnel on it; the sync loop will carry
	// it over when the node answers again.
	return &node, nil
}

func (s *Interfaces) validate(in *CreateInterfaceInput, checkPort bool) error {
	local := checkPort
	in.Name = strings.TrimSpace(in.Name)
	in.EndpointHost = strings.TrimSpace(in.EndpointHost)

	if err := checkIfaceName(in.Name); err != nil {
		return err
	}
	if !in.Protocol.Valid() {
		return invalidField("protocol", "unknown protocol %q", in.Protocol)
	}
	if !backend.Supports(in.Protocol) {
		return invalidField("protocol", "no driver available for %q on this server", in.Protocol)
	}
	shared, err := checkProtocolSettings(in)
	if err != nil {
		return err
	}
	if shared {
		checkPort = false
	}
	if err := checkListenPort(in, checkPort, local); err != nil {
		return err
	}
	if err := checkAddressing(in); err != nil {
		return err
	}
	return checkMode(in)
}

// checkProtocolSettings checks what belongs to one protocol -- its standard
// port, its key, its subnet, its ways of signing in -- and that nothing of
// one is set on another. shared is a protocol whose ports are held on
// purpose by a daemon the panel already runs, so not checked as free.
func checkProtocolSettings(in *CreateInterfaceInput) (shared bool, err error) {
	shared, err = checkVPNTunnelSettings(in)
	if err != nil {
		return false, err
	}
	if err := checkProxyTunnelSettings(in); err != nil {
		return false, err
	}
	return shared, nil
}

// checkVPNTunnelSettings validates and defaults the address-based VPN tunnels
// (L2TP, PPTP, IKEv2, OpenConnect) and refuses their settings on other
// protocols. It reports whether the tunnel shares strongSwan, which IKEv2 does.
func checkVPNTunnelSettings(in *CreateInterfaceInput) (shared bool, err error) {
	if in.Protocol == model.ProtocolL2TP {
		// The clients built into Windows, macOS and iOS use 1701 inside
		// IPsec on 500 and 4500, with no setting for any of them; another
		// port is redirected to it, for the routers that take one.
		if in.ListenPort == 0 {
			in.ListenPort = l2tpconf.PortL2TP
		}
		if in.PSK != "" {
			if err := l2tpconf.CheckPSK(in.PSK); err != nil {
				return false, invalidField("psk", "the pre-shared key is %d to %d printable characters, with no spaces, quotes, # or backslash", l2tpconf.MinPSK, l2tpconf.MaxPSK)
			}
		}
		if p, err := netip.ParsePrefix(in.Subnet); err == nil {
			if err := checkL2TPSubnet(p); err != nil {
				return false, err
			}
		}
	} else if in.Protocol == model.ProtocolPPTP {
		// Every client built into a router or a computer dials TCP 1723;
		// another port is redirected to it, for those that take one.
		if in.ListenPort == 0 {
			in.ListenPort = l2tpconf.PortPPTP
		}
		if p, err := netip.ParsePrefix(in.Subnet); err == nil {
			if err := checkL2TPSubnet(p); err != nil {
				return false, err
			}
		}
	} else if in.Protocol == model.ProtocolIKEv2 {
		// IKE is on UDP 500 and 4500, in the same strongSwan an L2TP tunnel
		// on this server uses, so they are not checked as free --
		// strongSwan holding them is how it should be. Another port is
		// redirected to 4500, for the strongSwan app, which takes one.
		if in.ListenPort == 0 {
			in.ListenPort = l2tpconf.PortIKE
		}
		shared = true
		if _, err := ikev2Modes(in.IKEv2Modes); err != nil {
			return false, err
		}
		if p, err := netip.ParsePrefix(in.Subnet); err == nil {
			if err := checkL2TPSubnet(p); err != nil {
				return false, err
			}
		}
	}
	if in.Protocol == model.ProtocolOpenConnect {
		// Any port: 443 by default, where it looks like the web; TLS on
		// TCP and, with DTLS, the same number on UDP.
		if in.ListenPort == 0 {
			in.ListenPort = 443
		}
		if p, err := netip.ParsePrefix(in.Subnet); err == nil {
			if err := checkL2TPSubnet(p); err != nil {
				return false, err
			}
		}
		if in.OpenConnect != nil && in.OpenConnect.CamouflageSecret != nil {
			if s := strings.TrimSpace(*in.OpenConnect.CamouflageSecret); s != "" {
				if err := occonf.CheckCamouflage(s); err != nil {
					return false, invalidField("openconnect.camouflageSecret", "the camouflage secret is %d to %d letters and digits", occonf.MinCamouflage, occonf.MaxCamouflage)
				}
			}
		}
	} else if in.OpenConnect != nil {
		return false, invalidField("openconnect", "these settings apply to OpenConnect tunnels only")
	}
	if in.Protocol != model.ProtocolIKEv2 && len(in.IKEv2Modes) > 0 {
		return false, invalidField("ikev2Modes", "ways of signing in apply to IKEv2 tunnels only")
	}
	if in.Protocol != model.ProtocolL2TP && in.PSK != "" {
		return false, invalidField("psk", "a pre-shared key applies to L2TP tunnels only")
	} else if in.Protocol != model.ProtocolL2TP && in.L2TPPlain {
		return false, invalidField("l2tpPlain", "L2TP without IPsec applies to L2TP tunnels only")
	}
	return shared, nil
}

// checkProxyTunnelSettings validates, defaults and normalizes the
// sing-box-family proxy tunnels (native xray, Hysteria2, TUIC, AnyTLS,
// ShadowTLS, MASQUE), and refuses each one's settings on any other protocol.
// Only the shape is checked here; the panel draws the keys and certificates in
// Create.
func checkProxyTunnelSettings(in *CreateInterfaceInput) error {
	if in.Protocol == model.ProtocolXrayNative {
		// Any port: 443 by default, where a VLESS inbound behind Reality or
		// TLS looks like the web.
		if in.ListenPort == 0 {
			in.ListenPort = 443
		}
		if in.XrayNative == nil {
			in.XrayNative = &model.XrayParams{}
		}
		in.XrayNative.Normalize()
		// The shape only: a Reality inbound's key pair is the panel's to
		// generate in Create, not the operator's to supply.
		if err := in.XrayNative.ValidateShape(); err != nil {
			return invalidField("xrayNative", "%s", err)
		}
	} else if in.XrayNative != nil {
		return invalidField("xrayNative", "native xray settings apply to an xray tunnel only")
	}

	if in.Protocol == model.ProtocolHysteria2 {
		// Hysteria2 rides QUIC on UDP; 443 by default, where it looks like
		// ordinary HTTP/3 web traffic.
		if in.ListenPort == 0 {
			in.ListenPort = 443
		}
		if in.Hysteria2 == nil {
			in.Hysteria2 = &model.Hysteria2Params{}
		}
		in.Hysteria2.Normalize()
		// The shape only: the certificate and obfs password are the panel's to
		// draw in Create.
		if err := in.Hysteria2.ValidateShape(); err != nil {
			return invalidField("hysteria2", "%s", err)
		}
	} else if in.Hysteria2 != nil {
		return invalidField("hysteria2", "Hysteria2 settings apply to a Hysteria2 tunnel only")
	}

	if in.Protocol == model.ProtocolTUIC {
		// TUIC rides QUIC on UDP, like Hysteria2; 443 by default, where it looks
		// like ordinary HTTP/3 web traffic.
		if in.ListenPort == 0 {
			in.ListenPort = 443
		}
		if in.TUIC == nil {
			in.TUIC = &model.TUICParams{}
		}
		in.TUIC.Normalize()
		// The shape only: the certificate is the panel's to draw in Create.
		if err := in.TUIC.ValidateShape(); err != nil {
			return invalidField("tuic", "%s", err)
		}
	} else if in.TUIC != nil {
		return invalidField("tuic", "TUIC settings apply to a TUIC tunnel only")
	}

	if in.Protocol == model.ProtocolAnyTLS {
		// AnyTLS is a TLS stream on TCP; 443 by default, where it looks like an
		// ordinary HTTPS server.
		if in.ListenPort == 0 {
			in.ListenPort = 443
		}
		if in.AnyTLS == nil {
			in.AnyTLS = &model.AnyTLSParams{}
		}
		in.AnyTLS.Normalize()
		// The shape only: the certificate is the panel's to draw in Create.
		if err := in.AnyTLS.ValidateShape(); err != nil {
			return invalidField("anytls", "%s", err)
		}
	} else if in.AnyTLS != nil {
		return invalidField("anytls", "AnyTLS settings apply to an AnyTLS tunnel only")
	}

	if in.Protocol == model.ProtocolShadowTLS {
		// ShadowTLS presents a TLS handshake on TCP; 443 by default, where it
		// looks like an ordinary HTTPS server.
		if in.ListenPort == 0 {
			in.ListenPort = 443
		}
		if in.ShadowTLS == nil {
			in.ShadowTLS = &model.ShadowTLSParams{}
		}
		in.ShadowTLS.Normalize()
		// The shape only: the cover password and server key are the panel's to
		// draw in Create.
		if err := in.ShadowTLS.ValidateShape(); err != nil {
			return invalidField("shadowtls", "%s", err)
		}
	} else if in.ShadowTLS != nil {
		return invalidField("shadowtls", "ShadowTLS settings apply to a ShadowTLS tunnel only")
	}

	if in.Protocol == model.ProtocolMASQUE {
		// MASQUE rides HTTP/3 over QUIC on UDP; 443 by default, where it looks
		// like ordinary HTTP/3 web traffic.
		if in.ListenPort == 0 {
			in.ListenPort = 443
		}
		if in.MASQUE == nil {
			in.MASQUE = &model.MASQUEParams{}
		}
		in.MASQUE.Normalize()
		// The shape only: the certificate is the panel's to draw in Create.
		if err := in.MASQUE.ValidateShape(); err != nil {
			return invalidField("masque", "%s", err)
		}
	} else if in.MASQUE != nil {
		return invalidField("masque", "MASQUE settings apply to a MASQUE tunnel only")
	}
	return nil
}

// checkListenPort checks the tunnel's port and transport, and, on this
// server, that nothing else holds them.
func checkListenPort(in *CreateInterfaceInput, checkPort, local bool) error {
	if in.ListenPort < 1 || in.ListenPort > 65535 {
		return invalidField("listenPort", "listen port %d is out of range", in.ListenPort)
	}
	// Only OpenVPN and WireGuard have a choice of transport; accepting the
	// field elsewhere would be accepting a setting that does nothing.
	switch in.Protocol {
	case model.ProtocolOpenVPN:
		switch in.Transport {
		case "", "udp", "tcp":
		default:
			return invalidField("transport", "transport must be udp or tcp, not %q", in.Transport)
		}
	case model.ProtocolWireGuard:
		if err := checkWireGuardTransport(in.Transport); err != nil {
			return err
		}
	default:
		if in.Transport != "" {
			return invalidField("transport", "only OpenVPN and WireGuard have a choice of transport")
		}
	}

	// Checked here rather than discovered later. A tunnel on a port something
	// else already holds is created, reported as configured, and simply never
	// reachable — the kind of failure that is only ever found by a customer.
	//
	// Checked against the transport this interface will actually use: UDP 443
	// being free says nothing about TCP 443, which is the port most worth
	// asking about because a web server is so often already on it.
	networks := in.networks()
	proto := networks[0]
	if checkPort && in.Protocol == model.ProtocolXrayNative && len(networks) > 1 {
		// Shadowsocks takes the same number on UDP.
		if err := checkPortFree(in.ListenPort, networks[1]); err != nil {
			return &FieldError{Field: "listenPort", Err: err}
		}
	}
	if checkPort && in.Protocol == model.ProtocolOpenConnect && (in.OpenConnect == nil || in.OpenConnect.DTLS == nil || *in.OpenConnect.DTLS) {
		// DTLS takes the same number on UDP.
		if err := checkPortFree(in.ListenPort, "udp"); err != nil {
			return &FieldError{Field: "listenPort", Err: fmt.Errorf("%w; OpenConnect's DTLS needs UDP %d too, or turn DTLS off", err, in.ListenPort)}
		}
	}
	if err := checkAlternatePort(in.Protocol, in.ListenPort); err != nil {
		return err
	}
	if std, ok := StandardPort(in.Protocol); ok && in.ListenPort != std && local {
		// The tunnel's own port, which nothing may hold: the daemon's
		// standard one is checked below as it always was.
		if err := checkPortFree(in.ListenPort, proto); err != nil {
			return &FieldError{Field: "listenPort", Err: err}
		}
	}
	if checkPort {
		port := in.ListenPort
		if std, ok := StandardPort(in.Protocol); ok {
			port = std
		}
		if err := checkPortFree(port, proto); err != nil {
			if in.Protocol == model.ProtocolL2TP {
				return &FieldError{Field: "listenPort", Err: fmt.Errorf(
					"%w; L2TP needs UDP 1701 and nothing else can hold it -- an xl2tpd already running on this server would", err)}
			}
			if in.Protocol == model.ProtocolPPTP {
				return &FieldError{Field: "listenPort", Err: fmt.Errorf(
					"%w; PPTP needs TCP 1723 and nothing else can hold it -- a pptpd already running on this server would", err)}
			}
			return &FieldError{Field: "listenPort", Err: err}
		}
	}
	return nil
}

// checkAddressing checks where clients dial and what the tunnel hands them,
// and fills in the defaults.
func checkAddressing(in *CreateInterfaceInput) error {
	if in.EndpointHost == "" {
		return invalidField("endpointHost", "endpoint host is required; it is what clients dial")
	}
	if err := checkEndpointHost(in.EndpointHost); err != nil {
		return err
	}
	if err := checkDNSList(in.DNS); err != nil {
		return err
	}
	if err := checkNetDevice(in.NATInterface); err != nil {
		return err
	}
	if _, err := netip.ParsePrefix(in.Subnet); err != nil {
		return invalidField("subnet", "subnet %q: %v", in.Subnet, err)
	}
	if in.MTU == 0 {
		in.MTU = 1420
		if in.Protocol == model.ProtocolMASQUE {
			// Inside QUIC datagrams, which 1420 does not fit.
			in.MTU = 1280
		}
		if in.Protocol.IsPPP() {
			in.MTU = l2tpconf.DefaultMTU
		}
		if in.Protocol == model.ProtocolOpenConnect {
			in.MTU = occonf.DefaultMTU
		}
	}
	if err := checkMTU(in.Protocol, in.MTU); err != nil {
		return err
	}
	if in.DNS == "" {
		in.DNS = "1.1.1.1"
	}
	if in.NATInterface == "" {
		in.NATInterface = "eth0"
	}
	if in.WGAdvanced != nil {
		if in.Protocol != model.ProtocolWireGuard {
			return invalidField("wgAdvanced", "advanced WireGuard options apply to WireGuard tunnels only")
		}
		if err := checkWGAdvanced(in.WGAdvanced); err != nil {
			return err
		}
	}
	return nil
}

// checkMode checks the WireGuard flavour.
func checkMode(in *CreateInterfaceInput) error {
	switch in.Mode {
	case "":
		in.Mode = model.ModeStandard
	case model.ModeStandard, model.ModeAmnezia:
	default:
		return invalidField("mode", "unknown mode %q", in.Mode)
	}
	if in.Mode == model.ModeAmnezia && in.Protocol != model.ProtocolWireGuard {
		return invalidField("mode", "AmneziaWG mode applies to WireGuard only")
	}
	return nil
}

// List returns every interface.
func (s *Interfaces) List(ctx context.Context) ([]model.Interface, error) {
	var out []model.Interface
	if err := s.db.WithContext(ctx).Order("id").Find(&out).Error; err != nil {
		return nil, fmt.Errorf("service: list interfaces: %w", err)
	}
	return out, nil
}

// Get loads one interface.
func (s *Interfaces) Get(ctx context.Context, id uint) (*model.Interface, error) {
	var iface model.Interface
	err := s.db.WithContext(ctx).First(&iface, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: interface %d", ErrNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("service: load interface: %w", err)
	}
	return &iface, nil
}

// Profile is the one OpenVPN file every customer on this tunnel uses.
//
// An OpenVPN profile carries nothing about who is connecting: the certificate
// authority, the addresses and the cipher belong to the tunnel, and the
// customer is settled at connect time by the username and password they type.
// So there is one file per tunnel, handed out once, and selling somebody access
// is creating them credentials rather than generating them a file.
//
// That is also what makes taking access away work. Deleting a customer removes
// their credentials; the file they still have on their phone connects to
// nothing, and nobody else's file has to change.
//
// WireGuard has no equivalent — its profile carries the device's own private
// key — so this is refused there rather than returning something misleading.
func (s *Interfaces) Profile(ctx context.Context, id uint) (name, body string, err error) {
	iface, err := s.Get(ctx, id)
	if err != nil {
		return "", "", err
	}
	if iface.Protocol != model.ProtocolOpenVPN {
		return "", "", fmt.Errorf(
			"%w: a WireGuard profile is per device, because it carries that device's own key",
			ErrInvalid)
	}

	var hosts []model.Host
	if err := s.db.WithContext(ctx).
		Where("interface_id = ? AND enabled = ?", iface.ID, true).
		Order("priority, id").Find(&hosts).Error; err != nil {
		return "", "", fmt.Errorf("service: read hosts: %w", err)
	}
	iface.Hosts = hosts

	return iface.Name + ".ovpn", ovpnconf.RenderProfile(iface), nil
}

// Load is what an interface is carrying: how many customers sit on it, how many
// devices they hold, and how much they have used between them.
type Load struct {
	Clients   int64  `json:"clients"`
	Devices   int64  `json:"devices"`
	UsedBytes uint64 `json:"usedBytes"`
	UpBytes   uint64 `json:"upBytes"`
	DownBytes uint64 `json:"downBytes"`
	// How the customers on it are doing, the way the classic panel counts them beside
	// an inbound: enabled, switched off, out of traffic or time, and seen
	// in the last few minutes.
	Active   int64 `json:"active"`
	Disabled int64 `json:"disabled"`
	Depleted int64 `json:"depleted"`
	Online   int64 `json:"online"`
	// Speed is what its files are moving right now, up and down; nil when
	// nothing is.
	Speed *model.Speed `json:"speed"`
}

// SetLive gives the tunnels' list what each file is moving now; without it
// they are listed without a speed.
func (s *Interfaces) SetLive(l Live) { s.live = l }

// Loads returns per-interface totals, keyed by interface id.
//
// This is two grouped queries rather than a query per interface: a panel with
// several interfaces should not pay a round trip for each one every time the
// list is drawn.
func (s *Interfaces) Loads(ctx context.Context) (map[uint]Load, error) {
	out := map[uint]Load{}

	var counts []struct {
		InterfaceID uint
		Clients     int64
		Devices     int64
	}
	err := s.db.WithContext(ctx).Model(&model.Account{}).
		Select("interface_id, COUNT(DISTINCT client_id) AS clients, COUNT(*) AS devices").
		Group("interface_id").
		Scan(&counts).Error
	if err != nil {
		return nil, fmt.Errorf("service: count interface load: %w", err)
	}
	for _, c := range counts {
		out[c.InterfaceID] = Load{Clients: c.Clients, Devices: c.Devices}
	}

	// A tunnel's traffic is the sum of its own files' counters: a customer
	// on two tunnels spends one allowance, but each tunnel is charged with
	// what crossed it and no more. The customers' states are counted once
	// per customer on the tunnel.
	var usage []struct {
		InterfaceID uint
		Up          uint64
		Down        uint64
	}
	err = s.db.WithContext(ctx).Model(&model.Account{}).
		Select("interface_id, COALESCE(SUM(up_bytes), 0) AS up, COALESCE(SUM(down_bytes), 0) AS down").
		Group("interface_id").
		Scan(&usage).Error
	if err != nil {
		return nil, fmt.Errorf("service: sum interface traffic: %w", err)
	}
	for _, u := range usage {
		l := out[u.InterfaceID]
		l.UpBytes, l.DownBytes, l.UsedBytes = u.Up, u.Down, u.Up+u.Down
		out[u.InterfaceID] = l
	}

	var states []struct {
		InterfaceID uint
		Active      int64
		Disabled    int64
		Depleted    int64
	}
	err = s.db.WithContext(ctx).
		Table("(?) AS a", s.db.Model(&model.Account{}).
			Select("DISTINCT client_id, interface_id")).
		Joins("JOIN clients c ON c.id = a.client_id").
		Select("a.interface_id AS interface_id, " +
			"SUM(CASE WHEN c.status = 'active' THEN 1 ELSE 0 END) AS active, " +
			"SUM(CASE WHEN c.status = 'disabled' THEN 1 ELSE 0 END) AS disabled, " +
			"SUM(CASE WHEN c.status IN ('expired','exhausted') THEN 1 ELSE 0 END) AS depleted").
		Group("a.interface_id").
		Scan(&states).Error
	if err != nil {
		return nil, fmt.Errorf("service: count customer states: %w", err)
	}
	for _, u := range states {
		l := out[u.InterfaceID]
		l.Active, l.Disabled, l.Depleted = u.Active, u.Disabled, u.Depleted
		out[u.InterfaceID] = l
	}

	var online []struct {
		InterfaceID uint
		N           int64
	}
	// UTC, as handshakes are stored. In local time this compared wrong
	// against them whenever the owner set the panel to a zone other than
	// UTC, and every tunnel showed nobody online.
	since := onlineSince()
	paused, err := PausedOperatorIDs(ctx, s.db)
	if err != nil {
		return nil, fmt.Errorf("service: read paused operators: %w", err)
	}
	// A customer under a paused operator is off: not online, however recent
	// their last handshake.
	err = notUnderPaused(s.db.WithContext(ctx).Model(&model.Account{}).
		Joins("JOIN clients c ON c.id = accounts.client_id").
		Select("accounts.interface_id AS interface_id, COUNT(DISTINCT accounts.client_id) AS n").
		Where("accounts.last_handshake > ?", since), "c.", paused).
		Group("accounts.interface_id").Scan(&online).Error
	if err != nil {
		return nil, fmt.Errorf("service: count online: %w", err)
	}
	for _, o := range online {
		l := out[o.InterfaceID]
		l.Online = o.N
		out[o.InterfaceID] = l
	}
	if err := s.fillSpeeds(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// fillSpeeds adds up, per tunnel, what its files are moving right now. Only
// the files moving something are looked up, so a quiet panel asks nothing.
func (s *Interfaces) fillSpeeds(ctx context.Context, out map[uint]Load) error {
	if s.live == nil {
		return nil
	}
	speeds := s.live.FileSpeeds()
	if len(speeds) == 0 {
		return nil
	}
	ids := make([]uint, 0, len(speeds))
	for id := range speeds {
		ids = append(ids, id)
	}
	const batch = 500
	for start := 0; start < len(ids); start += batch {
		var rows []struct {
			ID          uint
			InterfaceID uint
		}
		err := s.db.WithContext(ctx).Model(&model.Account{}).
			Select("id, interface_id").
			Where("id IN ?", ids[start:min(start+batch, len(ids))]).
			Scan(&rows).Error
		if err != nil {
			return fmt.Errorf("service: find the moving files' tunnels: %w", err)
		}
		for _, r := range rows {
			sp := speeds[r.ID]
			l := out[r.InterfaceID]
			if l.Speed == nil {
				l.Speed = &model.Speed{}
			}
			l.Speed.Up += sp.Up
			l.Speed.Down += sp.Down
			out[r.InterfaceID] = l
		}
	}
	return nil
}

// UpdateInterfaceInput carries the fields an operator may change after
// creation. Subnet and protocol are absent on purpose: changing either would
// invalidate every config already handed out.
type UpdateInterfaceInput struct {
	Enabled      *bool   `json:"enabled"`
	EndpointHost *string `json:"endpointHost"`

	// The parts that reach the kernel. Any of them changing reopens the
	// interface -- the reconciler sees a new fingerprint and brings it up
	// again -- and a new subnet moves every account on it to a fresh
	// address, so customers need their configuration again. Allowed anyway:
	// an operator who has to change a port or a range should not have to
	// delete every customer to do it.
	Name         *string              `json:"name"`
	ListenPort   *int                 `json:"listenPort"`
	Subnet       *string              `json:"subnet"`
	Mode         *model.InterfaceMode `json:"mode"`
	MTU          *int                 `json:"mtu"`
	DNS          *string              `json:"dns"`
	NATInterface *string              `json:"natInterface"`

	// Transport switches an OpenVPN tunnel between udp and tcp. Every customer
	// on it needs their configuration again afterwards, so it is not a setting
	// to change idly.
	Transport *string `json:"transport"`

	// PSK replaces an L2TP tunnel's pre-shared key. Every device on it needs
	// the new one, and every session ends when it changes.
	PSK *string `json:"psk"`

	// L2TPPlain turns accepting L2TP without IPsec on or off. Every session
	// on the tunnel ends when it changes.
	L2TPPlain *bool `json:"l2tpPlain"`

	// AWG replaces an AmneziaWG tunnel's obfuscation profile, as the
	// operator typed it; RegenerateAWG draws a new one instead. Either way
	// every customer on the tunnel needs their file again.
	AWG           *model.AWGParams `json:"awg"`
	RegenerateAWG bool             `json:"regenerateAwg"`

	// WGAdvanced replaces a WireGuard tunnel's client-config overrides
	// (keepalive, AllowedIPs, client MTU). Every customer needs their file
	// again afterwards, as with any change to what their config carries.
	WGAdvanced *model.WGAdvancedParams `json:"wgAdvanced"`

	// IKEv2Modes replaces the ways into an IKEv2 tunnel. A device signed in
	// by a way taken away is ended.
	IKEv2Modes *[]string `json:"ikev2Modes"`

	// OpenConnect changes an OpenConnect tunnel's DTLS, camouflage or
	// certificate. Every session ends when it changes, except for a new
	// certificate alone.
	OpenConnect *OpenConnectInput `json:"openconnect"`

	// TransportPort moves a WireGuard tunnel's stealth transport, which
	// Transport chooses. A device needs its file again to use one.
	TransportPort *int `json:"transportPort"`
	// TransportWS replaces anchor's, drift's, relay's or bare's
	// name, path and decoy. An empty path, or cookie, keeps the one there is.
	TransportWS *WSSettings `json:"transportWs"`

	// XrayNative replaces a native xray inbound's settings. The form sends the
	// operator-chosen fields, not the secrets only the panel mints (the Reality
	// keys, the Shadowsocks server key, the VLESS Encryption and ECH keys);
	// those are carried over from the inbound as it stands, so its customers
	// keep connecting, and only a changed shape (a new method, a new ECH cover
	// name, a newly chosen security) draws a fresh one.
	XrayNative *model.XrayParams `json:"xrayNative"`

	// Hysteria2 replaces a Hysteria2 inbound's settings. The form sends the
	// operator-chosen fields, not the certificate or obfs password the panel
	// mints; those are carried over from the inbound as it stands so its
	// customers keep connecting, and drawn fresh only when newly needed.
	Hysteria2 *model.Hysteria2Params `json:"hysteria2"`

	// TUIC replaces a TUIC inbound's settings. Like Hysteria2, the certificate
	// the panel minted is carried over from the inbound as it stands so its
	// customers keep connecting, and drawn fresh only when newly needed.
	TUIC *model.TUICParams `json:"tuic"`

	// AnyTLS replaces an AnyTLS inbound's settings, carrying over the minted
	// certificate the same way.
	AnyTLS *model.AnyTLSParams `json:"anytls"`

	// ShadowTLS replaces a ShadowTLS inbound's settings, carrying over the
	// minted cover password and inner Shadowsocks server key so its customers
	// keep connecting.
	ShadowTLS *model.ShadowTLSParams `json:"shadowtls"`

	// MASQUE replaces a MASQUE inbound's settings, carrying over the minted
	// certificate the same way, so its customers keep connecting.
	MASQUE *model.MASQUEParams `json:"masque"`

	// The inbound's allowance and lifetime, each a pointer so only what is sent
	// changes. ExpiresAtMs is a Unix millisecond stamp: nil leaves the expiry,
	// 0 clears it, a positive value sets it.
	DataLimitBytes        *uint64           `json:"dataLimitBytes"`
	ResetCycle            *model.ResetCycle `json:"resetCycle"`
	ExpiresAtMs           *int64            `json:"expiresAtMs"`
	PreserveClientTraffic *bool             `json:"preserveClientTraffic"`
}

// Update applies changes to an interface.
func (s *Interfaces) Update(ctx context.Context, id uint, in UpdateInterfaceInput) (*model.Interface, error) {
	if err := refuseMachineHooks(ctx, in.WGAdvanced); err != nil {
		return nil, err
	}
	iface, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if iface.Protocol == model.ProtocolXray {
		return nil, fmt.Errorf("%w: %q is an inbound of a 3x-ui or Pasarguard node; change it on that panel, and it is read here within a minute",
			ErrInvalid, iface.Name)
	}

	fields := map[string]any{}
	if in.Enabled != nil {
		fields["enabled"] = *in.Enabled
	}
	if err := s.updateName(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updatePort(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateMode(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	newSubnet, err := s.updateSubnet(ctx, iface, in, fields)
	if err != nil {
		return nil, err
	}
	if err := s.updateLink(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateL2TP(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateOpenConnect(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateIKEv2(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateNetwork(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateTransport(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateStealth(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateXrayNative(ctx, iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateHysteria2(iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateTUIC(iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateAnyTLS(iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateShadowTLS(iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateMASQUE(iface, in, fields); err != nil {
		return nil, err
	}
	if err := s.updateAllowance(in, fields); err != nil {
		return nil, err
	}

	if len(fields) == 0 {
		return iface, nil
	}
	// The old device cannot become the new one: a renamed link keeps its old
	// name, a moved port stays bound until the process lets go. It is taken
	// down before the row changes, and the next reconcile brings the new one
	// up. Customers on it reconnect to the new configuration.
	_, renamed := fields["name"]
	_, moved := fields["listen_port"]
	_, remoded := fields["mode"]
	if (renamed || moved || remoded || newSubnet != "") && s.Teardown != nil {
		s.Teardown(ctx, iface)
	}
	if newSubnet != "" {
		if err := s.readdress(ctx, iface, newSubnet, fields); err != nil {
			return nil, err
		}
	} else if err := s.db.WithContext(ctx).Model(&model.Interface{}).
		Where("id = ?", id).Updates(fields).Error; err != nil {
		return nil, fmt.Errorf("service: update interface: %w", err)
	}
	s.log.Info("interface updated", "id", id, "name", iface.Name, "fields", len(fields))
	return s.Get(ctx, id)
}

// drawXrayKeys fills the secrets only the panel can mint on a native inbound: a
// Reality key pair and short id, the Shadowsocks server key, the VLESS
// Encryption pair, and the ECH pair. Each is drawn only when missing, so a value
// already there -- an edit that carried it over -- is kept.
func drawXrayKeys(p *model.XrayParams) error {
	if p.Security == model.XraySecurityReality {
		if p.Reality.PrivateKey == "" || p.Reality.PublicKey == "" {
			priv, pub, err := xraykey.NewReality()
			if err != nil {
				return err
			}
			p.Reality.PrivateKey, p.Reality.PublicKey = priv, pub
		}
		if len(p.Reality.ShortIDs) == 0 {
			sid, err := xraykey.NewShortID()
			if err != nil {
				return err
			}
			p.Reality.ShortIDs = []string{sid}
		}
		if p.Reality.PostQuantum && (p.Reality.MLDSA65Seed == "" || p.Reality.MLDSA65Verify == "") {
			// The ML-DSA-65 pair, drawn beside the x25519 one: the seed stays on
			// the server, the verify key goes to clients.
			seed, verify, err := xraykey.NewRealityMLDSA65()
			if err != nil {
				return err
			}
			p.Reality.MLDSA65Seed, p.Reality.MLDSA65Verify = seed, verify
		}
	}
	if p.Variant == model.XrayShadowsocks && p.SSPassword == "" {
		// The inbound-wide server key every device's key is joined to.
		key, err := xraykey.NewShadowsocks(p.Method)
		if err != nil {
			return err
		}
		p.SSPassword = key
	}
	if p.VlessEnc.On && (p.VlessEnc.PrivateKey == "" || p.VlessEnc.PublicKey == "") {
		// The VLESS Encryption key pair: an x25519 pair, as Reality's.
		priv, pub, err := xraykey.NewReality()
		if err != nil {
			return err
		}
		p.VlessEnc.PrivateKey, p.VlessEnc.PublicKey = priv, pub
	}
	if p.Security == model.XraySecurityTLS && p.TLS.ECH.On &&
		(p.TLS.ECH.ConfigList == "" || p.TLS.ECH.ServerKeys == "") {
		// The ECH key pair: the public config list goes to clients, the private
		// server keys stay on the inbound.
		list, keys, err := xraykey.NewECH(p.TLS.ECH.PublicName)
		if err != nil {
			return err
		}
		p.TLS.ECH.ConfigList, p.TLS.ECH.ServerKeys = list, keys
	}
	return nil
}

// drawSingboxCert draws a self-signed certificate for a sing-box inbound's TLS
// face when the operator supplied none and the self mode is in force. A
// certificate already there -- an edit that carried it over, or operator-
// supplied file/inline material -- is kept. Shared by every sing-box protocol.
func drawSingboxCert(t *model.SingboxTLS, endpointHost string) error {
	if t.NeedsDrawnCert() {
		sni := strings.TrimSpace(t.ServerName)
		if sni == "" {
			sni = strings.TrimSpace(endpointHost)
		}
		cert, key, err := sbcert.SelfSigned(sni)
		if err != nil {
			return err
		}
		t.CertMode = model.SingboxCertSelf
		t.Cert, t.Key = cert, key
	}
	return nil
}

// drawMasqueCert draws a self-signed certificate for a MASQUE inbound's HTTP/3
// face when the operator supplied none and the self mode is in force. A
// certificate already there -- an edit that carried it over, or operator-
// supplied file/inline material -- is kept. The MASQUE engine owns its own TLS
// type, so this is its own helper, not the sing-box one.
func drawMasqueCert(t *model.MasqueTLS, endpointHost string) error {
	if t.NeedsDrawnCert() {
		sni := strings.TrimSpace(t.ServerName)
		if sni == "" {
			sni = strings.TrimSpace(endpointHost)
		}
		cert, key, err := sbcert.SelfSigned(sni)
		if err != nil {
			return err
		}
		t.CertMode = model.MasqueCertSelf
		t.Cert, t.Key = cert, key
	}
	return nil
}

// drawShadowTLSSecrets fills a ShadowTLS inbound's panel-drawn material: the
// shared cover password and the inner Shadowsocks server key. ShadowTLS relays
// the handshake site's certificate, so it needs none of its own. A secret
// already there -- an edit that carried it over -- is kept.
func drawShadowTLSSecrets(p *model.ShadowTLSParams) error {
	if p.CoverPassword == "" {
		pw, err := ovpnconf.NewSecret(16)
		if err != nil {
			return err
		}
		p.CoverPassword = pw
	}
	if p.ServerKey == "" {
		key, err := xraykey.NewShadowsocks(p.Method)
		if err != nil {
			return err
		}
		p.ServerKey = key
	}
	return nil
}

// drawSingboxSecrets fills a Hysteria2 inbound's panel-drawn material: a
// self-signed certificate for the TLS face when the operator supplied none, and
// the obfs password when that layer is on. A certificate or password
// already there -- an edit that carried it over -- is kept.
func drawSingboxSecrets(p *model.Hysteria2Params, endpointHost string) error {
	if err := drawSingboxCert(&p.TLS, endpointHost); err != nil {
		return err
	}
	// Both obfuscators -- salamander and gecko -- are gated by a shared password
	// sing-box requires; draw one for whichever is on when the inbound has none.
	if p.Obfs.Type != model.Hysteria2ObfsNone && p.Obfs.Password == "" {
		pw, err := ovpnconf.NewSecret(16)
		if err != nil {
			return err
		}
		p.Obfs.Password = pw
	}
	return nil
}

// carryXraySecrets copies into p the drawn secrets the form does not resend,
// from the inbound as it stands, so an edit keeps the Reality keys, Shadowsocks
// server key, VLESS Encryption keys and ECH keys its customers already use. A
// secret is carried only while it still fits the new shape; a changed method or
// ECH cover name, or a switched security or variant, leaves it empty so
// drawXrayKeys mints a fresh one.
func carryXraySecrets(p *model.XrayParams, old model.XrayParams) {
	p.TLS.Key = model.KeepKey(p.TLS.Cert, p.TLS.Key, old.TLS.Cert, old.TLS.Key)
	if p.Security == model.XraySecurityReality && old.Security == model.XraySecurityReality {
		if p.Reality.PrivateKey == "" {
			p.Reality.PrivateKey = old.Reality.PrivateKey
		}
		if p.Reality.PublicKey == "" {
			p.Reality.PublicKey = old.Reality.PublicKey
		}
		if len(p.Reality.ShortIDs) == 0 {
			p.Reality.ShortIDs = old.Reality.ShortIDs
		}
		// The post-quantum pair is kept while it stays on, so an edit does not
		// reissue the verify key its customers' links already carry. Turning it
		// off drops the pair; turning it on later has drawXrayKeys mint a fresh one.
		if p.Reality.PostQuantum && old.Reality.PostQuantum {
			if p.Reality.MLDSA65Seed == "" {
				p.Reality.MLDSA65Seed = old.Reality.MLDSA65Seed
			}
			if p.Reality.MLDSA65Verify == "" {
				p.Reality.MLDSA65Verify = old.Reality.MLDSA65Verify
			}
		}
	}
	if p.Variant == model.XrayShadowsocks && old.Variant == model.XrayShadowsocks &&
		p.Method == old.Method && p.SSPassword == "" {
		p.SSPassword = old.SSPassword
	}
	if p.VlessEnc.On && old.VlessEnc.On {
		if p.VlessEnc.PrivateKey == "" {
			p.VlessEnc.PrivateKey = old.VlessEnc.PrivateKey
		}
		if p.VlessEnc.PublicKey == "" {
			p.VlessEnc.PublicKey = old.VlessEnc.PublicKey
		}
	}
	if p.Security == model.XraySecurityTLS && old.Security == model.XraySecurityTLS &&
		p.TLS.ECH.On && old.TLS.ECH.On && p.TLS.ECH.PublicName == old.TLS.ECH.PublicName {
		if p.TLS.ECH.ConfigList == "" {
			p.TLS.ECH.ConfigList = old.TLS.ECH.ConfigList
		}
		if p.TLS.ECH.ServerKeys == "" {
			p.TLS.ECH.ServerKeys = old.TLS.ECH.ServerKeys
		}
	}
}

// updateXrayNative replaces a native inbound's xray settings, carrying over the
// secrets the panel minted so its customers keep connecting. It is for a native
// inbound only; the field is refused on any other tunnel rather than ignored.
func (s *Interfaces) updateXrayNative(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.XrayNative == nil {
		return nil
	}
	if iface.Protocol != model.ProtocolXrayNative {
		return invalidField("xrayNative", "only a native xray inbound carries xray settings")
	}
	p := *in.XrayNative
	// Carry the panel-minted secrets from the inbound as it stands; a value it
	// never had is simply drawn fresh below.
	carryXraySecrets(&p, iface.Xray.V)
	if err := drawXrayKeys(&p); err != nil {
		return err
	}
	if err := p.Validate(); err != nil {
		return invalidField("xrayNative", "%s", err)
	}
	old := iface.Xray.V
	local, err := s.isLocal(ctx, iface.NodeID)
	if err != nil {
		return err
	}
	host := iface.EndpointHost
	if h, ok := fields["endpoint_host"].(string); ok {
		host = h
	}
	// Asked only when the edit touches it: an inbound whose certificate the
	// panel lost can still have its name or allowance changed.
	if !old.WantsPanelCert() || old.TLSName(iface.EndpointHost) != p.TLSName(host) {
		if err := s.checkXrayPanelCert(p, host, local); err != nil {
			return err
		}
	}
	// A transport on another network needs the port there too. A port that
	// moves in the same edit was asked about by updatePort.
	if _, moved := fields["listen_port"]; !moved {
		for _, n := range p.Networks() {
			if slices.Contains(old.Networks(), n) {
				continue
			}
			if err := s.checkPortClash(ctx, iface.NodeID, iface.ID, iface.ListenPort, []string{n}); err != nil {
				return err
			}
			if local {
				if err := checkPortFree(iface.ListenPort, n); err != nil {
					return &FieldError{Field: "listenPort", Err: err}
				}
			}
		}
	}
	fields["xray"] = model.JSON(p)
	return nil
}

// updateHysteria2 replaces a Hysteria2 inbound's settings, carrying over the
// certificate and obfs password the panel minted so its customers keep
// connecting. It is for a Hysteria2 inbound only; the field is refused on any
// other tunnel rather than ignored.
func (s *Interfaces) updateHysteria2(iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.Hysteria2 == nil {
		return nil
	}
	if iface.Protocol != model.ProtocolHysteria2 {
		return invalidField("hysteria2", "only a Hysteria2 inbound carries Hysteria2 settings")
	}
	p := *in.Hysteria2
	p.Normalize()
	// Carry the panel-minted secrets from the inbound as it stands.
	old := iface.Hysteria2.V
	if p.TLS.Cert == "" && p.TLS.Key == "" {
		p.TLS.Cert, p.TLS.Key = old.TLS.Cert, old.TLS.Key
	}
	p.TLS.Key = model.KeepKey(p.TLS.Cert, p.TLS.Key, old.TLS.Cert, old.TLS.Key)
	if p.Obfs.Type != model.Hysteria2ObfsNone && p.Obfs.Password == "" {
		p.Obfs.Password = old.Obfs.Password
	}
	if err := p.ValidateShape(); err != nil {
		return invalidField("hysteria2", "%s", err)
	}
	// Draw anything still missing (a newly enabled obfs, a first certificate).
	if err := drawSingboxSecrets(&p, iface.EndpointHost); err != nil {
		return err
	}
	fields["hysteria2"] = model.JSON(p)
	return nil
}

// updateTUIC replaces a TUIC inbound's settings, carrying over the certificate
// the panel minted so its customers keep connecting. It is for a TUIC inbound
// only; the field is refused on any other tunnel rather than ignored. A
// device's UUID and derived password are untouched: they are per-account.
func (s *Interfaces) updateTUIC(iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.TUIC == nil {
		return nil
	}
	if iface.Protocol != model.ProtocolTUIC {
		return invalidField("tuic", "only a TUIC inbound carries TUIC settings")
	}
	p := *in.TUIC
	p.Normalize()
	// Carry the panel-minted certificate from the inbound as it stands.
	old := iface.TUIC.V
	if p.TLS.Cert == "" && p.TLS.Key == "" {
		p.TLS.Cert, p.TLS.Key = old.TLS.Cert, old.TLS.Key
	}
	p.TLS.Key = model.KeepKey(p.TLS.Cert, p.TLS.Key, old.TLS.Cert, old.TLS.Key)
	if err := p.ValidateShape(); err != nil {
		return invalidField("tuic", "%s", err)
	}
	// Draw a certificate still missing (a first one, or a switched cert mode).
	if err := drawSingboxCert(&p.TLS, iface.EndpointHost); err != nil {
		return err
	}
	fields["tuic"] = model.JSON(p)
	return nil
}

// updateAnyTLS replaces an AnyTLS inbound's settings, carrying over the
// certificate the panel minted so its customers keep connecting. It is for an
// AnyTLS inbound only; the field is refused on any other tunnel. A device's
// password is untouched: it is per-account.
func (s *Interfaces) updateAnyTLS(iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.AnyTLS == nil {
		return nil
	}
	if iface.Protocol != model.ProtocolAnyTLS {
		return invalidField("anytls", "only an AnyTLS inbound carries AnyTLS settings")
	}
	p := *in.AnyTLS
	p.Normalize()
	// Carry the panel-minted certificate from the inbound as it stands.
	old := iface.AnyTLS.V
	if p.TLS.Cert == "" && p.TLS.Key == "" {
		p.TLS.Cert, p.TLS.Key = old.TLS.Cert, old.TLS.Key
	}
	p.TLS.Key = model.KeepKey(p.TLS.Cert, p.TLS.Key, old.TLS.Cert, old.TLS.Key)
	if err := p.ValidateShape(); err != nil {
		return invalidField("anytls", "%s", err)
	}
	// Draw a certificate still missing (a first one, or a switched cert mode).
	if err := drawSingboxCert(&p.TLS, iface.EndpointHost); err != nil {
		return err
	}
	fields["anytls"] = model.JSON(p)
	return nil
}

// updateShadowTLS replaces a ShadowTLS inbound's settings, carrying over the
// minted cover password and inner Shadowsocks server key so its customers keep
// connecting. It is for a ShadowTLS inbound only. A device's inner key is
// untouched: it is per-account. Changing the inner method would invalidate the
// server key's length, so the key is redrawn when the method changes.
func (s *Interfaces) updateShadowTLS(iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.ShadowTLS == nil {
		return nil
	}
	if iface.Protocol != model.ProtocolShadowTLS {
		return invalidField("shadowtls", "only a ShadowTLS inbound carries ShadowTLS settings")
	}
	p := *in.ShadowTLS
	p.Normalize()
	old := iface.ShadowTLS.V
	if p.CoverPassword == "" {
		p.CoverPassword = old.CoverPassword
	}
	// The server key's length is tied to the method; carry it over only while
	// the method is unchanged, else drawShadowTLSSecrets mints one that fits.
	if p.ServerKey == "" && p.Method == old.Method {
		p.ServerKey = old.ServerKey
	}
	if err := p.ValidateShape(); err != nil {
		return invalidField("shadowtls", "%s", err)
	}
	if err := drawShadowTLSSecrets(&p); err != nil {
		return err
	}
	fields["shadowtls"] = model.JSON(p)
	return nil
}

// updateMASQUE replaces a MASQUE inbound's settings, carrying over the
// certificate the panel minted so its customers keep connecting. It is for a
// MASQUE inbound only; the field is refused on any other tunnel. A device's
// Basic-auth credentials are untouched: they are per-account.
func (s *Interfaces) updateMASQUE(iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.MASQUE == nil {
		return nil
	}
	if iface.Protocol != model.ProtocolMASQUE {
		return invalidField("masque", "only a MASQUE inbound carries MASQUE settings")
	}
	p := *in.MASQUE
	p.Normalize()
	// Carry the panel-minted certificate from the inbound as it stands.
	old := iface.MASQUE.V
	if p.TLS.Cert == "" && p.TLS.Key == "" {
		p.TLS.Cert, p.TLS.Key = old.TLS.Cert, old.TLS.Key
	}
	p.TLS.Key = model.KeepKey(p.TLS.Cert, p.TLS.Key, old.TLS.Cert, old.TLS.Key)
	if err := p.ValidateShape(); err != nil {
		return invalidField("masque", "%s", err)
	}
	// Draw a certificate still missing (a first one, or a switched cert mode).
	if err := drawMasqueCert(&p.TLS, iface.EndpointHost); err != nil {
		return err
	}
	fields["masque"] = model.JSON(p)
	return nil
}

// updateAllowance applies the inbound's data cap, reset cycle, expiry and
// preserve-client-traffic flag, each only when sent. A reset cycle changing
// restarts the period from now, so a tunnel switched to monthly does not reset
// on an old daily boundary; clearing the cycle stops resets and leaves the
// counter where it is. ExpiresAtMs of 0 clears the expiry.
func (s *Interfaces) updateAllowance(in UpdateInterfaceInput, fields map[string]any) error {
	if in.DataLimitBytes != nil {
		fields["data_limit_bytes"] = *in.DataLimitBytes
	}
	if in.ResetCycle != nil {
		cycle := *in.ResetCycle
		if cycle == "" {
			cycle = model.ResetNone
		}
		if !cycle.Valid() {
			return invalidField("resetCycle", "unknown traffic reset cycle %q", cycle)
		}
		fields["reset_cycle"] = cycle
		// A fresh cycle counts from now, written as the last reset so the first
		// boundary is one whole period away rather than an old one already past.
		if cycle == model.ResetNone {
			fields["last_reset_at"] = nil
		} else {
			fields["last_reset_at"] = time.Now().UTC()
		}
	}
	if in.PreserveClientTraffic != nil {
		fields["preserve_client_traffic"] = *in.PreserveClientTraffic
	}
	if in.ExpiresAtMs != nil {
		if *in.ExpiresAtMs > 0 {
			fields["expires_at"] = time.UnixMilli(*in.ExpiresAtMs).UTC()
		} else {
			fields["expires_at"] = nil
		}
	}
	return nil
}

// updateName takes the name, which no other tunnel on its server may have.
func (s *Interfaces) updateName(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.Name != nil && strings.TrimSpace(*in.Name) != iface.Name {
		name := strings.TrimSpace(*in.Name)
		if err := checkIfaceName(name); err != nil {
			return err
		}
		var clash int64
		if err := s.db.WithContext(ctx).Model(&model.Interface{}).
			Where("node_id = ? AND name = ? AND id <> ?", iface.NodeID, name, iface.ID).Count(&clash).Error; err != nil {
			return fmt.Errorf("service: check interface name: %w", err)
		}
		if clash > 0 {
			return invalidField("name", "a tunnel called %q already exists on this server", name)
		}
		fields["name"] = name
	}
	return nil
}

// updatePort takes the port, which nothing else on its server may hold.
func (s *Interfaces) updatePort(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.ListenPort != nil && *in.ListenPort != iface.ListenPort {
		port := *in.ListenPort
		if port < 1 || port > 65535 {
			return invalidField("listenPort", "listen port %d is out of range", port)
		}
		if err := checkAlternatePort(iface.Protocol, port); err != nil {
			return err
		}
		// A native xray inbound may change its transport, and so what it
		// listens on, in the same edit.
		next := *iface
		if in.XrayNative != nil && iface.Protocol == model.ProtocolXrayNative {
			next.Xray = model.JSON(*in.XrayNative)
		}
		networks := next.Networks()
		if err := s.checkPortClash(ctx, iface.NodeID, iface.ID, port, networks); err != nil {
			return err
		}
		if name, own := iface.StealthTransport(); own == port && model.TransportNetwork(name) == "udp" && (in.TransportPort == nil || *in.TransportPort == port) {
			return invalidField("listenPort", "udp %d is this tunnel's %s port", port, name)
		}
		proto := networks[0]
		// A daemon's standard port is its own to hold; only a port of the
		// tunnel's own is asked about.
		std, fixed := StandardPort(iface.Protocol)
		if local, err := s.isLocal(ctx, iface.NodeID); err == nil && local && (!fixed || port != std) {
			if err := checkPortFree(port, proto); err != nil {
				return &FieldError{Field: "listenPort", Err: err}
			}
			if iface.Protocol == model.ProtocolXrayNative && len(networks) > 1 {
				if err := checkPortFree(port, networks[1]); err != nil {
					return &FieldError{Field: "listenPort", Err: err}
				}
			}
			if iface.Protocol == model.ProtocolOpenConnect && iface.OpenConnect.V.DTLS {
				if err := checkPortFree(port, "udp"); err != nil {
					return &FieldError{Field: "listenPort", Err: fmt.Errorf("%w; OpenConnect's DTLS needs UDP %d too", err, port)}
				}
			}
		}
		fields["listen_port"] = port
	}
	return nil
}

// updateMode takes WireGuard's flavour, drawing AmneziaWG's parameters when it has none.
func (s *Interfaces) updateMode(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.Mode != nil && *in.Mode != iface.Mode {
		mode := *in.Mode
		if mode == "" {
			mode = model.ModeStandard
		}
		switch mode {
		case model.ModeStandard, model.ModeAmnezia:
		default:
			return invalidField("mode", "unknown mode %q", mode)
		}
		if mode == model.ModeAmnezia && iface.Protocol != model.ProtocolWireGuard {
			return invalidField("mode", "AmneziaWG mode applies to WireGuard only")
		}
		if mode == model.ModeAmnezia && iface.AWG.V.Jc == 0 && in.AWG == nil {
			mtu := iface.MTU
			if in.MTU != nil {
				mtu = *in.MTU
			}
			p, err := s.DrawAWG(ctx, iface.NodeID, iface.ID, mtu, AWGModern)
			if err != nil {
				return err
			}
			fields["awg"] = model.JSON(p)
		}
		fields["mode"] = mode
		s.log.Warn("tunnel mode changed; every customer needs their configuration again",
			"interface", iface.Name, "from", iface.Mode, "to", mode)
	}
	return nil
}

// updateSubnet takes a new subnet, which no other tunnel on its server may
// overlap; it is the new one, or "" for none.
func (s *Interfaces) updateSubnet(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) (string, error) {
	var newSubnet string
	if in.Subnet != nil && strings.TrimSpace(*in.Subnet) != iface.Subnet {
		newSubnet = strings.TrimSpace(*in.Subnet)
		pfx, err := netip.ParsePrefix(newSubnet)
		if err != nil {
			return "", invalidField("subnet", "subnet %q: %v", newSubnet, err)
		}
		if iface.Protocol.ByAgent() {
			if err := checkL2TPSubnet(pfx); err != nil {
				return "", err
			}
		}
		if err := s.checkSubnetFree(ctx, iface.NodeID, iface.ID, newSubnet); err != nil {
			return "", err
		}
		fields["subnet"] = newSubnet
	}
	return newSubnet, nil
}

// updateLink takes where clients dial, the MTU, and AmneziaWG's parameters.
func (s *Interfaces) updateLink(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.EndpointHost != nil {
		host := strings.TrimSpace(*in.EndpointHost)
		if host == "" {
			return invalidField("endpointHost", "endpoint host is required")
		}
		if err := checkEndpointHost(host); err != nil {
			return err
		}
		fields["endpoint_host"] = host
	}
	if in.MTU != nil {
		if err := checkMTU(iface.Protocol, *in.MTU); err != nil {
			return err
		}
		fields["mtu"] = *in.MTU
	}
	if in.WGAdvanced != nil {
		if iface.Protocol != model.ProtocolWireGuard {
			return invalidField("wgAdvanced", "advanced WireGuard options apply to WireGuard tunnels only")
		}
		if err := checkWGAdvanced(in.WGAdvanced); err != nil {
			return err
		}
		fields["wg_advanced"] = model.JSON(*in.WGAdvanced)
	}
	if in.AWG != nil || in.RegenerateAWG {
		if err := s.updateAWG(ctx, iface, in, fields); err != nil {
			return err
		}
	} else if in.MTU != nil && iface.Mode == model.ModeAmnezia && iface.AWG.V.S4 > awgMaxS4(*in.MTU) {
		// A larger MTU leaves less room for the data packets' padding.
		return invalidField("mtu", "with S4 = %d an MTU of %d makes every data packet too big for the link; at most %d, or lower S4 first",
			iface.AWG.V.S4, *in.MTU, awgPacketLimit-awgDataOverhead-iface.AWG.V.S4)
	}
	return nil
}

// updateL2TP takes L2TP's key and whether plain L2TP is accepted.
func (s *Interfaces) updateL2TP(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	// The key and whether plain L2TP is accepted live together; each change
	// is made to what is there, so changing one keeps the other.
	l2tp := iface.L2TP.V
	l2tpChanged := false
	if in.PSK != nil && *in.PSK != l2tp.PSK {
		if iface.Protocol != model.ProtocolL2TP {
			return invalidField("psk", "a pre-shared key applies to L2TP tunnels only")
		}
		if err := l2tpconf.CheckPSK(*in.PSK); err != nil {
			return invalidField("psk", "the pre-shared key is %d to %d printable characters, with no spaces, quotes, # or backslash", l2tpconf.MinPSK, l2tpconf.MaxPSK)
		}
		l2tp.PSK = *in.PSK
		l2tpChanged = true
		s.log.Warn("L2TP pre-shared key changed; every customer on the tunnel needs the new one",
			"interface", iface.Name)
	}
	if in.L2TPPlain != nil && *in.L2TPPlain != l2tp.AllowPlain {
		if iface.Protocol != model.ProtocolL2TP {
			return invalidField("l2tpPlain", "L2TP without IPsec applies to L2TP tunnels only")
		}
		l2tp.AllowPlain = *in.L2TPPlain
		l2tpChanged = true
		if l2tp.AllowPlain {
			s.log.Warn("L2TP without IPsec is now accepted on this tunnel; those sessions are not encrypted",
				"interface", iface.Name)
		} else {
			s.log.Info("L2TP without IPsec is no longer accepted on this tunnel", "interface", iface.Name)
		}
	}
	if l2tpChanged {
		fields["l2tp"] = model.JSON(l2tp)
	}
	return nil
}

// updateOpenConnect takes OpenConnect's settings, and a certificate for a new address.
func (s *Interfaces) updateOpenConnect(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.OpenConnect != nil && iface.Protocol != model.ProtocolOpenConnect {
		return invalidField("openconnect", "these settings apply to OpenConnect tunnels only")
	}
	if iface.Protocol == model.ProtocolOpenConnect {
		// A new address needs a certificate for it now, not at the next pass:
		// devices dialling it would be refused until then.
		host := iface.EndpointHost
		if h, ok := fields["endpoint_host"].(string); ok {
			host = h
		}
		p := iface.OpenConnect.V
		if err := applyOpenConnect(&p, in.OpenConnect); err != nil {
			return err
		}
		if _, err := ocCertFor(&p, host, s.panelCert, time.Now()); err != nil {
			return err
		}
		if p != iface.OpenConnect.V {
			fields["openconnect"] = model.JSON(p)
			s.log.Info("OpenConnect settings changed", "interface", iface.Name)
		}
	}
	return nil
}

// updateIKEv2 takes IKEv2's ways of signing in.
func (s *Interfaces) updateIKEv2(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.IKEv2Modes != nil {
		if iface.Protocol != model.ProtocolIKEv2 {
			return invalidField("ikev2Modes", "ways of signing in apply to IKEv2 tunnels only")
		}
		want, err := ikev2Modes(*in.IKEv2Modes)
		if err != nil {
			return err
		}
		p := iface.IKEv2.V
		if p.MSCHAPv2 != want.MSCHAPv2 || p.PSK != want.PSK || p.RSA != want.RSA || p.EAPTLS != want.EAPTLS {
			p.MSCHAPv2, p.PSK, p.RSA, p.EAPTLS = want.MSCHAPv2, want.PSK, want.RSA, want.EAPTLS
			fields["ikev2"] = model.JSON(p)
			s.log.Info("IKEv2 ways of signing in changed", "interface", iface.Name)
		}
	}
	return nil
}

// updateNetwork takes the resolvers handed out and the device traffic leaves by.
func (s *Interfaces) updateNetwork(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	if in.DNS != nil {
		if err := checkDNSList(strings.TrimSpace(*in.DNS)); err != nil {
			return err
		}
		fields["dns"] = strings.TrimSpace(*in.DNS)
	}
	if in.NATInterface != nil {
		if err := checkNetDevice(strings.TrimSpace(*in.NATInterface)); err != nil {
			return err
		}
		fields["nat_interface"] = strings.TrimSpace(*in.NATInterface)
	}
	return nil
}

// updateTransport takes OpenVPN's transport.
func (s *Interfaces) updateTransport(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	// Switching an OpenVPN tunnel between UDP and TCP.
	//
	// It rewrites both halves of the configuration — the server's proto line
	// and every customer's — so a customer whose file still says udp cannot
	// connect afterwards. Said plainly in the log rather than left for the
	// operator to work out from support messages.
	if in.Transport != nil && iface.Protocol == model.ProtocolWireGuard {
		return nil // updateStealth's
	}
	if in.Transport != nil {
		want := strings.ToLower(strings.TrimSpace(*in.Transport))
		switch want {
		case "udp", "tcp":
		default:
			return invalidField("transport", "transport must be udp or tcp, not %q", want)
		}
		if iface.Protocol != model.ProtocolOpenVPN {
			return invalidField("transport", "only OpenVPN and WireGuard have a choice of transport")
		}
		params := iface.OpenVPN.V
		if params.Transport != want {
			// The port has to be free on the transport being moved to. UDP 443
			// being ours says nothing about TCP 443, where a web server usually
			// already is.
			if err := checkPortFree(iface.ListenPort, want); err != nil {
				return &FieldError{Field: "transport", Err: err}
			}
			params.Transport = want
			fields["open_vpn"] = model.JSON(params)
			s.log.Warn("openvpn transport changed; every customer needs their configuration again",
				"interface", iface.Name, "from", iface.OpenVPN.V.Transport, "to", want)
		}
	}
	return nil
}

// readdress moves a tunnel to a new subnet: every account on it gets a fresh
// address from the new range, in one transaction with the interface's own
// change, and the pool follows only once that has committed.
func (s *Interfaces) readdress(ctx context.Context, iface *model.Interface, subnet string, fields map[string]any) error {
	// An address or subnet the panel validated when it was saved: it reads.
	prefix, _ := netip.ParsePrefix(subnet)
	fresh, err := ipam.New(prefix)
	if err != nil {
		return invalidField("subnet", "subnet %q: %v", subnet, err)
	}
	var accounts []model.Account
	if err := s.db.WithContext(ctx).Where("interface_id = ?", iface.ID).Order("id").Find(&accounts).Error; err != nil {
		return fmt.Errorf("service: load accounts: %w", err)
	}
	moved := make(map[uint]string, len(accounts))
	for _, a := range accounts {
		addr, err := fresh.Allocate()
		if err != nil {
			return invalidField("subnet", "%q is too small for the %d devices on this tunnel", subnet, len(accounts))
		}
		moved[a.ID] = addr.String()
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Interface{}).Where("id = ?", iface.ID).Updates(fields).Error; err != nil {
			return err
		}
		// Two passes, so an address that is both somebody's old one and
		// somebody else's new one does not trip the unique index halfway.
		for id := range moved {
			if err := tx.Model(&model.Account{}).Where("id = ?", id).Update("ip", fmt.Sprintf("pending-%d", id)).Error; err != nil {
				return err
			}
		}
		for id, ip := range moved {
			if err := tx.Model(&model.Account{}).Where("id = ?", id).Update("ip", ip).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("service: move tunnel to %s: %w", subnet, err)
	}
	if s.pools != nil {
		if _, err := s.pools.Add(iface.ID, subnet); err != nil {
			s.log.Error("tunnel moved to a new subnet but its address pool could not be rebuilt; new devices on it may be refused until the panel restarts",
				"interface", iface.Name, "subnet", subnet, "error", err)
		} else {
			for _, ip := range moved {
				// An address not reserved here could be handed to a second
				// device: said, with which, rather than passed over.
				if err := s.pools.Replay(iface.ID, ip); err != nil {
					s.log.Error("an address moved with its tunnel could not be held; it may be given to a second device",
						"interface", iface.Name, "address", ip, "error", err)
				}
			}
		}
	}
	if !iface.Protocol.Overlay() {
		s.log.Info("proxy inbound given a new internal range; no customer's configuration changes",
			"interface", iface.Name, "from", iface.Subnet, "to", subnet, "devices", len(moved))
		return nil
	}
	s.log.Warn("tunnel moved to a new subnet; every customer on it needs their configuration again",
		"interface", iface.Name, "from", iface.Subnet, "to", subnet, "devices", len(moved))
	return nil
}

// isLocal says whether a node id is this panel.
func (s *Interfaces) isLocal(ctx context.Context, nodeID uint) (bool, error) {
	var n model.Node
	if err := s.db.WithContext(ctx).First(&n, nodeID).Error; err != nil {
		return false, err
	}
	return n.Kind == model.KindLocal, nil
}

// checkSubnetFree refuses a range that overlaps another tunnel's on the same
// server: two interfaces on one range give the kernel two routes to the same
// addresses, and the replies leave by whichever it picks.
//
// On this panel's own server it also refuses a range already on one of the
// machine's network devices that is not one of these tunnels -- Docker's
// bridge, another VPN's interface, the server's own network. The panel is a
// guest there: a tunnel on such a range takes that program's traffic, or the
// server's own, into the tunnel.
// xrayInternalBlock is the shared CGNAT space a native xray inbound draws its
// hidden range from. The range is never routed -- xray meters devices by email,
// not address -- so it only has to be unique among the node's tunnels, and
// CGNAT space is chosen to stay clear of ordinary LAN and overlay ranges.
var xrayInternalBlock = netip.MustParsePrefix("100.64.0.0/10")

// assignXrayAddressing fills the overlay fields a lone-listener inbound carries
// only as internal bookkeeping, so the form never has to ask for them. The
// native xray inbound and every sing-box inbound (Hysteria2, TUIC, AnyTLS,
// ShadowTLS) are the same here: they listen on a port and meter each device by
// its own identity, not by an overlay address, so the subnet, MTU, DNS and NAT
// device are the panel's to fill. The subnet is the first free /16 in the CGNAT
// block, or a smaller one once those are gone; MTU, DNS and the NAT device take the same defaults every tunnel would.
// A caller-set value is left alone, so an import or an existing row keeps what
// it had.
func (s *Interfaces) assignXrayAddressing(ctx context.Context, nodeID uint, in *CreateInterfaceInput) error {
	if in.Protocol.Overlay() {
		return nil
	}
	if in.MTU == 0 {
		in.MTU = 1420
	}
	if in.DNS == "" {
		in.DNS = "1.1.1.1"
	}
	if in.NATInterface == "" {
		in.NATInterface = "eth0"
	}
	if strings.TrimSpace(in.Subnet) != "" {
		return nil
	}
	subnet, err := s.freeInternalSubnet(ctx, nodeID, 0, 24)
	if err != nil {
		return err
	}
	in.Subnet = subnet
	return nil
}

// freeInternalSubnet is the widest range of the internal block nothing on the
// node uses, no narrower than narrowest. A device takes an address of it, so a
// /24 was a ceiling of 253 customers on an inbound with no such limit, and one
// the form had no field to lift.
func (s *Interfaces) freeInternalSubnet(ctx context.Context, nodeID, selfID uint, narrowest int) (string, error) {
	base := binary.BigEndian.Uint32(xrayInternalBlock.Addr().AsSlice())
	end := base + 1<<(32-xrayInternalBlock.Bits())
	for bits := 16; bits <= narrowest; bits += 4 {
		for at := base; at < end; at += 1 << (32 - bits) {
			var ip [4]byte
			binary.BigEndian.PutUint32(ip[:], at)
			cand := netip.PrefixFrom(netip.AddrFrom4(ip), bits).String()
			if s.checkSubnetFree(ctx, nodeID, selfID, cand) == nil {
				return cand, nil
			}
		}
	}
	return "", fmt.Errorf("service: no free internal subnet for the inbound")
}

// WidenProxySubnets gives the proxy inbounds made with room for 253 devices the
// room new ones have. Nothing a customer holds names the address, so no
// configuration changes. Run at the start, before anything hands addresses out.
func (s *Interfaces) WidenProxySubnets(ctx context.Context) {
	var ifaces []model.Interface
	if err := s.db.WithContext(ctx).Where("managed = ?", false).Find(&ifaces).Error; err != nil {
		s.log.Error("could not look for proxy inbounds short of room", "error", err)
		return
	}
	for i := range ifaces {
		iface := &ifaces[i]
		have, err := netip.ParsePrefix(iface.Subnet)
		if iface.Protocol.Overlay() || err != nil || have.Bits() <= 20 || !xrayInternalBlock.Contains(have.Addr()) {
			continue
		}
		subnet, err := s.freeInternalSubnet(ctx, iface.NodeID, iface.ID, 20)
		if err == nil {
			err = s.readdress(ctx, iface, subnet, map[string]any{"subnet": subnet})
		}
		if err != nil {
			s.log.Error("a proxy inbound stays at 253 devices", "interface", iface.Name, "error", err)
		}
	}
}

func (s *Interfaces) checkSubnetFree(ctx context.Context, nodeID, selfID uint, subnet string) error {
	want, err := netip.ParsePrefix(subnet)
	if err != nil {
		return invalidField("subnet", "subnet %q: %v", subnet, err)
	}
	var others []model.Interface
	if err := s.db.WithContext(ctx).Where("node_id = ? AND id <> ?", nodeID, selfID).Find(&others).Error; err != nil {
		return fmt.Errorf("service: check subnets: %w", err)
	}
	for _, o := range others {
		have, err := netip.ParsePrefix(o.Subnet)
		if err != nil {
			continue
		}
		if have.Overlaps(want) {
			return invalidField("subnet", "%s overlaps %s, the subnet of tunnel %q; every tunnel on a server needs its own range", subnet, o.Subnet, o.Name)
		}
	}

	local, err := s.isLocal(ctx, nodeID)
	if err != nil || !local {
		// Another machine's devices are not visible from here; that
		// machine's own panel checks them.
		return nil
	}
	ours := map[string]bool{}
	for _, o := range others {
		ours[o.Name] = true
	}
	if selfID != 0 {
		var self model.Interface
		if s.db.WithContext(ctx).Select("name").First(&self, selfID).Error == nil {
			ours[self.Name] = true
		}
	}
	nets, err := hostNetworks()
	if err != nil {
		// Not being able to look is no reason to refuse.
		return nil
	}
	for _, h := range nets {
		if ours[h.Device] {
			continue
		}
		if h.Prefix.Overlaps(want) {
			return invalidField("subnet", "%s overlaps %s on %s, a network already on this server — another "+
				"program's, such as Docker or another VPN, or the server's own; pick a range nothing here uses",
				subnet, h.Prefix.Masked(), h.Device)
		}
	}
	return nil
}

// hostNet is one address range on one of this machine's network devices.
type hostNet struct {
	Device string
	Prefix netip.Prefix
}

// hostNetworks lists the ranges on this machine's network devices, loopback
// and link-local addresses aside; a test answers for it.
var hostNetworks = func() ([]hostNet, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var out []hostNet
	for _, ifc := range ifaces {
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip, ok := netip.AddrFromSlice(ipn.IP)
			if !ok {
				continue
			}
			ip = ip.Unmap()
			if ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			bits, _ := ipn.Mask.Size()
			out = append(out, hostNet{Device: ifc.Name, Prefix: netip.PrefixFrom(ip, bits)})
		}
	}
	return out, nil
}

// checkIfaceName is the kernel's rule for a network device name, said before
// the kernel says it: up to 15 characters, none of them a space, a slash or
// a dot -- a domain name typed here would only fail at bring-up.
func checkIfaceName(name string) error {
	if name == "" {
		return invalidField("name", "name is required")
	}
	if len(name) > 15 {
		return invalidField("name", "a tunnel name is at most 15 characters; %q is %d", name, len(name))
	}
	for _, r := range name {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			continue
		}
		return invalidField("name", "a tunnel name can only contain letters, digits, - and _ (found %q); it names a network device, not a host", string(r))
	}
	return nil
}

// Delete removes an interface.
//
// It refuses while accounts still sit on it. Cascading would silently destroy
// working customer configs, and an operator who means that should remove the
// clients first and see how many there were.
func (s *Interfaces) Delete(ctx context.Context, id uint) error {
	iface, err := s.Get(ctx, id)
	if err != nil {
		return err
	}

	var accounts int64
	if err := s.db.WithContext(ctx).Model(&model.Account{}).
		Where("interface_id = ?", id).Count(&accounts).Error; err != nil {
		return fmt.Errorf("service: count accounts: %w", err)
	}
	if accounts > 0 {
		return fmt.Errorf("%w: %d device(s) still use %q; remove it with its customers, which moves or removes them in the same step",
			ErrInvalid, accounts, iface.Name)
	}
	if iface.Protocol == model.ProtocolXray && !iface.XUI.V.Gone {
		return fmt.Errorf("%w: %q is an inbound of a 3x-ui or Pasarguard node; remove it on that panel", ErrInvalid, iface.Name)
	}

	if s.Teardown != nil {
		s.Teardown(ctx, iface)
	}
	if err := s.db.WithContext(ctx).Delete(&model.Interface{}, id).Error; err != nil {
		return fmt.Errorf("service: delete interface: %w", err)
	}
	// Some of a tunnel lets go of its ports a moment after it is taken down:
	// a stealth gateway on the reconciler's next pass that no longer finds
	// the row, ocserv when the agent next looks. A tunnel made on the same
	// port at once -- an import of what was just removed -- was refused as
	// "in use". Delete returns when they are free, or after portReleaseWait.
	if s.Teardown != nil {
		if local, err := s.isLocal(ctx, iface.NodeID); err == nil && local {
			awaitPortsFree(ctx, tunnelPorts(iface), portReleaseWait)
		}
	}
	s.log.Info("interface deleted", "id", id, "name", iface.Name)
	return nil
}

// Usage reports how full an interface's address pool is.
type Usage struct {
	InterfaceID uint `json:"interfaceId"`
	Allocated   int  `json:"allocated"`
	Capacity    int  `json:"capacity"`
}

// PoolUsage returns allocation counts for one interface.
func (s *Interfaces) PoolUsage(id uint) (Usage, error) {
	alloc, err := s.pools.Get(id)
	if err != nil {
		return Usage{}, err
	}
	return Usage{InterfaceID: id, Allocated: alloc.InUse(), Capacity: alloc.Capacity()}, nil
}

// awgForNew is a new tunnel's profile: the one the form shows, checked, or
// one drawn for this server.
func (s *Interfaces) awgForNew(ctx context.Context, node *model.Node, in CreateInterfaceInput) (model.AWGParams, error) {
	if in.AWG == nil {
		level := in.AWGLevel
		if node.Kind != model.KindLocal && !versionAtLeast(node.Version, 3, 0) {
			level = AWGClassic // what a panel before 3.0 can write
		}
		return s.drawAWGOn(ctx, node.ID, 0, in.MTU, linkMTUOf(node), level)
	}
	p := normalizeAWG(*in.AWG)
	if err := checkAWG(p, in.MTU); err != nil {
		return p, err
	}
	if p.UsesAWG2() {
		if err := s.checkAWG2Node(ctx, node.ID); err != nil {
			return p, err
		}
	}
	return p, nil
}

// normalizeAWG trims what was typed, and stores a one-value range as the
// value, as every profile before ranges was.
func normalizeAWG(p model.AWGParams) model.AWGParams {
	p.HeaderProtectionKey = strings.TrimSpace(p.HeaderProtectionKey)
	for _, v := range []*string{&p.I1, &p.I2, &p.I3, &p.I4, &p.I5} {
		*v = strings.TrimSpace(*v)
	}
	for _, h := range []struct{ lo, hi *uint32 }{{&p.H1, &p.H1Max}, {&p.H2, &p.H2Max}, {&p.H3, &p.H3Max}, {&p.H4, &p.H4Max}} {
		if *h.hi <= *h.lo {
			*h.hi = 0
		}
	}
	return p
}

// updateAWG puts a new obfuscation profile in fields: the one typed, checked
// as AmneziaWG would check it, or a freshly drawn one.
func (s *Interfaces) updateAWG(ctx context.Context, iface *model.Interface, in UpdateInterfaceInput, fields map[string]any) error {
	mode := iface.Mode
	if m, ok := fields["mode"].(model.InterfaceMode); ok {
		mode = m
	}
	if iface.Protocol != model.ProtocolWireGuard || mode != model.ModeAmnezia {
		return invalidField("awg", "obfuscation settings apply to AmneziaWG tunnels only")
	}
	mtu := iface.MTU
	if v, ok := fields["mtu"].(int); ok {
		mtu = v
	}
	var p model.AWGParams
	if in.RegenerateAWG {
		level := AWGClassic
		if iface.AWG.V.UsesAWG2() || (in.AWG != nil && in.AWG.UsesAWG2()) {
			level = AWGModern
		}
		drawn, err := s.DrawAWG(ctx, iface.NodeID, iface.ID, mtu, level)
		if err != nil {
			return err
		}
		p = drawn
		if in.AWG != nil {
			// The packets before the handshake are the operator's choice;
			// a new draw of the numbers keeps them.
			p.I1, p.I2, p.I3, p.I4, p.I5 = in.AWG.I1, in.AWG.I2, in.AWG.I3, in.AWG.I4, in.AWG.I5
		}
	} else {
		p = normalizeAWG(*in.AWG)
	}
	if err := checkAWG(p, mtu); err != nil {
		return err
	}
	if p.UsesAWG2() {
		if err := s.checkAWG2Node(ctx, iface.NodeID); err != nil {
			return err
		}
	}
	if p != iface.AWG.V {
		fields["awg"] = model.JSON(p)
		s.log.Warn("AmneziaWG settings changed; every customer on the tunnel needs their file again",
			"interface", iface.Name)
	}
	return nil
}

// checkAWG2Node refuses identifier ranges and I1-I5 on a node whose panel
// predates them: it would write the profile without them, and its
// customers' files would not match its server.
func (s *Interfaces) checkAWG2Node(ctx context.Context, nodeID uint) error {
	var node model.Node
	if err := s.db.WithContext(ctx).First(&node, nodeID).Error; err != nil {
		return fmt.Errorf("service: load node: %w", err)
	}
	if node.Kind != model.KindLocal && !versionAtLeast(node.Version, 3, 0) {
		v := node.Version
		if v == "" {
			v = "an unknown version"
		}
		return invalidField("awg", "%s runs %s; identifier ranges and I1-I5 need W-UI 3.0 or later on the node. Update it first", node.Name, v)
	}
	return nil
}

// handshakeLengthGap is the difference between an initiation packet and a
// response packet, 148 - 92. Padding that closes it makes the two the same size.
const handshakeLengthGap = 56

// NewAWGParams generates an AmneziaWG obfuscation profile.
//
// S1-S4 and H1-H4 are interface-wide: every client of this interface must carry
// the same values, which is why they are generated once here rather than per
// customer. Jc/Jmin/Jmax only affect what the sender pads with and are ignored
// by the far side, so their exact values matter less.
//
// The H1-H4 ranges are kept far apart so the four message types stay
// distinguishable to a peer that validates them.
func NewAWGParams() model.AWGParams {
	// Not secret -- every client is handed these -- but drawn from the
	// kernel's randomness anyway, so two servers set up the same minute do
	// not share a profile.
	between := func(lo, hi int) int {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(hi-lo+1)))
		if err != nil {
			return lo
		}
		return lo + int(n.Int64())
	}

	jmin := between(40, 89)

	// A handshake initiation is 148 bytes and a response is 92, so padding them
	// by S1 and S2 makes the pair the same length whenever S2 - S1 is 56. The
	// two packets then become indistinguishable by size, which is the property
	// the padding exists to destroy, and AmneziaWG rejects the combination
	// outright. Roughly one profile in two hundred lands on it by chance, so it
	// is ruled out here rather than discovered by a customer whose tunnel will
	// not start.
	s1, s2 := between(15, 150), between(15, 150)
	for s2-s1 == handshakeLengthGap {
		s2 = between(15, 150)
	}

	return model.AWGParams{
		Jc:   between(3, 6),
		Jmin: jmin,
		Jmax: between(jmin+50, 250),

		// Kept at or above 12 bytes so AmneziaWG 3.x header protection, which
		// draws its nonce from the first 12 bytes of this padding, can be
		// switched on later without regenerating every client config.
		S1: s1,
		S2: s2,
		S3: between(12, 55),
		// No more than fits a 1500-byte link at the default MTU of 1420
		// (awgMaxS4): a data packet past it is split in two.
		S4: between(12, 20),

		H1: uint32(between(100000, 500000)),
		H2: uint32(between(1000000, 5000000)),
		H3: uint32(between(10000000, 50000000)),
		H4: uint32(between(100000000, 500000000)),
	}
}

// checkEndpointHost accepts a hostname, an IPv4 or a bracketed IPv6 -- what
// goes on the Endpoint line of every customer's file. A space, a quote or
// a newline there would put a line of the operator's choosing into those
// files, and none belongs in an address anyway.
func checkEndpointHost(host string) error {
	if len(host) > 253 {
		return invalidField("endpointHost", "the endpoint host is too long")
	}
	if ip, err := netip.ParseAddr(strings.Trim(host, "[]")); err == nil {
		if ip.Is6() && !strings.HasPrefix(host, "[") {
			return invalidField("endpointHost", "an IPv6 endpoint goes in brackets, as in [2001:db8::1]")
		}
		return nil
	}
	for _, r := range host {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' {
			continue
		}
		return invalidField("endpointHost", "the endpoint host can only contain letters, digits, . and - (found %q)", string(r))
	}
	return nil
}

// checkDNSList accepts a comma-separated list of addresses, which is what
// the DNS line of a customer's file carries.
func checkDNSList(list string) error {
	if strings.TrimSpace(list) == "" {
		return nil
	}
	for _, part := range strings.Split(list, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, err := netip.ParseAddr(part); err != nil {
			return invalidField("dns", "DNS %q is not an IP address; give one or more, separated by commas", part)
		}
	}
	return nil
}

// checkNetDevice is the kernel's own rule for a device name, for the
// interface customers leave by.
func checkNetDevice(name string) error {
	if name == "" {
		return nil
	}
	if len(name) > 15 {
		return invalidField("natInterface", "a device name is at most 15 characters")
	}
	for _, r := range name {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			continue
		}
		return invalidField("natInterface", "a device name can only contain letters, digits, . - and _ (found %q)", string(r))
	}
	return nil
}

// checkMTU is the range a tunnel's MTU can take: a PPP link inside L2TP and
// IPsec, or PPTP's GRE, sits in a 1500-byte link and cannot be larger than it.
func checkMTU(p model.Protocol, mtu int) error {
	if p == model.ProtocolOpenConnect {
		if mtu < occonf.MinMTU || mtu > occonf.MaxMTU {
			return invalidField("mtu", "an OpenConnect MTU is %d to %d; %d leaves room for DTLS on most links", occonf.MinMTU, occonf.MaxMTU, occonf.DefaultMTU)
		}
		return nil
	}
	if p.IsPPP() {
		if mtu < l2tpconf.MinMTU || mtu > l2tpconf.MaxMTU {
			return invalidField("mtu", "an %s MTU is %d to %d; %d leaves room for its headers", strings.ToUpper(string(p)), l2tpconf.MinMTU, l2tpconf.MaxMTU, l2tpconf.DefaultMTU)
		}
		return nil
	}
	if mtu < 576 || mtu > 9000 {
		return invalidField("mtu", "MTU %d is out of range (576-9000)", mtu)
	}
	return nil
}

// checkWGAdvanced validates a WireGuard tunnel's client-config overrides and
// tidies them in place: a zero keepalive, empty AllowedIPs or zero MTU each mean
// "the default", and AllowedIPs is re-joined so what is stored is exactly what a
// config will carry. It mutates the input, so a caller stores the cleaned value.
func checkWGAdvanced(p *model.WGAdvancedParams) error {
	if p == nil {
		return nil
	}
	if p.Keepalive < 0 || p.Keepalive > 65535 {
		return invalidField("wgAdvanced.keepalive", "persistent keepalive is 0 to 65535 seconds; 0 keeps the default of %d", wgconf.DefaultKeepalive)
	}
	if p.MTU != 0 && (p.MTU < 576 || p.MTU > 9000) {
		return invalidField("wgAdvanced.mtu", "a client MTU is 576 to 9000, or 0 to inherit the interface MTU; %d is out of range", p.MTU)
	}
	if s := strings.TrimSpace(p.AllowedIPs); s != "" {
		parts := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' })
		clean := make([]string, 0, len(parts))
		for _, part := range parts {
			if part == "" {
				continue
			}
			if _, err := netip.ParsePrefix(part); err != nil {
				return invalidField("wgAdvanced.allowedIps", "AllowedIPs %q is not a valid CIDR: %v", part, err)
			}
			clean = append(clean, part)
		}
		p.AllowedIPs = strings.Join(clean, ", ")
	} else {
		p.AllowedIPs = ""
	}
	if hook, err := cleanHook("wgAdvanced.postUp", p.PostUp); err != nil {
		return err
	} else {
		p.PostUp = hook
	}
	if hook, err := cleanHook("wgAdvanced.postDown", p.PostDown); err != nil {
		return err
	} else {
		p.PostDown = hook
	}
	return nil
}

// refuseMachineHooks keeps a WireGuard PostUp/PostDown off a request made with
// a machine token.
//
// The hooks run a shell on the server (wgdriver.runHooks), which is exactly the
// "keep the door open" power a leak-prone token must not have -- the same reason
// the route gates hold a token off the owner-only routes. A machine token is
// documented to manage tunnels (create, change, remove), so the route stays open
// to it; only this one field, the one that executes, is refused. The caller's
// own session sets hooks as before. Setting them to nothing is not refused, so a
// token may still clear a hook, and a clone carries no hook onto a machine
// token's copy (Clone builds a CreateInterfaceInput and comes back through here).
func refuseMachineHooks(ctx context.Context, wg *model.WGAdvancedParams) error {
	if wg == nil || !ScopeOf(ctx).Machine {
		return nil
	}
	if strings.TrimSpace(wg.PostUp) != "" || strings.TrimSpace(wg.PostDown) != "" {
		return invalidField("wgAdvanced.postUp",
			"PostUp and PostDown run a shell on the server and can only be set by a signed-in administrator, not an API token")
	}
	return nil
}

// cleanHook tidies a PostUp/PostDown block and guards its size. The commands
// themselves are the owner's to write -- the panel already runs as root -- so
// this only trims the block, rejects the NUL that a shell cannot carry, and
// caps the length so a stray paste cannot fill a row.
func cleanHook(field, hook string) (string, error) {
	hook = strings.TrimSpace(hook)
	if hook == "" {
		return "", nil
	}
	if strings.ContainsRune(hook, 0) {
		return "", invalidField(field, "a command may not contain a null byte")
	}
	if len(hook) > 4000 {
		return "", invalidField(field, "the hook is %d characters; keep it under 4000", len(hook))
	}
	return hook, nil
}

// checkL2TPSubnet is the subnet an L2TP tunnel can take: pppd hands out IPv4
// addresses only, and the gateway and one device need two of them.
func checkL2TPSubnet(p netip.Prefix) error {
	if !p.Addr().Is4() || p.Bits() > 30 {
		return invalidField("subnet", "an L2TP subnet is IPv4 with room for at least two devices (a /30 or larger)")
	}
	return nil
}

// checkPPPPlace refuses a second L2TP or PPTP tunnel on a server, and one on
// a node whose panel predates it.
//
// One of each per server because the ports are fixed: two L2TP tunnels would
// both need UDP 1701, two PPTP tunnels TCP 1723, and the clients cannot be
// told to use another. selfID is the tunnel being moved, which does not count
// against itself.
func (s *Interfaces) checkPPPPlace(ctx context.Context, node *model.Node, p model.Protocol, selfID uint) error {
	name := strings.ToUpper(string(p))
	var n int64
	q := s.db.WithContext(ctx).Model(&model.Interface{}).
		Where("node_id = ? AND protocol = ?", node.ID, p)
	if selfID != 0 {
		q = q.Where("id <> ?", selfID)
	}
	if err := q.Count(&n).Error; err != nil {
		return fmt.Errorf("service: count %s tunnels: %w", name, err)
	}
	if n > 0 {
		return invalidField("protocol", "%s already has an %s tunnel; a server carries one, because the clients use fixed ports", node.Name, name)
	}
	// IKEv2's and OpenConnect's certificates are made and renewed here, for
	// a node's tunnel as for this server's, and carried to the node with
	// the tunnel (package nodes): what a customer is shown is what the node
	// serves.
	if node.Kind != model.KindLocal && !versionAtLeast(node.Version, 3, 0) {
		v := node.Version
		if v == "" {
			v = "an unknown version"
		}
		return invalidField("nodeId", "%s runs %s; %s needs W-UI 3.0 or later on the node. Update it first", node.Name, v, name)
	}
	return nil
}

// versionAtLeast reports whether a release name like "v3.1.2" is at least
// major.minor. A development build is taken to have everything; a name that
// cannot be read is not.
func versionAtLeast(v string, major, minor int) bool {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if strings.HasPrefix(v, "dev") {
		return true
	}
	parts := strings.SplitN(v, ".", 3)
	if len(parts) < 2 {
		return false
	}
	ma, err1 := strconv.Atoi(parts[0])
	mi, err2 := strconv.Atoi(strings.SplitN(parts[1], "-", 2)[0])
	if err1 != nil || err2 != nil {
		return false
	}
	return ma > major || (ma == major && mi >= minor)
}

// OwnCount is how many of the asking operator's customers are on a tunnel,
// and how many of those are online now.
type OwnCount struct {
	Clients int64
	Online  int64
}

// OwnCounts is, per tunnel, the asking operator's own customers on it and
// how many of them are online -- for the read-only server status a reseller
// or an admin is shown. Counted over their customers alone, as Narrow puts
// it: the tunnel's total would be every other operator's customers in
// aggregate. With no restriction it is every customer, which is the owner's
// view of the same numbers.
func (s *Interfaces) OwnCounts(ctx context.Context) (map[uint]OwnCount, error) {
	type row struct {
		InterfaceID uint
		N           int64
	}
	count := func(online bool) ([]row, error) {
		q := s.db.WithContext(ctx).Model(&model.Account{}).
			Joins("JOIN clients ON clients.id = accounts.client_id").
			Select("accounts.interface_id AS interface_id, COUNT(DISTINCT accounts.client_id) AS n").
			Group("accounts.interface_id")
		if online {
			// UTC, as handshakes are stored: the owner may set the panel's
			// time zone, and a local cutoff compares wrong against them.
			q = q.Where("accounts.last_handshake > ?", onlineSince())
			paused, err := PausedOperatorIDs(ctx, s.db)
			if err != nil {
				return nil, err
			}
			q = notUnderPaused(q, "clients.", paused)
		}
		var out []row
		err := scope.Narrow(ctx, q, "clients.owner_id").Scan(&out).Error
		return out, err
	}
	out := map[uint]OwnCount{}
	all, err := count(false)
	if err != nil {
		return nil, fmt.Errorf("service: count own customers per tunnel: %w", err)
	}
	for _, r := range all {
		out[r.InterfaceID] = OwnCount{Clients: r.N}
	}
	live, err := count(true)
	if err != nil {
		return nil, fmt.Errorf("service: count own customers online per tunnel: %w", err)
	}
	for _, r := range live {
		c := out[r.InterfaceID]
		c.Online = r.N
		out[r.InterfaceID] = c
	}
	return out, nil
}

// Running is the enabled tunnels and the enabled remote nodes, for the
// list of what is going wrong with them.
func (s *Interfaces) Running(ctx context.Context) ([]model.Interface, []model.Node, error) {
	var ifaces []model.Interface
	if err := s.db.WithContext(ctx).Where("enabled = ?", true).Find(&ifaces).Error; err != nil {
		return nil, nil, fmt.Errorf("service: read the tunnels: %w", err)
	}
	var nodes []model.Node
	if err := s.db.WithContext(ctx).Where("enabled = ? AND kind <> ?", true, model.KindLocal).Find(&nodes).Error; err != nil {
		return nil, nil, fmt.Errorf("service: read the nodes: %w", err)
	}
	return ifaces, nodes, nil
}
