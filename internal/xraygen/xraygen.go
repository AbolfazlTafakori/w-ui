// Package xraygen turns the panel's state into an xray config.json.
//
// It is the agent's, not the panel's: it is free of the database model and of
// xray-core, and it adds no dependency. The agent writes this config, runs
// xray against it, and from then on adds and removes users and reads usage
// through xray's own `xray api` subcommands -- so nothing here, and nothing in
// the one wui binary, links xray-core or gRPC.
//
// The config always carries an api inbound (a dokodemo-door on the loopback)
// and the stats policy, because that is what `xray api inbounduser` and
// `xray api statsquery` talk to. The served inbounds are built from the panel's
// XrayParams, carried opaque through xrayconf and parsed here; one such inbound
// per native interface, all in the one process.
package xraygen

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/abolfazl/w-ui/internal/enginekit"
	"github.com/abolfazl/w-ui/internal/xrayconf"
)

// APITag and apiListen are the loopback control inbound xray's own CLI talks
// to. StatsService reads per-user bytes; HandlerService adds and removes users
// with no restart.
const (
	APITag    = "api"
	apiListen = "127.0.0.1"
)

// inbound mirrors model.XrayParams' JSON shape, so this package need not import
// the model (and its gorm) to read what the panel wrote.
type inbound struct {
	Variant      string        `json:"variant"`
	Transport    string        `json:"transport"`
	Security     string        `json:"security"`
	Flow         string        `json:"flow"`
	Listen       string        `json:"listen"`
	FallbackDest string        `json:"fallbackDest"`
	Path         string        `json:"path"`
	Host         string        `json:"host"`
	ServiceName  string        `json:"serviceName"`
	HeaderType   string        `json:"headerType"`
	Seed         string        `json:"seed"`
	XHTTPMode    string        `json:"xhttpMode"`
	Method       string        `json:"method"`
	SSPassword   string        `json:"ssPassword"`
	SSNetwork    string        `json:"ssNetwork"`
	IVCheck      bool          `json:"ivCheck"`
	Sniffing     bool          `json:"sniffing"`
	SniffingOpts inboundSniff  `json:"sniffingOpts"`
	Fallbacks    []inboundFB   `json:"fallbacks"`
	TLS          inboundTLS    `json:"tls"`
	Reality      inboundReal   `json:"reality"`
	VlessEnc     inboundVEnc   `json:"vlessEnc"`
	Stream       inboundStream `json:"stream"`
	Routing      inboundRoute  `json:"routing"`
	Geo          inboundGeo    `json:"geo"`
	Raw          inboundRaw    `json:"raw"`
	Allocate     inboundAlloc  `json:"allocate"`
}

// inboundAlloc mirrors model.XrayAllocate: the inbound's port-allocation policy.
// A zero value writes no allocate block, so the inbound stays on its one port.
type inboundAlloc struct {
	Strategy    string `json:"strategy"`
	Refresh     int    `json:"refresh"`
	Concurrency int    `json:"concurrency"`
}

// inboundRaw mirrors model.XrayRaw: the operator's per-section JSON overrides,
// deep-merged onto the generated inbound. Each section is empty or a JSON
// object; empty merges nothing.
type inboundRaw struct {
	Settings json.RawMessage `json:"settings"`
	Stream   json.RawMessage `json:"stream"`
	Sniffing json.RawMessage `json:"sniffing"`
}

// inboundFB mirrors model.XrayFallback.
type inboundFB struct {
	Name string `json:"name"`
	ALPN string `json:"alpn"`
	Path string `json:"path"`
	Dest string `json:"dest"`
	Xver int    `json:"xver"`
}

// inboundSniff mirrors model.XraySniffing.
type inboundSniff struct {
	Enabled         bool     `json:"enabled"`
	DestOverride    []string `json:"destOverride"`
	MetadataOnly    bool     `json:"metadataOnly"`
	RouteOnly       bool     `json:"routeOnly"`
	DomainsExcluded []string `json:"domainsExcluded"`
	IPsExcluded     []string `json:"ipsExcluded"`
}

// inboundStream mirrors model.XrayStream: the extra transport tuning a native
// inbound may carry. Every field is emitted only when set, so a zero stream
// leaves the generated config as it was.
type inboundStream struct {
	ProxyProtocol bool              `json:"proxyProtocol"`
	TCPHeaderHTTP bool              `json:"tcpHeaderHttp"`
	HTTPHost      []string          `json:"httpHost"`
	HTTPPath      []string          `json:"httpPath"`
	WSHeaders     map[string]string `json:"wsHeaders"`
	Heartbeat     int               `json:"heartbeat"`
	GRPCMultiMode bool              `json:"grpcMultiMode"`
	GRPCAuthority string            `json:"grpcAuthority"`
	KCPMTU        int               `json:"kcpMtu"`
	KCPTTI        int               `json:"kcpTti"`
	KCPUp         int               `json:"kcpUp"`
	KCPDown       int               `json:"kcpDown"`
	KCPCongestion bool              `json:"kcpCongestion"`
	XHTTPExtra    json.RawMessage   `json:"xhttpExtra"`
	Sockopt       inboundSockopt    `json:"sockopt"`
}

