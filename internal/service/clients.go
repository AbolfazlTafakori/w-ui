package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/abolfazl/w-ui/internal/capacity"
	"github.com/abolfazl/w-ui/internal/database"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/idset"
	"github.com/abolfazl/w-ui/internal/ipam"
	"github.com/abolfazl/w-ui/internal/l2tpconf"
	"github.com/abolfazl/w-ui/internal/optional"
	"github.com/abolfazl/w-ui/internal/ovpnconf"
	"github.com/abolfazl/w-ui/internal/scope"
	"github.com/abolfazl/w-ui/internal/wgkey"
	"github.com/abolfazl/w-ui/internal/xraykey"
)

// Clients manages the sellable unit and its devices.
type Clients struct {
	db    *gorm.DB
	pools *ipam.Pools
	log   *slog.Logger

	// live is what is happening now, and changes is told when something a
	// customer sees changes: both set once the panel's data plane is up
	// (SetLive, SetChanges), nil for a CLI.
	live    Live
	changes *Changes

	// subClashes counts, per reseller, the subscription ids refused as
	// taken. See checkSubID.
	subClashes *clashCounter
	// ipj is the address journal of the transaction this view runs in
	// (withSeats); nil outside one.
	ipj *ipJournal
	// remote is the panels used as nodes, whose users are brought in
	// (SetRemote); nil for a CLI.
	remote RemotePanels
}

// clashCounter is a small sliding window of refusals per operator.
type clashCounter struct {
	mu   sync.Mutex
	seen map[uint][]time.Time
}

const (
	clashWindow = time.Hour
	clashLimit  = 5
)

func (c *clashCounter) prune(id uint, now time.Time) []time.Time {
	kept := c.seen[id][:0]
	for _, t := range c.seen[id] {
		if now.Sub(t) < clashWindow {
			kept = append(kept, t)
		}
	}
	c.seen[id] = kept
	return kept
}

func (c *clashCounter) blocked(id uint, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen == nil {
		return false
	}
	return len(c.prune(id, now)) >= clashLimit
}

func (c *clashCounter) miss(id uint, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen == nil {
		c.seen = map[uint][]time.Time{}
	}
	c.seen[id] = append(c.prune(id, now), now)
}

// NewClients builds the client service.
func NewClients(db *gorm.DB, pools *ipam.Pools, log *slog.Logger) *Clients {
	return &Clients{db: db, pools: pools, log: log, subClashes: &clashCounter{}}
}

// CreateInput describes a new client.
type CreateInput struct {
	// HandTo makes the customer another operator's in the same change
	// (Transfer): both happen or neither does.
	HandTo *HandTo `json:"handTo"`

	Name string `json:"name"`
	Note string `json:"note"`
	// Groups the customer is in; Group is the one-label form an older
	// caller sends, taken as a list of one.
	Group      string   `json:"group"`
	Groups     []string `json:"groups"`
	TelegramID int64    `json:"telegramId"`
	BaleID     int64    `json:"baleId"`
	// InterfaceID is the tunnel a customer is placed on. Kept for callers that
	// sell one server, and it is the first entry of InterfaceIDs when both are
	// given.
	InterfaceID uint `json:"interfaceId"`

	// InterfaceIDs is every tunnel this customer may connect to.
	//
	// One plan, several servers: the allowance, the expiry and the device
	// limit are the customer's and are shared across all of them, so when one
	// server is blocked the others keep working on the same purchase. Each
	// tunnel needs its own credentials — a WireGuard peer carries a key per
	// interface and each OpenVPN tunnel has its own authority — so a device
	// gets one account on every tunnel it is allowed to reach.
	InterfaceIDs []uint `json:"interfaceIds"`

	QuotaBytes     uint64           `json:"quotaBytes"`
	ExpiresAt      *time.Time       `json:"expiresAt"`
	DeviceLimit    int              `json:"deviceLimit"`
	RateBitsPerSec uint64           `json:"rateBitsPerSec"`
	ResetCycle     model.ResetCycle `json:"resetCycle"`

	// StartOnFirstUse defers the clock until the customer connects, with
	// DurationDays standing in for a date until then.
	StartOnFirstUse bool `json:"startOnFirstUse"`
	DurationDays    int  `json:"durationDays"`

	// Historical marks a record being restored rather than a plan being sold.
	// It is not part of the API: an expiry in the past is a typo on the form
	// and a fact in an import, and only the importer may say which.
	Historical bool `json:"-"`

	// Adopt, by tunnel, is the user on another panel each file there takes
	// over rather than being made anew; UsedBytes what that user had spent.
	// Set only by an import from a 3x-ui or Pasarguard node.
	Adopt     map[uint]AdoptedAccount `json:"-"`
	UsedBytes uint64                  `json:"-"`

	// SubID is the secret in the customer's subscription link, when the
	// operator wants to choose it -- a reseller carrying customers over from
	// another panel keeps their links working by keeping their ids. Left
	// empty one is generated. 8 to 64 characters of letters, digits, - and _,
	// unique across customers.
	SubID string `json:"subId"`

	// Enabled, when given and false, creates the customer switched off: a
	// plan sold ahead of time, or a row prepared for a customer who has not
	// paid yet. Absent, they are active.
	Enabled *bool `json:"enabled"`

	// OpenVPNUsername and OpenVPNPassword, when given, are the credentials
	// the customer's first device gets on every OpenVPN tunnel it is put on
	// -- what a reseller who sells "username and password" plans types in
	// themselves. Left empty they are generated. A second device on the
	// same tunnel gets the username with a number after it, since a tunnel
	// knows its sessions by name.
	OpenVPNUsername string `json:"openvpnUsername"`
	OpenVPNPassword string `json:"openvpnPassword"`

	// OpenVPNUsers are the credentials per user, in the plan's order: the
	// first entry is user 1's, the second user 2's. A plan for several is
	// several people, and each logs in as themselves -- which is what keeps
	// a two-user plan two single-user plans. An empty entry is generated;
	// the two fields above are the same thing for a plan of one.
	OpenVPNUsers []OpenVPNUser `json:"openvpnUsers"`

	// DeviceNames seeds the first devices. When empty one device is created,
	// because a client with no device has nothing to hand the customer.
	DeviceNames []string `json:"deviceNames"`
}

// Create builds a client and its initial devices.
//
// The protocol is taken from the interface rather than asked for separately: an
// account only exists on an interface, and an interface serves exactly one
// protocol, so accepting both would allow them to disagree.
func (s *Clients) createRaw(ctx context.Context, in CreateInput) (*model.Client, error) {
	if err := checkBarred(ctx); err != nil {
		return nil, err
	}
	ifaces, err := s.loadInterfaces(ctx, in.chosenInterfaces())
	if err != nil {
		return nil, err
	}
	names, err := s.validateCreate(&in)
	if err != nil {
		return nil, err
	}
	if err := s.checkCeiling(ctx, in.DeviceLimit, -1); err != nil {
		return nil, err
	}
	// The first tunnel decides the protocol recorded on the customer, which is
	// only a label for the list; what each device actually speaks is settled
	// per account by the tunnel it sits on.
	iface := ifaces[0]

	client := model.Client{
		OwnerID:        OwnerOf(ctx),
		AdminID:        AdminStampOf(ctx),
		Name:           in.Name,
		Note:           in.Note,
		Group:          firstGroup(groupsOf(in.Groups, in.Group)),
		TelegramID:     in.TelegramID,
		BaleID:         in.BaleID,
		Protocol:       iface.Protocol,
		QuotaBytes:     in.QuotaBytes,
		ExpiresAt:      in.ExpiresAt,
		DeviceLimit:    in.DeviceLimit,
		RateBitsPerSec: in.RateBitsPerSec,
		ResetCycle:     in.ResetCycle,
		Status:         model.StatusActive,

		StartOnFirstUse: in.StartOnFirstUse,
		DurationDays:    in.DurationDays,
		UsedBytes:       in.UsedBytes,
	}
	if in.Enabled != nil && !*in.Enabled {
		client.Status = model.StatusDisabled
	}
	// The link's secret is settled now rather than the first time the link
	// is asked for, so the id shown on the form is the id that works.
	subID, err := s.checkSubID(ctx, 0, in.SubID)
	if err != nil {
		return nil, err
	}
	if subID == "" {
		if subID, err = newSubToken(); err != nil {
			return nil, err
		}
	}
	client.SubToken = subID

	// A deferred plan carries a duration instead of a date. Keeping both would
	// leave two answers to "when does this end", and the wrong one would be
	// enforced the moment the customer connected.
	if client.StartOnFirstUse && client.DurationDays > 0 {
		client.ExpiresAt = nil
	} else {
		client.StartOnFirstUse = false
		client.DurationDays = 0
		client.DurationHours = 0
	}

	// Addresses are reserved before the transaction opens and released if it
	// fails, so a rolled-back create cannot leak addresses out of the pool.
	// One address per device per tunnel: a device needs its own credentials on
	// each server it is allowed to reach.
	addrs := make(map[uint][]netip.Addr, len(ifaces))
	var releases []func()
	release := func() {
		for _, r := range releases {
			r()
		}
	}
	for _, f := range ifaces {
		got, rel, err := s.reserve(ctx, f.ID, len(names))
		if err != nil {
			release()
			return nil, err
		}
		addrs[f.ID] = got
		releases = append(releases, rel)
	}

	creds, err := s.checkOpenVPNCredentials(ctx, ifaces, 0, openvpnUsersOf(in.OpenVPNUsers, in.OpenVPNUsername, in.OpenVPNPassword))
	if err != nil {
		for _, rel := range releases {
			rel()
		}
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&client).Error; err != nil {
			return fmt.Errorf("create client: %w", err)
		}
		if err := setGroups(ctx, tx, client.ID, groupsOf(in.Groups, in.Group)); err != nil {
			return err
		}
		for _, f := range ifaces {
			for i, name := range names {
				acc, err := s.buildAccount(&client, f, name, addrs[f.ID][i])
				if err != nil {
					return err
				}
				creds.apply(acc, f, i)
				if a, ok := in.Adopt[f.ID]; ok && i == 0 {
					acc.Adopted, acc.Secret, acc.XUIUp, acc.XUIDown = a.Remote, a.Secret, a.Up, a.Down
					acc.XUIOn = a.On
				}
				if err := tx.Create(acc).Error; err != nil {
					return fmt.Errorf("create device %q on %s: %w", name, f.Name, err)
				}
				// A false is the column's default to gorm, which writes true.
				if acc.Adopted != "" && !acc.XUIOn {
					if err := tx.Model(acc).Update("xui_on", false).Error; err != nil {
						return err
					}
				}
				if err := tx.Create(&model.IPLease{
					AccountID: acc.ID,
					ClientID:  client.ID,
					IP:        acc.IP,
					FromTS:    time.Now().UTC(),
				}).Error; err != nil {
					return fmt.Errorf("record address lease: %w", err)
				}
			}
		}
		return nil
	})
	if err != nil {
		release()
		return nil, fmt.Errorf("service: %w", err)
	}

	s.log.Info("client created",
		"id", client.ID, "name", client.Name, "protocol", client.Protocol,
		"devices", len(names), "tunnels", len(ifaces),
		"accounts", len(names)*len(ifaces), "quotaBytes", client.QuotaBytes)

	return s.Get(ctx, client.ID)
}

