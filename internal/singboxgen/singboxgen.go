// Package singboxgen turns the panel's state into a sing-box config.json.
//
// It is the agent's, not the panel's: it is free of the database model and of
// sing-box itself, and it adds no dependency beyond sbconf. The agent writes
// this config, runs sing-box against it, and reads per-user usage through
// sing-box's V2Ray stats gRPC -- so nothing here, and nothing in the one wui
// binary, links sing-box.
//
// Unlike the xray engine, which has a live user API, sing-box has no way to add
// or remove a user without rewriting the config and reloading. So the agent
// regenerates the whole config whenever the user set or any inbound changes,
// and this package always produces the complete config for a given state.
//
// The config always carries the V2Ray stats listener and names every inbound
// and user in its stats policy, because that is what the agent's QueryStats
// reads. Each inbound is built from the panel's protocol params, carried opaque
// through sbconf and parsed here into shapes that mirror the model's JSON.
package singboxgen

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/abolfazl/w-ui/internal/enginekit"
	"github.com/abolfazl/w-ui/internal/sbconf"
)

// StatsAddr is the loopback gRPC the V2Ray stats service listens on and the
// agent's QueryStats dials. A high, fixed port unlikely to clash with a served
// inbound.
const StatsAddr = "127.0.0.1:18639"

// directTag is the single outbound every inbound egresses through for now:
// plain direct. Routing and hops are a later addition, matched to the xray
// engine's.
const directTag = "direct"

// InboundTag is an inbound's sing-box tag, derived from its interface id so it
// is stable and unique across a regenerated config.
func InboundTag(ifaceID uint) string { return fmt.Sprintf("in-%d", ifaceID) }

// ssInboundTag is the inner Shadowsocks inbound paired with a ShadowTLS
// inbound: the one that actually carries and meters traffic.
func ssInboundTag(ifaceID uint) string { return fmt.Sprintf("in-%d-ss", ifaceID) }

// Config builds the whole sing-box config for a state. Inbounds the running
// sing-box cannot serve are skipped with a note in the returned slice, never
// emitted half-formed, so one bad inbound does not stop the rest.
func Config(st *sbconf.State) ([]byte, []string, error) {
	var inbounds []any
	var statsInbounds, statsUsers, notes []string

	// Sort interfaces by id so the generated config is deterministic.
	ifaces := append([]sbconf.Iface(nil), st.Interfaces...)
	sort.Slice(ifaces, func(i, j int) bool { return ifaces[i].ID < ifaces[j].ID })

	for _, iface := range ifaces {
		built, ins, users, note, err := inboundFor(iface)
		if err != nil {
			return nil, nil, fmt.Errorf("singboxgen: interface %q (%s): %w", iface.Name, iface.Protocol, err)
		}
		if note != "" {
			notes = append(notes, note)
			continue
		}
		inbounds = append(inbounds, built...)
		statsInbounds = append(statsInbounds, ins...)
		statsUsers = append(statsUsers, users...)
	}

	cfg := map[string]any{
		"log":      map[string]any{"level": "warn", "timestamp": true},
		"inbounds": inbounds,
		"outbounds": []any{
			// Marked as a customer's, so the kernel keeps it off this server
			// itself and to what the panel blocks (package enginekit).
			map[string]any{"type": "direct", "tag": directTag, "routing_mark": enginekit.MarkSingbox},
		},
		"route": map[string]any{
			"rules": []any{
				map[string]any{"ip_cidr": enginekit.SelfRanges, "action": "reject"},
				map[string]any{"domain": []string{"localhost"}, "action": "reject"},
			},
			"final": directTag,
		},
		"experimental": map[string]any{
			"v2ray_api": map[string]any{
				"listen": StatsAddr,
				"stats": map[string]any{
					"enabled":   true,
					"inbounds":  dedupe(statsInbounds),
					"outbounds": []string{directTag},
					"users":     dedupe(statsUsers),
				},
			},
		},
	}
	if inbounds == nil {
		cfg["inbounds"] = []any{}
	}

	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("singboxgen: encode config: %w", err)
	}
	return raw, notes, nil
}

// inboundFor builds the sing-box inbound(s) for one interface, the stats
// inbound tags and user names they contribute, and a note if the protocol is
// one this generator does not serve. A protocol it serves returns no note.
func inboundFor(iface sbconf.Iface) (built []any, statsInbounds, statsUsers []string, note string, err error) {
	switch iface.Protocol {
	case "hysteria2":
		return hysteria2Inbound(iface)
	case "tuic":
		return tuicInbound(iface)
	case "anytls":
		return anytlsInbound(iface)
	case "shadowtls":
		return shadowtlsInbound(iface)
	default:
		return nil, nil, nil, fmt.Sprintf("the %q inbound %q is not served by this sing-box build", iface.Protocol, iface.Name), nil
	}
}

