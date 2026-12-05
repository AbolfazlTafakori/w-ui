package service

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/backend/ikev2driver"
	"github.com/abolfazl/w-ui/internal/database"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/devguide"
	"github.com/abolfazl/w-ui/internal/endpoints"
	"github.com/abolfazl/w-ui/internal/panelconf"
	"github.com/abolfazl/w-ui/internal/wgconf"
)

// Setting keys for the subscription service.
const (
	keySubEnabled  = "sub.enabled"
	keySubPath     = "sub.path"
	keySubHost     = "sub.host"
	keySubTitle    = "sub.title"
	keySubInterval = "sub.updateHours"
	keySubProxyURI = "sub.reverseProxyUri"
	keySubListen   = "sub.listen"
	keySubPort     = "sub.port"
	keySubCertFile = "sub.certFile"
	keySubKeyFile  = "sub.keyFile"
	keySubEncode   = "sub.encode"
	keySubSupport  = "sub.supportUrl"
	keySubProfile  = "sub.profileUrl"
	keySubAnnounce = "sub.announce"
	keySubTemplate = "sub.template"
	keySubFormer   = "sub.former"
)

// DefaultSubPath is where the subscription service answers when nothing else
// is configured.
//
// Deliberately not "/sub/". Every panel of this kind uses that, so it is the
// first thing anybody scanning for one tries, and a path that is guessable
// turns "you need the link" into "you need to have looked". The security
// warnings say so if an operator sets it back.
const DefaultSubPath = "/subscribe/"

// Subscriptions serves customers their own configuration over a link.
//
// A configuration file emailed once is a configuration file that is out of date
// the moment anything changes — a new device, a moved endpoint, a rotated key.
// A subscription link is fetched by the customer's client on a schedule, so the
// panel stays the single source of what they should be using.
type Subscriptions struct {
	db    *gorm.DB
	pool  *backend.Pool
	hosts *endpoints.Hosts
	log   *slog.Logger
}

func NewSubscriptions(
	db *gorm.DB, pool *backend.Pool, hosts *endpoints.Hosts, log *slog.Logger,
) *Subscriptions {
	return &Subscriptions{db: db, pool: pool, hosts: hosts, log: log}
}

// SubSettings is what the settings page can change.
type SubSettings struct {
	Enabled bool `json:"enabled"`
	// Path is where the service answers, beginning and ending with a slash.
	Path string `json:"path"`
	// Host is what goes into the link handed to a customer. Empty means the
	// address they reached the panel on, which is right for most installs and
	// wrong for one behind a proxy.
	Host string `json:"host"`
	// Title is shown by the client app as the profile name.
	Title string `json:"title"`
	// UpdateHours is what the client app is told about how often to refetch.
	UpdateHours int `json:"updateHours"`
	// ReverseProxyURI is the public prefix when the panel sits behind one.
	ReverseProxyURI string `json:"reverseProxyUri"`

	// Listen and Port put the service on a listener of its own, with its
	// own certificate; empty keeps it on the panel's. Applied at start.
	Listen   string `json:"listen"`
	Port     int    `json:"port"`
	CertFile string `json:"certFile"`
	KeyFile  string `json:"keyFile"`
	// Encode returns text subscriptions base64-encoded, which some apps
	// insist on.
	Encode bool `json:"encode"`
	// What the customer's app shows beside the profile: a support link, a
	// web page, and a notice.
	SupportURL string `json:"supportUrl"`
	ProfileURL string `json:"profileUrl"`
	Announce   string `json:"announce"`
	// Template is the look of the page a customer sees in a browser: one of
	// SubTemplates. The owner picks it; every customer's page follows.
	Template string `json:"template"`
	// Former are addresses the service had before, still answered: a link
	// handed out before the port, the encryption or the path changed keeps
	// working, as its customer cannot be told it moved. Each change of them
	// adds the one it leaves; the operator closes one when it is no longer
	// asked for, or names one this panel never recorded.
	Former []SubAddress `json:"former,omitempty"`
}

// SubAddress is one address the subscription service answers on: a port of
// its own (0 being the panel's), whether it is HTTPS, and its path.
type SubAddress struct {
	Port int    `json:"port"`
	TLS  bool   `json:"tls"`
	Path string `json:"path"`
}

// maxFormerSub is how many former addresses are kept answering.
const maxFormerSub = 5

// Paths are every path the service answers on, its own first.
func (c SubSettings) Paths() []string {
	out := []string{c.Path}
	for _, f := range c.Former {
		if !inList(out, f.Path) {
			out = append(out, f.Path)
		}
	}
	return out
}

// address is where the service answers now.
func (c SubSettings) address() SubAddress {
	return SubAddress{Port: c.Port, TLS: c.Port > 0 && c.CertFile != "", Path: c.Path}
}

// SubTemplates are the looks the subscription page can wear.
var SubTemplates = []string{"classic", "aurora", "waves", "network", "minimal", "midnight", "ember", "ocean", "forest", "sunset", "neon", "glass", "paper", "terminal", "carbon", "royal", "sakura", "frost", "graphite", "mesh", "retro"}

func validSubTemplate(v string) bool {
	for _, t := range SubTemplates {
		if t == v {
			return true
		}
	}
	return false
}

// SubDefaults is the shape a panel that has never been configured has.
func (s *Subscriptions) Defaults() SubSettings {
	return SubSettings{
		Enabled: false,
		Path:    DefaultSubPath,
		Title:   "W-UI",
		// An hour: what the operator changes -- an endpoint, a port, the DNS,
		// a renamed device -- reaches every app within the hour on its own.
		// The link is rendered from the records on every fetch, so the wait
		// is only the app's, never the panel's.
		UpdateHours: 1,
		Template:    "classic",
	}
}

// Settings reads the configuration.
func (s *Subscriptions) Settings(ctx context.Context) (SubSettings, error) {
	out := s.Defaults()

	var rows []model.Setting
	if err := s.db.WithContext(ctx).Where("key LIKE ?", "sub.%").
		Find(&rows).Error; err != nil {
		return out, fmt.Errorf("service: read subscription settings: %w", err)
	}
	stored := make(map[string]string, len(rows))
	for _, r := range rows {
		stored[r.Key] = r.Value
	}

	out.Enabled = stored[keySubEnabled] == "true"
	if v := strings.TrimSpace(stored[keySubPath]); v != "" {
		out.Path = v
	}
	out.Host = strings.TrimSpace(stored[keySubHost])
	if v := strings.TrimSpace(stored[keySubTitle]); v != "" {
		out.Title = v
	}
	out.UpdateHours = panelconf.IntOr(stored[keySubInterval], out.UpdateHours)
	out.ReverseProxyURI = strings.TrimSpace(stored[keySubProxyURI])
	out.Listen = strings.TrimSpace(stored[keySubListen])
	out.Port = panelconf.IntOr(stored[keySubPort], 0)
	out.CertFile = strings.TrimSpace(stored[keySubCertFile])
	out.KeyFile = strings.TrimSpace(stored[keySubKeyFile])
	out.Encode = stored[keySubEncode] == "true"
	out.SupportURL = strings.TrimSpace(stored[keySubSupport])
	out.ProfileURL = strings.TrimSpace(stored[keySubProfile])
	out.Announce = stored[keySubAnnounce]
	if v := strings.TrimSpace(stored[keySubTemplate]); validSubTemplate(v) {
		out.Template = v
	}
	if v := stored[keySubFormer]; v != "" {
		// A field another panel or a stored setting may lack or hold in another shape: missing is empty, and the code below works with empty.
		_ = json.Unmarshal([]byte(v), &out.Former)
	}
	return out, nil
}