// chosenInterfaces is every tunnel the caller asked for, de-duplicated and in
// the order they gave.
//
// Both fields are accepted so a caller selling one server keeps working
// unchanged. Order is kept because the first one decides the protocol label on
// the customer's row, and an operator who listed a WireGuard tunnel first
// should not find their customer described as OpenVPN.
func (in CreateInput) chosenInterfaces() []uint {
	out := make([]uint, 0, len(in.InterfaceIDs)+1)
	seen := map[uint]bool{}
	for _, id := range append([]uint{in.InterfaceID}, in.InterfaceIDs...) {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// loadInterfaces reads every tunnel a customer is being placed on.
//
// All of them are checked before anything is created: half a customer, on two
// of the three servers they paid for, is worse than a refusal that says which
// tunnel was wrong.
func (s *Clients) loadInterfaces(ctx context.Context, ids []uint) ([]*model.Interface, error) {
	if len(ids) == 0 {
		return nil, invalidField("interfaceId", "choose at least one server for this customer")
	}
	sc := ScopeOf(ctx)
	out := make([]*model.Interface, 0, len(ids))
	for _, id := range ids {
		// Checked before the tunnel is read, so a reseller probing ids
		// learns the same thing for one that exists and one that does not.
		if !sc.Allows(id) {
			return nil, invalidField("interfaceIds", "that server is not one of yours")
		}
		iface, err := s.loadInterface(ctx, id)
		if err != nil {
			return nil, err
		}
		if iface.Protocol == model.ProtocolXray {
			switch v := iface.XUI.V; {
			case v.Gone:
				return nil, invalidField("interfaceIds", "the inbound %q was removed on its 3x-ui panel", iface.Name)
			case !v.Customers:
				return nil, invalidField("interfaceIds", "customers cannot be added to a %s inbound (%q) of a 3x-ui panel", v.Kind, iface.Name)
			}
		}
		out = append(out, iface)
	}
	return out, nil
}

// checkBarred refuses a change from an operator who has been switched off,
// whose term has ended, or whose allowance is gone.
//
// Their customers are already off -- the reconciler suspends everything a
// barred operator holds, so nothing they edit is being served. What this
// stops is the storing up: a reseller with a week left could otherwise push
// every customer a year out and top each one to half a terabyte, and all of
// it would come into effect the moment they were switched back on. Reading
// is left alone, so they can still see the book they are being asked to pay
// for.
func checkBarred(ctx context.Context) error {
	sc := ScopeOf(ctx)
	if !sc.Capped || sc.Barred == "" {
		return nil
	}
	return fmt.Errorf("%w: %w: %s", ErrInvalid, ErrBarred, sc.Barred)
}

// checkCeiling refuses a plan an operator with a user ceiling cannot be
// sold: one for no users, or for any number at once, which the ceiling
// could not count. Whether they have the users left is not asked here: it is
// settled with the customer itself, in its transaction (withSeats), so two
// requests at once cannot both be let through on one free seat.
//
// users is what the customer's plan is to be for, was what it was for
// before: -1 for a new customer.
func (s *Clients) checkCeiling(ctx context.Context, users, was int) error {
	sc := ScopeOf(ctx)
	if !sc.Capped {
		return nil
	}
	if err := checkBarred(ctx); err != nil {
		return err
	}
	if users == was || users > 0 {
		return nil
	}
	acc, err := capacity.Account(s.db.WithContext(ctx), sc.AdminID, model.CapacityUsers)
	if err != nil {
		return err
	}
	if acc != nil {
		return invalidField("deviceLimit",
			"your customers are counted in users, so each is for a number of users: give 1 or more")
	}
	return nil
}

// buildAccount generates the credentials for one device.
func (s *Clients) buildAccount(client *model.Client, iface *model.Interface, name string, addr netip.Addr) (*model.Account, error) {
	acc := &model.Account{
		ClientID:    client.ID,
		InterfaceID: iface.ID,
		NodeID:      iface.NodeID,
		DeviceName:  name,
		IP:          addr.String(),
		Enabled:     true,
	}

	switch iface.Protocol {
	case model.ProtocolWireGuard:
		pair, err := wgkey.NewPair()
		if err != nil {
			return nil, err
		}
		acc.PrivateKey = pair.Private.String()
		acc.PublicKey = pair.Public.String()
		acc.PresharedKey = pair.Preshared.String()
		if acc.StealthSecret, err = newStealthSecret(); err != nil {
			return nil, err
		}

	case model.ProtocolOpenVPN, model.ProtocolL2TP, model.ProtocolPPTP, model.ProtocolIKEv2, model.ProtocolOpenConnect:
		// The same shape on both: a username and a password typed into the
		// client, drawn from an alphabet every client and pppd's secrets
		// file take as it is.
		secret, err := ovpnconf.NewSecret(16)
		if err != nil {
			return nil, err
		}
		// The username carries the client so the management interface,
		// which identifies sessions by common name, maps a live session back to
		// a customer without a lookup.
		acc.Username = fmt.Sprintf("s%d-%s", client.ID, slug(name))
		acc.Secret = secret

	case model.ProtocolXray:
		// The client's credential on the 3x-ui panel; its email there is
		// made from the account's id once it has one.
		secret, err := xuiSecret(iface.XUI.V)
		if err != nil {
			return nil, err
		}
		acc.Secret = secret

	case model.ProtocolXrayNative:
		// The device's identity: a UUID for VLESS and VMess, a password for
		// Trojan. It carries no tunnel traffic by its address -- xray meters it
		// by its email -- but it still gets one from the pool, like every other
		// device, so it is unique on the inbound and flows through the same
		// desired set and sync.
		switch iface.Xray.V.Variant {
		case model.XrayTrojan:
			secret, err := ovpnconf.NewSecret(16)
			if err != nil {
				return nil, err
			}
			acc.Secret = secret
		case model.XrayShadowsocks:
			// The device's own Shadowsocks key, of the method's length; its
			// link joins it to the inbound's server key.
			key, err := xraykey.NewShadowsocks(iface.Xray.V.Method)
			if err != nil {
				return nil, err
			}
			acc.Secret = key
		default:
			id, err := xraykey.NewUUID()
			if err != nil {
				return nil, err
			}
			acc.Secret = id
		}

	case model.ProtocolHysteria2:
		// The device's Hysteria2 password. Like an xray device it carries no
		// tunnel traffic by its address -- sing-box meters it by its user name --
		// but it still gets one from the pool so it is unique on the inbound and
		// flows through the same desired set and sync.
		secret, err := ovpnconf.NewSecret(16)
		if err != nil {
			return nil, err
		}
		acc.Secret = secret

	case model.ProtocolTUIC:
		// A TUIC device is a UUID and a password; the UUID is its Secret and the
		// password is derived from it (model.TUICPassword), so only the UUID is
		// stored. It too gets a pool address to flow through the desired set.
		id, err := xraykey.NewUUID()
		if err != nil {
			return nil, err
		}
		acc.Secret = id

	case model.ProtocolAnyTLS:
		// The device's AnyTLS password, metered by sing-box by its user name;
		// like the others it gets a pool address to flow through the desired set.
		secret, err := ovpnconf.NewSecret(16)
		if err != nil {
			return nil, err
		}
		acc.Secret = secret

	case model.ProtocolShadowTLS:
		// A ShadowTLS device is its inner Shadowsocks 2022 per-user key, of the
		// inbound method's length; its link joins it to the inbound's server
		// key. The shared cover password is on the inbound, not the device.
		key, err := xraykey.NewShadowsocks(iface.ShadowTLS.V.Method)
		if err != nil {
			return nil, err
		}
		acc.Secret = key

	case model.ProtocolMASQUE:
		// A MASQUE device signs in with HTTP Basic credentials: its MasqueName
		// and this Secret as the password. Unlike the self-metered proxies above,
		// its pool address is the tunnel's: CONNECT-IP hands the device that
		// overlay address, the way WireGuard does, while the engine still meters
		// it in userspace.
		secret, err := ovpnconf.NewSecret(16)
		if err != nil {
			return nil, err
		}
		acc.Secret = secret
	}
	return acc, nil
}

// reserve allocates n addresses and returns a function that gives them back.
func (s *Clients) reserve(ctx context.Context, interfaceID uint, n int) ([]netip.Addr, func(), error) {
	alloc, err := s.pools.Get(interfaceID)
	if err != nil {
		return nil, nil, err
	}

	addrs := make([]netip.Addr, 0, n)
	release := func() {
		for _, a := range addrs {
			if err := alloc.Release(a); err != nil {
				s.log.Error("could not return address to pool", "address", a, "error", err)
			} else {
				s.noteFreed(alloc, a)
			}
		}
	}

	for i := 0; i < n; i++ {
		addr, err := alloc.Allocate()
		if err == nil {
			s.noteTaken(alloc, addr)
		}
		if err != nil {
			release()
			if errors.Is(err, ipam.ErrPoolFull) {
				// Names the tunnel and says how to get out of it. "interface 1"
				// is an identifier the operator has never seen, on a page that
				// shows names.
				name := s.interfaceName(ctx, interfaceID)
				return nil, nil, fmt.Errorf(
					"%w: every address on %s is in use. Give it a wider subnet, "+
						"or remove devices that are no longer needed",
					ErrPoolExhausted, name)
			}
			return nil, nil, err
		}
		addrs = append(addrs, addr)
	}
	return addrs, release, nil
}

// checkText refuses a value longer than its column, or one carrying control
// characters.
//
// The columns are sized, and PostgreSQL enforces the size: a name past it was
// a database error and a 500 rather than a sentence about the name. A line
// break or an escape sequence in a name is never meant, and it is carried into
// places that read lines -- the log, the CSV export, a Telegram message.
func checkText(field, value string, limit int) error {
	if utf8.RuneCountInString(value) > limit {
		return invalidField(field, "at most %d characters", limit)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return invalidField(field, "no line breaks or control characters")
		}
	}
	return nil
}

// The sizes of the columns these are written to.
const (
	maxClientName = 128
	maxClientNote = 512
	maxDeviceName = 64
)

func (s *Clients) validateCreate(in *CreateInput) ([]string, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return nil, invalidField("name", "name is required")
	}
	if err := checkText("name", in.Name, maxClientName); err != nil {
		return nil, err
	}
	if len(in.Note) > 0 {
		if utf8.RuneCountInString(in.Note) > maxClientNote {
			return nil, invalidField("note", "at most %d characters", maxClientNote)
		}
	}
	// 0 is unlimited: the customer may be connected from as many places as
	// they like. Anything above 50 is a typo.
	if in.DeviceLimit < 0 {
		in.DeviceLimit = 0
	}
	if in.DeviceLimit > 50 {
		return nil, invalidField("deviceLimit", "device limit must be between 0 and 50")
	}
	if err := checkPlanSize(in.QuotaBytes, in.DurationDays); err != nil {
		return nil, err
	}
	switch in.ResetCycle {
	case "":
		in.ResetCycle = model.ResetNone
	case model.ResetNone, model.ResetDaily, model.ResetWeekly, model.ResetMonthly:
	default:
		return nil, invalidField("resetCycle", "unknown reset cycle %q", in.ResetCycle)
	}
	// A date in the past is a mistake when someone is selling a plan, and a
	// fact when a record is being restored. Import says so; the form does not.
	if !in.Historical && in.ExpiresAt != nil && in.ExpiresAt.Before(time.Now()) {
		return nil, invalidField("expiresAt", "expiry is in the past")
	}

	names := make([]string, 0, len(in.DeviceNames))
	for _, n := range in.DeviceNames {
		if n = strings.TrimSpace(n); n != "" {
			if err := checkText("deviceNames", n, maxDeviceName); err != nil {
				return nil, err
			}
			names = append(names, n)
		}
	}
	// One file per user. A plan for one is one file; a plan for three is
	// three files, each its own person's, each allowed one device at a
	// time -- so a two-user plan is two single-user plans that share an
	// allowance, which is the simplest thing to sell and to check.
	if len(names) == 0 {
		names = seatNames(in.DeviceLimit, nil)
	}
	// Files are not the limit; connections at once are, and the reconciler
	// holds a customer to those. A single-user plan may well hold a file for
	// every device its owner has, used one at a time.
	if len(names) > maxDeviceFiles {
		return nil, fmt.Errorf("%w: %d devices requested; at most %d per customer",
			ErrInvalid, len(names), maxDeviceFiles)
	}
	return names, nil
}