type inboundSockopt struct {
	AcceptProxyProtocol  bool   `json:"acceptProxyProtocol"`
	TCPFastOpen          bool   `json:"tcpFastOpen"`
	Mark                 int    `json:"mark"`
	TProxy               string `json:"tproxy"`
	TCPMptcp             bool   `json:"tcpMptcp"`
	DomainStrategy       string `json:"domainStrategy"`
	DialerProxy          string `json:"dialerProxy"`
	TCPKeepAliveIdle     int    `json:"tcpKeepAliveIdle"`
	TCPKeepAliveInterval int    `json:"tcpKeepAliveInterval"`
	TCPUserTimeout       int    `json:"tcpUserTimeout"`
	TCPCongestion        string `json:"tcpcongestion"`
	V6Only               bool   `json:"v6only"`
	Interface            string `json:"interface"`
	TCPMaxSeg            int    `json:"tcpMaxSeg"`
}

// inboundGeo mirrors model.XrayGeo's JSON shape.
type inboundGeo struct {
	Mode   string `json:"mode"`
	Source string `json:"source"`
}

// inboundRoute mirrors model.XrayRouting's JSON shape, so this package reads the
// operator's traffic policy without importing the model.
type inboundRoute struct {
	DomainStrategy string          `json:"domainStrategy"`
	Outbounds      []routeOutbound `json:"outbounds"`
	Rules          []routeRule     `json:"rules"`
	DNS            routeDNS        `json:"dns"`
}

type routeOutbound struct {
	Tag      string          `json:"tag"`
	Protocol string          `json:"protocol"`
	Settings json.RawMessage `json:"settings"`
	Stream   json.RawMessage `json:"streamSettings"`
}

type routeRule struct {
	OutboundTag string   `json:"outboundTag"`
	Domain      []string `json:"domain"`
	IP          []string `json:"ip"`
	Source      []string `json:"source"`
	Port        string   `json:"port"`
	SourcePort  string   `json:"sourcePort"`
	Network     string   `json:"network"`
	Protocol    []string `json:"protocol"`
	User        []string `json:"user"`
	InboundTag  []string `json:"inboundTag"`
}

type routeDNS struct {
	Servers       []string          `json:"servers"`
	Hosts         map[string]string `json:"hosts"`
	QueryStrategy string            `json:"queryStrategy"`
}

type inboundVEnc struct {
	On         bool   `json:"on"`
	PrivateKey string `json:"privateKey"`
	PublicKey  string `json:"publicKey"`
}

// vlessEncServer and vlessEncClient wrap an x25519 key in xray's hybrid
// post-quantum VLESS Encryption cipher: the server reads the private key as its
// decryption, the client the public key as its encryption.
const (
	vlessEncServer = "mlkem768x25519plus.native.600s."
	vlessEncClient = "mlkem768x25519plus.native.0rtt."
)

type inboundTLS struct {
	ServerName       string     `json:"serverName"`
	Cert             string     `json:"cert"`
	Key              string     `json:"key"`
	CertFile         string     `json:"certFile"`
	KeyFile          string     `json:"keyFile"`
	ALPN             []string   `json:"alpn"`
	MinVersion       string     `json:"minVersion"`
	MaxVersion       string     `json:"maxVersion"`
	CipherSuites     string     `json:"cipherSuites"`
	RejectUnknownSNI bool       `json:"rejectUnknownSni"`
	OCSPStapling     int        `json:"ocspStapling"`
	BuildChain       bool       `json:"buildChain"`
	ECH              inboundECH `json:"ech"`
}

type inboundECH struct {
	On         bool   `json:"on"`
	PublicName string `json:"publicName"`
	ConfigList string `json:"configList"`
	ServerKeys string `json:"serverKeys"`
}

type inboundReal struct {
	Dest         string   `json:"dest"`
	ServerNames  []string `json:"serverNames"`
	PrivateKey   string   `json:"privateKey"`
	ShortIDs     []string `json:"shortIds"`
	Show         bool     `json:"show"`
	Xver         int      `json:"xver"`
	MinClientVer string   `json:"minClientVer"`
	MaxClientVer string   `json:"maxClientVer"`
	MaxTimeDiff  int      `json:"maxTimeDiff"`
	MLDSA65Seed  string   `json:"mldsa65Seed"`
}