// formerAfter is the former addresses once the service moves from was to
// now: the operator's list, with the address it leaves added, the one it
// takes up dropped, each once, the newest kept.
func formerAfter(was, now SubSettings, listed []SubAddress) []SubAddress {
	var out []SubAddress
	add := func(a SubAddress) {
		a.Path = normalisePath(a.Path)
		if a.Port == 0 {
			a.TLS = false // the panel's own listener, whatever it is
		}
		if a == now.address() || checkSubPath(a.Path) != nil || a.Port < 0 || a.Port > 65535 {
			return
		}
		for _, have := range out {
			if have == a {
				return
			}
		}
		out = append(out, a)
	}
	if was.Enabled && was.address() != now.address() {
		add(was.address())
	}
	for _, a := range listed {
		add(a)
	}
	if len(out) > maxFormerSub {
		out = out[:maxFormerSub]
	}
	return out
}

// SaveSettings validates and stores them.
func (s *Subscriptions) SaveSettings(ctx context.Context, in SubSettings) (SubSettings, error) {
	in.Path = normalisePath(in.Path)
	if err := checkSubPath(in.Path); err != nil {
		return SubSettings{}, err
	}
	if in.UpdateHours < 1 || in.UpdateHours > 24*7 {
		return SubSettings{}, invalidField("updateHours",
			"an update interval of %d hours is outside the useful range of 1 to 168", in.UpdateHours)
	}
	in.Title = strings.TrimSpace(in.Title)
	if len(in.Title) > 64 {
		return SubSettings{}, invalidField("title", "that title is too long")
	}
	if in.ReverseProxyURI != "" && !strings.HasPrefix(in.ReverseProxyURI, "http") {
		return SubSettings{}, invalidField("reverseProxyUri",
			"this should be the full public address, beginning with http:// or https://")
	}
	if in.Port < 0 || in.Port > 65535 {
		return SubSettings{}, invalidField("port", "port %d is out of range", in.Port)
	}
	if v := strings.TrimSpace(in.Listen); v != "" {
		if _, err := netip.ParseAddr(v); err != nil {
			return SubSettings{}, invalidField("listen", "%q is not an IP address", v)
		}
	}
	if (in.CertFile == "") != (in.KeyFile == "") {
		return SubSettings{}, invalidField("certFile", "a certificate and its key go together")
	}
	for name, u := range map[string]string{"supportUrl": in.SupportURL, "profileUrl": in.ProfileURL} {
		if u = strings.TrimSpace(u); u != "" && !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			return SubSettings{}, invalidField(name, "this should be a full address, beginning with http:// or https://")
		}
	}
	in.Template = strings.TrimSpace(in.Template)
	if in.Template == "" {
		in.Template = "classic"
	}
	if !validSubTemplate(in.Template) {
		return SubSettings{}, invalidField("template", "%q is not a template; choose one of %s", in.Template, strings.Join(SubTemplates, ", "))
	}
	if len(in.Announce) > 1000 {
		return SubSettings{}, invalidField("announce", "that notice is too long")
	}
	for _, a := range in.Former {
		if a.Port < 0 || a.Port > 65535 {
			return SubSettings{}, invalidField("former", "port %d is out of range", a.Port)
		}
		if err := checkSubPath(normalisePath(a.Path)); err != nil {
			return SubSettings{}, invalidField("former", "%q is not a path the service can answer on", a.Path)
		}
	}
	was, err := s.Settings(ctx)
	if err != nil {
		return SubSettings{}, err
	}
	in.Former = formerAfter(was, in, in.Former)
	former := ""
	if len(in.Former) > 0 {
		// Marshalling plain data the panel built (maps, strings, numbers): it cannot fail.
		b, _ := json.Marshal(in.Former)
		former = string(b)
	}

	writes := map[string]string{
		keySubFormer:   former,
		keySubEnabled:  strconv.FormatBool(in.Enabled),
		keySubPath:     in.Path,
		keySubHost:     strings.TrimSpace(in.Host),
		keySubTitle:    in.Title,
		keySubInterval: strconv.Itoa(in.UpdateHours),
		keySubProxyURI: strings.TrimRight(in.ReverseProxyURI, "/"),
		keySubListen:   strings.TrimSpace(in.Listen),
		keySubPort:     strconv.Itoa(in.Port),
		keySubCertFile: strings.TrimSpace(in.CertFile),
		keySubKeyFile:  strings.TrimSpace(in.KeyFile),
		keySubEncode:   strconv.FormatBool(in.Encode),
		keySubSupport:  strings.TrimSpace(in.SupportURL),
		keySubProfile:  strings.TrimSpace(in.ProfileURL),
		keySubAnnounce: strings.TrimSpace(in.Announce),
		keySubTemplate: in.Template,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for k, v := range writes {
			row := model.Setting{Key: k, Value: v, UpdatedAt: time.Now().UTC()}
			if err := tx.Save(&row).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return SubSettings{}, fmt.Errorf("service: save subscription settings: %w", err)
	}

	s.log.Info("subscription settings changed", "enabled", in.Enabled, "path", in.Path)
	return s.Settings(ctx)
}

// EnsureToken gives a client a subscription token if it has none.
//
// The token is the whole of the secret: anyone holding the link gets the
// configuration. It is 192 bits from the system generator, which is more than a
// URL needs but costs nothing, and it is stored rather than derived so that
// rotating it is a one-row update and not a migration.
func (s *Subscriptions) EnsureToken(ctx context.Context, clientID uint) (string, error) {
	var c model.Client
	if err := s.db.WithContext(ctx).First(&c, clientID).Error; err != nil {
		return "", fmt.Errorf("%w: no client %d", ErrNotFound, clientID)
	}
	if c.SubToken != "" {
		return c.SubToken, nil
	}
	token, err := newSubToken()
	if err != nil {
		return "", err
	}
	if err := s.db.WithContext(ctx).Model(&c).Update("sub_token", token).Error; err != nil {
		return "", fmt.Errorf("service: store subscription token: %w", err)
	}
	return token, nil
}

// RotateToken issues a new token, which makes every existing link stop
// working. Settled as a change to the customer (SettleChange): on
// consumable users a new link is the plan handed on, and is paid for.
func (s *Subscriptions) RotateToken(ctx context.Context, clientID uint) (string, error) {
	var token string
	err := SettleChange(ctx, s.db, []uint{clientID}, ByCaller, func(tx *gorm.DB) ([]uint, error) {
		var err error
		token, err = s.over(tx).rotateTokenRaw(ctx, clientID)
		return nil, err
	})
	return token, err
}

// over is the service on a transaction.
func (s *Subscriptions) over(tx *gorm.DB) *Subscriptions {
	return &Subscriptions{db: tx, pool: s.pool, hosts: s.hosts, log: s.log}
}

func (s *Subscriptions) rotateTokenRaw(ctx context.Context, clientID uint) (string, error) {
	var c model.Client
	if err := s.db.WithContext(ctx).First(&c, clientID).Error; err != nil {
		return "", fmt.Errorf("%w: no client %d", ErrNotFound, clientID)
	}
	token, err := newSubToken()
	if err != nil {
		return "", err
	}
	if err := s.db.WithContext(ctx).Model(&c).Update("sub_token", token).Error; err != nil {
		return "", fmt.Errorf("service: rotate subscription token: %w", err)
	}
	s.log.Info("subscription link rotated", "client", c.Name)
	return token, nil
}