// maxDeviceFiles caps the files one customer can hold. Connections at once
// are the plan's limit and enforced live; this only keeps a runaway script
// from filling a subnet under one name.
const maxDeviceFiles = 64

// AddDevice adds one device to an existing client.
// AddDevice gives a customer a file for one more device, settled as any
// change to a customer is (withSeats): on consumable users a file for a
// user who was not there is new credentials, and is paid for.
func (s *Clients) AddDevice(ctx context.Context, subID uint, name string) ([]*model.Account, error) {
	var out []*model.Account
	err := s.withSeats(ctx, []uint{subID}, false, func(v *Clients) ([]uint, error) {
		var err error
		out, err = v.addDeviceRaw(ctx, subID, name)
		return nil, err
	})
	return out, err
}

func (s *Clients) addDeviceRaw(ctx context.Context, subID uint, name string) ([]*model.Account, error) {
	if err := checkBarred(ctx); err != nil {
		return nil, err
	}
	client, err := s.Get(ctx, subID)
	if err != nil {
		return nil, err
	}

	// Devices, not accounts. A customer on three servers holds three accounts
	// per device, and counting rows here would refuse their second device on
	// the grounds that they already have three.
	devices := deviceNames(client.Accounts)
	if len(devices) >= maxDeviceFiles {
		return nil, &FieldError{
			Field: "deviceLimit",
			// Deliberately not opened with the customer's name. Messages are
			// capitalised on the way out, and a name is not ours to re-case:
			// "iPhone user" would be shown back as "IPhone user". The name is
			// on the page this appears on regardless.
			Err: fmt.Errorf(
				"%w: this customer already has %d devices (%s), which is the most one can hold",
				ErrDeviceLimit, len(devices), client.Name),
		}
	}

	name = strings.TrimSpace(name)
	if name == "" {
		name = fmt.Sprintf("device-%d", len(devices)+1)
	}
	if err := checkText("name", name, maxDeviceName); err != nil {
		return nil, err
	}
	for _, existing := range devices {
		if strings.EqualFold(existing, name) {
			return nil, invalidField("name", "this customer already has a device called %q", name)
		}
	}

	// The new device goes on every server the customer already reaches, or it
	// would be the one device that stops working when the others fail over.
	ifaces, err := s.loadInterfaces(ctx, clientInterfaces(client.Accounts))
	if err != nil {
		return nil, err
	}

	addrs := make(map[uint][]netip.Addr, len(ifaces))
	var releases []func()
	release := func() {
		for _, r := range releases {
			r()
		}
	}
	for _, f := range ifaces {
		got, rel, err := s.reserve(ctx, f.ID, 1)
		if err != nil {
			release()
			return nil, err
		}
		addrs[f.ID] = got
		releases = append(releases, rel)
	}

	out := make([]*model.Account, 0, len(ifaces))
	for _, f := range ifaces {
		acc, err := s.buildAccount(client, f, name, addrs[f.ID][0])
		if err != nil {
			release()
			return nil, err
		}
		out = append(out, acc)
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, acc := range out {
			if err := tx.Create(acc).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.IPLease{
				AccountID: acc.ID,
				ClientID:  client.ID,
				IP:        acc.IP,
				FromTS:    time.Now().UTC(),
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		release()
		return nil, fmt.Errorf("service: add device: %w", err)
	}
	return out, nil
}

// deviceNames is the distinct devices a customer holds, in the order they were
// issued. One device has one account per server it can reach.
func deviceNames(accounts []model.Account) []string {
	var out []string
	seen := map[string]bool{}
	for _, a := range accounts {
		k := strings.ToLower(a.DeviceName)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, a.DeviceName)
	}
	return out
}

// clientInterfaces is every tunnel a customer currently reaches.
func clientInterfaces(accounts []model.Account) []uint {
	var out []uint
	seen := map[uint]bool{}
	for _, a := range accounts {
		if seen[a.InterfaceID] {
			continue
		}
		seen[a.InterfaceID] = true
		out = append(out, a.InterfaceID)
	}
	return out
}

// RemoveDevice deletes a device and returns its address to the pool.
// RemoveDevice takes a device's file away, settled as any change to a
// customer is (withSeats), so a file removed and another added after it is
// seen as the new credentials it is.
func (s *Clients) RemoveDevice(ctx context.Context, accountID uint) error {
	var clientID uint
	if err := s.db.WithContext(ctx).Model(&model.Account{}).Where("id = ?", accountID).
		Pluck("client_id", &clientID).Error; err != nil {
		return fmt.Errorf("service: load device: %w", err)
	}
	if clientID == 0 {
		return fmt.Errorf("%w: device %d", ErrNotFound, accountID)
	}
	return s.withSeats(ctx, []uint{clientID}, false, func(v *Clients) ([]uint, error) {
		return nil, v.removeDeviceRaw(ctx, accountID)
	})
}

func (s *Clients) removeDeviceRaw(ctx context.Context, accountID uint) error {
	if err := checkBarred(ctx); err != nil {
		return err
	}
	var acc model.Account
	err := s.db.WithContext(ctx).First(&acc, accountID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("%w: device %d", ErrNotFound, accountID)
	}
	if err != nil {
		return fmt.Errorf("service: load device: %w", err)
	}
	// Devices are not narrowed to their operator the way customers are, so
	// whose device this is has to be asked -- through the customers table,
	// which is. Without it a reseller could delete any customer's device on
	// the panel by counting up from one. Refused as not found, the same
	// answer an id that does not exist gets, so probing learns nothing.
	var visible int64
	if err := s.db.WithContext(ctx).Model(&model.Client{}).
		Where("id = ?", acc.ClientID).Count(&visible).Error; err != nil {
		return fmt.Errorf("service: load device: %w", err)
	}
	if visible == 0 {
		return fmt.Errorf("%w: device %d", ErrNotFound, accountID)
	}

	now := time.Now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Close the lease rather than deleting it: the record of who held the
		// address is exactly what an abuse report needs, and the customer being
		// gone is no reason to lose it.
		if err := tx.Model(&model.IPLease{}).
			Where("account_id = ? AND to_ts IS NULL", acc.ID).
			Update("to_ts", now).Error; err != nil {
			return err
		}
		if err := tx.Delete(&model.Account{}, acc.ID).Error; err != nil {
			return err
		}
		// The user's own link goes with their last file.
		return dropUserLink(tx, acc.ClientID, acc.DeviceName)
	})
	if err != nil {
		return fmt.Errorf("service: remove device: %w", err)
	}

	if addr, perr := netip.ParseAddr(acc.IP); perr == nil {
		if alloc, aerr := s.pools.Get(acc.InterfaceID); aerr == nil {
			if rerr := alloc.Release(addr); rerr != nil {
				s.log.Error("could not return address to pool", "address", addr, "error", rerr)
			} else {
				s.noteFreed(alloc, addr)
			}
		}
	}
	return nil
}

// ListFilter narrows a client listing.
type ListFilter struct {
	Search   string
	Status   model.ClientStatus
	Protocol model.Protocol
	Group    string
	Sort     string
	Page     int
	PerPage  int

	// The filter drawer's fields. Every one of them is a set or a range, so
	// each narrows the list and none of them replaces another: a customer has
	// to satisfy all of the categories the operator filled in, and any of the
	// values within one.
	Buckets      []string
	Protocols    []model.Protocol
	InterfaceIDs []uint
	Groups       []string
	ExpiryFrom   *time.Time
	ExpiryTo     *time.Time
	UsedFrom     *uint64
	UsedTo       *uint64
	// Renews and HasNote are three-state: empty asks nothing.
	Renews  string // "" | "on" | "off"
	HasNote string // "" | "yes" | "no"
}

// onlineWithin() is how recently a device must have handshaken to count as
// present. It matches the window WireGuard itself treats a session as live
// for, and the overview counter uses the same one.
func onlineWithin() time.Duration { return time.Duration(OnlineWithin.Load()) * time.Second }

// onlineSince is the oldest handshake that still counts as online now, in
// UTC as handshakes are stored. The one definition every count of who is
// online asks: the dashboard, the online filter, a tunnel's load, an
// operator's own servers, the bot.
func onlineSince() time.Time { return time.Now().UTC().Add(-onlineWithin()) }

// OnlineWindow is how recent a handshake has to be to count as online.
func OnlineWindow() time.Duration { return onlineWithin() }

// HandshakeLive reports whether a device that last handshook at t counts
// as online now.
func HandshakeLive(t *time.Time) bool { return t != nil && t.After(onlineSince()) }

// bucketWhere renders one status bucket as a condition.
//
// They are not all statuses. "depleting" is an active customer far enough
// through their allowance to be worth offering a renewal to, and "online" is a
// fact about their devices rather than about them -- which is why it reaches
// into accounts instead of comparing a column.
func (s *Clients) bucketWhere(bucket string, paused []uint) (string, []any) {
	switch bucket {
	case "active":
		return "status = ?", []any{model.StatusActive}
	case "disabled":
		return "status = ?", []any{model.StatusDisabled}
	case "expired":
		return "status = ?", []any{model.StatusExpired}
	case "exhausted":
		return "status = ?", []any{model.StatusExhausted}
	case "depleting":
		return "status = ? AND quota_bytes > 0 AND used_bytes * 100 >= quota_bytes * ?",
			[]any{model.StatusActive, depletingPercent}
	case "online":
		// A customer under a paused operator is off, however recent their
		// last handshake: not online.
		pausedOut, pausedArgs := "", []any{}
		if len(paused) > 0 {
			pausedOut, pausedArgs = " AND owner_id NOT IN ? AND admin_id NOT IN ?", []any{paused, paused}
		}
		if s.live != nil {
			// Every customer online, which on a busy panel is past what one
			// statement may bind id by id: sent as one list (InIDs).
			cond, args := database.InIDs(s.db, "id", s.live.LiveClients())
			return cond + pausedOut, append(args, pausedArgs...)
		}
		return "id IN (SELECT client_id FROM accounts WHERE last_handshake > ?)" + pausedOut,
			append([]any{onlineSince()}, pausedArgs...)
	}
	return "", nil
}

