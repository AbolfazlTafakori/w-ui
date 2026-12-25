package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/abolfazl/w-ui/internal/backend/ikev2driver"
	"github.com/abolfazl/w-ui/internal/backend/l2tpdriver"
	"github.com/abolfazl/w-ui/internal/backend/occdriver"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/devguide"
	"github.com/abolfazl/w-ui/internal/endpoints"
	"github.com/abolfazl/w-ui/internal/masquelink"
	"github.com/abolfazl/w-ui/internal/ovpnconf"
	"github.com/abolfazl/w-ui/internal/sblink"
	"github.com/abolfazl/w-ui/internal/wgconf"
	"github.com/abolfazl/w-ui/internal/xraylink"
)

// Profile is a rendered client configuration.
type Profile struct {
	Filename string `json:"filename"`
	MIMEType string `json:"mimeType"`
	Body     string `json:"body"`

	// Username and Secret are set for OpenVPN and L2TP, where the credential
	// is entered in the client rather than carried in a key.
	Username string `json:"username,omitempty"`
	Secret   string `json:"secret,omitempty"`
	// The host this file was written for, when it was written for one.
	HostID          uint   `json:"hostId,omitempty"`
	HostName        string `json:"hostName,omitempty"`
	HostDescription string `json:"hostDescription,omitempty"`

	// AmneziaKey is an AmneziaWG file as the AmneziaVPN app imports it, in
	// a link or a QR code.
	AmneziaKey string `json:"amneziaKey,omitempty"`

	// Guides are, for every device that can dial this file's protocol, where
	// its settings are and what goes in each field, filled in: a page shows
	// the one the customer picks.
	Guides []devguide.View `json:"guides,omitempty"`
}