// LinkFor builds the address handed to a customer.
func (s *Subscriptions) LinkFor(ctx context.Context, token, requestHost string) (string, error) {
	cfg, err := s.Settings(ctx)
	if err != nil {
		return "", err
	}
	return linkWith(cfg, token, requestHost), nil
}

// linkWith builds a link from settings already read, so a list of links
// reads them once and not once a link.
func linkWith(cfg SubSettings, token, requestHost string) string {
	if cfg.ReverseProxyURI != "" {
		return strings.TrimRight(cfg.ReverseProxyURI, "/") + cfg.Path + token
	}
	host := strings.TrimRight(cfg.Host, "/")
	if host == "" {
		host = requestHost
	}
	scheme := ""
	if !strings.HasPrefix(host, "https://") && !strings.HasPrefix(host, "http://") {
		scheme = "http://"
		if cfg.Port > 0 && cfg.CertFile != "" && cfg.KeyFile != "" {
			scheme = "https://"
		}
	}
	// A subscription service on its own port is reached on that port, as
	// the classic panel's is: the link says so, or the customer's app knocks on the
	// panel's instead -- and the panel no longer answers there. The port
	// the request came in on, the panel's, is replaced; a host the
	// operator typed with a port of its own already says where it lives.
	if cfg.Port > 0 {
		if cfg.Host == "" {
			host = stripPort(host)
		}
		host = withPort(host, cfg.Port)
	}
	return scheme + host + cfg.Path + token
}

// stripPort takes the port off a host that names one.
func stripPort(host string) string {
	prefix := ""
	if i := strings.Index(host, "://"); i >= 0 {
		prefix, host = host[:i+3], host[i+3:]
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		if strings.Contains(h, ":") {
			h = "[" + h + "]"
		}
		return prefix + h
	}
	return prefix + host
}