// --- Hysteria2 ---------------------------------------------------------------

// hy2Params mirrors model.Hysteria2Params' JSON shape.
type hy2Params struct {
	TLS        sbTLS   `json:"tls"`
	Obfs       hy2Obfs `json:"obfs"`
	Masquerade hy2Masq `json:"masquerade"`
	UpMbps     int     `json:"upMbps"`
	DownMbps   int     `json:"downMbps"`
	IgnoreCB   bool    `json:"ignoreClientBandwidth"`
	BBRProfile string  `json:"bbrProfile"`
}

type hy2Obfs struct {
	Type          string `json:"type"`
	Password      string `json:"password"`
	MinPacketSize int    `json:"minPacketSize"`
	MaxPacketSize int    `json:"maxPacketSize"`
}

type hy2Masq struct {
	Type      string            `json:"type"`
	URL       string            `json:"url"`
	Directory string            `json:"directory"`
	Status    int               `json:"status"`
	Content   string            `json:"content"`
	Headers   map[string]string `json:"headers"`
}

// sbTLS mirrors model.SingboxTLS' JSON shape.
type sbTLS struct {
	ServerName   string   `json:"serverName"`
	ALPN         []string `json:"alpn"`
	MinVersion   string   `json:"minVersion"`
	MaxVersion   string   `json:"maxVersion"`
	CipherSuites []string `json:"cipherSuites"`
	CertMode     string   `json:"certMode"`
	CertPath     string   `json:"certPath"`
	KeyPath      string   `json:"keyPath"`
	Cert         string   `json:"cert"`
	Key          string   `json:"key"`
}

func hysteria2Inbound(iface sbconf.Iface) ([]any, []string, []string, string, error) {
	var p hy2Params
	if err := json.Unmarshal(iface.Inbound, &p); err != nil {
		return nil, nil, nil, "", fmt.Errorf("decode hysteria2 params: %w", err)
	}
	tag := InboundTag(iface.ID)

	users := make([]any, 0, len(iface.Accounts))
	var userNames []string
	for _, a := range iface.Accounts {
		users = append(users, map[string]any{"name": a.Name, "password": a.Secret})
		userNames = append(userNames, a.Name)
	}

	in := map[string]any{
		"type":        "hysteria2",
		"tag":         tag,
		"listen":      "::",
		"listen_port": iface.Port,
		"users":       users,
		"tls":         tlsBlock(p.TLS),
	}
	if p.UpMbps > 0 {
		in["up_mbps"] = p.UpMbps
	}
	if p.DownMbps > 0 {
		in["down_mbps"] = p.DownMbps
	}
	if p.IgnoreCB {
		in["ignore_client_bandwidth"] = true
	}
	if p.BBRProfile != "" {
		in["bbr_profile"] = p.BBRProfile
	}
	if p.Obfs.Type != "" {
		obfs := map[string]any{"type": p.Obfs.Type, "password": p.Obfs.Password}
		if p.Obfs.MinPacketSize > 0 {
			obfs["min_packet_size"] = p.Obfs.MinPacketSize
		}
		if p.Obfs.MaxPacketSize > 0 {
			obfs["max_packet_size"] = p.Obfs.MaxPacketSize
		}
		in["obfs"] = obfs
	}
	if m := masqBlock(p.Masquerade); m != nil {
		in["masquerade"] = m
	}
	return []any{in}, []string{tag}, userNames, "", nil
}

// masqBlock renders Hysteria2's masquerade, or nil when none is set.
func masqBlock(m hy2Masq) any {
	switch m.Type {
	case "proxy":
		return map[string]any{"type": "proxy", "url": m.URL, "rewrite_host": true}
	case "file":
		return map[string]any{"type": "file", "directory": m.Directory}
	case "string":
		b := map[string]any{"type": "string"}
		if m.Status > 0 {
			b["status_code"] = m.Status
		}
		if len(m.Headers) > 0 {
			b["headers"] = m.Headers
		}
		if m.Content != "" {
			b["content"] = m.Content
		}
		return b
	}
	return nil
}

// --- TUIC --------------------------------------------------------------------