// orderBy maps a sort key to a SQL clause. Unknown keys fall back to newest
// first rather than being interpolated, so the parameter cannot reach the query.
func (f ListFilter) orderBy() string {
	switch f.Sort {
	case "oldest":
		return "id ASC"
	case "updated":
		return "updated_at DESC"
	case "online":
		// The freshest handshake on any of the customer's accounts.
		return "(SELECT MAX(last_handshake) FROM accounts WHERE accounts.client_id = clients.id) DESC"
	case "name":
		return "name ASC"
	case "name_desc":
		return "name DESC"
	case "traffic":
		return "used_bytes DESC"
	case "remaining":
		// Unlimited first, then whoever has the most left.
		return "CASE WHEN quota_bytes = 0 THEN 1 ELSE 0 END DESC, (quota_bytes - used_bytes) DESC"
	case "expiry":
		// Clients with no expiry sort last: an operator scanning by expiry is
		// looking for what runs out soonest, not for what never will.
		return "expires_at IS NULL ASC, expires_at ASC"
	default:
		return "id DESC"
	}
}

// Page is one page of clients.
type Page struct {
	Items   []model.Client `json:"items"`
	Total   int64          `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"perPage"`
}

// List returns a page of clients.
//
// Paging is not optional: an operator with ten thousand customers must never
// receive them all in one response, and the UI is built to page rather than to
// filter in the browser.
func (s *Clients) List(ctx context.Context, f ListFilter) (*Page, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PerPage < 1 || f.PerPage > 200 {
		f.PerPage = 25
	}

	q := s.filtered(ctx, f)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("service: count clients: %w", err)
	}

	var items []model.Client
	err := q.Preload("Accounts", accountsInOrder).
		Order(f.orderBy()).
		Offset((f.Page - 1) * f.PerPage).
		Limit(f.PerPage).
		Find(&items).Error
	if err != nil {
		return nil, fmt.Errorf("service: list clients: %w", err)
	}
	if err := fillGroups(ctx, s.db.WithContext(ctx), items); err != nil {
		return nil, err
	}
	// Who is paused first: a customer under a paused operator is shown with
	// nobody connected, and fillOnlineNow reads that.
	if err := fillOwnerPause(ctx, s.db, items); err != nil {
		return nil, fmt.Errorf("service: read resellers' standing: %w", err)
	}
	if err := s.fillOnlineNow(ctx, items); err != nil {
		return nil, err
	}

	return &Page{Items: items, Total: total, Page: f.Page, PerPage: f.PerPage}, nil
}

// filtered is the customer list narrowed by everything the page can filter
// on, before it is counted, ordered or paged. The list and the "every
// customer that matches" selection read it alike, so a selection across
// pages is exactly the customers the list would show.
func (s *Clients) filtered(ctx context.Context, f ListFilter) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&model.Client{})
	if f.Search != "" {
		like := "%" + strings.ToLower(f.Search) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(note) LIKE ?", like, like)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Protocol != "" {
		q = q.Where("protocol = ?", f.Protocol)
	}
	if f.Group != "" {
		q = q.Where("id IN (SELECT client_id FROM client_groups WHERE name = ?)", f.Group)
	}

	// Several buckets ticked means any of them, so they are OR-ed together and
	// the group as a whole is AND-ed with everything else.
	if len(f.Buckets) > 0 {
		any := s.db.Session(&gorm.Session{NewDB: true})
		matched := false
		var paused []uint
		if slices.Contains(f.Buckets, "online") {
			var err error
			if paused, err = PausedOperatorIDs(ctx, s.db); err != nil {
				// AddError returns the error it was given; it is already on the statement.
				_ = q.AddError(fmt.Errorf("service: read paused operators: %w", err))
				return q
			}
		}
		for _, b := range f.Buckets {
			where, args := s.bucketWhere(b, paused)
			if where == "" {
				continue // an unknown bucket narrows nothing rather than erroring
			}
			any = any.Or(where, args...)
			matched = true
		}
		if matched {
			q = q.Where(any)
		}
	}
	if len(f.Protocols) > 0 {
		q = q.Where("protocol IN ?", f.Protocols)
	}
	if len(f.Groups) > 0 {
		q = q.Where("id IN (SELECT client_id FROM client_groups WHERE name IN ?)", f.Groups)
	}
	// A customer is on a server through their devices, so this asks about those
	// rather than about the customer row.
	if len(f.InterfaceIDs) > 0 {
		q = q.Where("id IN (SELECT client_id FROM accounts WHERE interface_id IN ?)", f.InterfaceIDs)
	}
	if f.ExpiryFrom != nil {
		q = q.Where("expires_at IS NOT NULL AND expires_at >= ?", *f.ExpiryFrom)
	}
	if f.ExpiryTo != nil {
		q = q.Where("expires_at IS NOT NULL AND expires_at <= ?", *f.ExpiryTo)
	}
	if f.UsedFrom != nil {
		q = q.Where("used_bytes >= ?", *f.UsedFrom)
	}
	if f.UsedTo != nil {
		q = q.Where("used_bytes <= ?", *f.UsedTo)
	}
	switch f.Renews {
	case "on":
		q = q.Where("reset_cycle <> ?", model.ResetNone)
	case "off":
		q = q.Where("reset_cycle = ?", model.ResetNone)
	}
	switch f.HasNote {
	case "yes":
		q = q.Where("note <> ''")
	case "no":
		q = q.Where("note = ''")
	}
	return q
}

// maxMatchingIDs bounds one "select every match": a selection of every
// customer on a very large panel is still one request to act on.
const maxMatchingIDs = 50000

// MatchingIDs is every customer the filter matches, across every page, in
// the list's order -- for selecting all of them at once. A reseller gets
// only their own, as the list does.
func (s *Clients) MatchingIDs(ctx context.Context, f ListFilter) ([]uint, error) {
	var ids []uint
	if err := s.filtered(ctx, f).Order(f.orderBy()).Limit(maxMatchingIDs+1).Pluck("id", &ids).Error; err != nil {
		return nil, fmt.Errorf("service: list matching customers: %w", err)
	}
	if len(ids) > maxMatchingIDs {
		return nil, invalidField("filter", "more than %d customers match; narrow the filter", maxMatchingIDs)
	}
	return ids, nil
}

// SetLive gives the list, the overview and the online filter what is
// happening now. Without it they fall back to the addresses and handshakes
// on record.
func (s *Clients) SetLive(l Live) { s.live = l }

// SetChanges is what bulk changes to plans are told to.
func (s *Clients) SetChanges(c *Changes) { s.changes = c }