// ListenDomain is the bare domain in the Host setting -- what the
// subscription service answers to -- or "" when the setting is empty or
// names an address rather than a domain. A scheme or port typed with it is
// for the link and is not part of the name.
func ListenDomain(host string) string {
	host = strings.TrimSpace(strings.TrimRight(host, "/"))
	if i := strings.Index(host, "://"); i >= 0 {
		host = host[i+3:]
	}
	if i := strings.Index(host, "/"); i >= 0 {
		host = host[:i]
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if host == "" || net.ParseIP(host) != nil {
		return ""
	}
	return strings.ToLower(host)
}

// withPort puts a port on a host that names none.
func withPort(host string, port int) string {
	prefix := ""
	if i := strings.Index(host, "://"); i >= 0 {
		prefix, host = host[:i+3], host[i+3:]
	}
	if _, _, err := net.SplitHostPort(host); err == nil {
		return prefix + host
	}
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	return prefix + host + ":" + strconv.Itoa(port)
}

// Bundle is what a customer's client fetches.
type Bundle struct {
	// Body is the configuration itself, already in the requested shape.
	Body []byte
	// ContentType is what to serve it as.
	ContentType string
	// Filename is offered for a browser that saves rather than subscribes.
	Filename string
	// UserInfo is the header client apps read to show quota and expiry.
	UserInfo string
	// Title is the profile name the client app displays.
	Title string
	// UpdateHours is what the client is told about refetching.
	UpdateHours int
}

// Serve renders one client's subscription.
//
// A client that is out of data or past its expiry still gets an answer. Serving
// a 404 would look to the customer's app exactly like the server being down,
// and the header below is what lets their app say "you have run out" instead.
func (s *Subscriptions) Serve(ctx context.Context, token, format string) (*Bundle, error) {
	c, err := s.byToken(ctx, token)
	if err != nil {
		return nil, err
	}
	// Paused from above: the link still answers, with the header that tells
	// the app why, and no configuration to connect with.
	if s.pausedBy(ctx, c) != "" {
		cfg, err := s.Settings(ctx)
		if err != nil {
			return nil, err
		}
		return &Bundle{
			ContentType: "text/plain; charset=utf-8",
			Filename:    endpoints.SafeFilename(c.Name) + ".txt",
			UserInfo:    userInfo(c),
			Title:       cfg.Title,
			UpdateHours: cfg.UpdateHours,
		}, nil
	}
	return s.bundle(ctx, c, format)
}

// BundleForClient renders one customer's configurations for an administrator.
//
// The same work as Serve, reached by client id rather than by a subscription
// token: an operator asking the panel for a customer's files should not be made
// to turn the public subscription service on first, and should not have to
// handle that customer's token to do it.
func (s *Subscriptions) BundleForClient(ctx context.Context, id uint, format string) (*Bundle, error) {
	var c model.Client
	if err := s.db.WithContext(ctx).Preload("Accounts", accountsInOrder).
		Where("id = ?", id).Limit(1).Find(&c).Error; err != nil {
		return nil, fmt.Errorf("service: read client: %w", err)
	}
	if c.ID == 0 {
		return nil, fmt.Errorf("%w: no such client", ErrNotFound)
	}
	return s.bundle(ctx, &c, format)
}

// bundle renders every device a client has, in the format asked for.
func (s *Subscriptions) bundle(ctx context.Context, c *model.Client, format string) (*Bundle, error) {
	cfg, err := s.Settings(ctx)
	if err != nil {
		return nil, err
	}

	var ifaces []model.Interface
	if err := s.db.WithContext(ctx).Find(&ifaces).Error; err != nil {
		return nil, fmt.Errorf("service: read interfaces: %w", err)
	}
	byID, err := s.interfacesWithHosts(ctx, ifaces)
	if err != nil {
		return nil, err
	}

	format = strings.ToLower(strings.TrimSpace(format))
	switch format {
	case "raw":
		// What a link with no format gets, by another name some links carry.
		format = ""
	case "", "conf", "base64", "links", "zip":
	case FormatWUI:
		return s.wuiBundle(ctx, c, byID, cfg)
	default:
		return nil, fmt.Errorf("%w %q: it is conf, base64, links, zip or wui", ErrUnknownFormat, format)
	}

	rendered, err := s.renderDevicesFor(ctx, c, byID, bundleFormatName(format))
	if err != nil {
		return nil, err
	}
	parts := bundleParts(rendered, byID, format)
	switch {
	case len(parts) <= 1 || format == "zip" || format == "links":
	case format == "base64":
		// Several files in one text are no file any app reads; what a
		// proxy app asking for base64 reads is links.
		if parts = linkParts(rendered, byID); len(parts) == 0 {
			return nil, fmt.Errorf("%w: %s", ErrSeveralFiles, c.Name)
		}
		format = "links"
	default:
		// A configuration file holds one tunnel. Several written one after
		// another are a file no WireGuard, AmneziaWG or OpenVPN app imports
		// -- it refuses it, or takes the first and drops the rest -- so a
		// customer with several gets them as what holds several: a zip.
		format = "zip"
		if rendered, err = s.renderDevicesFor(ctx, c, byID, bundleFormatName(format)); err != nil {
			return nil, err
		}
		parts = bundleParts(rendered, byID, format)
	}
	if format == "zip" {
		parts = append(parts, ikev2Extras(rendered, byID)...)
	}
	if len(parts) == 0 && format == "links" {
		return nil, fmt.Errorf("%w: %s", ErrNoLinks, c.Name)
	}
	body, ctype := encodeBundle(parts, format, filesChanged(c))

	return &Bundle{
		Body:        body,
		ContentType: ctype,
		Filename:    endpoints.SafeFilename(c.Name) + configExt(format),
		UserInfo:    userInfo(c),
		Title:       cfg.Title,
		UpdateHours: cfg.UpdateHours,
	}, nil
}

// interfacesWithHosts indexes interfaces by id, each carrying the spare
// addresses an operator configured for it.
//
// The renderer has no database of its own, so the addresses have to arrive
// attached to the interface. Loaded in one query rather than one per interface:
// a customer with several devices on several tunnels would otherwise cost a
// round trip per device just to write their file.
func (s *Subscriptions) interfacesWithHosts(
	ctx context.Context, ifaces []model.Interface,
) (map[uint]model.Interface, error) {
	var hosts []model.Host
	if err := s.db.WithContext(ctx).Where("enabled = ?", true).
		Order("priority, id").Find(&hosts).Error; err != nil {
		return nil, fmt.Errorf("service: read hosts: %w", err)
	}
	byIface := make(map[uint][]model.Host, len(hosts))
	for _, h := range hosts {
		byIface[h.InterfaceID] = append(byIface[h.InterfaceID], h)
	}

	spent, err := s.nodesOverAllowance(ctx)
	if err != nil {
		return nil, err
	}

	out := make(map[uint]model.Interface, len(ifaces))
	for i := range ifaces {
		iface := ifaces[i]
		// A server that has used up its host's transfer allowance is left out
		// of what the customer is handed. Their app then uses the servers that
		// are left, which is the whole reason a customer is sold more than one.
		if spent[iface.NodeID] {
			continue
		}
		iface.Hosts = byIface[iface.ID]
		out[iface.ID] = iface
	}
	return out, nil
}

// nodesOverAllowance is the set of servers that have carried more this period
// than their host allows.
func (s *Subscriptions) nodesOverAllowance(ctx context.Context) (map[uint]bool, error) {
	var nodes []model.Node
	if err := s.db.WithContext(ctx).
		Where("data_limit_bytes > 0 AND used_bytes >= data_limit_bytes").
		Find(&nodes).Error; err != nil {
		return nil, fmt.Errorf("service: read node allowances: %w", err)
	}
	out := make(map[uint]bool, len(nodes))
	for _, n := range nodes {
		out[n.ID] = true
	}
	return out, nil
}

// RenderedDevice is one device's configuration together with the account it
// belongs to, so a caller that needs to say which device this is — a page
// listing them — does not have to look the account up again.
type RenderedDevice struct {
	Account model.Account
	Profile backend.ClientProfile
	// Withheld is, for an L2TP or PPTP file, its text without the sign-in:
	// what the link and a one-file download hand out, since anyone holding
	// the link can fetch those. The customer's page has the sign-in, and
	// shows it only on a click. Nil for every other protocol.
	Withheld []byte
	// Host is the endpoint this entry was written for; nil for the
	// interface's own. A device on an interface with three hosts renders
	// three times, once per host, as the classic panel fans its links out.
	Host *model.Host
}

// Served is what the link and a one-file download hand out for this device:
// its file, or for L2TP and PPTP the text without the sign-in.
func (d RenderedDevice) Served() backend.ClientProfile {
	p := d.Profile
	if d.Withheld != nil {
		p.Body = d.Withheld
	}
	return p
}

// renderDevices produces a configuration for every device that has a working
// driver.
//
// A device whose interface is not running is skipped rather than failing the
// lot: one interface being down should not take away the configurations for a
// customer's other devices. Producing nothing at all is a different matter and
// is an error, because a client app given an empty body accepts it, shows a
// subscription with nothing in it, and leaves the customer with nothing to
// report but "it stopped working".
func (s *Subscriptions) renderDevices(
	ctx context.Context, c *model.Client, byID map[uint]model.Interface,
) ([]RenderedDevice, error) {
	return s.renderDevicesFor(ctx, c, byID, "")
}

// renderDevicesFor renders for one subscription format, so a host left out
// of that format is left out.
// subSortKey is an account's place in the subscription: a native xray inbound's
// own sort order, and 0 for every other protocol, which keeps their account
// order under a stable sort.
func subSortKey(byID map[uint]model.Interface, acc model.Account) int {
	if iface, ok := byID[acc.InterfaceID]; ok && iface.Protocol == model.ProtocolXrayNative {
		return iface.Xray.V.Sub.SortIndex
	}
	return 0
}

func (s *Subscriptions) renderDevicesFor(
	ctx context.Context, c *model.Client, byID map[uint]model.Interface, format string,
) ([]RenderedDevice, error) {
	var out []RenderedDevice

	// A file is listed in the customer's app under the name the seller gave
	// their subscription page, and the tunnel's: read once for the lot.
	title := ""
	if cfg, err := s.Settings(ctx); err == nil {
		title = strings.TrimSpace(cfg.Title)
	}

	// Native xray inbounds may set a subscription sort order; everything else
	// sorts at 0 and keeps its account order. A stable sort by that key leaves
	// an all-zero customer (every customer today) in exactly the account order
	// the query already produced.
	order := make([]int, len(c.Accounts))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return subSortKey(byID, c.Accounts[order[a]]) < subSortKey(byID, c.Accounts[order[b]])
	})

	for _, i := range order {
		acc := c.Accounts[i]
		iface, ok := byID[acc.InterfaceID]
		if !ok {
			continue
		}
		// A native inbound the operator excluded from subscriptions is skipped,
		// while it keeps serving the clients that already hold its link.
		if iface.Protocol == model.ProtocolXrayNative && iface.Xray.V.Sub.Exclude {
			continue
		}
		if iface.Protocol == model.ProtocolXray {
			// The links the 3x-ui panel makes for this client, as it makes
			// them: its own address, its Reality keys, its transport. Left
			// out while that panel has made none yet, or the tunnel is off
			// there.
			if acc.XUILink == "" || !iface.Enabled || iface.XUI.V.Gone {
				continue
			}
			out = append(out, RenderedDevice{Account: acc, Profile: backend.ClientProfile{
				Filename: deviceFilename(c.Name, iface.Name, endpoints.SafeFilename(iface.Name)+".txt",
					fileParts(c.Accounts, acc, iface.Name, endpoints.HostVariant{})...),
				MIMEType: "text/plain",
				Body:     []byte(acc.XUILink),
			}})
			continue
		}
		drv, err := s.renderer(acc.InterfaceID, iface.Protocol)
		if err != nil {
			s.log.Warn("no driver could render a configuration",
				"client", c.Name, "account", acc.ID, "error", err)
			continue
		}
		for _, v := range endpoints.VariantsFor(&iface, format) {
			at := endpoints.WithEndpoint(iface, v)
			if title != "" {
				at.ListedAs = title + " · " + iface.Name
			}
			profile, err := drv.Render(ctx, &acc, &at)
			if err != nil {
				s.log.Warn("could not render a configuration for a subscription",
					"client", c.Name, "account", acc.ID, "error", err)
				continue
			}
			profile.Filename = deviceFilename(c.Name, iface.Name, profile.Filename, fileParts(c.Accounts, acc, iface.Name, v)...)
			rd := RenderedDevice{Account: acc, Profile: profile, Host: v.Host}
			if iface.Protocol.ByAgent() {
				rd.Withheld = []byte(withheldText(&acc, &at))
			}
			out = append(out, rd)
		}
	}

	if len(out) == 0 {
		if len(c.Accounts) == 0 {
			return nil, fmt.Errorf("%w: %s has no devices to configure", ErrInvalid, c.Name)
		}
		s.log.Error("a subscription could not be rendered",
			"client", c.Name, "devices", len(c.Accounts),
			"reason", "no driver produced a configuration; the interfaces are probably not open")
		return nil, fmt.Errorf(
			"service: no configuration could be produced for %s: its interfaces are not running",
			c.Name)
	}
	return out, nil
}