// tuicParams mirrors model.TUICParams' JSON shape.
type tuicParams struct {
	TLS                sbTLS  `json:"tls"`
	CongestionControl  string `json:"congestionControl"`
	UDPRelayMode       string `json:"udpRelayMode"`
	ZeroRTTHandshake   bool   `json:"zeroRttHandshake"`
	HeartbeatSeconds   int    `json:"heartbeatSeconds"`
	AuthTimeoutSeconds int    `json:"authTimeoutSeconds"`
}

func tuicInbound(iface sbconf.Iface) ([]any, []string, []string, string, error) {
	var p tuicParams
	if err := json.Unmarshal(iface.Inbound, &p); err != nil {
		return nil, nil, nil, "", fmt.Errorf("decode tuic params: %w", err)
	}
	tag := InboundTag(iface.ID)

	// TUIC runs over QUIC, whose TLS must agree an ALPN: real TUIC clients offer
	// "h3" and abort the handshake if the server selects none, so when the
	// operator pinned no ALPN we default to h3. sing-box's TUIC inbound does not
	// inject this itself.
	if len(p.TLS.ALPN) == 0 {
		p.TLS.ALPN = []string{"h3"}
	}

	// A TUIC user is a UUID and a password both: the account's Secret is the
	// UUID, Secret2 the derived password. The udp relay mode is the client's,
	// so it is not emitted here -- only carried in the share link.
	users := make([]any, 0, len(iface.Accounts))
	var userNames []string
	for _, a := range iface.Accounts {
		users = append(users, map[string]any{"name": a.Name, "uuid": a.Secret, "password": a.Secret2})
		userNames = append(userNames, a.Name)
	}

	in := map[string]any{
		"type":        "tuic",
		"tag":         tag,
		"listen":      "::",
		"listen_port": iface.Port,
		"users":       users,
		"tls":         tlsBlock(p.TLS),
	}
	if p.CongestionControl != "" {
		in["congestion_control"] = p.CongestionControl
	}
	if p.ZeroRTTHandshake {
		in["zero_rtt_handshake"] = true
	}
	if p.HeartbeatSeconds > 0 {
		in["heartbeat"] = fmt.Sprintf("%ds", p.HeartbeatSeconds)
	}
	if p.AuthTimeoutSeconds > 0 {
		in["auth_timeout"] = fmt.Sprintf("%ds", p.AuthTimeoutSeconds)
	}
	return []any{in}, []string{tag}, userNames, "", nil
}

// --- AnyTLS ------------------------------------------------------------------

// anytlsParams mirrors model.AnyTLSParams' JSON shape.
type anytlsParams struct {
	TLS           sbTLS    `json:"tls"`
	PaddingScheme []string `json:"paddingScheme"`
}

func anytlsInbound(iface sbconf.Iface) ([]any, []string, []string, string, error) {
	var p anytlsParams
	if err := json.Unmarshal(iface.Inbound, &p); err != nil {
		return nil, nil, nil, "", fmt.Errorf("decode anytls params: %w", err)
	}
	tag := InboundTag(iface.ID)

	users := make([]any, 0, len(iface.Accounts))
	var userNames []string
	for _, a := range iface.Accounts {
		users = append(users, map[string]any{"name": a.Name, "password": a.Secret})
		userNames = append(userNames, a.Name)
	}

	in := map[string]any{
		"type":        "anytls",
		"tag":         tag,
		"listen":      "::",
		"listen_port": iface.Port,
		"users":       users,
		"tls":         tlsBlock(p.TLS),
	}
	// Empty leaves sing-box's built-in default padding scheme, which both ends
	// agree on, so nothing is emitted unless the operator set one.
	if len(p.PaddingScheme) > 0 {
		in["padding_scheme"] = p.PaddingScheme
	}
	return []any{in}, []string{tag}, userNames, "", nil
}

// --- ShadowTLS ---------------------------------------------------------------

// shadowtlsParams mirrors model.ShadowTLSParams' JSON shape.
type shadowtlsParams struct {
	Handshake struct {
		Server string `json:"server"`
		Port   int    `json:"port"`
	} `json:"handshake"`
	CoverPassword          string `json:"coverPassword"`
	Method                 string `json:"method"`
	ServerKey              string `json:"serverKey"`
	WildcardSNI            string `json:"wildcardSni"`
	RelaxedMode            bool   `json:"relaxedMode"`
	HandshakeForServerName []struct {
		ServerName string `json:"serverName"`
		Server     string `json:"server"`
		Port       int    `json:"port"`
	} `json:"handshakeForServerName"`
}