// Config builds the xray config.json for every native inbound and its devices.
// apiPort is where the control inbound listens on the loopback, chosen by the
// agent so it does not collide.
//
// One xray process serves all the inbounds, each under its own tag
// ("inbound-<id>"), so a device change on one is an api call on that tag and
// never a restart of the rest. A state with no interface still yields a valid
// config -- just the control inbound.
//
// VLESS is served now; the other variants return an error until their phase,
// rather than a config xray would reject in a way that names nothing.
func Config(state *xrayconf.State, apiPort int) ([]byte, error) {
	if state == nil {
		return nil, fmt.Errorf("xraygen: no state")
	}

	inbounds := []any{
		map[string]any{
			"tag":      APITag,
			"listen":   apiListen,
			"port":     apiPort,
			"protocol": "dokodemo-door",
			"settings": map[string]any{"address": apiListen},
		},
	}
	ins := make([]inbound, len(state.Interfaces))
	for i, iface := range state.Interfaces {
		in, err := parseIface(iface)
		if err != nil {
			return nil, err
		}
		served, err := servedFor(iface, in)
		if err != nil {
			return nil, err
		}
		ins[i] = in
		inbounds = append(inbounds, served)
	}

	cfg := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"api": map[string]any{
			"tag":      APITag,
			"services": []string{"HandlerService", "StatsService"},
		},
		"stats": map[string]any{},
		"policy": map[string]any{
			"levels": map[string]any{
				// statsUserOnline tracks each device's online source addresses,
				// which the agent reads to feed the panel's sharing detector.
				"0": map[string]any{"statsUserUplink": true, "statsUserDownlink": true, "statsUserOnline": true},
			},
			"system": map[string]any{
				"statsInboundUplink":   true,
				"statsInboundDownlink": true,
			},
		},
		"inbounds": inbounds,
		"outbounds": []any{
			map[string]any{"protocol": "freedom", "tag": "direct", "streamSettings": markedSockets()},
		},
		// Without this, the dokodemo-door api inbound forwards its traffic to
		// the default outbound instead of the api service, and `xray api` can
		// never reach it: the rule routes the api inbound to the api tag.
		"routing": map[string]any{
			"rules": []any{map[string]any{
				"type": "field", "inboundTag": []string{APITag}, "outboundTag": APITag,
			}},
		},
	}
	applyRouting(cfg, state.Interfaces, ins)
	return json.Marshal(cfg)
}

// servedFor builds one interface's served inbound as xray should load it: the
// generated inbound, its sniffing policy, and the operator's raw overrides.
func servedFor(iface xrayconf.Iface, in inbound) (map[string]any, error) {
	served, err := servedInbound(iface, in)
	if err != nil {
		return nil, err
	}
	// Read the real destination for routing; off, the inbound forwards
	// everything blind, which is what a plain VPN inbound wants. A new inbound
	// carries the full policy in SniffingOpts; an older one only the bare bool,
	// which keeps generating exactly as before.
	if in.SniffingOpts.Enabled {
		served["sniffing"] = sniffingBlock(in.SniffingOpts)
	} else if in.Sniffing {
		served["sniffing"] = map[string]any{
			"enabled":      true,
			"destOverride": []string{"http", "tls", "quic"},
		}
	}
	// The operator's raw escape hatch, deep-merged onto the generated sections
	// last, so a surfaced option it overlaps is overridden deliberately. An empty
	// section merges nothing, leaving the generated inbound untouched.
	if err := mergeRaw(served, "settings", in.Raw.Settings); err != nil {
		return nil, err
	}
	if err := mergeRaw(served, "streamSettings", in.Raw.Stream); err != nil {
		return nil, err
	}
	if err := mergeRaw(served, "sniffing", in.Raw.Sniffing); err != nil {
		return nil, err
	}
	return served, nil
}

// markedSockets is the stream of an outbound that connects to where a customer
// asked: marked as theirs, so the kernel keeps it off this server itself.
func markedSockets() map[string]any {
	return map[string]any{"sockopt": map[string]any{"mark": enginekit.MarkXray}}
}

// privateRanges is geoip:private written out. It is the one list every server
// has a rule on -- private ranges are blocked unless the operator says otherwise
// -- and naming it needed geoip.dat, which nothing installs: an inbound made
// with the form's own defaults was refused on a new server.
var privateRanges = []string{
	"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12",
	"192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "192.168.0.0/16", "198.18.0.0/15",
	"198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/3",
	"::/127", "fc00::/7", "fe80::/10", "ff00::/8",
}

const geoPrivate = "geoip:private"

// written is a list of addresses with geoip:private written out.
func written(in []string) []string {
	if !slices.Contains(in, geoPrivate) {
		return in
	}
	var out []string
	for _, v := range in {
		if v == geoPrivate {
			out = append(out, privateRanges...)
			continue
		}
		out = append(out, v)
	}
	return out
}