// renderer finds something that can produce a customer's file for an interface.
//
// The open driver when there is one, since that is the interface as this
// machine actually runs it. Otherwise an unopened one built from the protocol,
// which is what makes a customer's other servers reachable at all: an interface
// on a node has no driver on the panel that holds the records — that node runs
// it — and requiring an open driver quietly dropped every one of those
// configurations from the subscription. A customer sold three servers received
// only the ones this panel happened to terminate, which is the opposite of the
// reason for having nodes.
//
// Rendering needs no device. A profile is made of the keys, addresses and ports
// already on these rows, which is why an unopened driver is enough.
func (s *Subscriptions) renderer(interfaceID uint, protocol model.Protocol) (backend.Backend, error) {
	if drv, ok := s.pool.Get(interfaceID); ok {
		return drv, nil
	}
	return backend.New(protocol)
}

// SubPage is everything a customer's own page shows them.
//
// Assembled here rather than in the HTTP layer so that the one place which
// decides what a customer may see about their own account is this package, and
// so the page cannot accidentally grow a field the API would not have exposed.
type SubPage struct {
	// Rev changes whenever anything the page shows could have: the page
	// polls it and reloads itself the moment it differs, so what the
	// operator changes is in front of the customer within seconds.
	Rev       string
	Title     string
	Name      string
	Status    string
	Protocol  string
	Locale    string
	Template  string
	UpdatedAt time.Time

	QuotaBytes uint64
	UsedBytes  uint64
	UpBytes    uint64
	DownBytes  uint64
	ExpiresAt  *time.Time
	// LastOnline is the freshest handshake on any of the customer's devices.
	LastOnline *time.Time

	// SubURL is the link itself, for a customer who wants to paste it into a
	// client app rather than download a file.
	SubURL  string
	Devices []SubPageDevice
	// Users are each user's own link, on the customer's own page of a plan
	// for several: whoever holds the plan hands them out. Never on a user's
	// own page, which is theirs alone.
	Users []SubPageUser
	// PlanUsers is how many users share the plan's one allowance: its quota,
	// its usage and what is left are theirs together. 0 or 1 is a plan for
	// one. OwnUser is, on a user's own page, which user they are, and
	// OwnUpBytes and OwnDownBytes what their own files carried each way;
	// all 0 on the plan's page.
	PlanUsers    int
	OwnUser      int
	OwnUpBytes   uint64
	OwnDownBytes uint64
	// FilesSince is when the files' usage starts counting, when that is
	// after the customer's current period began: their per-user table then
	// covers less than their usage, and says from when. Nil when the table
	// covers the whole period and adds up to the usage.
	FilesSince *time.Time
}

// shared fills in who the plan's allowance is shared by, and on a user's
// own page what that user spent of it.
func (p *SubPage) shared(c *model.Client, scope linkScope) {
	p.PlanUsers = scope.Users
	p.OwnUser = scope.User
	if scope.User > 0 {
		for _, a := range c.Accounts {
			p.OwnUpBytes += a.UpBytes
			p.OwnDownBytes += a.DownBytes
		}
	}
}

// SubPageUser is one user's own link, as the plan's page lists it.
type SubPageUser struct {
	User  int
	Token string
	Link  string
}

// SubPageDevice is one row on that page.
type SubPageDevice struct {
	ID       uint
	Name     string
	Address  string
	Filename string
	Config   string
	// Protocol of the tunnel this device is on: a customer on both a
	// WireGuard and an OpenVPN tunnel sees each file labelled for its app.
	Protocol string
	// Label is what the row is called on the page: the customer's name,
	// the device when they hold several, and the tunnel -- never the
	// panel's own "device-1", which means nothing to the person reading.
	Label string
	// Tunnel is the interface's name, for grouping a plan's files by
	// tunnel; User is the user's number in a plan for several (0 for a
	// plan of one, or a file with a name of its own).
	Tunnel string
	User   int
	// Username is the OpenVPN login this file carries, shown beside the
	// user's line so a seller can read it off the page.
	Username string
	// UsedBytes is what the kernel counted this one file carrying in the
	// customer's current period, for the usage table: who spent what, and
	// where. Every file's count adds up to the customer's usage.
	UsedBytes uint64
	// The host this entry was written for, when it was written for one.
	HostID          uint
	HostName        string
	HostDescription string
	// Guide is this file's values for the device guides: the page fills in
	// the fields of the device the customer picks with them.
	Guide *devguide.Values
	// AmneziaKey is an AmneziaWG file as the AmneziaVPN app imports it
	// (wgconf.AmneziaVPNKey); empty for any other.
	AmneziaKey string
}

// Unlimited reports whether this plan has no volume ceiling.
func (p SubPage) Unlimited() bool { return p.QuotaBytes == 0 }

// Remaining is what is left of the allowance, floored at zero.
func (p SubPage) Remaining() uint64 {
	if p.QuotaBytes == 0 || p.UsedBytes >= p.QuotaBytes {
		return 0
	}
	return p.QuotaBytes - p.UsedBytes
}

// UsedPercent is how full the allowance is, clamped to 100.
func (p SubPage) UsedPercent() int {
	if p.QuotaBytes == 0 {
		return 0
	}
	pct := int(float64(p.UsedBytes) / float64(p.QuotaBytes) * 100)
	if pct > 100 {
		return 100
	}
	return pct
}

// bundleFormatName is the exclusion name of a bundle format.
func bundleFormatName(format string) string {
	switch strings.ToLower(format) {
	case "zip":
		return "zip"
	case "base64", "links":
		return "base64"
	default:
		return "conf"
	}
}

// StatusPaused is what a customer's own page and link say while someone
// above them is paused: their own plan is fine, and service comes back
// exactly as it was once the pause is lifted.
const StatusPaused = "paused"

// statusShown is the customer's status as their own page should state it.
//
// A customer of a paused admin or reseller is off although their own plan is
// not, and a page saying "active" would send them looking for a fault in
// their phone. It says "paused": stopped from above, not used up.
func (s *Subscriptions) statusShown(ctx context.Context, c *model.Client) string {
	if s.pausedBy(ctx, c) != "" {
		return StatusPaused
	}
	return string(c.Status)
}

// pausedBy is who above this customer is paused -- "admin" or "reseller" --
// or empty. The direct owner first, then the admin over a reseller: two
// lookups by primary key, and none for a customer of the owner.
func (s *Subscriptions) PausedBy(ctx context.Context, c *model.Client) string {
	return s.pausedBy(ctx, c)
}

func (s *Subscriptions) pausedBy(ctx context.Context, c *model.Client) string {
	if !c.Status.Serviceable() {
		return ""
	}
	now := time.Now().UTC()
	for _, id := range []uint{c.OwnerID, c.AdminID} {
		if id == 0 {
			continue
		}
		var a model.Admin
		if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&a).Error; err != nil || a.ID == 0 {
			continue
		}
		if a.Suspended(now) {
			return string(a.Role)
		}
	}
	return ""
}