// shadowtlsInbound builds the paired ShadowTLS + inner Shadowsocks inbounds. The
// ShadowTLS cover layer carries one shared password and relays a real site's TLS
// handshake; the inner Shadowsocks, reached by detour, holds the per-user keys
// and is where the traffic flows and is metered, so it is the stats inbound.
func shadowtlsInbound(iface sbconf.Iface) ([]any, []string, []string, string, error) {
	var p shadowtlsParams
	if err := json.Unmarshal(iface.Inbound, &p); err != nil {
		return nil, nil, nil, "", fmt.Errorf("decode shadowtls params: %w", err)
	}
	outerTag := InboundTag(iface.ID)
	innerTag := ssInboundTag(iface.ID)

	users := make([]any, 0, len(iface.Accounts))
	var userNames []string
	for _, a := range iface.Accounts {
		users = append(users, map[string]any{"name": a.Name, "password": a.Secret})
		userNames = append(userNames, a.Name)
	}

	outer := map[string]any{
		"type":        "shadowtls",
		"tag":         outerTag,
		"listen":      "::",
		"listen_port": iface.Port,
		"version":     3,
		// ShadowTLS v3 carries its cover credential in a users array; the single
		// "password" field is v2-only and a v3 inbound that uses it fails the
		// config load. One shared cover user is enough -- the per-user keys live
		// on the inner Shadowsocks, which is what meters.
		"users":       []any{map[string]any{"name": outerTag + "-cover", "password": p.CoverPassword}},
		"strict_mode": !p.RelaxedMode,
		"handshake": map[string]any{
			"server":      p.Handshake.Server,
			"server_port": p.Handshake.Port,
		},
		"detour": innerTag,
	}
	// A wildcard-SNI cover relays a client's own requested name to the real
	// site; without it the cover only ever presents its one handshake target.
	if p.WildcardSNI != "" && p.WildcardSNI != "off" {
		outer["wildcard_sni"] = p.WildcardSNI
	}
	// Per-SNI handshakes route specific requested names to their own cover site,
	// keyed by the name the client asks for.
	if len(p.HandshakeForServerName) > 0 {
		m := map[string]any{}
		for _, h := range p.HandshakeForServerName {
			if h.ServerName == "" {
				continue
			}
			m[h.ServerName] = map[string]any{"server": h.Server, "server_port": h.Port}
		}
		if len(m) > 0 {
			outer["handshake_for_server_name"] = m
		}
	}
	// The inner Shadowsocks does not listen on a socket: it receives the
	// decrypted stream from the ShadowTLS layer through the detour.
	inner := map[string]any{
		"type":     "shadowsocks",
		"tag":      innerTag,
		"method":   p.Method,
		"password": p.ServerKey,
		"users":    users,
	}
	return []any{outer, inner}, []string{innerTag}, userNames, "", nil
}

// --- shared TLS --------------------------------------------------------------

// tlsBlock renders a sing-box server InboundTLS block. The certificate is
// always present by the time the agent generates: the panel drew a self-signed
// pair on create for the self mode, so this reads Cert/Key or the file paths.
func tlsBlock(t sbTLS) map[string]any {
	b := map[string]any{"enabled": true}
	if t.ServerName != "" {
		b["server_name"] = t.ServerName
	}
	if len(t.ALPN) > 0 {
		b["alpn"] = t.ALPN
	}
	if t.MinVersion != "" {
		b["min_version"] = t.MinVersion
	}
	if t.MaxVersion != "" {
		b["max_version"] = t.MaxVersion
	}
	if len(t.CipherSuites) > 0 {
		b["cipher_suites"] = t.CipherSuites
	}
	switch t.CertMode {
	case "file":
		b["certificate_path"] = t.CertPath
		b["key_path"] = t.KeyPath
	default: // self or inline: PEM carried in the inbound
		if t.Cert != "" {
			b["certificate"] = pemLines(t.Cert)
		}
		if t.Key != "" {
			b["key"] = pemLines(t.Key)
		}
	}
	return b
}

// pemLines splits a PEM blob into the array of lines sing-box expects.
func pemLines(pem string) []string {
	lines := strings.Split(strings.TrimRight(pem, "\n"), "\n")
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, strings.TrimRight(l, "\r"))
	}
	return out
}

// dedupe sorts and removes duplicates; an empty input returns an empty,
// non-nil slice so the stats policy always carries the (possibly empty) arrays.
func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