// fillOnlineNow counts, for each listed customer, the connections in use:
// one per device with traffic moving, or more when one file is on two
// devices at once, on this server and on every node. Without the live
// count it reads the public addresses on record; a device whose handshake
// has gone stale is not connected, whatever address it last had.
func (s *Clients) fillOnlineNow(ctx context.Context, items []model.Client) error {
	if len(items) == 0 {
		return nil
	}
	// Under a paused operator: off, whatever the kernel last saw. Read from
	// OwnerPaused, which fillOwnerPause set before this.
	defer func() {
		for i := range items {
			if items[i].OwnerPaused != "" {
				items[i].OnlineNow, items[i].Speed = 0, nil
			}
		}
	}()
	ids := make([]uint, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	if s.live != nil {
		speeds := s.live.Speeds(ids)
		for i := range items {
			if sp, ok := speeds[items[i].ID]; ok {
				items[i].Speed = &sp
			}
		}
	}
	if s.live != nil {
		live := s.live.ConnectionsNow(ids)
		for i := range items {
			items[i].OnlineNow = live[items[i].ID]
		}
		return nil
	}
	cutoff := onlineSince()
	var rows []struct {
		ClientID uint
		N        int
	}
	err := s.db.WithContext(ctx).
		Table("account_endpoints AS e").
		Select("a.client_id AS client_id, COUNT(DISTINCT e.addr) AS n").
		Joins("JOIN accounts a ON a.id = e.account_id").
		Where("a.client_id IN ? AND e.last_seen > ? AND a.last_handshake > ?", ids, cutoff, cutoff).
		Group("a.client_id").
		Scan(&rows).Error
	if err != nil {
		return fmt.Errorf("service: count connections: %w", err)
	}
	byClient := make(map[uint]int, len(rows))
	for _, r := range rows {
		byClient[r.ClientID] = r.N
	}
	for i := range items {
		items[i].OnlineNow = byClient[items[i].ID]
	}
	return nil
}

// Get loads one client with its devices.
func (s *Clients) Get(ctx context.Context, id uint) (*model.Client, error) {
	var client model.Client
	err := s.db.WithContext(ctx).Preload("Accounts", accountsInOrder).First(&client, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: client %d", ErrNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("service: load client: %w", err)
	}
	one := []model.Client{client}
	if err := fillOwnerPause(ctx, s.db, one); err != nil {
		return nil, fmt.Errorf("service: read the reseller's standing: %w", err)
	}
	if err := s.fillOnlineNow(ctx, one); err != nil {
		return nil, err
	}
	if err := fillGroups(ctx, s.db.WithContext(ctx), one); err != nil {
		return nil, err
	}
	s.fillFilesOnline(&one[0])
	// The operator reading one customer sees each OpenVPN user's password,
	// so it can be told to them or changed; a WireGuard file has no such
	// thing, and the list never carries any.
	for i := range one[0].Accounts {
		a := &one[0].Accounts[i]
		if a.Username != "" {
			a.Password = a.Secret
		}
	}
	return &one[0], nil
}

// fillFilesOnline says which of a customer's files are connected now, by
// the reading the list's online count uses -- live sessions on this server
// and the nodes, every protocol -- so the page and the list never disagree.
// Without it, a handshake inside the panel's online window. A customer
// switched off, ended or under a paused operator has none online.
func (s *Clients) fillFilesOnline(c *model.Client) {
	if c.Status != model.StatusActive || c.OwnerPaused != "" {
		return
	}
	if s.live == nil {
		for i := range c.Accounts {
			c.Accounts[i].Online = HandshakeLive(c.Accounts[i].LastHandshake)
		}
		return
	}
	ids := make([]uint, len(c.Accounts))
	for i := range c.Accounts {
		ids[i] = c.Accounts[i].ID
	}
	on := s.live.FilesNow(ids)
	for i := range c.Accounts {
		c.Accounts[i].Online = on[c.Accounts[i].ID]
	}
}

// UpdateInput carries the fields an operator may change.
type UpdateInput struct {
	// HandTo hands the customer to another operator in the same change
	// (Transfer): both happen or neither does.
	HandTo *HandTo `json:"handTo"`

	Name *string `json:"name"`
	Note *string `json:"note"`
	// Groups replaces the customer's groups; Group, from an older caller,
	// is a list of one. Absent, they are left alone.
	Group      *string   `json:"group"`
	Groups     *[]string `json:"groups"`
	TelegramID *int64    `json:"telegramId"`
	BaleID     *int64    `json:"baleId"`
	QuotaBytes *uint64   `json:"quotaBytes"`
	// ExpiresAt: absent leaves the date alone, null clears it (no expiry),
	// a time sets it. A plain pointer could not tell the first two apart.
	ExpiresAt      OptionalTime        `json:"expiresAt"`
	DeviceLimit    *int                `json:"deviceLimit"`
	RateBitsPerSec *uint64             `json:"rateBitsPerSec"`
	ResetCycle     *model.ResetCycle   `json:"resetCycle"`
	Status         *model.ClientStatus `json:"status"`

	// SubID replaces the secret in the customer's subscription link; the old
	// link stops working. Empty leaves it.
	SubID string `json:"subId"`

	// OpenVPNUsername and OpenVPNPassword rename the customer's first device
	// on every OpenVPN tunnel it is on, and are what a tunnel added here
	// issues. Either may be given alone; empty leaves things as they are.
	OpenVPNUsername string `json:"openvpnUsername"`
	OpenVPNPassword string `json:"openvpnPassword"`
	// OpenVPNUsers sets each user's credentials by position; an empty
	// username or password in an entry leaves that one as it is.
	OpenVPNUsers []OpenVPNUser `json:"openvpnUsers"`

	// StartOnFirstUse and DurationDays: a plan whose clock starts at the
	// first connection. Turning it on clears any fixed expiry; turning it
	// off keeps whatever date the customer had.
	StartOnFirstUse *bool `json:"startOnFirstUse"`
	DurationDays    *int  `json:"durationDays"`

	// InterfaceIDs replaces the set of servers this customer can reach.
	//
	// Adding one issues them credentials there for every device they already
	// have; removing one deletes those credentials and frees the addresses.
	// Their allowance, expiry and usage are untouched either way, because those
	// belong to the customer and not to a server.
	InterfaceIDs []uint `json:"interfaceIds"`
}

// Update applies changes to a client.
func (s *Clients) updateRaw(ctx context.Context, id uint, in UpdateInput) (*model.Client, error) {
	if err := checkBarred(ctx); err != nil {
		return nil, err
	}
	client, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	fields := map[string]any{}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: name cannot be empty", ErrInvalid)
		}
		if err := checkText("name", name, maxClientName); err != nil {
			return nil, err
		}
		fields["name"] = name
	}
	if in.Note != nil {
		if utf8.RuneCountInString(*in.Note) > maxClientNote {
			return nil, invalidField("note", "at most %d characters", maxClientNote)
		}
		fields["note"] = *in.Note
	}
	var groups []string
	setGroupsToo := false
	if in.Groups != nil {
		groups, setGroupsToo = groupsOf(*in.Groups, ""), true
	} else if in.Group != nil {
		groups, setGroupsToo = groupsOf(nil, *in.Group), true
	}
	if setGroupsToo {
		fields["group"] = firstGroup(groups)
	}
	if in.TelegramID != nil {
		fields["telegram_id"] = *in.TelegramID
	}
	if in.BaleID != nil {
		fields["bale_id"] = *in.BaleID
	}
	if in.QuotaBytes != nil {
		if err := checkPlanSize(*in.QuotaBytes, 0); err != nil {
			return nil, err
		}
		fields["quota_bytes"] = *in.QuotaBytes
	}
	if in.ExpiresAt.Set {
		fields["expires_at"] = in.ExpiresAt.Value
	}
	if in.StartOnFirstUse != nil || in.DurationDays != nil {
		on := client.StartOnFirstUse
		days := client.DurationDays
		if in.StartOnFirstUse != nil {
			on = *in.StartOnFirstUse
		}
		if in.DurationDays != nil {
			days = *in.DurationDays
		}
		if days < 0 {
			return nil, invalidField("durationDays", "the duration cannot be negative")
		}
		if err := checkPlanSize(0, days); err != nil {
			return nil, err
		}
		if on && days > 0 && client.ActivatedAt == nil {
			// Deferred: the date is decided at the first handshake.
			fields["start_on_first_use"] = true
			fields["duration_days"] = days
			fields["expires_at"] = nil
		} else {
			fields["start_on_first_use"] = false
			fields["duration_days"] = 0
			fields["duration_hours"] = 0
		}
	}
	var seats *int
	if in.DeviceLimit != nil {
		// Connections at once, not files: a customer keeps every file they
		// hold when the limit is lowered, and simply cannot use as many of
		// them together.
		if *in.DeviceLimit < 0 || *in.DeviceLimit > 50 {
			return nil, fmt.Errorf("%w: device limit must be between 0 and 50", ErrInvalid)
		}
		if err := s.checkCeiling(ctx, *in.DeviceLimit, client.DeviceLimit); err != nil {
			return nil, err
		}
		fields["device_limit"] = *in.DeviceLimit
		seats = in.DeviceLimit
	}
	if in.SubID != "" && in.SubID != client.SubToken {
		subID, err := s.checkSubID(ctx, client.ID, in.SubID)
		if err != nil {
			return nil, err
		}
		fields["sub_token"] = subID
	}
	if in.RateBitsPerSec != nil {
		fields["rate_bits_per_sec"] = *in.RateBitsPerSec
	}
	// The files follow the users: a plan raised from one to three gets two
	// more files, one lowered from three to one loses the two newest. Done
	// before the plan is saved, so a failure here leaves the plan as it was.
	if seats != nil && *seats > 0 {
		if err := s.fitSeats(ctx, client, *seats); err != nil {
			return nil, err
		}
	}
	if in.ResetCycle != nil {
		fields["reset_cycle"] = *in.ResetCycle
	}
	if in.Status != nil {
		fields["status"] = *in.Status
	}

	// Raising the quota or pushing back the expiry on a client that was
	// cut off should put the customer back online without a second action.
	if s.revives(client, in) {
		fields["status"] = model.StatusActive
	}

	if len(fields) > 0 {
		if err := s.db.WithContext(ctx).Model(&model.Client{}).
			Where("id = ?", id).Updates(fields).Error; err != nil {
			return nil, fmt.Errorf("service: update client: %w", err)
		}
	}
	if setGroupsToo {
		if err := setGroups(ctx, s.db.WithContext(ctx), id, groups); err != nil {
			return nil, err
		}
	}

	// Done after the plan, and separately, because it creates and deletes rows
	// rather than setting columns. A failure here leaves the plan change
	// applied, which is the right way round: the customer keeps what they were
	// sold even if a server could not be added.
	if in.InterfaceIDs != nil {
		if err := s.setInterfaces(ctx, client, in.InterfaceIDs); err != nil {
			return nil, err
		}
	}

	// What changed, by column, so the log says "quota_bytes, expires_at"
	// rather than only that something did.
	if len(fields) > 0 || in.InterfaceIDs != nil {
		changed := make([]string, 0, len(fields)+1)
		for k := range fields {
			changed = append(changed, k)
		}
		sort.Strings(changed)
		if in.InterfaceIDs != nil {
			changed = append(changed, "servers")
		}
		s.log.Info("client updated", "id", id, "name", client.Name, "changed", strings.Join(changed, ", "))
	}

	// After the servers, so a tunnel added in the same save gets the name.
	if users := openvpnUsersOf(in.OpenVPNUsers, in.OpenVPNUsername, in.OpenVPNPassword); len(users) > 0 {
		if err := s.setOpenVPNCredentials(ctx, client, users); err != nil {
			return nil, err
		}
	} else if len(fields) == 0 && in.InterfaceIDs == nil {
		return client, nil
	}
	return s.Get(ctx, id)
}