// filesSince is when the customer's files began to be counted, when that is
// after their current period began.
//
// Each file is counted by the kernel from the moment this panel started doing
// so, recorded once in database.KeyFileUsageSince; what came before was an
// estimate and was not kept. A period that began earlier has usage from before
// that moment that no file holds, and the page says so rather than presenting
// a table that does not add up as if it did.
func (s *Subscriptions) filesSince(ctx context.Context, c *model.Client) *time.Time {
	if c.UsedBytes == 0 {
		return nil
	}
	v, ok, err := database.GetSetting(s.db.WithContext(ctx), database.KeyFileUsageSince)
	if err != nil || !ok {
		return nil
	}
	since, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil
	}
	began := c.CreatedAt
	if c.LastResetAt != nil {
		began = *c.LastResetAt
	}
	if !began.Before(since) {
		return nil
	}
	return &since
}

// PageFor builds what a customer sees when they open their link in a browser.
// StatusFor is PageFor without the configurations: the counters and the
// freshest handshake, which is all a page refreshing itself needs, and
// cheap enough to answer every few seconds for every page that is open.
func (s *Subscriptions) StatusFor(ctx context.Context, token string) (*SubPage, error) {
	c, scope, err := s.resolve(ctx, token)
	if err != nil {
		return nil, err
	}
	page := &SubPage{
		Name:       c.Name,
		Status:     s.statusShown(ctx, c),
		Protocol:   string(c.Protocol),
		UpdatedAt:  time.Now().UTC(),
		QuotaBytes: c.QuotaBytes,
		UsedBytes:  c.UsedBytes,
		ExpiresAt:  c.ExpiresAt,
	}
	page.UpBytes, page.DownBytes = c.UpDown()
	for _, a := range c.Accounts {
		if hs := a.LastHandshake; hs != nil && (page.LastOnline == nil || hs.After(*page.LastOnline)) {
			t := *hs
			page.LastOnline = &t
		}
		page.Devices = append(page.Devices, SubPageDevice{ID: a.ID, Name: a.DeviceName, Address: a.IP})
	}
	page.shared(c, scope)
	page.Rev = s.revision(ctx, c)
	return page, nil
}

func (s *Subscriptions) PageFor(ctx context.Context, token, subURL string) (*SubPage, error) {
	c, scope, err := s.resolve(ctx, token)
	if err != nil {
		return nil, err
	}
	only := scope.User

	cfg, err := s.Settings(ctx)
	if err != nil {
		return nil, err
	}

	var ifaces []model.Interface
	if err := s.db.WithContext(ctx).Find(&ifaces).Error; err != nil {
		return nil, fmt.Errorf("service: read interfaces: %w", err)
	}
	byID, err := s.interfacesWithHosts(ctx, ifaces)
	if err != nil {
		return nil, err
	}

	rendered, err := s.renderDevicesFor(ctx, c, byID, "page")
	if err != nil {
		return nil, err
	}
	// Paused from above: the page says so and offers nothing to connect with.
	if s.pausedBy(ctx, c) != "" {
		rendered = nil
	}

	page := &SubPage{
		Rev:        s.revision(ctx, c),
		Title:      cfg.Title,
		Template:   cfg.Template,
		Name:       c.Name,
		Status:     s.statusShown(ctx, c),
		Protocol:   string(c.Protocol),
		UpdatedAt:  time.Now().UTC(),
		QuotaBytes: c.QuotaBytes,
		UsedBytes:  c.UsedBytes,
		ExpiresAt:  c.ExpiresAt,
		SubURL:     subURL,
		FilesSince: s.filesSince(ctx, c),
	}
	page.UpBytes, page.DownBytes = c.UpDown()
	page.shared(c, scope)
	several := len(deviceNames(c.Accounts)) > 1
	numbers := userNumbers(c.Accounts)
	for _, d := range rendered {
		if hs := d.Account.LastHandshake; hs != nil && (page.LastOnline == nil || hs.After(*page.LastOnline)) {
			t := *hs
			page.LastOnline = &t
		}
		label := c.Name
		if several {
			label += " · " + d.Account.DeviceName
		}
		tunnel := ""
		if iface, ok := byID[d.Account.InterfaceID]; ok && iface.Name != "" {
			tunnel = iface.Name
			label += " · " + iface.Name
		}
		// In a plan for several, a user is the place of their file's name
		// among the customer's, in the order the files were issued: the file
		// a customer had as a plan of one is user 1 whatever it was called.
		// Counted per file and not per entry, so a tunnel with spare hosts
		// does not number one user's entries as several users. A user's own
		// link is one user of the plan, numbered as the plan numbers them.
		user := 0
		switch {
		case only > 0:
			user = only
		case several:
			user = numbers[d.Account.ID]
		}
		dev := SubPageDevice{
			ID:        d.Account.ID,
			Name:      d.Account.DeviceName,
			Address:   d.Account.IP,
			Filename:  d.Profile.Filename,
			Config:    string(d.Profile.Body),
			Protocol:  string(byID[d.Account.InterfaceID].Protocol),
			Label:     label,
			Tunnel:    tunnel,
			User:      user,
			Username:  d.Account.Username,
			UsedBytes: d.Account.UpBytes + d.Account.DownBytes,
		}
		if f := byID[d.Account.InterfaceID]; f.Protocol == model.ProtocolWireGuard && f.Mode == model.ModeAmnezia {
			dev.AmneziaKey = wgconf.AmneziaVPNKey(string(d.Profile.Body))
		}
		if d.Host != nil {
			dev.HostID = d.Host.ID
			dev.HostName = d.Host.Name
			dev.HostDescription = d.Host.Description
		}
		if iface, ok := byID[d.Account.InterfaceID]; ok {
			acc := d.Account
			if d.Host != nil {
				// As the file was written: the host's address where it has one.
				if d.Host.Address != "" {
					iface.EndpointHost = d.Host.Address
				}
				iface.ListenPort = d.Host.EffectivePort(iface.ListenPort)
			}
			vals := guideValues(&acc, &iface, dev.Filename)
			dev.Guide = &vals
		}
		page.Devices = append(page.Devices, dev)
	}
	if only == 0 && subURL != "" && strings.HasSuffix(subURL, token) {
		if page.Users, err = s.pageUsers(ctx, c, strings.TrimSuffix(subURL, token)); err != nil {
			return nil, err
		}
	}
	return page, nil
}

// pageUsers is each user's own link for the plan's page, on the address the
// plan's own link was given: a plan for one has none to list.
func (s *Subscriptions) pageUsers(ctx context.Context, c *model.Client, base string) ([]SubPageUser, error) {
	names := deviceNames(sortedByID(c.Accounts))
	if len(names) < 2 {
		return nil, nil
	}
	tokens, err := s.ensureUserTokens(ctx, c.ID, c.Accounts)
	if err != nil {
		return nil, err
	}
	out := make([]SubPageUser, 0, len(names))
	for i, n := range names {
		tok := tokens[userKey(n)]
		out = append(out, SubPageUser{User: i + 1, Token: tok, Link: base + tok})
	}
	return out, nil
}