// applyRouting folds every inbound's traffic policy into the base config. ins[i]
// is the parsed inbound of ifaces[i]. With no policy there is one "direct"
// outbound, the api rule and those that keep customers off this server itself.
//
//   - Each operator outbound is appended after "direct"; a tag already taken by
//     an earlier inbound is skipped, since xray refuses two outbounds of one
//     tag.
//   - Each rule is appended AFTER the api rule, never before, so the control
//     inbound is always reachable. The api rule keeps first-match priority.
//   - With several inbounds a rule that names no inbound of its own is pinned
//     to the inbound that carries it, so one inbound's policy never leaks onto
//     another's traffic. A lone inbound keeps its rules exactly as written.
//   - domainStrategy and the dns block are global in xray: the first inbound
//     that sets one wins, and later ones are ignored.
func applyRouting(cfg map[string]any, ifaces []xrayconf.Iface, ins []inbound) {
	outbounds := append(cfg["outbounds"].([]any), map[string]any{"protocol": "blackhole", "tag": "block"})
	routing := cfg["routing"].(map[string]any)
	// The server itself first, ahead of what anybody writes.
	rules := append(routing["rules"].([]any),
		map[string]any{"type": "field", "ip": enginekit.SelfRanges, "outboundTag": "block"},
		map[string]any{"type": "field", "domain": []string{"full:localhost"}, "outboundTag": "block"})
	taken := map[string]bool{}
	scoped := len(ifaces) > 1

	for i, in := range ins {
		r := in.Routing
		for _, o := range r.Outbounds {
			if taken[o.Tag] {
				continue
			}
			taken[o.Tag] = true
			ob := map[string]any{"protocol": o.Protocol, "tag": o.Tag}
			if len(o.Settings) > 0 {
				ob["settings"] = json.RawMessage(o.Settings)
			}
			if len(o.Stream) > 0 {
				ob["streamSettings"] = json.RawMessage(o.Stream)
			} else if o.Protocol == "freedom" {
				ob["streamSettings"] = markedSockets()
			}
			outbounds = append(outbounds, ob)
		}

		for _, rule := range r.Rules {
			if scoped && len(rule.InboundTag) == 0 {
				rule.InboundTag = []string{inboundTag(ifaces[i].ID)}
			}
			rules = append(rules, fieldRule(rule))
		}

		if _, set := routing["domainStrategy"]; !set && r.DomainStrategy != "" {
			routing["domainStrategy"] = r.DomainStrategy
		}
		if _, set := cfg["dns"]; !set {
			if dns := dnsBlock(r.DNS); dns != nil {
				cfg["dns"] = dns
			}
		}
	}

	cfg["outbounds"] = outbounds
	routing["rules"] = rules
}

// inboundTag is the tag a served inbound carries, which routing rules and
// `xray api` address it by.
func inboundTag(id uint) string {
	return fmt.Sprintf("inbound-%d", id)
}

// fieldRule turns one operator rule into an xray field routing rule, carrying
// only the selectors that are set so a rule says no more than it means.
func fieldRule(r routeRule) map[string]any {
	rule := map[string]any{"type": "field", "outboundTag": r.OutboundTag}
	if len(r.Domain) > 0 {
		rule["domain"] = r.Domain
	}
	if len(r.IP) > 0 {
		rule["ip"] = written(r.IP)
	}
	if len(r.Source) > 0 {
		rule["source"] = written(r.Source)
	}
	if r.Port != "" {
		rule["port"] = r.Port
	}
	if r.SourcePort != "" {
		rule["sourcePort"] = r.SourcePort
	}
	if r.Network != "" {
		rule["network"] = r.Network
	}
	if len(r.Protocol) > 0 {
		rule["protocol"] = r.Protocol
	}
	if len(r.User) > 0 {
		rule["user"] = r.User
	}
	if len(r.InboundTag) > 0 {
		rule["inboundTag"] = r.InboundTag
	}
	return rule
}

// dnsBlock builds the dns object, or nil when nothing is set so no empty dns
// block is written.
func dnsBlock(d routeDNS) map[string]any {
	if len(d.Servers) == 0 && len(d.Hosts) == 0 && d.QueryStrategy == "" {
		return nil
	}
	dns := map[string]any{}
	if len(d.Servers) > 0 {
		servers := make([]any, len(d.Servers))
		for i, s := range d.Servers {
			servers[i] = s
		}
		dns["servers"] = servers
	}
	if len(d.Hosts) > 0 {
		dns["hosts"] = d.Hosts
	}
	if d.QueryStrategy != "" {
		dns["queryStrategy"] = d.QueryStrategy
	}
	return dns
}

// parseIface reads the panel's XrayParams out of one interface, or an empty
// inbound when it carries none.
func parseIface(iface xrayconf.Iface) (inbound, error) {
	var in inbound
	if len(iface.Inbound) > 0 {
		if err := json.Unmarshal(iface.Inbound, &in); err != nil {
			return in, fmt.Errorf("xraygen: inbound is not readable: %w", err)
		}
	}
	return in, nil
}