// setInterfaces makes the customer reach exactly these servers.
//
// Adding one issues credentials there for every device they already hold;
// removing one deletes those credentials and returns the addresses to the pool.
// Nothing about their plan moves: the allowance and the expiry belong to the
// customer, not to a server, which is the whole reason one purchase can span
// several.
func (s *Clients) setInterfaces(ctx context.Context, client *model.Client, want []uint) error {
	want = idset.Unique(want)
	if len(want) == 0 {
		return invalidField("interfaceId", "choose at least one server for this customer")
	}

	have := map[uint]bool{}
	for _, id := range clientInterfaces(client.Accounts) {
		have[id] = true
	}
	keep := map[uint]bool{}
	var adding []uint
	for _, id := range want {
		keep[id] = true
		if !have[id] {
			adding = append(adding, id)
		}
	}

	// Only a server being added is checked against what this operator may
	// sell. One the customer already has is not a new sale: when the owner
	// takes a server back from a reseller, the customers on it keep working,
	// and the reseller must still be able to rename them, extend them, or
	// take them off it -- which a check on every server they hold would
	// refuse, the whole edit failing on a server nobody was touching.
	var ifaces []*model.Interface
	if len(adding) > 0 {
		var err error
		if ifaces, err = s.loadInterfaces(ctx, adding); err != nil {
			return err
		}
	}

	devices := deviceNames(client.Accounts)
	if len(devices) == 0 {
		devices = []string{"device-1"}
	}

	// Added first. If reserving addresses on a new server fails, the customer
	// still reaches everything they did before rather than having been moved
	// off the old one for nothing.
	for _, f := range ifaces {
		addrs, release, err := s.reserve(ctx, f.ID, len(devices))
		if err != nil {
			return err
		}
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			for i, name := range devices {
				acc, err := s.buildAccount(client, f, name, addrs[i])
				if err != nil {
					return err
				}
				if err := tx.Create(acc).Error; err != nil {
					return fmt.Errorf("add %q on %s: %w", name, f.Name, err)
				}
				if err := tx.Create(&model.IPLease{
					AccountID: acc.ID, ClientID: client.ID,
					IP: acc.IP, FromTS: time.Now().UTC(),
				}).Error; err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			release()
			return fmt.Errorf("service: %w", err)
		}
		s.log.Info("customer added to a server",
			"client", client.Name, "interface", f.Name, "devices", len(devices))
	}

	for _, acc := range client.Accounts {
		if keep[acc.InterfaceID] {
			continue
		}
		if err := s.removeDeviceRaw(ctx, acc.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Clients) revives(client *model.Client, in UpdateInput) bool {
	if in.Status != nil {
		return false // an explicit status wins
	}
	// No allowance at all, 0, is more than any that was used up.
	if client.Status == model.StatusExhausted && in.QuotaBytes != nil && (*in.QuotaBytes == 0 || *in.QuotaBytes > client.UsedBytes) {
		return true
	}
	if client.Status == model.StatusExpired && in.ExpiresAt.Set {
		exp := in.ExpiresAt.Value
		return exp == nil || exp.After(time.Now())
	}
	return false
}

// ResetTraffic zeroes usage and reactivates a client that had run out.
func (s *Clients) resetTrafficRaw(ctx context.Context, id uint) (*model.Client, error) {
	if err := checkBarred(ctx); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	// The direction split goes with the total: left behind, the page showed
	// last period's downloaded and uploaded beside a usage of zero.
	fields := map[string]any{"used_bytes": 0, "up_bytes": 0, "down_bytes": 0, "last_reset_at": now}

	client, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if client.Status == model.StatusExhausted {
		fields["status"] = model.StatusActive
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Client{}).Where("id = ?", id).Updates(fields).Error; err != nil {
			return fmt.Errorf("service: reset traffic: %w", err)
		}
		return ZeroFileUsage(tx, "id = ?", id)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// Delete removes a client and returns its addresses to the pool.
func (s *Clients) deleteRaw(ctx context.Context, id uint) error {
	if err := checkBarred(ctx); err != nil {
		return err
	}
	client, err := s.Get(ctx, id)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.IPLease{}).
			Where("client_id = ? AND to_ts IS NULL", id).
			Update("to_ts", now).Error; err != nil {
			return err
		}
		if err := tx.Where("client_id = ?", id).Delete(&model.ClientGroup{}).Error; err != nil {
			return fmt.Errorf("delete group rows: %w", err)
		}
		if err := tx.Where("client_id = ?", id).Delete(&model.Account{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Client{}, id).Error
	})
	if err != nil {
		return fmt.Errorf("service: delete client: %w", err)
	}

	for _, acc := range client.Accounts {
		addr, perr := netip.ParseAddr(acc.IP)
		if perr != nil {
			continue
		}
		if alloc, aerr := s.pools.Get(acc.InterfaceID); aerr == nil {
			if rerr := alloc.Release(addr); rerr != nil {
				s.log.Error("could not return address to pool", "address", addr, "error", rerr)
			} else {
				s.noteFreed(alloc, addr)
			}
		}
	}
	s.log.Info("client deleted", "id", id, "name", client.Name)
	return nil
}

// depletingPercent is the share of the allowance at which a client is flagged
// as running low.
const depletingPercent = 80

// BulkAction is an operation applied to a selected set of clients.
type BulkAction string

const (
	BulkEnable  BulkAction = "enable"
	BulkDisable BulkAction = "disable"
	BulkReset   BulkAction = "reset"
	BulkDelete  BulkAction = "delete"
)

// Bulk applies an action to many clients at once and reports how many changed.
//
// Enable and reset are written as single statements rather than a loop: an
// operator renewing a few hundred customers at the start of a month should not
// pay for one round trip each.
func (s *Clients) bulkRaw(ctx context.Context, action BulkAction, ids []uint) (int64, error) {
	if err := checkBarred(ctx); err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, fmt.Errorf("%w: no clients selected", ErrInvalid)
	}
	if len(ids) > 1000 {
		return 0, fmt.Errorf("%w: %d clients selected, limit is 1000", ErrInvalid, len(ids))
	}

	db := s.db.WithContext(ctx)
	now := time.Now().UTC()

	switch action {
	case BulkEnable:
		res := db.Model(&model.Client{}).Where("id IN ?", ids).
			Update("status", model.StatusActive)
		return res.RowsAffected, wrapBulk(res.Error)

	case BulkDisable:
		res := db.Model(&model.Client{}).Where("id IN ?", ids).
			Update("status", model.StatusDisabled)
		return res.RowsAffected, wrapBulk(res.Error)

	case BulkReset:
		// Resetting usage also revives anyone who had been cut off for running
		// out, which is what "renew" means to the person doing it.
		var n int64
		err := db.Transaction(func(tx *gorm.DB) error {
			res := tx.Model(&model.Client{}).Where("id IN ?", ids).
				Updates(map[string]any{
					"used_bytes":    0,
					"up_bytes":      0,
					"down_bytes":    0,
					"last_reset_at": now,
					"status": gorm.Expr(
						"CASE WHEN status = ? THEN ? ELSE status END",
						model.StatusExhausted, model.StatusActive),
				})
			if res.Error != nil {
				return res.Error
			}
			n = res.RowsAffected
			return ZeroFileUsage(tx, "id IN ?", ids)
		})
		return n, wrapBulk(err)

	case BulkDelete:
		// Deletion goes one at a time because each client's addresses have to
		// be returned to the pool and its leases closed.
		var n int64
		for _, id := range ids {
			if err := s.deleteRaw(ctx, id); err != nil {
				if errors.Is(err, ErrNotFound) {
					continue
				}
				return n, err
			}
			n++
		}
		return n, nil

	default:
		return 0, fmt.Errorf("%w: unknown action %q", ErrInvalid, action)
	}
}

// AdjustInput changes expiry, allowance or renewal across a selection.
//
// Every field is optional and nil means "leave alone", so one dialog can offer
// all three without forcing the operator to restate the two they do not want to
// touch.
type AdjustInput struct {
	IDs []uint `json:"ids"`
	// AddDays may be fractional: half a day is twelve hours.
	AddDays    *float64          `json:"addDays"`
	QuotaBytes *uint64           `json:"quotaBytes"`
	ResetCycle *model.ResetCycle `json:"resetCycle"`
}

// Adjust applies an expiry/quota/renewal change to the selected clients.
func (s *Clients) adjustRaw(ctx context.Context, in AdjustInput) (int64, error) {
	if err := checkBarred(ctx); err != nil {
		return 0, err
	}
	if len(in.IDs) == 0 {
		return 0, fmt.Errorf("%w: no clients selected", ErrInvalid)
	}
	if in.AddDays == nil && in.QuotaBytes == nil && in.ResetCycle == nil {
		return 0, fmt.Errorf("%w: nothing to change", ErrInvalid)
	}

	db := s.db.WithContext(ctx)
	now := time.Now().UTC()

	var members []model.Client
	for _, part := range idset.Chunks(in.IDs, idset.Batch) {
		var got []model.Client
		if err := db.Where("id IN ?", part).Find(&got).Error; err != nil {
			return 0, fmt.Errorf("service: load selection: %w", err)
		}
		members = append(members, got...)
	}

	var n int64
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, m := range members {
			fields := map[string]any{}

			if in.AddDays != nil {
				// Measured from each client's own expiry, so time already paid
				// for is not lost. Anyone expired starts from today.
				base := now
				if m.ExpiresAt != nil && m.ExpiresAt.After(now) {
					base = *m.ExpiresAt
				}
				next := base.Add(time.Duration(*in.AddDays * 24 * float64(time.Hour)))
				fields["expires_at"] = next
				if m.Status == model.StatusExpired && next.After(now) {
					fields["status"] = model.StatusActive
				}
			}
			if in.QuotaBytes != nil {
				fields["quota_bytes"] = *in.QuotaBytes
				if m.Status == model.StatusExhausted &&
					(*in.QuotaBytes == 0 || m.UsedBytes < *in.QuotaBytes) {
					fields["status"] = model.StatusActive
				}
			}
			if in.ResetCycle != nil {
				fields["reset_cycle"] = *in.ResetCycle
			}

			if err := tx.Model(&model.Client{}).
				Where("id = ?", m.ID).Updates(fields).Error; err != nil {
				return err
			}
			n++
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("service: adjust clients: %w", err)
	}
	return n, nil
}

// ResetAllTraffic zeroes usage for every client and revives the exhausted.
func (s *Clients) resetAllTrafficRaw(ctx context.Context) (int64, error) {
	if err := checkBarred(ctx); err != nil {
		return 0, err
	}
	var n int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.Client{}).
			Where("1 = 1").
			Updates(map[string]any{
				"used_bytes":    0,
				"up_bytes":      0,
				"down_bytes":    0,
				"last_reset_at": time.Now().UTC(),
				"status": gorm.Expr("CASE WHEN status = ? THEN ? ELSE status END",
					model.StatusExhausted, model.StatusActive),
			})
		if res.Error != nil {
			return fmt.Errorf("service: reset all traffic: %w", res.Error)
		}
		n = res.RowsAffected
		return ZeroFileUsage(tx, "")
	})
	if err != nil {
		return 0, err
	}
	s.log.Warn("traffic reset for every client", "clients", n)
	return n, nil
}

// DeleteByStatus removes every client in a given state, which is how an
// operator clears out the customers who never renewed.
func (s *Clients) DeleteByStatus(ctx context.Context, status model.ClientStatus) (int64, error) {
	if err := checkBarred(ctx); err != nil {
		return 0, err
	}
	var ids []uint
	switch status {
	case model.StatusExhausted, model.StatusExpired, model.StatusDisabled:
		if err := s.db.WithContext(ctx).Model(&model.Client{}).
			Where("status = ?", status).Pluck("id", &ids).Error; err != nil {
			return 0, fmt.Errorf("service: list %s clients: %w", status, err)
		}
	case "depleted":
		// the classic panel's "depleted": out of traffic or out of time, either one.
		if err := s.db.WithContext(ctx).Model(&model.Client{}).
			Where("status IN ?", []model.ClientStatus{model.StatusExhausted, model.StatusExpired}).
			Pluck("id", &ids).Error; err != nil {
			return 0, fmt.Errorf("service: list depleted clients: %w", err)
		}
	case "unattached":
		// Customers on no server at all: nothing to hand them, nothing to
		// bill. What the classic panel calls orphans.
		if err := s.db.WithContext(ctx).Model(&model.Client{}).
			Where("NOT EXISTS (SELECT 1 FROM accounts WHERE accounts.client_id = clients.id)").
			Pluck("id", &ids).Error; err != nil {
			return 0, fmt.Errorf("service: list unattached clients: %w", err)
		}
	default:
		return 0, fmt.Errorf("%w: refusing to bulk delete %q clients", ErrInvalid, status)
	}
	if len(ids) == 0 {
		return 0, nil
	}
	return s.Bulk(ctx, BulkDelete, ids)
}

// BatchInput creates several clients in one go, named by a method the
// classic panel's bulk dialog offers: a random handle, a prefix with a
// running number, or a prefix, a random handle and a postfix.
type BatchInput struct {
	CreateInput
	Count int `json:"count"`
	// Method is "random", "prefixNumber" (the default) or "prefixRandom".
	Method  string `json:"method"`
	Prefix  string `json:"prefix"`
	Postfix string `json:"postfix"`
	Start   int    `json:"start"`
}

const (
	batchRandom       = "random"
	batchPrefixNumber = "prefixNumber"
	batchPrefixRandom = "prefixRandom"
)

// batchName is the name of the i-th client of a batch, counted from 0.
func batchName(in BatchInput, i int) (string, error) {
	prefix := strings.TrimSpace(in.Prefix)
	postfix := strings.TrimSpace(in.Postfix)
	switch in.Method {
	case batchRandom:
		h, err := ovpnconf.NewSecret(10)
		if err != nil {
			return "", err
		}
		return strings.ToLower(h), nil
	case batchPrefixRandom:
		h, err := ovpnconf.NewSecret(8)
		if err != nil {
			return "", err
		}
		return prefix + strings.ToLower(h) + postfix, nil
	default:
		start := in.Start
		if start < 1 {
			start = 1
		}
		return fmt.Sprintf("%s%d%s", prefix, start+i, postfix), nil
	}
}