// DeviceConfig returns one device's configuration, for a customer downloading a
// single file from their own page.
//
// The device is looked up through the token's client rather than by id alone:
// an id is guessable and a token is not, so the ownership check is what stops
// one customer reading another's keys.
func (s *Subscriptions) DeviceConfig(
	ctx context.Context, token string, deviceID, hostID uint,
) (*backend.ClientProfile, error) {
	c, err := s.byToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if s.pausedBy(ctx, c) != "" {
		return nil, fmt.Errorf("%w: no such device on this subscription", ErrNotFound)
	}

	var ifaces []model.Interface
	if err := s.db.WithContext(ctx).Find(&ifaces).Error; err != nil {
		return nil, fmt.Errorf("service: read interfaces: %w", err)
	}
	byID, err := s.interfacesWithHosts(ctx, ifaces)
	if err != nil {
		return nil, err
	}

	rendered, err := s.renderDevices(ctx, c, byID)
	if err != nil {
		return nil, err
	}
	for i := range rendered {
		r := &rendered[i]
		if r.Account.ID != deviceID {
			continue
		}
		if hostID == 0 && r.Host == nil || r.Host != nil && r.Host.ID == hostID {
			p := r.Served()
			return &p, nil
		}
	}
	// A host that was asked for but is not on this device: the first
	// rendering is still the right file for the device.
	for i := range rendered {
		if rendered[i].Account.ID == deviceID {
			p := rendered[i].Served()
			return &p, nil
		}
	}
	return nil, fmt.Errorf("%w: no such device on this subscription", ErrNotFound)
}

// byToken finds the client a subscription token belongs to: all of the
// customer's files for their own link, one user's for a user's (resolve).
func (s *Subscriptions) byToken(ctx context.Context, token string) (*model.Client, error) {
	c, _, err := s.resolve(ctx, token)
	return c, err
}

// encodeBundle puts the configurations into the shape asked for.
// bundleParts is what goes into the file an app fetches.
//
// An L2TP sign-in is a page of text for a person, typed into the device's own
// settings. In the text an app imports it would be lines the app cannot read
// between the configurations it can, so it is left out there -- unless it is
// all the customer has, when the text is at least something a person can
// read. An archive holds each as a file of its own and carries them all.
func bundleParts(rendered []RenderedDevice, byID map[uint]model.Interface, format string) []backend.ClientProfile {
	if strings.EqualFold(format, "links") {
		return linkParts(rendered, byID)
	}
	all := make([]backend.ClientProfile, 0, len(rendered))
	importable := make([]backend.ClientProfile, 0, len(rendered))
	for _, d := range rendered {
		all = append(all, d.Served())
		if !byID[d.Account.InterfaceID].Protocol.ByAgent() {
			importable = append(importable, d.Profile)
		}
	}
	if strings.EqualFold(format, "zip") || len(importable) == 0 {
		return all
	}
	return importable
}

// ErrUnknownFormat is a format a subscription is not served in.
var ErrUnknownFormat = fmt.Errorf("%w: unknown format", ErrInvalid)

// ErrSeveralFiles is base64 asked of a customer with several files and none
// a proxy app reads: no one text holds them.
var ErrSeveralFiles = fmt.Errorf("%w: several files, none a link", ErrNotFound)

// ikev2Extras are the files an IKEv2 device's instructions name beside
// them: the tunnel's authority, once, and the device's certificate, which
// opens only with its password. A zip that named them and left them out
// was instructions for files the customer did not have.
func ikev2Extras(rendered []RenderedDevice, byID map[uint]model.Interface) []backend.ClientProfile {
	var out []backend.ClientProfile
	cas := map[uint]bool{}
	for _, d := range rendered {
		iface, ok := byID[d.Account.InterfaceID]
		if !ok || iface.Protocol != model.ProtocolIKEv2 {
			continue
		}
		if p := iface.IKEv2.V; p.CACert != "" && !cas[iface.ID] {
			cas[iface.ID] = true
			out = append(out, backend.ClientProfile{Filename: ikev2driver.CAFileName(&iface), Body: []byte(p.CACert)})
		}
		acc := d.Account
		if b, ok, err := ikev2driver.CertBundle(&acc, &iface); err == nil && ok {
			out = append(out, backend.ClientProfile{Filename: ikev2driver.CertFileName(&acc), Body: b})
		}
	}
	return out
}

// filesChanged is when a customer's files last changed: the newest of the
// customer's own row and their devices'. A zip is dated with it, so it says
// when the files were made, and is the same zip for the same files.
func filesChanged(c *model.Client) time.Time {
	t := c.UpdatedAt
	for _, a := range c.Accounts {
		if a.UpdatedAt.After(t) {
			t = a.UpdatedAt
		}
	}
	return t.UTC()
}

func encodeBundle(parts []backend.ClientProfile, format string, made time.Time) (body []byte, contentType string) {
	switch strings.ToLower(format) {
	case "zip":
		// One file per device. Concatenating them, which is what every other
		// format here does, produces something no WireGuard client can import:
		// a .conf holds exactly one [Interface], so a customer with a phone and
		// a laptop was being handed a file where the second device silently did
		// not exist. This is the only format that can carry more than one.
		//
		// The link's answer for a customer with several files (bundle); one
		// file is still that file, as an app fetching the link expects.
		return zipBundle(parts, made), "application/zip"
	case "links":
		// One link a line, as every proxy app reads them.
		lines := make([]string, 0, len(parts))
		for _, p := range parts {
			lines = append(lines, strings.TrimSpace(string(p.Body)))
		}
		return []byte(base64.StdEncoding.EncodeToString([]byte(strings.Join(lines, "\n")))), "text/plain; charset=utf-8"
	case "base64":
		// What most subscription clients expect. Standard encoding rather than
		// URL-safe: the body is not a URL, and clients decode it as standard.
		enc := base64.StdEncoding.EncodeToString(joinProfiles(parts))
		return []byte(enc), "text/plain; charset=utf-8"
	default:
		return joinProfiles(parts), "text/plain; charset=utf-8"
	}
}

func joinProfiles(parts []backend.ClientProfile) []byte {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(string(p.Body)))
	}
	return []byte(strings.Join(out, "\n\n"))
}

// zipBundle writes one entry per configuration.
//
// Names are made unique as they go: two devices on different interfaces can
// arrive with the same filename, and a zip with two identical names is one an
// unpacker will either refuse or silently reduce to one file -- losing exactly
// the configuration this format exists to deliver.
func zipBundle(parts []backend.ClientProfile, made time.Time) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	used := make(map[string]int, len(parts))
	// Dated, so an unpacker shows when the files were made rather than 1980.
	if made.Year() < 2000 {
		made = time.Now().UTC()
	}

	for i, p := range parts {
		// Only the last element, and only after slashes are normalised: a
		// filename is chosen by a driver, but an archive entry with a path in
		// it is how an unpacker gets talked into writing outside its directory.
		name := path.Base(filepath.ToSlash(strings.TrimSpace(p.Filename)))
		if name == "" || name == "." || name == "/" {
			name = fmt.Sprintf("device-%d.conf", i+1)
		}

		// Suffixed until it is free, rather than once: -2 can itself already be
		// taken by a device that happened to be named that way.
		base, ext := strings.TrimSuffix(name, path.Ext(name)), path.Ext(name)
		for n := 2; used[name] > 0; n++ {
			name = fmt.Sprintf("%s-%d%s", base, n, ext)
		}
		used[name]++

		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: made})
		if err != nil {
			continue
		}
		if !utf8.Valid(p.Body) {
			// A certificate bundle: bytes, written as they are.
			_, _ = w.Write(p.Body)
			continue
		}
		// A trailing newline: some editors and some clients will not read the
		// last line of a file that does not end in one.
		_, _ = w.Write(append(bytes.TrimSpace(p.Body), '\n'))
	}

	if err := zw.Close(); err != nil {
		return nil
	}
	return buf.Bytes()
}