// Profile renders the configuration for one device: the first of its host
// variants, which is the interface's own endpoint when it has no hosts.
func (s *Clients) Profile(ctx context.Context, accountID uint) (*Profile, error) {
	all, err := s.Profiles(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return &all[0], nil
}

// Profiles renders one configuration per host the device can reach, as
// the subscription hands them out.
func (s *Clients) Profiles(ctx context.Context, accountID uint) ([]Profile, error) {
	var acc model.Account
	if err := s.db.WithContext(ctx).First(&acc, accountID).Error; err != nil {
		return nil, fmt.Errorf("%w: device %d", ErrNotFound, accountID)
	}
	iface, err := s.loadInterface(ctx, acc.InterfaceID)
	if err != nil {
		return nil, err
	}
	// The file is named after the customer, so what lands in their app is
	// the name the operator gave them rather than "device-1".
	var owner model.Client
	if err := s.db.WithContext(ctx).Preload("Accounts", accountsInOrder).First(&owner, acc.ClientID).Error; err != nil {
		return nil, fmt.Errorf("%w: customer %d", ErrNotFound, acc.ClientID)
	}
	if err := s.withHosts(ctx, iface); err != nil {
		return nil, err
	}
	return renderProfiles(&owner, &acc, iface)
}

// DeviceProfiles is one device's configurations, for a customer's whole set.
type DeviceProfiles struct {
	DeviceID uint      `json:"deviceId"`
	Profiles []Profile `json:"profiles"`
}

// ClientProfiles renders every configuration of every device a customer
// holds, in one go: the customer, each tunnel and its hosts read once, not
// once a device. The QR dialog asked device by device, one request after
// another, and a customer of ten users on three tunnels kept it waiting on
// thirty round trips before it showed anything.
func (s *Clients) ClientProfiles(ctx context.Context, clientID uint) ([]DeviceProfiles, error) {
	// Read the way every read of a customer is, narrowed to the caller's.
	owner, err := s.Get(ctx, clientID)
	if err != nil {
		return nil, err
	}
	ifaces := map[uint]*model.Interface{}
	out := make([]DeviceProfiles, 0, len(owner.Accounts))
	for i := range owner.Accounts {
		acc := &owner.Accounts[i]
		iface, ok := ifaces[acc.InterfaceID]
		if !ok {
			if iface, err = s.loadInterface(ctx, acc.InterfaceID); err != nil {
				return nil, err
			}
			if err := s.withHosts(ctx, iface); err != nil {
				return nil, err
			}
			ifaces[acc.InterfaceID] = iface
		}
		// A user on a 3x-ui or Pasarguard inbound has their link from that
		// panel, not a file from this one: left out, as asking for that
		// device alone refuses it, rather than failing everyone else's.
		if iface.Protocol == model.ProtocolXray {
			continue
		}
		list, err := renderProfiles(owner, acc, iface)
		if err != nil {
			return nil, err
		}
		out = append(out, DeviceProfiles{DeviceID: acc.ID, Profiles: list})
	}
	return out, nil
}

// withHosts reads the addresses an interface is reached at onto it.
func (s *Clients) withHosts(ctx context.Context, iface *model.Interface) error {
	var hosts []model.Host
	if err := s.db.WithContext(ctx).Where("interface_id = ?", iface.ID).Order("priority, id").Find(&hosts).Error; err != nil {
		return fmt.Errorf("service: read hosts: %w", err)
	}
	iface.Hosts = hosts
	return nil
}

// renderProfiles is a device's configurations, one per host variant of its
// interface; owner carries every file of the customer, for the file names.
func renderProfiles(owner *model.Client, acc *model.Account, iface *model.Interface) ([]Profile, error) {
	var out []Profile
	for _, v := range endpoints.VariantsFor(iface, "") {
		at := endpoints.WithEndpoint(*iface, v)
		var p *Profile
		switch iface.Protocol {
		case model.ProtocolWireGuard:
			p = renderWireGuard(acc, &at)
		case model.ProtocolOpenVPN:
			p = renderOpenVPN(acc, &at)
		case model.ProtocolL2TP, model.ProtocolPPTP, model.ProtocolIKEv2, model.ProtocolOpenConnect:
			p = renderPPP(acc, &at)
		case model.ProtocolXrayNative:
			p = renderXray(acc, &at, v)
		case model.ProtocolHysteria2, model.ProtocolTUIC, model.ProtocolAnyTLS, model.ProtocolShadowTLS:
			p = renderSingbox(acc, &at, v)
		case model.ProtocolMASQUE:
			p = renderMasque(acc, &at)
		default:
			return nil, fmt.Errorf("%w: protocol %q", ErrInvalid, iface.Protocol)
		}
		if p == nil {
			// An inbound with nothing to dial or no keys yet has no file; the
			// customer's others are still theirs to see.
			continue
		}
		p.Filename = deviceFilename(owner.Name, iface.Name, p.Filename, fileParts(owner.Accounts, *acc, iface.Name, v)...)
		p.Guides = devguide.Views(guideValues(acc, &at, p.Filename))
		if v.Host != nil {
			p.HostID = v.Host.ID
			p.HostName = v.Host.Name
			p.HostDescription = v.Host.Description
		}
		out = append(out, *p)
	}
	return out, nil
}

func renderWireGuard(acc *model.Account, iface *model.Interface) *Profile {
	// Rendered by the shared generator, the same one the driver writes the
	// server side with. Two copies would eventually disagree and hand a
	// customer a file the server no longer matches.
	p := &Profile{
		Filename: fmt.Sprintf("%s.conf", filenameFor(acc)),
		MIMEType: "text/plain; charset=utf-8",
		Body:     wgconf.RenderClient(acc, iface),
	}
	if iface.Mode == model.ModeAmnezia {
		p.AmneziaKey = wgconf.AmneziaVPNKey(p.Body)
	}
	return p
}

func renderOpenVPN(acc *model.Account, iface *model.Interface) *Profile {
	// Rendered by the shared generator, the same one the driver writes the
	// server side with. Two copies would eventually disagree about a cipher or
	// a port and produce a failure that names neither.
	return &Profile{
		Filename: fmt.Sprintf("%s.ovpn", filenameFor(acc)),
		MIMEType: "application/x-openvpn-profile",
		Body:     ovpnconf.RenderClient(acc, iface),
		Username: acc.Username,
		Secret:   acc.Secret,
	}
}

// renderXray is the device's vless:// link, built the same way the server's
// own inbound is so the two cannot disagree. A link, not a file: it carries no
// sign-in and the subscription hands it out as one of the links a proxy app
// imports.
func renderXray(acc *model.Account, iface *model.Interface, v endpoints.HostVariant) *Profile {
	name := iface.Name
	if iface.ListedAs != "" {
		name = iface.ListedAs
	}
	if v.Host != nil && v.Host.Name != "" {
		name += " · " + v.Host.Name
	}
	return &Profile{
		Filename: fmt.Sprintf("%s.txt", filenameFor(acc)),
		MIMEType: "text/plain; charset=utf-8",
		Body:     strings.Join(xraylink.Links(iface, acc, name), "\n"),
	}
}

// renderSingbox is the device's hysteria2://, tuic:// or anytls:// link, or for
// ShadowTLS the pair of outbounds a sing-box app imports: what the driver
// renders for the subscription, from the same package. Nil when there is none.
func renderSingbox(acc *model.Account, iface *model.Interface, v endpoints.HostVariant) *Profile {
	name := iface.Name
	if v.Host != nil && v.Host.Name != "" {
		name += " · " + v.Host.Name
	}
	if iface.Protocol == model.ProtocolShadowTLS {
		body, ok := sblink.ShadowTLSOutbounds(iface, acc, name)
		if !ok {
			return nil
		}
		return &Profile{
			Filename: filenameFor(acc) + "-shadowtls.json",
			MIMEType: "application/json; charset=utf-8",
			Body:     string(body),
		}
	}
	link := sblink.Link(iface, acc, name)
	if link == "" {
		return nil
	}
	return &Profile{
		Filename: filenameFor(acc) + "-" + string(iface.Protocol) + ".txt",
		MIMEType: "text/plain; charset=utf-8",
		Body:     link,
	}
}

// renderMasque is the device's MASQUE profile, with its sign-in in it.
func renderMasque(acc *model.Account, iface *model.Interface) *Profile {
	body, ok := masquelink.Profile(iface, acc)
	if !ok {
		return nil
	}
	return &Profile{
		Filename: filenameFor(acc) + "-masque.json",
		MIMEType: "application/json; charset=utf-8",
		Body:     string(body),
	}
}

// renderPPP is the sign-in a customer types into their device: an L2TP or
// PPTP client imports no file. Rendered by the driver's own function, the same
// one the subscription uses, so the two cannot disagree.
func renderPPP(acc *model.Account, iface *model.Interface) *Profile {
	return &Profile{
		Filename: fmt.Sprintf("%s-%s.txt", filenameFor(acc), iface.Protocol),
		MIMEType: "text/plain; charset=utf-8",
		Body:     signInText(acc, iface),
		Username: acc.Username,
		Secret:   acc.Secret,
	}
}

// signInText is a typed-in sign-in as a page of text.
func signInText(acc *model.Account, iface *model.Interface) string {
	if iface.Protocol == model.ProtocolIKEv2 {
		return ikev2driver.Profile(acc, iface)
	}
	if iface.Protocol == model.ProtocolOpenConnect {
		return occdriver.Profile(acc, iface)
	}
	return l2tpdriver.Profile(acc, iface)
}

// withheldText is signInText without the sign-in.
func withheldText(acc *model.Account, iface *model.Interface) string {
	if iface.Protocol == model.ProtocolIKEv2 {
		return ikev2driver.WithheldProfile(acc, iface)
	}
	if iface.Protocol == model.ProtocolOpenConnect {
		return occdriver.WithheldProfile(acc, iface)
	}
	return l2tpdriver.WithheldProfile(acc, iface)
}

func filenameFor(acc *model.Account) string {
	name := slug(acc.DeviceName)
	return fmt.Sprintf("%s-%d", name, acc.ID)
}