// CreateBatch issues a run of clients that share a plan.
//
// Each is created through the normal path rather than by bulk insert, so every
// one gets its own keys and addresses and a partial failure leaves the
// successful ones intact rather than rolling back a whole batch.
func (s *Clients) createBatchRaw(ctx context.Context, in BatchInput) ([]model.Client, error) {
	if in.Count < 1 || in.Count > 200 {
		return nil, invalidField("count", "how many is between 1 and 200")
	}
	if in.Method == "" {
		in.Method = batchPrefixNumber
	}
	if in.Method != batchRandom && strings.TrimSpace(in.Prefix) == "" {
		return nil, invalidField("prefix", "a name prefix is required for this naming")
	}
	if len(strings.TrimSpace(in.Prefix))+len(strings.TrimSpace(in.Postfix)) > 48 {
		return nil, invalidField("prefix", "the prefix and postfix together are at most 48 characters")
	}

	out := make([]model.Client, 0, in.Count)
	for i := 0; i < in.Count; i++ {
		spec := in.CreateInput
		name, err := batchName(in, i)
		if err != nil {
			return out, err
		}
		spec.Name = name
		// Each of a batch gets a link of its own; a subId given would be
		// one link for all of them, which is not what a batch is.
		spec.SubID = ""
		created, err := s.Create(ctx, spec)
		if err != nil {
			if len(out) > 0 {
				return out, fmt.Errorf("service: created %d of %d before failing: %w",
					len(out), in.Count, err)
			}
			return nil, err
		}
		out = append(out, *created)
	}
	s.log.Info("client batch created", "method", in.Method, "prefix", strings.TrimSpace(in.Prefix), "count", len(out))
	return out, nil
}

func wrapBulk(err error) error {
	if err != nil {
		return fmt.Errorf("service: bulk update: %w", err)
	}
	return nil
}

// Overview is the dashboard summary.
type Overview struct {
	Clients    int64  `json:"clients"`
	Active     int64  `json:"active"`
	Exhausted  int64  `json:"exhausted"`
	Expired    int64  `json:"expired"`
	Disabled   int64  `json:"disabled"`
	Depleting  int64  `json:"depleting"`
	Devices    int64  `json:"devices"`
	Online     int64  `json:"online"`
	Interfaces int64  `json:"interfaces"`
	TotalUsed  uint64 `json:"totalUsedBytes"`
	// TotalQuota sums only the clients that have a ceiling. Unlimited
	// ones are excluded rather than counted as zero, so the ratio of sold to
	// consumed traffic stays meaningful when both kinds are on the same server.
	TotalQuota  uint64 `json:"totalQuotaBytes"`
	DeviceSlots int64  `json:"deviceSlots"`
}

// Overview returns the dashboard counters.
func (s *Clients) Overview(ctx context.Context) (*Overview, error) {
	db := s.db.WithContext(ctx)
	var o Overview

	count := func(dst *int64, m any, where ...any) error {
		q := db.Model(m)
		if len(where) > 0 {
			q = q.Where(where[0], where[1:]...)
		}
		return q.Count(dst).Error
	}

	if err := count(&o.Clients, &model.Client{}); err != nil {
		return nil, err
	}
	if err := count(&o.Active, &model.Client{}, "status = ?", model.StatusActive); err != nil {
		return nil, err
	}
	if err := count(&o.Exhausted, &model.Client{}, "status = ?", model.StatusExhausted); err != nil {
		return nil, err
	}
	if err := count(&o.Expired, &model.Client{}, "status = ?", model.StatusExpired); err != nil {
		return nil, err
	}
	if err := count(&o.Disabled, &model.Client{}, "status = ?", model.StatusDisabled); err != nil {
		return nil, err
	}
	// Depleting is the early warning: still working, but far enough through the
	// allowance that the operator can offer a renewal before service stops
	// rather than after the customer complains.
	if err := count(&o.Depleting, &model.Client{},
		"status = ? AND quota_bytes > 0 AND used_bytes * 100 >= quota_bytes * ?",
		model.StatusActive, depletingPercent); err != nil {
		return nil, err
	}
	// Customers are narrowed for us, because the callback covers that table.
	// Devices, tunnels and who is online are counted over tables it does not,
	// so a reseller asking for their own tiles would otherwise be handed the
	// panel's totals -- how many devices are on this machine, how many tunnels
	// it runs, how many people are connected to it. Their own numbers, or
	// nothing.
	sc := ScopeOf(ctx)
	devices := db.Model(&model.Account{})
	if sc.Restricted {
		devices = devices.Where(
			"client_id IN (SELECT id FROM clients WHERE owner_id IN ?)", sc.OwnerList())
	}
	if err := devices.Count(&o.Devices).Error; err != nil {
		return nil, err
	}

	switch {
	case !sc.Restricted:
		if err := count(&o.Interfaces, &model.Interface{}); err != nil {
			return nil, err
		}
	case sc.Interfaces != nil:
		// The tunnels they were given to sell, which is what "interfaces"
		// means from where they are standing.
		o.Interfaces = int64(len(sc.Interfaces))
	}

	// A peer is considered present if it handshook within the window after
	// which WireGuard itself treats a session as stale.
	cutoff := onlineSince()
	// Customers under a paused operator are off and not counted online,
	// whatever their last handshake.
	paused, err := PausedOperatorIDs(ctx, s.db)
	if err != nil {
		return nil, fmt.Errorf("service: read paused operators: %w", err)
	}
	served := notUnderPaused(s.db.Session(&gorm.Session{NewDB: true}).Model(&model.Client{}).Select("id"), "", paused)
	switch {
	case sc.Restricted:
		online := db.Model(&model.Account{}).
			Where("last_handshake > ?", cutoff).
			Where("client_id IN (SELECT id FROM clients WHERE owner_id IN ?)", sc.OwnerList())
		if len(paused) > 0 {
			online = online.Where("client_id IN (?)", served)
		}
		if err := online.Count(&o.Online).Error; err != nil {
			return nil, err
		}
	case s.live != nil:
		ids := s.live.LiveClients()
		if len(paused) > 0 && len(ids) > 0 {
			cond, args := database.InIDs(db, "id", ids)
			if err := db.Model(&model.Client{}).Where(cond, args...).
				Where("owner_id NOT IN ? AND admin_id NOT IN ?", paused, paused).
				Count(&o.Online).Error; err != nil {
				return nil, err
			}
		} else {
			o.Online = int64(len(ids))
		}
	default:
		online := db.Model(&model.Account{}).Where("last_handshake > ?", cutoff)
		if len(paused) > 0 {
			online = online.Where("client_id IN (?)", served)
		}
		if err := online.Count(&o.Online).Error; err != nil {
			return nil, err
		}
	}

	var sums struct {
		Used  *uint64
		Quota *float64
		Slots *int64
	}
	if err := db.Model(&model.Client{}).
		Select("SUM(used_bytes) AS used, " +
			// Summed as a double: many large allowances together pass what a
			// signed 64-bit sum holds, and SQLite refuses the whole query
			// then. A double is exact to 8 PiB, past any real panel.
			"SUM(CASE WHEN quota_bytes > 0 THEN CAST(quota_bytes AS DOUBLE PRECISION) ELSE 0 END) AS quota, " +
			"SUM(device_limit) AS slots").
		Scan(&sums).Error; err != nil {
		return nil, fmt.Errorf("service: sum usage: %w", err)
	}
	if sums.Used != nil {
		o.TotalUsed = *sums.Used
	}
	if sums.Quota != nil {
		o.TotalQuota = uint64(*sums.Quota)
	}
	if sums.Slots != nil {
		o.DeviceSlots = *sums.Slots
	}
	return &o, nil
}

func (s *Clients) loadInterface(ctx context.Context, id uint) (*model.Interface, error) {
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

// slug reduces a device name to something safe for an OpenVPN common name.
func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "device"
	}
	if len(out) > 32 {
		out = out[:32]
	}
	return out
}

// interfaceName resolves an interface id to the name shown in the panel.
//
// Errors quote the name because that is what the operator has on screen; the
// id is a database detail they have never been shown.
func (s *Clients) interfaceName(ctx context.Context, id uint) string {
	var iface model.Interface
	if err := s.db.WithContext(ctx).Select("name").First(&iface, id).Error; err != nil {
		return fmt.Sprintf("interface %d", id)
	}
	return iface.Name
}

// ByTelegramID finds the customers a Telegram account is on, for the bot.
func (s *Clients) ByTelegramID(ctx context.Context, id int64) ([]model.Client, error) {
	var out []model.Client
	if id == 0 {
		return out, nil
	}
	if err := s.db.WithContext(ctx).Preload("Accounts", accountsInOrder).Where("telegram_id = ?", id).Order("name").Find(&out).Error; err != nil {
		return nil, fmt.Errorf("service: find by telegram id: %w", err)
	}
	return out, nil
}

// ByBaleID finds the customers a Bale account is on, for the Bale bot.
func (s *Clients) ByBaleID(ctx context.Context, id int64) ([]model.Client, error) {
	var out []model.Client
	if id == 0 {
		return out, nil
	}
	if err := s.db.WithContext(ctx).Preload("Accounts", accountsInOrder).Where("bale_id = ?", id).Order("name").Find(&out).Error; err != nil {
		return nil, fmt.Errorf("service: find by bale id: %w", err)
	}
	return out, nil
}

// ByName finds one customer by exact name, case-insensitively.
func (s *Clients) ByName(ctx context.Context, name string) (*model.Client, error) {
	var c model.Client
	err := s.db.WithContext(ctx).Preload("Accounts", accountsInOrder).Where("LOWER(name) = LOWER(?)", strings.TrimSpace(name)).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("%w: no customer called %q", ErrNotFound, name)
	}
	if err != nil {
		return nil, fmt.Errorf("service: find client: %w", err)
	}
	return &c, nil
}

// OpenVPNUser is one user's login on the customer's OpenVPN tunnels.
type OpenVPNUser struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// openvpnUsersOf is the list form of what was sent: the per-user list, or
// the single pair an older caller sends for user 1. Nil when nothing was.
func openvpnUsersOf(users []OpenVPNUser, username, password string) []OpenVPNUser {
	if len(users) > 0 {
		return users
	}
	if strings.TrimSpace(username) != "" || password != "" {
		return []OpenVPNUser{{Username: username, Password: password}}
	}
	return nil
}

// openvpnCreds is a checked wish for the credentials of a customer's
// OpenVPN users, by position.
type openvpnCreds struct {
	users []OpenVPNUser
}

// apply puts the wish for one user on their account; a user with no wish
// keeps what they have or what was generated.
func (c openvpnCreds) apply(acc *model.Account, iface *model.Interface, userIndex int) {
	if !iface.Protocol.UsesCredentials() || userIndex >= len(c.users) {
		return
	}
	u := c.users[userIndex]
	if u.Username != "" {
		acc.Username = u.Username
	}
	if u.Password != "" {
		acc.Secret = u.Password
	}
}