func configExt(format string) string {
	switch strings.ToLower(format) {
	case "base64", "links":
		return ".txt"
	case "zip":
		return ".zip"
	default:
		return ".conf"
	}
}

// userInfo renders the header client apps read.
//
// The format is the one the subscription clients already understand:
// upload, download and total in bytes, and expire as a unix timestamp with 0
// meaning never. Getting this right is what makes a customer's own app show
// their remaining data, which is the single thing that stops them asking.
func userInfo(c *model.Client) string {
	var expire int64
	if c.ExpiresAt != nil {
		expire = c.ExpiresAt.Unix()
	}
	up, down := c.UpDown()
	return fmt.Sprintf("upload=%d; download=%d; total=%d; expire=%d",
		up, down, c.QuotaBytes, expire)
}

func newSubToken() (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("service: generate subscription token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func normalisePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return DefaultSubPath
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if !strings.HasSuffix(p, "/") {
		p += "/"
	}
	return p
}

func checkSubPath(p string) error {
	// The paths the panel already serves. A subscription mounted on one of them
	// would shadow it, and the symptom would be the whole panel breaking rather
	// than anything pointing at this field.
	for _, taken := range []string{"/", "/api/", "/assets/", "/login/"} {
		if p == taken {
			return invalidField("path", "%q is already used by the panel itself", p)
		}
	}
	if strings.HasPrefix(p, "/api/") {
		return invalidField("path", "the path cannot start with /api/, which the panel serves")
	}
	for _, r := range p {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			r == '/' || r == '-' || r == '_' {
			continue
		}
		return invalidField("path",
			"a path can only contain letters, digits, - and _ (found %q)", string(r))
	}
	// The slashes around it do not count: "/a/" is one letter of path.
	if len(strings.Trim(p, "/")) < 2 {
		return invalidField("path", "that path is too short to be worth having")
	}
	return nil
}

// deviceFilename is the name of one of a customer's files: theirs, and
// after it what tells this file apart from their others -- the tunnel when
// they are on several, the device when they have several, the host when
// the tunnel has several -- with the extension the driver chose.
//
// A WireGuard or AmneziaWG app makes the tunnel's name of the file's, and
// on Android and Windows takes only a-z, A-Z, 0-9 and _ = + . - in it, at
// most fifteen: a file named otherwise is refused on import. So a .conf
// keeps to that: a customer named in another script is named by the
// tunnel, and what does not fit is cut from the customer's name, never from
// what tells two files apart -- two files of one name are a tunnel that
// "already exists" in the app. Other files keep the customer's own script.
func deviceFilename(client, tunnel, base string, parts ...string) string {
	ext := ""
	if i := strings.LastIndex(base, "."); i > 0 {
		ext = base[i:]
	}
	var keep []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			keep = append(keep, p)
		}
	}
	if ext != ".conf" {
		name := endpoints.SafeFilename(client)
		for _, p := range keep {
			name += "-" + endpoints.SafeFilename(p)
		}
		return name + ext
	}
	who := confName(client)
	var tail []string
	for _, p := range keep {
		if n := confName(p); n != "" {
			tail = append(tail, n)
		}
	}
	suffix := strings.Join(tail, "-")
	if who == "" && suffix == "" {
		who = confName(tunnel)
	}
	if who == "" && suffix == "" {
		who = "vpn"
	}
	return fitConfName(who, suffix) + ext
}

// confNameMax is the longest tunnel name a WireGuard app takes.
const confNameMax = 15

// confName is s as a WireGuard app takes a tunnel's name: a space a dash,
// anything but a-z, A-Z, 0-9 and _ = + . - left out.
func confName(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '_', r == '=', r == '+', r == '.', r == '-':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-.")
}

// fitConfName joins who and suffix within confNameMax, cutting who first.
func fitConfName(who, suffix string) string {
	cut := func(s string, n int) string {
		if len(s) > n {
			s = s[:n]
		}
		return strings.Trim(s, "-.")
	}
	switch {
	case suffix == "":
		return cut(who, confNameMax)
	case who == "":
		return cut(suffix, confNameMax)
	}
	if room := confNameMax - len(suffix) - 1; room >= 3 {
		return cut(who, room) + "-" + suffix
	}
	return cut(suffix, confNameMax)
}

// fileParts is what tells one of a customer's files from their others:
// the tunnel when they are on several, the device when they have several,
// the host when the tunnel has several.
func fileParts(accounts []model.Account, acc model.Account, tunnel string, v endpoints.HostVariant) []string {
	tunnels := map[uint]bool{}
	for _, a := range accounts {
		tunnels[a.InterfaceID] = true
	}
	var parts []string
	if len(tunnels) > 1 {
		parts = append(parts, tunnel)
	}
	if len(deviceNames(accounts)) > 1 {
		parts = append(parts, acc.DeviceName)
	}
	if v.Host != nil {
		parts = append(parts, v.Host.Name)
	}
	return parts
}

// TokenExists reports whether a link's secret belongs to a customer or to
// one of their users, for the throttle on guessed links; it is one or two
// indexed lookups.
func (s *Subscriptions) TokenExists(ctx context.Context, token string) (bool, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return false, nil
	}
	var n int64
	if err := s.db.WithContext(ctx).Model(&model.Client{}).Where("sub_token = ?", token).Count(&n).Error; err != nil {
		return false, fmt.Errorf("service: read subscription: %w", err)
	}
	if n > 0 {
		return true, nil
	}
	taken, err := userTokenTaken(s.db.WithContext(ctx), token)
	if err != nil {
		return false, fmt.Errorf("service: read subscription: %w", err)
	}
	return taken, nil
}

// revision is a fingerprint of what the customer's page and files are made
// of: every file as it would be handed out right now, the plan's own
// figures, and the page's title and look. Any change on the panel that
// reaches the customer changes one of those; the open page notices on its
// next poll and reloads. Deliberately not a timestamp: the customer's row
// and their devices are written to every few seconds with usage and
// handshakes, and a page that reloaded on each of those would never hold
// still. Rendering a few files every three seconds is cheap.
func (s *Subscriptions) revision(ctx context.Context, c *model.Client) string {
	h := sha256.New()
	fmt.Fprintf(h, "c:%s:%s:%d:%d:%v:%d:%d|", c.Name, c.Status, c.QuotaBytes, c.DeviceLimit, c.ExpiresAt, c.DurationDays, c.DurationHours)
	if cfg, err := s.Settings(ctx); err == nil {
		fmt.Fprintf(h, "s:%s:%s:%s:%s:%d|", cfg.Title, cfg.Template, cfg.Announce, cfg.SupportURL, cfg.UpdateHours)
	}
	var ifaces []model.Interface
	if err := s.db.WithContext(ctx).Find(&ifaces).Error; err == nil {
		if byID, err := s.interfacesWithHosts(ctx, ifaces); err == nil {
			if rendered, err := s.renderDevicesFor(ctx, c, byID, "page"); err == nil {
				for _, d := range rendered {
					fmt.Fprintf(h, "d:%d:%s:%s|", d.Account.ID, d.Profile.Filename, d.Profile.Body)
				}
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}
