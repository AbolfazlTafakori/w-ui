package singboxgen

import (
	"encoding/json"
	"testing"

	"github.com/abolfazl/w-ui/internal/sbconf"
)

// hy2State builds a state with one Hysteria2 inbound carrying the given params
// JSON and two devices, as the panel would write.
func hy2State(inboundJSON string) *sbconf.State {
	return &sbconf.State{Interfaces: []sbconf.Iface{{
		ID: 7, Name: "hy0", Protocol: "hysteria2", Port: 8443,
		Inbound: json.RawMessage(inboundJSON),
		Accounts: []sbconf.Account{
			{ID: 1, Name: "acct-1", Secret: "pw1"},
			{ID: 2, Name: "acct-2", Secret: "pw2"},
		},
	}}}
}

// parse decodes the generated config and returns the tree and the first served
// inbound (there is no control inbound in sing-box; stats is a gRPC listener).
func parse(t *testing.T, body []byte) (cfg map[string]any, inbounds []any) {
	t.Helper()
	if err := json.Unmarshal(body, &cfg); err != nil {
		t.Fatalf("generated config is not JSON: %v", err)
	}
	inbounds, _ = cfg["inbounds"].([]any)
	return cfg, inbounds
}

func statsBlock(t *testing.T, cfg map[string]any) map[string]any {
	t.Helper()
	exp, _ := cfg["experimental"].(map[string]any)
	api, _ := exp["v2ray_api"].(map[string]any)
	st, _ := api["stats"].(map[string]any)
	if st == nil {
		t.Fatal("no experimental.v2ray_api.stats block")
	}
	return st
}

// The config always carries the V2Ray stats listener, enabled, or the agent's
// QueryStats has nothing to read usage from.
func TestConfigAlwaysHasStats(t *testing.T) {
	body, _, err := Config(hy2State(`{"tls":{"certMode":"inline","cert":"C","key":"K"}}`))
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := parse(t, body)
	exp, _ := cfg["experimental"].(map[string]any)
	api, _ := exp["v2ray_api"].(map[string]any)
	if api["listen"] != StatsAddr {
		t.Errorf("stats listen = %v, want %v", api["listen"], StatsAddr)
	}
	st := statsBlock(t, cfg)
	if st["enabled"] != true {
		t.Error("stats not enabled")
	}
}

// Every device is a named user on the inbound, and every name is listed in the
// stats policy so per-user counters are emitted.
func TestHysteria2UsersAndStatsNames(t *testing.T) {
	body, _, err := Config(hy2State(`{"tls":{"certMode":"inline","cert":"C","key":"K"}}`))
	if err != nil {
		t.Fatal(err)
	}
	cfg, inbounds := parse(t, body)
	if len(inbounds) != 1 {
		t.Fatalf("want one inbound, got %d", len(inbounds))
	}
	in, _ := inbounds[0].(map[string]any)
	if in["type"] != "hysteria2" || in["tag"] != "in-7" {
		t.Errorf("inbound type/tag wrong: %v / %v", in["type"], in["tag"])
	}
	if in["listen_port"].(float64) != 8443 {
		t.Errorf("listen_port = %v", in["listen_port"])
	}
	users, _ := in["users"].([]any)
	if len(users) != 2 {
		t.Fatalf("want two users, got %d", len(users))
	}
	u0, _ := users[0].(map[string]any)
	if u0["name"] != "acct-1" || u0["password"] != "pw1" {
		t.Errorf("first user wrong: %v", u0)
	}
	st := statsBlock(t, cfg)
	names, _ := st["users"].([]any)
	if len(names) != 2 {
		t.Errorf("stats users = %v, want 2", names)
	}
	ins, _ := st["inbounds"].([]any)
	if len(ins) != 1 || ins[0] != "in-7" {
		t.Errorf("stats inbounds = %v, want [in-7]", ins)
	}
}