// NeedsGeo reports whether any inbound's routing references a geoip.dat or
// geosite.dat entry, so the agent fetches or checks for those files only when a
// rule actually needs them. An inbound that cannot be read needs nothing.
func NeedsGeo(state *xrayconf.State) bool {
	if state == nil {
		return false
	}
	for _, iface := range state.Interfaces {
		in, err := parseIface(iface)
		if err != nil {
			continue
		}
		for _, r := range in.Routing.Rules {
			for _, d := range r.Domain {
				if strings.HasPrefix(d, "geosite:") {
					return true
				}
			}
			for _, lists := range [][]string{r.IP, r.Source} {
				for _, v := range lists {
					if strings.HasPrefix(v, "geoip:") && v != geoPrivate {
						return true
					}
				}
			}
		}
	}
	return false
}

// GeoPolicy is how the engine's geo-data is provided: the mode ("auto" or
// "manual"/empty) and the auto source, if the operator set one. The agent
// prepares the files once for the whole xray process, so the inbounds cannot
// each have their own: the first one that sets a mode wins.
func GeoPolicy(state *xrayconf.State) (mode, source string) {
	if state == nil {
		return "", ""
	}
	for _, iface := range state.Interfaces {
		in, err := parseIface(iface)
		if err != nil {
			continue
		}
		if in.Geo.Mode != "" {
			return in.Geo.Mode, in.Geo.Source
		}
	}
	return "", ""
}

// AddUserDoc is the document `xray api adu` reads a user out of: the served
// inbound, with its listener and settings, carrying the one device to add in
// its clients. adu builds the whole inbound detour from it, so it needs the
// real shape -- which is exactly servedInbound's -- not a bare user list.
// iface is the inbound being added to, carrying just the one account.
func AddUserDoc(iface xrayconf.Iface) ([]byte, error) {
	in, err := parseIface(iface)
	if err != nil {
		return nil, err
	}
	served, err := servedInbound(iface, in)
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"inbounds": []any{served}})
}

// servedInbound builds the served inbound: its protocol, its clients and the
// stream it rides.
func servedInbound(iface xrayconf.Iface, in inbound) (map[string]any, error) {
	stream, err := streamSettings(in)
	if err != nil {
		return nil, err
	}

	var settings map[string]any
	switch in.Variant {
	case "vless":
		clients := make([]any, 0, len(iface.Accounts))
		for _, a := range iface.Accounts {
			c := map[string]any{"id": a.Secret, "email": a.Email}
			if a.Flow != "" {
				c["flow"] = a.Flow
			}
			clients = append(clients, c)
		}
		decryption := "none"
		if in.VlessEnc.On && in.VlessEnc.PrivateKey != "" {
			decryption = vlessEncServer + in.VlessEnc.PrivateKey
		}
		settings = map[string]any{"clients": clients, "decryption": decryption}
		addFallbacks(settings, in)
	case "vmess":
		clients := make([]any, 0, len(iface.Accounts))
		for _, a := range iface.Accounts {
			clients = append(clients, map[string]any{"id": a.Secret, "email": a.Email})
		}
		settings = map[string]any{"clients": clients}
	case "trojan":
		clients := make([]any, 0, len(iface.Accounts))
		for _, a := range iface.Accounts {
			clients = append(clients, map[string]any{"password": a.Secret, "email": a.Email})
		}
		settings = map[string]any{"clients": clients}
		addFallbacks(settings, in)
	case "shadowsocks":
		// SS 2022 multi-user: the inbound-wide server key at the top, each
		// device's own key in its client. tcp and udp both by default, as SS
		// carries UDP, unless the operator pins the network.
		clients := make([]any, 0, len(iface.Accounts))
		for _, a := range iface.Accounts {
			clients = append(clients, map[string]any{"password": a.Secret, "email": a.Email})
		}
		network := "tcp,udp"
		if in.SSNetwork != "" {
			network = in.SSNetwork
		}
		settings = map[string]any{
			"method":   in.Method,
			"password": in.SSPassword,
			"network":  network,
			"clients":  clients,
		}
		if in.IVCheck {
			settings["ivCheck"] = true
		}
	default:
		return nil, fmt.Errorf("xraygen: variant %q is not served yet", in.Variant)
	}

	listen := "0.0.0.0"
	if in.Listen != "" {
		listen = in.Listen
	}
	served := map[string]any{
		"tag":            inboundTag(iface.ID),
		"listen":         listen,
		"port":           iface.Port,
		"protocol":       string(in.Variant),
		"settings":       settings,
		"streamSettings": stream,
	}
	if alloc := allocateBlock(in.Allocate); alloc != nil {
		served["allocate"] = alloc
	}
	return served, nil
}

// allocateBlock turns the port-allocation policy into xray's inbound "allocate"
// object, or nil when the strategy is unset so the inbound keeps its one fixed
// port and no block is written. "random" carries its span controls; "always"
// (the explicit single port) carries only the strategy.
func allocateBlock(a inboundAlloc) map[string]any {
	if a.Strategy == "" {
		return nil
	}
	block := map[string]any{"strategy": a.Strategy}
	if a.Strategy == "random" {
		if a.Refresh > 0 {
			block["refresh"] = a.Refresh
		}
		if a.Concurrency > 0 {
			block["concurrency"] = a.Concurrency
		}
	}
	return block
}