// checkOpenVPNCredentials validates what was typed for each user and makes
// sure every name is free on every tunnel it would be used on -- OpenVPN and
// L2TP, the two where a device signs in with one -- and that no two users
// were given the same one. selfID is the customer whose own accounts do not
// count as a clash.
func (s *Clients) checkOpenVPNCredentials(ctx context.Context, ifaces []*model.Interface, selfID uint, users []OpenVPNUser) (openvpnCreds, error) {
	if len(users) == 0 {
		return openvpnCreds{}, nil
	}
	hasOVPN, hasL2TP := false, false
	for _, f := range ifaces {
		if f.Protocol.UsesCredentials() {
			hasOVPN = true
		}
		if f.Protocol.ByAgent() {
			hasL2TP = true
		}
	}
	given := false
	for _, u := range users {
		if strings.TrimSpace(u.Username) != "" || u.Password != "" {
			given = true
		}
	}
	if !given {
		return openvpnCreds{}, nil
	}
	if !hasOVPN {
		return openvpnCreds{}, invalidField("openvpnUsername", "a username and password only apply when the customer is on an OpenVPN or L2TP tunnel")
	}
	seen := map[string]bool{}
	out := make([]OpenVPNUser, len(users))
	for i, u := range users {
		username := strings.TrimSpace(u.Username)
		if username != "" {
			if len(username) < 3 || len(username) > 48 {
				return openvpnCreds{}, invalidField("openvpnUsername", "an OpenVPN username is 3 to 48 characters")
			}
			for _, r := range username {
				if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.' || r == '@' {
					continue
				}
				return openvpnCreds{}, invalidField("openvpnUsername", "an OpenVPN username can only contain letters, digits, - _ . and @ (found %q)", string(r))
			}
			if seen[strings.ToLower(username)] {
				return openvpnCreds{}, invalidField("openvpnUsername", "two users were given the same username %q; each logs in as themselves", username)
			}
			seen[strings.ToLower(username)] = true
			for _, f := range ifaces {
				if !f.Protocol.UsesCredentials() {
					continue
				}
				var n int64
				q := s.db.WithContext(ctx).Model(&model.Account{}).Where("interface_id = ? AND username = ?", f.ID, username)
				if selfID != 0 {
					q = q.Where("client_id <> ?", selfID)
				}
				if err := q.Count(&n).Error; err != nil {
					return openvpnCreds{}, fmt.Errorf("service: check username: %w", err)
				}
				if n > 0 {
					return openvpnCreds{}, invalidField("openvpnUsername", "the username %q is already used on %s", username, f.Name)
				}
			}
		}
		if u.Password != "" {
			if len(u.Password) < 6 || len(u.Password) > 64 {
				return openvpnCreds{}, invalidField("openvpnPassword", "an OpenVPN password is 6 to 64 characters")
			}
			if strings.ContainsAny(u.Password, " \t\r\n") {
				return openvpnCreds{}, invalidField("openvpnPassword", "an OpenVPN password cannot contain spaces")
			}
			// pppd's secrets file holds the password as it is, so on L2TP it
			// takes what that file can carry and nothing that would read as
			// its own syntax.
			if hasL2TP {
				if err := l2tpconf.CheckSecret(u.Password); err != nil {
					return openvpnCreds{}, invalidField("openvpnPassword", "an L2TP password is printable characters with no spaces, quotes, # or backslash")
				}
			}
		}
		out[i] = OpenVPNUser{Username: username, Password: u.Password}
	}
	return openvpnCreds{users: out}, nil
}

// setOpenVPNCredentials renames and re-passwords the customer's existing
// OpenVPN users, each by their position in the plan. The tunnel picks the
// change up on the next reconcile; a session under the old name is ended
// by it, as any removed account is.
func (s *Clients) setOpenVPNCredentials(ctx context.Context, client *model.Client, users []OpenVPNUser) error {
	var accounts []model.Account
	if err := s.db.WithContext(ctx).Where("client_id = ?", client.ID).Order("interface_id, id").Find(&accounts).Error; err != nil {
		return fmt.Errorf("service: load accounts: %w", err)
	}
	byIface := map[uint]*model.Interface{}
	var ovpn []*model.Interface
	for _, a := range accounts {
		if _, ok := byIface[a.InterfaceID]; ok {
			continue
		}
		f, err := s.loadInterface(ctx, a.InterfaceID)
		if err != nil {
			return err
		}
		byIface[a.InterfaceID] = f
		if f.Protocol.UsesCredentials() {
			ovpn = append(ovpn, f)
		}
	}
	creds, err := s.checkOpenVPNCredentials(ctx, ovpn, client.ID, users)
	if err != nil {
		return err
	}
	index := map[uint]int{}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range accounts {
			a := &accounts[i]
			f := byIface[a.InterfaceID]
			if !f.Protocol.UsesCredentials() {
				continue
			}
			creds.apply(a, f, index[f.ID])
			index[f.ID]++
			if err := tx.Model(&model.Account{}).Where("id = ?", a.ID).Updates(map[string]any{"username": a.Username, "secret": a.Secret}).Error; err != nil {
				return fmt.Errorf("service: set credentials: %w", err)
			}
		}
		return nil
	})
}

// checkSubID validates a subscription id an operator typed and makes sure
// no other customer holds it. Empty is allowed and means "generate one".
func (s *Clients) checkSubID(ctx context.Context, selfID uint, id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", nil
	}
	if len(id) < 8 || len(id) > 64 {
		return "", invalidField("subId", "a subscription id is 8 to 64 characters")
	}
	for _, r := range id {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			continue
		}
		return "", invalidField("subId", "a subscription id can only contain letters, digits, - and _ (found %q)", string(r))
	}
	// Asked across the whole panel, not only this operator's customers. A
	// link is one URL on the internet whoever sold it: narrowed to one
	// reseller, two of them could each pick "12345678", and one link would
	// then hand one reseller's customer the other's files.
	//
	// Across the whole panel the answer is also a way to ask whether a link
	// exists, and an existing link is a customer's private keys. So a
	// reseller who keeps choosing taken ids is stopped after a few, and the
	// refusal does not say whose it is.
	sc := ScopeOf(ctx)
	if sc.Restricted && s.subClashes != nil && s.subClashes.blocked(sc.AdminID, time.Now()) {
		return "", invalidField("subId", "too many subscription ids refused; wait a while, or leave it empty for one to be drawn")
	}
	var n int64
	q := s.db.WithContext(WithScope(ctx, Scope{})).Model(&model.Client{}).Where("sub_token = ?", id)
	if selfID != 0 {
		q = q.Where("id <> ?", selfID)
	}
	if err := q.Count(&n).Error; err != nil {
		return "", fmt.Errorf("service: check subscription id: %w", err)
	}
	// A user's own link is a link too, and one id cannot be two.
	if n == 0 {
		taken, err := userTokenTaken(s.db.WithContext(ctx), id)
		if err != nil {
			return "", fmt.Errorf("service: check subscription id: %w", err)
		}
		if taken {
			n = 1
		}
	}
	if n > 0 {
		if sc.Restricted {
			if s.subClashes != nil {
				s.subClashes.miss(sc.AdminID, time.Now())
			}
		}
		return "", invalidField("subId", "that subscription id cannot be used; choose another, or leave it empty for one to be drawn")
	}
	return id, nil
}

// DeleteCustomers removes customers the way Bulk's delete does, for the
// operators' service deleting a reseller with everything they sold.
func (s *Clients) DeleteCustomers(ctx context.Context, ids []uint) error {
	// A thousand at a time, the most one bulk action takes: an operator or a
	// tunnel removed with its customers can have many more.
	for _, part := range idset.Chunks(ids, 1000) {
		if _, err := s.Bulk(ctx, BulkDelete, part); err != nil {
			return err
		}
	}
	return nil
}

// OptionalTime is a time that can be absent, null or set, for the fields an
// edit may leave alone, clear or change.
type OptionalTime = optional.Time

// At is the OptionalTime for a given time; Clear is one that removes the date.
func At(t time.Time) OptionalTime { return optional.At(t) }
func ClearTime() OptionalTime     { return optional.Clear() }

// seatNames names the files of a plan for n users: a plan for one keeps
// the one name a single file has always had, a plan for more numbers them,
// skipping any name the customer already holds.
func seatNames(n int, taken []string) []string {
	have := map[string]bool{}
	for _, t := range taken {
		have[strings.ToLower(t)] = true
	}
	if n <= 1 {
		if len(taken) == 0 {
			return []string{"device-1"}
		}
		return nil
	}
	// Numbered on from the files the customer holds, so the one they had
	// as a plan of one is user 1 and the next issued is user 2.
	var out []string
	for i := len(taken) + 1; len(taken)+len(out) < n; i++ {
		name := fmt.Sprintf("user-%d", i)
		if have[strings.ToLower(name)] {
			continue
		}
		have[strings.ToLower(name)] = true
		out = append(out, name)
	}
	return out
}

// fitSeats makes the customer hold exactly one file per user: issuing the
// ones missing, removing the newest beyond the count.
func (s *Clients) fitSeats(ctx context.Context, client *model.Client, seats int) error {
	fresh, err := s.Get(ctx, client.ID)
	if err != nil {
		return err
	}
	devices := deviceNames(fresh.Accounts)
	// A single-user plan whose one file has the old name keeps it: renaming
	// would invalidate a file already installed for nothing.
	for _, name := range seatNames(seats, devices) {
		if _, err := s.addDeviceRaw(ctx, client.ID, name); err != nil {
			return err
		}
	}
	if len(devices) > seats {
		// Newest first, by the order they were issued, so the file the
		// customer has had longest is the one that stays.
		extra := devices[seats:]
		for _, name := range extra {
			for _, a := range fresh.Accounts {
				if strings.EqualFold(a.DeviceName, name) {
					if err := s.removeDeviceRaw(ctx, a.ID); err != nil {
						return err
					}
				}
			}
		}
		s.log.Info("files removed to fit the plan", "client", client.Name, "removed", strings.Join(extra, ", "), "users", seats)
	}
	return nil
}

// Own is which of these customers the asking operator holds: the ids read
// back from the customers table, which narrows itself to their scope. An id
// that is not theirs, or no longer exists, is not in the answer.
func (s *Clients) Own(ctx context.Context, ids []uint) (map[uint]bool, error) {
	out := map[uint]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	var own []uint
	cond, args := database.InIDs(s.db, "id", ids)
	if err := s.db.WithContext(ctx).Model(&model.Client{}).Where(cond, args...).Pluck("id", &own).Error; err != nil {
		return nil, fmt.Errorf("service: which customers are the operator's: %w", err)
	}
	for _, id := range own {
		out[id] = true
	}
	return out, nil
}

// SharingRecord is the sharing record, newest first, of the asking
// operator's customers -- their deleted customers' included, by whose
// customer each entry was when it was written. The record is not a
// customers' table and is not narrowed on its own: the condition is here,
// as Narrow puts it.
func (s *Clients) SharingRecord(ctx context.Context, limit int) ([]model.SharingEvent, error) {
	if limit <= 0 || limit > 1000 {
		limit = 500
	}
	q := s.db.WithContext(ctx).Model(&model.SharingEvent{}).Order("last_seen DESC, id DESC").Limit(limit)
	var out []model.SharingEvent
	if err := scope.Narrow(ctx, q, "owner_id").Find(&out).Error; err != nil {
		return nil, fmt.Errorf("service: the operator's sharing record: %w", err)
	}
	return out, nil
}

// OwnIDs is the id of every customer the caller may see: narrowed like any
// read, so an operator's are their tree's.
func (s *Clients) OwnIDs(ctx context.Context) ([]uint, error) {
	var ids []uint
	if err := s.db.WithContext(ctx).Model(&model.Client{}).Pluck("id", &ids).Error; err != nil {
		return nil, fmt.Errorf("service: read the caller's customers: %w", err)
	}
	return ids, nil
}