// Bandwidth caps and obfuscation appear only when set.
func TestHysteria2OptionalFields(t *testing.T) {
	// Nothing optional set: no up/down, no obfs, no masquerade.
	body, _, err := Config(hy2State(`{"tls":{"certMode":"inline","cert":"C","key":"K"}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds := parse(t, body)
	in, _ := inbounds[0].(map[string]any)
	for _, k := range []string{"up_mbps", "down_mbps", "ignore_client_bandwidth", "obfs", "masquerade"} {
		if _, ok := in[k]; ok {
			t.Errorf("unset field %q was emitted", k)
		}
	}

	// Caps + salamander obfs + proxy masquerade all set.
	body, _, err = Config(hy2State(`{"tls":{"certMode":"inline","cert":"C","key":"K"},"upMbps":100,"downMbps":50,"obfs":{"type":"salamander","password":"obf"},"masquerade":{"type":"proxy","url":"https://example.org"}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds = parse(t, body)
	in, _ = inbounds[0].(map[string]any)
	if in["up_mbps"].(float64) != 100 || in["down_mbps"].(float64) != 50 {
		t.Errorf("bandwidth caps wrong: %v %v", in["up_mbps"], in["down_mbps"])
	}
	obfs, _ := in["obfs"].(map[string]any)
	if obfs["type"] != "salamander" || obfs["password"] != "obf" {
		t.Errorf("obfs wrong: %v", obfs)
	}
	masq, _ := in["masquerade"].(map[string]any)
	if masq["type"] != "proxy" || masq["url"] != "https://example.org" {
		t.Errorf("masquerade wrong: %v", masq)
	}
}

// The 1.14 additions: gecko obfs with packet-size shaping, a string masquerade
// with fixed headers, and the BBR profile.
func TestHysteria2GeckoHeadersBBR(t *testing.T) {
	body, _, err := Config(hy2State(`{"tls":{"certMode":"inline","cert":"C","key":"K"},"bbrProfile":"aggressive","obfs":{"type":"gecko","password":"g","minPacketSize":600,"maxPacketSize":1100},"masquerade":{"type":"string","status":404,"content":"no","headers":{"Server":"nginx"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds := parse(t, body)
	in, _ := inbounds[0].(map[string]any)
	if in["bbr_profile"] != "aggressive" {
		t.Errorf("bbr_profile = %v, want aggressive", in["bbr_profile"])
	}
	obfs, _ := in["obfs"].(map[string]any)
	if obfs["type"] != "gecko" || obfs["min_packet_size"].(float64) != 600 || obfs["max_packet_size"].(float64) != 1100 {
		t.Errorf("gecko obfs wrong: %v", obfs)
	}
	masq, _ := in["masquerade"].(map[string]any)
	hdrs, _ := masq["headers"].(map[string]any)
	if masq["type"] != "string" || hdrs["Server"] != "nginx" {
		t.Errorf("string masquerade headers wrong: %v", masq)
	}
}

// The inline/self TLS cert is emitted as a line array; the file mode as paths.
func TestHysteria2TLSModes(t *testing.T) {
	body, _, err := Config(hy2State(`{"tls":{"certMode":"inline","serverName":"a.example","alpn":["h3"],"minVersion":"1.3","cert":"-----BEGIN-----\nAAAA\n-----END-----","key":"-----BEGIN KEY-----\nBBBB\n-----END KEY-----"}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds := parse(t, body)
	in, _ := inbounds[0].(map[string]any)
	tls, _ := in["tls"].(map[string]any)
	if tls["enabled"] != true || tls["server_name"] != "a.example" || tls["min_version"] != "1.3" {
		t.Errorf("tls block wrong: %v", tls)
	}
	cert, _ := tls["certificate"].([]any)
	if len(cert) != 3 || cert[0] != "-----BEGIN-----" {
		t.Errorf("certificate lines wrong: %v", cert)
	}

	body, _, err = Config(hy2State(`{"tls":{"certMode":"file","certPath":"/c.pem","keyPath":"/k.pem"}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds = parse(t, body)
	in, _ = inbounds[0].(map[string]any)
	tls, _ = in["tls"].(map[string]any)
	if tls["certificate_path"] != "/c.pem" || tls["key_path"] != "/k.pem" {
		t.Errorf("file-mode tls wrong: %v", tls)
	}
}

// tuicState builds a state with one TUIC inbound carrying the given params JSON
// and two devices, each a UUID (Secret) and a derived password (Secret2).
func tuicState(inboundJSON string) *sbconf.State {
	return &sbconf.State{Interfaces: []sbconf.Iface{{
		ID: 7, Name: "t0", Protocol: "tuic", Port: 2443,
		Inbound: json.RawMessage(inboundJSON),
		Accounts: []sbconf.Account{
			{ID: 1, Name: "acct-1", Secret: "uuid-1", Secret2: "pass-1"},
			{ID: 2, Name: "acct-2", Secret: "uuid-2", Secret2: "pass-2"},
		},
	}}}
}

// Every TUIC device is a named user with a uuid and a password, and every name
// is listed in the stats policy so per-user counters are emitted.
func TestTUICUsersAndStatsNames(t *testing.T) {
	body, _, err := Config(tuicState(`{"tls":{"certMode":"inline","cert":"C","key":"K"}}`))
	if err != nil {
		t.Fatal(err)
	}
	cfg, inbounds := parse(t, body)
	if len(inbounds) != 1 {
		t.Fatalf("want one inbound, got %d", len(inbounds))
	}
	in, _ := inbounds[0].(map[string]any)
	if in["type"] != "tuic" || in["tag"] != "in-7" {
		t.Errorf("inbound type/tag wrong: %v / %v", in["type"], in["tag"])
	}
	if in["listen_port"].(float64) != 2443 {
		t.Errorf("listen_port = %v", in["listen_port"])
	}
	users, _ := in["users"].([]any)
	if len(users) != 2 {
		t.Fatalf("want two users, got %d", len(users))
	}
	u0, _ := users[0].(map[string]any)
	if u0["name"] != "acct-1" || u0["uuid"] != "uuid-1" || u0["password"] != "pass-1" {
		t.Errorf("first user wrong: %v", u0)
	}
	st := statsBlock(t, cfg)
	names, _ := st["users"].([]any)
	if len(names) != 2 {
		t.Errorf("stats users = %v, want 2", names)
	}
}

// A TUIC inbound must advertise an ALPN for its QUIC/TLS handshake: with none
// pinned the generator defaults to h3 (real TUIC clients offer h3 and abort if
// the server selects nothing), and an operator-pinned ALPN is kept as given.
func TestTUICDefaultsALPNToH3(t *testing.T) {
	body, _, err := Config(tuicState(`{"tls":{"certMode":"inline","cert":"C","key":"K"}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds := parse(t, body)
	in, _ := inbounds[0].(map[string]any)
	tls, _ := in["tls"].(map[string]any)
	alpn, _ := tls["alpn"].([]any)
	if len(alpn) != 1 || alpn[0] != "h3" {
		t.Errorf("default tuic alpn = %v, want [h3]", tls["alpn"])
	}

	body, _, err = Config(tuicState(`{"tls":{"certMode":"inline","cert":"C","key":"K","alpn":["h3","h2"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds = parse(t, body)
	in, _ = inbounds[0].(map[string]any)
	tls, _ = in["tls"].(map[string]any)
	alpn, _ = tls["alpn"].([]any)
	if len(alpn) != 2 || alpn[0] != "h3" || alpn[1] != "h2" {
		t.Errorf("operator alpn not kept: %v", tls["alpn"])
	}
}

// Congestion control, zero-RTT and heartbeat appear only when set; the client's
// udp relay mode is never emitted on the inbound.
func TestTUICOptionalFields(t *testing.T) {
	// Nothing optional set.
	body, _, err := Config(tuicState(`{"tls":{"certMode":"inline","cert":"C","key":"K"},"udpRelayMode":"quic"}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds := parse(t, body)
	in, _ := inbounds[0].(map[string]any)
	for _, k := range []string{"congestion_control", "zero_rtt_handshake", "heartbeat", "auth_timeout", "udp_relay_mode", "udpRelayMode"} {
		if _, ok := in[k]; ok {
			t.Errorf("field %q should not be emitted on the inbound", k)
		}
	}

	// Congestion control, zero-RTT, a heartbeat and an auth timeout all set.
	body, _, err = Config(tuicState(`{"tls":{"certMode":"inline","cert":"C","key":"K"},"congestionControl":"bbr","zeroRttHandshake":true,"heartbeatSeconds":12,"authTimeoutSeconds":5}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds = parse(t, body)
	in, _ = inbounds[0].(map[string]any)
	if in["congestion_control"] != "bbr" {
		t.Errorf("congestion_control = %v", in["congestion_control"])
	}
	if in["zero_rtt_handshake"] != true {
		t.Errorf("zero_rtt_handshake = %v", in["zero_rtt_handshake"])
	}
	if in["heartbeat"] != "12s" {
		t.Errorf("heartbeat = %v, want 12s", in["heartbeat"])
	}
	if in["auth_timeout"] != "5s" {
		t.Errorf("auth_timeout = %v, want 5s", in["auth_timeout"])
	}
}

// anytlsState builds a state with one AnyTLS inbound carrying the given params
// JSON and two devices, each a password (Secret).
func anytlsState(inboundJSON string) *sbconf.State {
	return &sbconf.State{Interfaces: []sbconf.Iface{{
		ID: 7, Name: "a0", Protocol: "anytls", Port: 8443,
		Inbound: json.RawMessage(inboundJSON),
		Accounts: []sbconf.Account{
			{ID: 1, Name: "acct-1", Secret: "pw1"},
			{ID: 2, Name: "acct-2", Secret: "pw2"},
		},
	}}}
}

// Every AnyTLS device is a named user with a password; the padding scheme is
// emitted only when the operator set one (empty leaves sing-box's default).
func TestAnyTLSUsersAndPadding(t *testing.T) {
	// No padding scheme set.
	body, _, err := Config(anytlsState(`{"tls":{"certMode":"inline","cert":"C","key":"K"}}`))
	if err != nil {
		t.Fatal(err)
	}
	cfg, inbounds := parse(t, body)
	in, _ := inbounds[0].(map[string]any)
	if in["type"] != "anytls" || in["tag"] != "in-7" {
		t.Errorf("inbound type/tag wrong: %v / %v", in["type"], in["tag"])
	}
	users, _ := in["users"].([]any)
	if len(users) != 2 {
		t.Fatalf("want two users, got %d", len(users))
	}
	u0, _ := users[0].(map[string]any)
	if u0["name"] != "acct-1" || u0["password"] != "pw1" {
		t.Errorf("first user wrong: %v", u0)
	}
	if _, ok := in["padding_scheme"]; ok {
		t.Error("padding_scheme should not be emitted when unset")
	}
	st := statsBlock(t, cfg)
	if names, _ := st["users"].([]any); len(names) != 2 {
		t.Errorf("stats users = %v, want 2", names)
	}

	// A padding scheme set is emitted as an array.
	body, _, err = Config(anytlsState(`{"tls":{"certMode":"inline","cert":"C","key":"K"},"paddingScheme":["stop=8","0=30-30"]}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds = parse(t, body)
	in, _ = inbounds[0].(map[string]any)
	pad, _ := in["padding_scheme"].([]any)
	if len(pad) != 2 || pad[0] != "stop=8" {
		t.Errorf("padding_scheme wrong: %v", pad)
	}
}

// shadowtlsState builds a state with one ShadowTLS inbound and two devices,
// each an inner Shadowsocks per-user key.
func shadowtlsState(inboundJSON string) *sbconf.State {
	return &sbconf.State{Interfaces: []sbconf.Iface{{
		ID: 7, Name: "s0", Protocol: "shadowtls", Port: 8443,
		Inbound: json.RawMessage(inboundJSON),
		Accounts: []sbconf.Account{
			{ID: 1, Name: "acct-1", Secret: "upsk1"},
			{ID: 2, Name: "acct-2", Secret: "upsk2"},
		},
	}}}
}

// ShadowTLS generates a cover inbound detouring to an inner Shadowsocks that
// carries the per-user keys and is the metered inbound.
func TestShadowTLSPairAndMetering(t *testing.T) {
	body, _, err := Config(shadowtlsState(`{"handshake":{"server":"www.apple.com","port":443},"coverPassword":"cover","method":"2022-blake3-aes-128-gcm","serverKey":"SRVKEY"}`))
	if err != nil {
		t.Fatal(err)
	}
	cfg, inbounds := parse(t, body)
	if len(inbounds) != 2 {
		t.Fatalf("want two inbounds (cover + inner ss), got %d", len(inbounds))
	}
	var outer, inner map[string]any
	for _, raw := range inbounds {
		in, _ := raw.(map[string]any)
		switch in["type"] {
		case "shadowtls":
			outer = in
		case "shadowsocks":
			inner = in
		}
	}
	if outer == nil || inner == nil {
		t.Fatalf("want a shadowtls and a shadowsocks inbound, got %v", inbounds)
	}
	// The cover layer listens, carries the shared password and detours to the
	// inner inbound; it presents the handshake site.
	if outer["tag"] != "in-7" || outer["listen_port"].(float64) != 8443 {
		t.Errorf("cover tag/port wrong: %v / %v", outer["tag"], outer["listen_port"])
	}
	if outer["version"].(float64) != 3 || outer["strict_mode"] != true {
		t.Errorf("cover v3/strict wrong: %v", outer)
	}
	// ShadowTLS v3 carries the cover credential in a users array, not a
	// v2-only password field.
	if _, ok := outer["password"]; ok {
		t.Error("v3 cover must not emit a top-level password (v2-only)")
	}
	coverUsers, _ := outer["users"].([]any)
	if len(coverUsers) != 1 {
		t.Fatalf("want one cover user, got %d", len(coverUsers))
	}
	if cu, _ := coverUsers[0].(map[string]any); cu["name"] != "in-7-cover" || cu["password"] != "cover" {
		t.Errorf("cover user wrong: %v", coverUsers[0])
	}
	if outer["detour"] != "in-7-ss" {
		t.Errorf("cover detour = %v, want in-7-ss", outer["detour"])
	}
	hs, _ := outer["handshake"].(map[string]any)
	if hs["server"] != "www.apple.com" || hs["server_port"].(float64) != 443 {
		t.Errorf("handshake wrong: %v", hs)
	}
	// Wildcard SNI is off unless the operator turns it on.
	if _, ok := outer["wildcard_sni"]; ok {
		t.Error("wildcard_sni should not be emitted when unset")
	}
	// The inner Shadowsocks carries the per-user keys and the server key, and
	// does not listen on a socket.
	if inner["tag"] != "in-7-ss" || inner["method"] != "2022-blake3-aes-128-gcm" || inner["password"] != "SRVKEY" {
		t.Errorf("inner ss wrong: %v", inner)
	}
	if _, ok := inner["listen_port"]; ok {
		t.Error("inner ss should not listen on a socket")
	}
	users, _ := inner["users"].([]any)
	if len(users) != 2 {
		t.Fatalf("want two inner users, got %d", len(users))
	}
	u0, _ := users[0].(map[string]any)
	if u0["name"] != "acct-1" || u0["password"] != "upsk1" {
		t.Errorf("first inner user wrong: %v", u0)
	}
	// Metering is on the inner Shadowsocks inbound, not the cover.
	st := statsBlock(t, cfg)
	ins, _ := st["inbounds"].([]any)
	if len(ins) != 1 || ins[0] != "in-7-ss" {
		t.Errorf("stats inbounds = %v, want [in-7-ss]", ins)
	}
	if names, _ := st["users"].([]any); len(names) != 2 {
		t.Errorf("stats users = %v, want 2", names)
	}
}

// A ShadowTLS cover with wildcard SNI set relays the client's own requested
// name; the mode rides onto the outer cover inbound.
func TestShadowTLSWildcardSNI(t *testing.T) {
	body, _, err := Config(shadowtlsState(`{"handshake":{"server":"www.apple.com","port":443},"coverPassword":"cover","method":"2022-blake3-aes-128-gcm","serverKey":"SRVKEY","wildcardSni":"authed"}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds := parse(t, body)
	var outer map[string]any
	for _, raw := range inbounds {
		if in, _ := raw.(map[string]any); in["type"] == "shadowtls" {
			outer = in
		}
	}
	if outer == nil {
		t.Fatalf("no shadowtls cover inbound in %v", inbounds)
	}
	if outer["wildcard_sni"] != "authed" {
		t.Errorf("wildcard_sni = %v, want authed", outer["wildcard_sni"])
	}
}

// Relaxing strict mode flips strict_mode off, and per-SNI handshakes ride the
// cover as a name->target map.
func TestShadowTLSRelaxedAndPerSNI(t *testing.T) {
	body, _, err := Config(shadowtlsState(`{"handshake":{"server":"www.apple.com","port":443},"coverPassword":"cover","method":"2022-blake3-aes-128-gcm","serverKey":"SRVKEY","relaxedMode":true,"handshakeForServerName":[{"serverName":"a.example","server":"b.example","port":8443}]}`))
	if err != nil {
		t.Fatal(err)
	}
	_, inbounds := parse(t, body)
	var outer map[string]any
	for _, raw := range inbounds {
		if in, _ := raw.(map[string]any); in["type"] == "shadowtls" {
			outer = in
		}
	}
	if outer == nil {
		t.Fatalf("no shadowtls cover inbound in %v", inbounds)
	}
	if outer["strict_mode"] != false {
		t.Errorf("strict_mode = %v, want false when relaxed", outer["strict_mode"])
	}
	m, _ := outer["handshake_for_server_name"].(map[string]any)
	h, _ := m["a.example"].(map[string]any)
	if h["server"] != "b.example" || h["server_port"].(float64) != 8443 {
		t.Errorf("per-SNI handshake wrong: %v", m)
	}
}

// An inbound of a protocol this sing-box build does not serve is skipped with a
// note, not emitted half-formed, and does not stop the rest.
func TestUnservedProtocolIsNoted(t *testing.T) {
	st := &sbconf.State{Interfaces: []sbconf.Iface{
		{ID: 1, Name: "m", Protocol: "masque", Port: 443, Inbound: json.RawMessage(`{}`)},
		{ID: 2, Name: "h", Protocol: "hysteria2", Port: 8443, Inbound: json.RawMessage(`{"tls":{"certMode":"inline","cert":"C","key":"K"}}`)},
	}}
	body, notes, err := Config(st)
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 {
		t.Fatalf("want one note, got %v", notes)
	}
	_, inbounds := parse(t, body)
	if len(inbounds) != 1 {
		t.Fatalf("want the served inbound only, got %d", len(inbounds))
	}
	in, _ := inbounds[0].(map[string]any)
	if in["tag"] != "in-2" {
		t.Errorf("served the wrong inbound: %v", in["tag"])
	}
}

// An empty state generates a valid config with an empty inbound list.
func TestEmptyState(t *testing.T) {
	body, notes, err := Config(&sbconf.State{})
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 0 {
		t.Errorf("unexpected notes: %v", notes)
	}
	cfg, inbounds := parse(t, body)
	if len(inbounds) != 0 {
		t.Errorf("want no inbounds, got %d", len(inbounds))
	}
	if _, ok := cfg["experimental"]; !ok {
		t.Error("empty state still needs the stats block")
	}
}