// streamSettings is the network and security layer the inbound rides.
func streamSettings(in inbound) (map[string]any, error) {
	s := map[string]any{"network": in.Transport}
	if err := addTransportSettings(s, in); err != nil {
		return nil, err
	}
	if err := addSecuritySettings(s, in); err != nil {
		return nil, err
	}
	if so := sockoptBlock(in.Stream.Sockopt); so != nil {
		s["sockopt"] = so
	}
	return s, nil
}

// addTransportSettings writes the per-transport block (wsSettings, grpcSettings
// and the rest) onto s for in.Transport, or returns an error for a transport
// this generator does not serve.
func addTransportSettings(s map[string]any, in inbound) error {
	st := in.Stream

	switch in.Transport {
	case "tcp":
		if tcp := tcpSettings(st); tcp != nil {
			s["tcpSettings"] = tcp
		}
	case "ws":
		ws := map[string]any{}
		if in.Path != "" {
			ws["path"] = in.Path
		}
		if in.Host != "" {
			ws["host"] = in.Host
		}
		if len(st.WSHeaders) > 0 {
			ws["headers"] = st.WSHeaders
		}
		if st.Heartbeat > 0 {
			ws["heartbeatPeriod"] = st.Heartbeat
		}
		if st.ProxyProtocol {
			ws["acceptProxyProtocol"] = true
		}
		s["wsSettings"] = ws
	case "httpupgrade":
		hu := map[string]any{}
		if in.Path != "" {
			hu["path"] = in.Path
		}
		if in.Host != "" {
			hu["host"] = in.Host
		}
		if len(st.WSHeaders) > 0 {
			hu["headers"] = st.WSHeaders
		}
		if st.ProxyProtocol {
			hu["acceptProxyProtocol"] = true
		}
		s["httpupgradeSettings"] = hu
	case "xhttp":
		xh := map[string]any{}
		if in.Path != "" {
			xh["path"] = in.Path
		}
		if in.Host != "" {
			xh["host"] = in.Host
		}
		if in.XHTTPMode != "" {
			xh["mode"] = in.XHTTPMode
		}
		if len(st.XHTTPExtra) > 0 {
			xh["extra"] = json.RawMessage(st.XHTTPExtra)
		}
		s["xhttpSettings"] = xh
	case "grpc":
		grpc := map[string]any{"serviceName": in.ServiceName}
		if st.GRPCMultiMode {
			grpc["multiMode"] = true
		}
		if st.GRPCAuthority != "" {
			grpc["authority"] = st.GRPCAuthority
		}
		s["grpcSettings"] = grpc
	case "kcp":
		// The camouflage and the seed are masks over the packets since xray 26.
		// It refuses them in kcpSettings, even a header of "none", and with
		// them the whole configuration.
		s["finalmask"] = map[string]any{"udp": kcpMasks(in.HeaderType, in.Seed)}
		kcp := map[string]any{}
		if st.KCPMTU > 0 {
			kcp["mtu"] = st.KCPMTU
		}
		if st.KCPTTI > 0 {
			kcp["tti"] = st.KCPTTI
		}
		if st.KCPUp > 0 {
			kcp["uplinkCapacity"] = st.KCPUp
		}
		if st.KCPDown > 0 {
			kcp["downlinkCapacity"] = st.KCPDown
		}
		if st.KCPCongestion {
			kcp["congestion"] = true
		}
		s["kcpSettings"] = kcp
	default:
		return fmt.Errorf("xraygen: transport %q is not served yet", in.Transport)
	}
	return nil
}

// kcpMasks is an mKCP inbound's camouflage header and seed as xray's masks, the
// outermost first. Together they put on the wire what kcpSettings did, so the
// customers' links -- headerType and seed -- stay as they were. Without a seed
// mKCP had its own light scrambling, which is a mask of its own now and has to
// be asked for.
func kcpMasks(header, seed string) []any {
	var out []any
	if header != "" && header != "none" {
		if header == "wechat-video" {
			header = "wechat"
		}
		out = append(out, map[string]any{"type": "header-" + header})
	}
	if seed != "" {
		return append(out, map[string]any{"type": "mkcp-aes128gcm", "settings": map[string]any{"password": seed}})
	}
	return append(out, map[string]any{"type": "mkcp-original"})
}

// Listens is where an inbound listens, as its settings say: the address, empty
// for every one, and the networks it takes its port on.
func Listens(raw json.RawMessage) (listen string, networks []string) {
	var in inbound
	if err := json.Unmarshal(raw, &in); err != nil {
		return "", nil
	}
	switch {
	case in.Variant == "shadowsocks":
		if in.SSNetwork == "tcp" || in.SSNetwork == "udp" {
			return in.Listen, []string{in.SSNetwork}
		}
		return in.Listen, []string{"tcp", "udp"}
	case in.Transport == "kcp":
		return in.Listen, []string{"udp"}
	case in.Transport == "xhttp" && in.Security == "tls" && len(in.TLS.ALPN) == 1 && in.TLS.ALPN[0] == "h3":
		return in.Listen, []string{"udp"}
	}
	return in.Listen, []string{"tcp"}
}

// addSecuritySettings writes the security block -- "security" plus tlsSettings
// or realitySettings -- onto s for in.Security, or returns an error for a
// security this generator does not serve.
func addSecuritySettings(s map[string]any, in inbound) error {
	switch in.Security {
	case "none", "":
		s["security"] = "none"
	case "tls":
		s["security"] = "tls"
		tls := map[string]any{}
		if in.TLS.ServerName != "" {
			tls["serverName"] = in.TLS.ServerName
		}
		if len(in.TLS.ALPN) > 0 {
			tls["alpn"] = in.TLS.ALPN
		}
		var cert map[string]any
		if in.TLS.Cert != "" && in.TLS.Key != "" {
			cert = map[string]any{
				"certificate": pemLines(in.TLS.Cert),
				"key":         pemLines(in.TLS.Key),
			}
		} else if in.TLS.CertFile != "" && in.TLS.KeyFile != "" {
			cert = map[string]any{
				"certificateFile": in.TLS.CertFile,
				"keyFile":         in.TLS.KeyFile,
			}
		}
		if cert != nil {
			if in.TLS.OCSPStapling > 0 {
				cert["ocspStapling"] = in.TLS.OCSPStapling
			}
			if in.TLS.BuildChain {
				cert["buildChain"] = true
			}
			tls["certificates"] = []any{cert}
		}
		if in.TLS.MinVersion != "" {
			tls["minVersion"] = in.TLS.MinVersion
		}
		if in.TLS.MaxVersion != "" {
			tls["maxVersion"] = in.TLS.MaxVersion
		}
		if in.TLS.CipherSuites != "" {
			tls["cipherSuites"] = in.TLS.CipherSuites
		}
		if in.TLS.RejectUnknownSNI {
			tls["rejectUnknownSni"] = true
		}
		if in.TLS.ECH.On && in.TLS.ECH.ServerKeys != "" {
			tls["echServerKeys"] = in.TLS.ECH.ServerKeys
		}
		s["tlsSettings"] = tls
	case "reality":
		s["security"] = "reality"
		shortIDs := in.Reality.ShortIDs
		if len(shortIDs) == 0 {
			shortIDs = []string{""}
		}
		reality := map[string]any{
			"show":        in.Reality.Show,
			"dest":        in.Reality.Dest,
			"serverNames": in.Reality.ServerNames,
			"privateKey":  in.Reality.PrivateKey,
			"shortIds":    shortIDs,
		}
		if in.Reality.Xver > 0 {
			reality["xver"] = in.Reality.Xver
		}
		if in.Reality.MinClientVer != "" {
			reality["minClientVer"] = in.Reality.MinClientVer
		}
		if in.Reality.MaxClientVer != "" {
			reality["maxClientVer"] = in.Reality.MaxClientVer
		}
		if in.Reality.MaxTimeDiff > 0 {
			reality["maxTimeDiff"] = in.Reality.MaxTimeDiff
		}
		if in.Reality.MLDSA65Seed != "" {
			// The server's post-quantum signing seed; xray grows the ML-DSA-65
			// key from it. Emitted only when the operator turned PQ on, so a
			// pre-PQ inbound's config is byte-identical.
			reality["mldsa65Seed"] = in.Reality.MLDSA65Seed
		}
		s["realitySettings"] = reality
	default:
		return fmt.Errorf("xraygen: security %q is not served yet", in.Security)
	}
	return nil
}

// tcpSettings builds the raw-tcp streamSettings.tcpSettings, or nil when the
// inbound asks for neither the PROXY protocol nor an HTTP masquerade -- so a
// plain tcp inbound writes no tcpSettings at all, exactly as before.
func tcpSettings(st inboundStream) map[string]any {
	if !st.ProxyProtocol && !st.TCPHeaderHTTP {
		return nil
	}
	tcp := map[string]any{}
	if st.ProxyProtocol {
		tcp["acceptProxyProtocol"] = true
	}
	if st.TCPHeaderHTTP {
		header := map[string]any{"type": "http"}
		req := map[string]any{}
		if len(st.HTTPPath) > 0 {
			req["path"] = st.HTTPPath
		}
		if len(st.HTTPHost) > 0 {
			req["headers"] = map[string]any{"Host": st.HTTPHost}
		}
		if len(req) > 0 {
			header["request"] = req
		}
		tcp["header"] = header
	}
	return tcp
}

// sockoptBlock builds streamSettings.sockopt, or nil when every option is at its
// zero so no sockopt block is written and an inbound that set none is unchanged.
func sockoptBlock(so inboundSockopt) map[string]any {
	m := map[string]any{}
	if so.AcceptProxyProtocol {
		m["acceptProxyProtocol"] = true
	}
	if so.TCPFastOpen {
		m["tcpFastOpen"] = true
	}
	if so.Mark != 0 {
		m["mark"] = so.Mark
	}
	if so.TProxy != "" {
		m["tproxy"] = so.TProxy
	}
	if so.TCPMptcp {
		m["tcpMptcp"] = true
	}
	if so.DomainStrategy != "" {
		m["domainStrategy"] = so.DomainStrategy
	}
	if so.DialerProxy != "" {
		m["dialerProxy"] = so.DialerProxy
	}
	if so.TCPKeepAliveIdle != 0 {
		m["tcpKeepAliveIdle"] = so.TCPKeepAliveIdle
	}
	if so.TCPKeepAliveInterval != 0 {
		m["tcpKeepAliveInterval"] = so.TCPKeepAliveInterval
	}
	if so.TCPUserTimeout != 0 {
		m["tcpUserTimeout"] = so.TCPUserTimeout
	}
	if so.TCPCongestion != "" {
		m["tcpcongestion"] = so.TCPCongestion
	}
	if so.V6Only {
		m["V6Only"] = true
	}
	if so.Interface != "" {
		m["interface"] = so.Interface
	}
	if so.TCPMaxSeg != 0 {
		m["tcpMaxSeg"] = so.TCPMaxSeg
	}
	if len(m) == 0 {
		return nil
	}
	return m
}

// addFallbacks adds the inbound's fallbacks, where a connection that is not one
// of the inbound's own is handed on so the port can be shared with a real site.
// The ordered Fallbacks list wins; an inbound made before it keeps its single
// FallbackDest, generating exactly as before.
func addFallbacks(settings map[string]any, in inbound) {
	if len(in.Fallbacks) > 0 {
		out := make([]any, 0, len(in.Fallbacks))
		for _, f := range in.Fallbacks {
			fb := map[string]any{"dest": fallbackDest(f.Dest), "xver": f.Xver}
			if f.Name != "" {
				fb["name"] = f.Name
			}
			if f.ALPN != "" {
				fb["alpn"] = f.ALPN
			}
			if f.Path != "" {
				fb["path"] = f.Path
			}
			out = append(out, fb)
		}
		settings["fallbacks"] = out
		return
	}
	dest := strings.TrimSpace(in.FallbackDest)
	if dest == "" {
		return
	}
	settings["fallbacks"] = []any{map[string]any{"dest": fallbackDest(dest), "xver": 0}}
}

// fallbackDest reads a fallback target: a bare number is a port, anything else
// an address or a unix socket path.
func fallbackDest(dest string) any {
	dest = strings.TrimSpace(dest)
	if n, err := strconv.Atoi(dest); err == nil {
		return n
	}
	return dest
}

// sniffingBlock builds the sniffing object from the full policy. An empty
// destOverride inspects the same protocols the bare toggle always did.
func sniffingBlock(sn inboundSniff) map[string]any {
	dest := sn.DestOverride
	if len(dest) == 0 {
		dest = []string{"http", "tls", "quic"}
	}
	b := map[string]any{"enabled": true, "destOverride": dest}
	if sn.MetadataOnly {
		b["metadataOnly"] = true
	}
	if sn.RouteOnly {
		b["routeOnly"] = true
	}
	if len(sn.DomainsExcluded) > 0 {
		b["domainsExcluded"] = sn.DomainsExcluded
	}
	if len(sn.IPsExcluded) > 0 {
		b["ipsExcluded"] = sn.IPsExcluded
	}
	return b
}

// mergeRaw deep-merges an operator's raw JSON object onto one section of the
// served inbound. Empty raw is a no-op. If the section does not exist yet, the
// raw object becomes it; otherwise the two are merged key by key, with raw
// winning on a conflict. The raw bytes are already validated as a JSON object.
func mergeRaw(served map[string]any, key string, raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	var overlay map[string]any
	if err := json.Unmarshal(raw, &overlay); err != nil {
		return fmt.Errorf("xraygen: raw %s is not an object: %w", key, err)
	}
	base, ok := served[key].(map[string]any)
	if !ok {
		served[key] = overlay
		return nil
	}
	served[key] = deepMerge(base, overlay)
	return nil
}

// deepMerge returns base with overlay laid over it: a value present in both and
// an object in both is merged recursively; otherwise overlay's value replaces
// base's. Neither input is mutated.
func deepMerge(base, overlay map[string]any) map[string]any {
	out := make(map[string]any, len(base)+len(overlay))
	for k, v := range base {
		out[k] = v
	}
	for k, ov := range overlay {
		if bv, ok := out[k]; ok {
			if bm, ok1 := bv.(map[string]any); ok1 {
				if om, ok2 := ov.(map[string]any); ok2 {
					out[k] = deepMerge(bm, om)
					continue
				}
			}
		}
		out[k] = ov
	}
	return out
}

// pemLines splits a PEM block into the line array xray's inline certificate
// field expects.
func pemLines(pem string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(pem, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}
