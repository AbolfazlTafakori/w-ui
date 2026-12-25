package xraygen

import (
	"encoding/json"
	"fmt"
	"github.com/abolfazl/w-ui/internal/enginekit"
	"strings"
	"testing"

	"github.com/abolfazl/w-ui/internal/xrayconf"
)

// stateWith builds a state whose inbound is the given JSON and with two
// devices on it, as the panel would write.
func stateWith(inboundJSON string) *xrayconf.State {
	return &xrayconf.State{Interfaces: []xrayconf.Iface{{
		ID: 7, Name: "xr0", Port: 443,
		Inbound: json.RawMessage(inboundJSON),
		Accounts: []xrayconf.Account{
			{ID: 1, Secret: "uuid-1", Email: "acct-1@wui", Flow: "xtls-rprx-vision"},
			{ID: 2, Secret: "uuid-2", Email: "acct-2@wui", Flow: "xtls-rprx-vision"},
		},
	}}}
}

// parse decodes the generated config and returns it as a tree, with the served
// (non-api) inbound found for the caller.
func parse(t *testing.T, body []byte) (cfg map[string]any, served map[string]any) {
	t.Helper()
	if err := json.Unmarshal(body, &cfg); err != nil {
		t.Fatalf("generated config is not JSON: %v", err)
	}
	ins, _ := cfg["inbounds"].([]any)
	for _, raw := range ins {
		in, _ := raw.(map[string]any)
		if in["tag"] != APITag {
			served = in
		}
	}
	if served == nil {
		t.Fatal("no served inbound in the config")
	}
	return cfg, served
}

// The config always carries the api control inbound and the stats policy, or
// `xray api` has nothing to talk to and usage cannot be read.
func TestConfigAlwaysHasApiAndStats(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := parse(t, body)
	if _, ok := cfg["stats"]; !ok {
		t.Error("no stats block")
	}
	api, _ := cfg["api"].(map[string]any)
	svcs, _ := api["services"].([]any)
	if len(svcs) != 2 {
		t.Errorf("api services: %v", svcs)
	}
	// The api inbound listens on the loopback at the chosen port.
	ins, _ := cfg["inbounds"].([]any)
	var found bool
	for _, raw := range ins {
		in, _ := raw.(map[string]any)
		if in["tag"] == APITag {
			found = true
			if in["listen"] != apiListen || in["port"].(float64) != 10085 {
				t.Errorf("api inbound wrong: %v", in)
			}
		}
	}
	if !found {
		t.Error("no api inbound")
	}
}

// The served inbound is VLESS with the devices as clients, each with its id,
// email and flow.
func TestVlessClientsCarryIdentityEmailAndFlow(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","flow":"xtls-rprx-vision","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	if served["protocol"] != "vless" || served["port"].(float64) != 443 {
		t.Fatalf("served inbound wrong: %v", served)
	}
	settings, _ := served["settings"].(map[string]any)
	if settings["decryption"] != "none" {
		t.Error("vless decryption must be none")
	}
	clients, _ := settings["clients"].([]any)
	if len(clients) != 2 {
		t.Fatalf("clients: %v", clients)
	}
	c0, _ := clients[0].(map[string]any)
	if c0["id"] != "uuid-1" || c0["email"] != "acct-1@wui" || c0["flow"] != "xtls-rprx-vision" {
		t.Fatalf("client 0 wrong: %v", c0)
	}
}

func TestRealityStreamSettings(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"www.cloudflare.com:443","serverNames":["www.cloudflare.com"],"privateKey":"priv","shortIds":["0123abcd"]}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	stream, _ := served["streamSettings"].(map[string]any)
	if stream["network"] != "tcp" || stream["security"] != "reality" {
		t.Fatalf("stream: %v", stream)
	}
	r, _ := stream["realitySettings"].(map[string]any)
	if r["dest"] != "www.cloudflare.com:443" || r["privateKey"] != "priv" {
		t.Fatalf("reality: %v", r)
	}
	// The private key stays server-side; the public key never appears in the
	// server config.
	if _, leaked := r["publicKey"]; leaked {
		t.Error("the reality public key must not be in the server config")
	}
}

// An empty short-id list becomes the single empty id xray needs, not an empty
// array it rejects.
func TestRealityDefaultsAShortId(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	stream, _ := served["streamSettings"].(map[string]any)
	r, _ := stream["realitySettings"].(map[string]any)
	ids, _ := r["shortIds"].([]any)
	if len(ids) != 1 || ids[0] != "" {
		t.Fatalf("shortIds: %v", ids)
	}
}

func TestWebSocketAndGrpcTransports(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"ws","security":"tls","path":"/p","host":"h.example.com","tls":{"serverName":"h.example.com","cert":"-----BEGIN CERTIFICATE-----\nAAA\n-----END CERTIFICATE-----","key":"-----BEGIN PRIVATE KEY-----\nBBB\n-----END PRIVATE KEY-----"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	stream, _ := served["streamSettings"].(map[string]any)
	if stream["network"] != "ws" || stream["security"] != "tls" {
		t.Fatalf("stream: %v", stream)
	}
	ws, _ := stream["wsSettings"].(map[string]any)
	if ws["path"] != "/p" || ws["host"] != "h.example.com" {
		t.Fatalf("ws: %v", ws)
	}
	tls, _ := stream["tlsSettings"].(map[string]any)
	certs, _ := tls["certificates"].([]any)
	if len(certs) != 1 {
		t.Fatalf("tls certificates: %v", certs)
	}

	// grpc carries its serviceName.
	body, err = Config(stateWith(`{"variant":"vless","transport":"grpc","security":"reality","serviceName":"gun","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served = parse(t, body)
	stream, _ = served["streamSettings"].(map[string]any)
	g, _ := stream["grpcSettings"].(map[string]any)
	if stream["network"] != "grpc" || g["serviceName"] != "gun" {
		t.Fatalf("grpc: %v", stream)
	}
}

// A plain tcp inbound that sets no stream tuning writes neither a tcpSettings
// block nor a sockopt: the guarantee that an untouched inbound is generated
// exactly as it was before the stream fields existed.
func TestZeroStreamWritesNothingExtra(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	stream, _ := served["streamSettings"].(map[string]any)
	if _, ok := stream["tcpSettings"]; ok {
		t.Error("a plain tcp inbound must write no tcpSettings")
	}
	if _, ok := stream["sockopt"]; ok {
		t.Error("an inbound with no sockopt must write none")
	}
}

// The PROXY protocol, a raw-tcp HTTP masquerade and the socket options reach the
// stream exactly where xray reads them.
func TestTcpMasqueradeAndSockopt(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"none","stream":{"tcpHeaderHttp":true,"httpHost":["a.example.com"],"httpPath":["/x"],"sockopt":{"tcpFastOpen":true,"tproxy":"tproxy","mark":255,"tcpcongestion":"bbr"}}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	stream, _ := served["streamSettings"].(map[string]any)
	tcp, _ := stream["tcpSettings"].(map[string]any)
	header, _ := tcp["header"].(map[string]any)
	if header["type"] != "http" {
		t.Fatalf("tcp header: %v", tcp)
	}
	req, _ := header["request"].(map[string]any)
	if paths, _ := req["path"].([]any); len(paths) != 1 || paths[0] != "/x" {
		t.Fatalf("masquerade path: %v", req)
	}
	hdrs, _ := req["headers"].(map[string]any)
	if host, _ := hdrs["Host"].([]any); len(host) != 1 || host[0] != "a.example.com" {
		t.Fatalf("masquerade host: %v", hdrs)
	}
	so, _ := stream["sockopt"].(map[string]any)
	if so["tcpFastOpen"] != true || so["tproxy"] != "tproxy" || so["mark"].(float64) != 255 || so["tcpcongestion"] != "bbr" {
		t.Fatalf("sockopt: %v", so)
	}
}

// ws carries extra headers, a heartbeat and the PROXY protocol; grpc its
// multi-mode and authority; mKCP its capacity tuning.
func TestStreamExtras(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"ws","security":"none","path":"/p","stream":{"proxyProtocol":true,"heartbeat":20,"wsHeaders":{"X-Try":"1"}}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	ws, _ := served["streamSettings"].(map[string]any)["wsSettings"].(map[string]any)
	if ws["acceptProxyProtocol"] != true || ws["heartbeatPeriod"].(float64) != 20 {
		t.Fatalf("ws extras: %v", ws)
	}
	if h, _ := ws["headers"].(map[string]any); h["X-Try"] != "1" {
		t.Fatalf("ws headers: %v", ws)
	}

	body, err = Config(stateWith(`{"variant":"vless","transport":"grpc","security":"none","serviceName":"gun","stream":{"grpcMultiMode":true,"grpcAuthority":"a.example.com"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served = parse(t, body)
	g, _ := served["streamSettings"].(map[string]any)["grpcSettings"].(map[string]any)
	if g["multiMode"] != true || g["authority"] != "a.example.com" {
		t.Fatalf("grpc extras: %v", g)
	}

	body, err = Config(stateWith(`{"variant":"vless","transport":"kcp","security":"none","stream":{"kcpMtu":1350,"kcpUp":5,"kcpDown":20,"kcpCongestion":true}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served = parse(t, body)
	kcp, _ := served["streamSettings"].(map[string]any)["kcpSettings"].(map[string]any)
	if kcp["mtu"].(float64) != 1350 || kcp["uplinkCapacity"].(float64) != 5 || kcp["congestion"] != true {
		t.Fatalf("kcp tuning: %v", kcp)
	}
}

// A random port span writes the allocate block with its strategy and span
// controls; an inbound with no allocate strategy writes no block at all, so it
// stays on its single listen port and byte-identical to before the field.
func TestAllocate(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"kcp","security":"none","allocate":{"strategy":"random","refresh":5,"concurrency":3}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	a, ok := served["allocate"].(map[string]any)
	if !ok {
		t.Fatalf("allocate missing: %v", served)
	}
	if a["strategy"] != "random" || a["refresh"].(float64) != 5 || a["concurrency"].(float64) != 3 {
		t.Fatalf("allocate: %v", a)
	}

	body, err = Config(stateWith(`{"variant":"vless","transport":"tcp","security":"none"}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	if _, served = parse(t, body); served["allocate"] != nil {
		t.Fatalf("no-strategy inbound should carry no allocate block: %v", served["allocate"])
	}

	// "always" is the explicit single port: it carries the strategy and nothing
	// of the random span.
	body, err = Config(stateWith(`{"variant":"vless","transport":"tcp","security":"none","allocate":{"strategy":"always"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served = parse(t, body)
	a, _ = served["allocate"].(map[string]any)
	if a["strategy"] != "always" || a["refresh"] != nil || a["concurrency"] != nil {
		t.Fatalf("always allocate: %v", a)
	}
}

// A plain reality inbound writes show:false and no version knobs, so a stored
// inbound from before these fields generates exactly as it did.
func TestRealityZeroExtras(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	r, _ := served["streamSettings"].(map[string]any)["realitySettings"].(map[string]any)
	if r["show"] != false {
		t.Fatalf("reality show default: %v", r)
	}
	for _, k := range []string{"xver", "minClientVer", "maxClientVer", "maxTimeDiff", "mldsa65Seed"} {
		if _, ok := r[k]; ok {
			t.Errorf("reality wrote %q when unset", k)
		}
	}
}

// A post-quantum reality inbound carries its ml-dsa-65 seed into the server
// config; a non-PQ one writes none, so it stays byte-identical to before.
func TestRealityPostQuantum(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv","postQuantum":true,"mldsa65Seed":"SEED","mldsa65Verify":"VERIFY"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	r, _ := served["streamSettings"].(map[string]any)["realitySettings"].(map[string]any)
	if r["mldsa65Seed"] != "SEED" {
		t.Fatalf("reality mldsa65Seed: %v", r)
	}
	// The public verify key is the client's, not the server's: it never reaches
	// the generated config.
	if _, ok := r["mldsa65Verify"]; ok {
		t.Errorf("the verify key leaked into the server config: %v", r)
	}
}

// The deeper TLS knobs (versions, cipher suites, rejectUnknownSni, a cert from
// files, OCSP) and the reality client-version bounds reach the stream.
func TestTlsAndRealityDeepKnobs(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"tls","tls":{"serverName":"e.example.com","minVersion":"1.2","maxVersion":"1.3","cipherSuites":"TLS_AES_128_GCM_SHA256","rejectUnknownSni":true,"certFile":"/c/cert.pem","keyFile":"/c/key.pem","ocspStapling":3600,"buildChain":true}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	tls, _ := served["streamSettings"].(map[string]any)["tlsSettings"].(map[string]any)
	if tls["minVersion"] != "1.2" || tls["maxVersion"] != "1.3" ||
		tls["cipherSuites"] != "TLS_AES_128_GCM_SHA256" || tls["rejectUnknownSni"] != true {
		t.Fatalf("tls knobs: %v", tls)
	}
	certs, _ := tls["certificates"].([]any)
	if len(certs) != 1 {
		t.Fatalf("certificates: %v", tls)
	}
	cert, _ := certs[0].(map[string]any)
	if cert["certificateFile"] != "/c/cert.pem" || cert["keyFile"] != "/c/key.pem" ||
		cert["ocspStapling"].(float64) != 3600 || cert["buildChain"] != true {
		t.Fatalf("cert from file: %v", cert)
	}

	body, err = Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv","show":true,"xver":1,"minClientVer":"1.8.0","maxTimeDiff":70000}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served = parse(t, body)
	r, _ := served["streamSettings"].(map[string]any)["realitySettings"].(map[string]any)
	if r["show"] != true || r["xver"].(float64) != 1 || r["minClientVer"] != "1.8.0" || r["maxTimeDiff"].(float64) != 70000 {
		t.Fatalf("reality knobs: %v", r)
	}
}

// The full sniffing policy, an ordered multi-fallback list, and the Shadowsocks
// network / ivCheck all reach the served inbound.
func TestSniffingFallbacksAndSS(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"none","sniffingOpts":{"enabled":true,"destOverride":["tls","quic"],"routeOnly":true,"domainsExcluded":["ads.example.com"]},"fallbacks":[{"path":"/ws","dest":"8001","xver":1},{"dest":"80"}]}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	sn, _ := served["sniffing"].(map[string]any)
	if sn["enabled"] != true || sn["routeOnly"] != true {
		t.Fatalf("sniffing: %v", sn)
	}
	if d, _ := sn["destOverride"].([]any); len(d) != 2 || d[0] != "tls" {
		t.Fatalf("sniffing destOverride: %v", sn)
	}
	if dx, _ := sn["domainsExcluded"].([]any); len(dx) != 1 || dx[0] != "ads.example.com" {
		t.Fatalf("sniffing excludes: %v", sn)
	}
	fb, _ := served["settings"].(map[string]any)["fallbacks"].([]any)
	if len(fb) != 2 {
		t.Fatalf("fallbacks: %v", served["settings"])
	}
	f0, _ := fb[0].(map[string]any)
	if f0["path"] != "/ws" || f0["dest"].(float64) != 8001 || f0["xver"].(float64) != 1 {
		t.Fatalf("fallback 0: %v", f0)
	}

	body, err = Config(stateWith(`{"variant":"shadowsocks","transport":"tcp","security":"none","method":"2022-blake3-aes-128-gcm","ssPassword":"k","ssNetwork":"tcp","ivCheck":true}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served = parse(t, body)
	ss, _ := served["settings"].(map[string]any)
	if ss["network"] != "tcp" || ss["ivCheck"] != true {
		t.Fatalf("shadowsocks: %v", ss)
	}
}

// An inbound carrying only the bare Sniffing bool and a single FallbackDest —
// the shape of a row stored before the full policy — generates exactly as it
// did: enabled http/tls/quic sniffing, one fallback, SS network tcp,udp.
func TestLegacySniffingAndFallbackUnchanged(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"none","sniffing":true,"fallbackDest":"8080"}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	sn, _ := served["sniffing"].(map[string]any)
	d, _ := sn["destOverride"].([]any)
	if sn["enabled"] != true || len(d) != 3 || d[0] != "http" {
		t.Fatalf("legacy sniffing: %v", sn)
	}
	if _, ok := sn["routeOnly"]; ok {
		t.Error("legacy sniffing must write no routeOnly")
	}
	fb, _ := served["settings"].(map[string]any)["fallbacks"].([]any)
	if len(fb) != 1 || fb[0].(map[string]any)["dest"].(float64) != 8080 {
		t.Fatalf("legacy fallback: %v", fb)
	}
}

// A VMess inbound serves the devices as vmess clients, each a UUID keyed by
// email, with no decryption field (that is VLESS's).
func TestVmessInbound(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vmess","transport":"ws","security":"tls","path":"/m","tls":{"serverName":"h"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	if served["protocol"] != "vmess" {
		t.Fatalf("protocol: %v", served["protocol"])
	}
	settings, _ := served["settings"].(map[string]any)
	if _, hasDecryption := settings["decryption"]; hasDecryption {
		t.Error("vmess must not carry a decryption field")
	}
	clients, _ := settings["clients"].([]any)
	c0, _ := clients[0].(map[string]any)
	if c0["id"] != "uuid-1" || c0["email"] != "acct-1@wui" {
		t.Fatalf("vmess client: %v", c0)
	}
}

// A Trojan inbound serves the devices as trojan clients, each a password keyed
// by email.
func TestTrojanInbound(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"trojan","transport":"tcp","security":"tls","tls":{"serverName":"h"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	if served["protocol"] != "trojan" {
		t.Fatalf("protocol: %v", served["protocol"])
	}
	settings, _ := served["settings"].(map[string]any)
	clients, _ := settings["clients"].([]any)
	c0, _ := clients[0].(map[string]any)
	if c0["password"] != "uuid-1" || c0["email"] != "acct-1@wui" {
		t.Fatalf("trojan client: %v", c0)
	}
}

// A Shadowsocks inbound carries the server key at the top, each device's own
// key in its client, and both tcp and udp.
func TestShadowsocksInbound(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"shadowsocks","transport":"tcp","security":"none","method":"2022-blake3-aes-128-gcm","ssPassword":"SERVERKEY"}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	if served["protocol"] != "shadowsocks" {
		t.Fatalf("protocol: %v", served["protocol"])
	}
	settings, _ := served["settings"].(map[string]any)
	if settings["method"] != "2022-blake3-aes-128-gcm" || settings["password"] != "SERVERKEY" || settings["network"] != "tcp,udp" {
		t.Fatalf("ss settings: %v", settings)
	}
	clients, _ := settings["clients"].([]any)
	c0, _ := clients[0].(map[string]any)
	if c0["password"] != "uuid-1" || c0["email"] != "acct-1@wui" {
		t.Fatalf("ss client: %v", c0)
	}
}

// A variant that is not served is refused with a named error, not a config
// xray would reject obscurely.
// mKCP carries its camouflage header and seed. (HTTP/2 is gone from xray-core,
// migrated into XHTTP, so the engine does not offer it.)
func TestKcpTransport(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"kcp","security":"none","headerType":"wechat-video","seed":"s3cret"}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	stream, _ := served["streamSettings"].(map[string]any)
	masks, _ := json.Marshal(stream["finalmask"])
	want := `{"udp":[{"type":"header-wechat"},{"settings":{"password":"s3cret"},"type":"mkcp-aes128gcm"}]}`
	if stream["network"] != "kcp" || string(masks) != want {
		t.Fatalf("kcp: %v", stream)
	}

	// Neither: only the scrambling mKCP always had. And nothing in kcpSettings
	// that xray 26 refuses, which "none" is.
	body, err = Config(stateWith(`{"variant":"vless","transport":"kcp","security":"none","headerType":"none"}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served = parse(t, body)
	stream, _ = served["streamSettings"].(map[string]any)
	masks, _ = json.Marshal(stream["finalmask"])
	kcp, _ := stream["kcpSettings"].(map[string]any)
	if string(masks) != `{"udp":[{"type":"mkcp-original"}]}` || kcp["header"] != nil || kcp["seed"] != nil {
		t.Fatalf("plain kcp: %v", stream)
	}
}

// A VLESS inbound with a fallback hands a non-customer connection to the given
// web server, so the port is shared with a real site. A bare number is a port.
func TestFallback(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","fallbackDest":"8080","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"p"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	settings, _ := served["settings"].(map[string]any)
	fbs, _ := settings["fallbacks"].([]any)
	if len(fbs) != 1 {
		t.Fatalf("fallbacks: %v", settings["fallbacks"])
	}
	fb, _ := fbs[0].(map[string]any)
	if fb["dest"].(float64) != 8080 {
		t.Fatalf("fallback dest not the port: %v", fb["dest"])
	}
}

// xhttp carries its mode, and sniffing adds the inbound block that reads a
// connection's real destination for routing.
func TestXhttpModeAndSniffing(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"xhttp","security":"reality","path":"/x","xhttpMode":"stream-up","sniffing":true,"reality":{"dest":"d:443","serverNames":["d"],"privateKey":"p"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	stream, _ := served["streamSettings"].(map[string]any)
	xh, _ := stream["xhttpSettings"].(map[string]any)
	if xh["mode"] != "stream-up" {
		t.Fatalf("xhttp mode: %v", xh)
	}
	sniff, _ := served["sniffing"].(map[string]any)
	if sniff["enabled"] != true {
		t.Fatalf("sniffing not on: %v", served["sniffing"])
	}

	// Off by default: no sniffing block.
	body, _ = Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"p"}}`), 10085)
	_, served = parse(t, body)
	if _, has := served["sniffing"]; has {
		t.Fatal("sniffing should be absent when off")
	}
}

// VLESS Encryption puts the server's half of the post-quantum cipher in the
// inbound's decryption, instead of "none".
func TestVlessEncryption(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"none","vlessEnc":{"on":true,"privateKey":"PRIVKEY"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	settings, _ := served["settings"].(map[string]any)
	if settings["decryption"] != "mlkem768x25519plus.native.600s.PRIVKEY" {
		t.Fatalf("decryption: %v", settings["decryption"])
	}
}

// TestECHServerKeysInTLS: an ECH-on inbound carries its private server keys in
// the TLS settings, where xray decrypts the ClientHello; the public config list
// is a client's and is not put on the inbound.
func TestECHServerKeysInTLS(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"tls","tls":{"serverName":"h","cert":"-----BEGIN CERTIFICATE-----\nAAA\n-----END CERTIFICATE-----","key":"-----BEGIN PRIVATE KEY-----\nBBB\n-----END PRIVATE KEY-----","ech":{"on":true,"publicName":"cover.example.com","configList":"AEH+DQ==","serverKeys":"SRVKEYS"}}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	_, served := parse(t, body)
	stream, _ := served["streamSettings"].(map[string]any)
	tls, _ := stream["tlsSettings"].(map[string]any)
	if tls["echServerKeys"] != "SRVKEYS" {
		t.Fatalf("echServerKeys: %v", tls["echServerKeys"])
	}
	if _, leaked := tls["echConfigList"]; leaked {
		t.Fatal("a client's config list was put on the inbound")
	}
}

func TestUnservedVariantIsRefused(t *testing.T) {
	if _, err := Config(stateWith(`{"variant":"hysteria","transport":"tcp","security":"tls"}`), 10085); err == nil {
		t.Fatal("an unknown variant should be refused")
	}
}

// outboundTags returns the tag of every outbound in the generated config, in
// order, so a test can assert what was added and that "direct" stays first.
func outboundTags(t *testing.T, cfg map[string]any) []string {
	t.Helper()
	obs, _ := cfg["outbounds"].([]any)
	tags := make([]string, 0, len(obs))
	for _, raw := range obs {
		ob, _ := raw.(map[string]any)
		tags = append(tags, ob["tag"].(string))
	}
	return tags
}

// routingRules returns the generated routing rules in order.
func routingRules(t *testing.T, cfg map[string]any) []map[string]any {
	t.Helper()
	routing, _ := cfg["routing"].(map[string]any)
	raws, _ := routing["rules"].([]any)
	out := make([]map[string]any, 0, len(raws))
	for _, raw := range raws {
		r, _ := raw.(map[string]any)
		out = append(out, r)
	}
	return out
}

// With no routing policy the config is the base: "direct" and the block the
// server's own addresses go to, the api rule and those that send them there,
// and no dns or domainStrategy.
func TestRoutingAbsentLeavesBaseConfig(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"tls","tls":{"serverName":"a","cert":"c","key":"k"}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := parse(t, body)
	if tags := outboundTags(t, cfg); len(tags) != 2 || tags[0] != "direct" || tags[1] != "block" {
		t.Fatalf("outbounds should be just [direct block], got %v", tags)
	}
	rules := routingRules(t, cfg)
	if len(rules) != 3 || rules[0]["outboundTag"] != APITag || rules[1]["outboundTag"] != "block" || rules[2]["outboundTag"] != "block" {
		t.Fatalf("routing should be the api rule and the server's own addresses, got %v", rules)
	}
	if _, ok := cfg["dns"]; ok {
		t.Error("a config with no dns policy should carry no dns block")
	}
	if _, ok := cfg["routing"].(map[string]any)["domainStrategy"]; ok {
		t.Error("no domainStrategy should be written when none is set")
	}
}

// A full routing policy is folded in: operator outbounds follow "direct", a
// "block" blackhole is added once however many rules name it, the api rule
// stays first with the operator rules after it, and dns and domainStrategy land.
func TestRoutingPolicyIsFoldedIn(t *testing.T) {
	inbound := `{
		"variant":"vless","transport":"tcp","security":"tls","sniffing":true,
		"tls":{"serverName":"a","cert":"c","key":"k"},
		"routing":{
			"domainStrategy":"IPIfNonMatch",
			"outbounds":[{"tag":"warp","protocol":"wireguard","settings":{"secretKey":"x"}}],
			"rules":[
				{"outboundTag":"block","domain":["geosite:category-ads-all"]},
				{"outboundTag":"block","ip":["geoip:private"]},
				{"outboundTag":"warp","domain":["geosite:openai"]},
				{"outboundTag":"direct","protocol":["bittorrent"]}
			],
			"dns":{"servers":["1.1.1.1","https://dns.google/dns-query"],"queryStrategy":"UseIPv4"}
		}
	}`
	body, err := Config(stateWith(inbound), 10085)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := parse(t, body)

	// direct first, then one block only, then the single operator outbound.
	if tags := outboundTags(t, cfg); len(tags) != 3 || tags[0] != "direct" || tags[1] != "block" || tags[2] != "warp" {
		t.Fatalf("outbounds wrong: %v", tags)
	}
	// warp carries its settings through.
	obs, _ := cfg["outbounds"].([]any)
	warp := obs[2].(map[string]any)
	if _, ok := warp["settings"].(map[string]any); !ok {
		t.Errorf("warp outbound lost its settings: %v", warp)
	}

	rules := routingRules(t, cfg)
	if len(rules) != 7 {
		t.Fatalf("want api rule, 2 for the server itself and 4 operator rules, got %d: %v", len(rules), rules)
	}
	rules = append(rules[:1:1], rules[3:]...)
	if rules[0]["outboundTag"] != APITag {
		t.Errorf("api rule must stay first, got %v", rules[0])
	}
	if rules[1]["outboundTag"] != "block" || rules[3]["outboundTag"] != "warp" {
		t.Errorf("operator rules in wrong order: %v", rules)
	}
	// Every field rule is typed "field".
	for i, r := range rules {
		if r["type"] != "field" {
			t.Errorf("rule %d not a field rule: %v", i, r)
		}
	}
	if cfg["routing"].(map[string]any)["domainStrategy"] != "IPIfNonMatch" {
		t.Error("domainStrategy not carried")
	}
	dns, ok := cfg["dns"].(map[string]any)
	if !ok {
		t.Fatal("dns block missing")
	}
	if servers, _ := dns["servers"].([]any); len(servers) != 2 {
		t.Errorf("dns servers wrong: %v", dns["servers"])
	}
	if dns["queryStrategy"] != "UseIPv4" {
		t.Errorf("dns queryStrategy wrong: %v", dns["queryStrategy"])
	}
}

// A single rule naming "block" still adds exactly one blackhole.
func TestRoutingBlockAddedOnce(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"tls","tls":{"serverName":"a","cert":"c","key":"k"},"routing":{"rules":[{"outboundTag":"block","ip":["geoip:ir"]}]}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := parse(t, body)
	n := 0
	for _, tag := range outboundTags(t, cfg) {
		if tag == "block" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("want exactly one block outbound, got %d", n)
	}
}

// NeedsGeo is true only when a rule actually names a geosite:/geoip: entry, so
// the agent fetches geo files only when something uses them.
func TestNeedsGeo(t *testing.T) {
	no := stateWith(`{"variant":"vless","transport":"tcp","security":"tls","tls":{"serverName":"a","cert":"c","key":"k"},"routing":{"rules":[{"outboundTag":"direct","domain":["domain:example.com"]}]}}`)
	if NeedsGeo(no) {
		t.Error("a plain domain rule needs no geo data")
	}
	site := stateWith(`{"variant":"vless","transport":"tcp","security":"tls","tls":{"serverName":"a","cert":"c","key":"k"},"routing":{"rules":[{"outboundTag":"block","domain":["geosite:category-ads-all"]}]}}`)
	if !NeedsGeo(site) {
		t.Error("a geosite rule needs geo data")
	}
	ip := stateWith(`{"variant":"vless","transport":"tcp","security":"tls","tls":{"serverName":"a","cert":"c","key":"k"},"routing":{"rules":[{"outboundTag":"direct","ip":["geoip:ir"]}]}}`)
	if !NeedsGeo(ip) {
		t.Error("a geoip rule needs geo data")
	}
}

func TestGeoPolicy(t *testing.T) {
	s := stateWith(`{"variant":"vless","transport":"tcp","security":"tls","tls":{"serverName":"a","cert":"c","key":"k"},"geo":{"mode":"auto","source":"https://x/"}}`)
	if mode, source := GeoPolicy(s); mode != "auto" || source != "https://x/" {
		t.Errorf("geo policy wrong: %q %q", mode, source)
	}
}

// A zero Raw merges nothing: the served inbound is identical to one generated
// without any raw block. This is the safe-upgrade guarantee for the escape hatch.
func TestRawEmptyChangesNothing(t *testing.T) {
	in := `{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`
	plain, err := Config(stateWith(in), 10085)
	if err != nil {
		t.Fatal(err)
	}
	// An explicit but empty raw object also merges nothing.
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"},"raw":{}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != string(plain) {
		t.Error("an empty raw object changed the config")
	}
}

// A non-zero Raw deep-merges onto the generated sections: a new key is added, a
// generated key the overlay also sets is overridden, and sibling generated keys
// survive.
func TestRawDeepMerges(t *testing.T) {
	in := `{"variant":"vless","transport":"ws","security":"none","path":"/gen","host":"h",` +
		`"raw":{` +
		`"settings":{"decryption":"none","extra":"x"},` +
		`"stream":{"wsSettings":{"path":"/raw"},"custom":1},` +
		`"sniffing":{"enabled":true,"destOverride":["fakedns"]}` +
		`}}`
	_, served := parse(t, mustConfig(t, in))

	settings, _ := served["settings"].(map[string]any)
	if settings["extra"] != "x" {
		t.Errorf("raw settings key not added: %v", settings)
	}
	stream, _ := served["streamSettings"].(map[string]any)
	if stream["custom"] != float64(1) {
		t.Errorf("raw stream key not added: %v", stream)
	}
	ws, _ := stream["wsSettings"].(map[string]any)
	if ws["path"] != "/raw" {
		t.Errorf("raw overlay did not override ws path: %v", ws)
	}
	if ws["host"] == nil {
		t.Errorf("generated sibling ws key lost on merge: %v", ws)
	}
	sn, _ := served["sniffing"].(map[string]any)
	dest, _ := sn["destOverride"].([]any)
	if len(dest) != 1 || dest[0] != "fakedns" {
		t.Errorf("raw sniffing not applied: %v", sn)
	}
}

func mustConfig(t *testing.T, inbound string) []byte {
	t.Helper()
	body, err := Config(stateWith(inbound), 10085)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// The inbound binds every address by default, and the operator's single listen
// address when one is set.
func TestListenAddress(t *testing.T) {
	_, served := parse(t, mustConfig(t, `{"variant":"vless","transport":"tcp","security":"reality","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`))
	if served["listen"] != "0.0.0.0" {
		t.Errorf("default listen: %v", served["listen"])
	}
	_, bound := parse(t, mustConfig(t, `{"variant":"vless","transport":"tcp","security":"reality","listen":"10.0.0.5","reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"}}`))
	if bound["listen"] != "10.0.0.5" {
		t.Errorf("set listen: %v", bound["listen"])
	}
}

// twoInterfaces is a state serving two inbounds from one xray: a vless/reality
// on 443 and a vmess/tls on 8443, each with its own devices and its own routing.
func twoInterfaces() *xrayconf.State {
	return &xrayconf.State{Interfaces: []xrayconf.Iface{
		{
			ID: 7, Name: "xr0", Port: 443,
			Inbound: json.RawMessage(`{"variant":"vless","transport":"tcp","security":"reality",
				"reality":{"dest":"d:443","serverNames":["d"],"privateKey":"priv"},
				"routing":{"domainStrategy":"IPIfNonMatch",
					"outbounds":[{"tag":"warp","protocol":"socks"}],
					"rules":[{"outboundTag":"block","domain":["geosite:ads"]},
						{"outboundTag":"warp","network":"udp","inboundTag":["custom"]}]}}`),
			Accounts: []xrayconf.Account{{ID: 1, Secret: "uuid-1", Email: "acct-1@wui", Flow: "xtls-rprx-vision"}},
		},
		{
			ID: 8, Name: "xr1", Port: 8443,
			Inbound: json.RawMessage(`{"variant":"vmess","transport":"tcp","security":"tls",
				"tls":{"serverName":"a","cert":"c","key":"k"},
				"routing":{"domainStrategy":"AsIs",
					"outbounds":[{"tag":"warp","protocol":"freedom"},{"tag":"other","protocol":"freedom"}],
					"rules":[{"outboundTag":"direct","ip":["10.0.0.0/8"]}]}}`),
			Accounts: []xrayconf.Account{{ID: 2, Secret: "uuid-2", Email: "acct-2@wui"}},
		},
	}}
}

// Several inbounds ride one xray: the api inbound first, then each served
// inbound under its own tag, port and clients.
func TestConfigServesEveryInterface(t *testing.T) {
	body, err := Config(twoInterfaces(), 10085)
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Inbounds []struct {
			Tag      string `json:"tag"`
			Port     int    `json:"port"`
			Protocol string `json:"protocol"`
			Settings struct {
				Clients []struct {
					Email string `json:"email"`
				} `json:"clients"`
			} `json:"settings"`
		} `json:"inbounds"`
	}
	if err := json.Unmarshal(body, &cfg); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Inbounds) != 3 {
		t.Fatalf("want the api inbound plus two served, got %d", len(cfg.Inbounds))
	}
	if cfg.Inbounds[0].Tag != APITag {
		t.Errorf("the api inbound must come first, got %q", cfg.Inbounds[0].Tag)
	}
	want := []struct {
		tag, protocol, email string
		port                 int
	}{
		{"inbound-7", "vless", "acct-1@wui", 443},
		{"inbound-8", "vmess", "acct-2@wui", 8443},
	}
	for i, w := range want {
		got := cfg.Inbounds[i+1]
		if got.Tag != w.tag || got.Port != w.port || got.Protocol != w.protocol {
			t.Errorf("inbound %d: %+v, want %+v", i, got, w)
		}
		if len(got.Settings.Clients) != 1 || got.Settings.Clients[0].Email != w.email {
			t.Errorf("inbound %d clients: %+v, want only %s", i, got.Settings.Clients, w.email)
		}
	}
}

// Each inbound's rules are pinned to it, so one inbound's policy never leaks onto
// another's traffic; a rule that names inbounds itself is left as written.
// Outbounds merge by tag, and the global domainStrategy is the first one set.
func TestConfigScopesRoutingPerInbound(t *testing.T) {
	body, err := Config(twoInterfaces(), 10085)
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Routing struct {
			DomainStrategy string `json:"domainStrategy"`
			Rules          []struct {
				InboundTag  []string `json:"inboundTag"`
				OutboundTag string   `json:"outboundTag"`
			} `json:"rules"`
		} `json:"routing"`
		Outbounds []struct {
			Tag      string `json:"tag"`
			Protocol string `json:"protocol"`
		} `json:"outbounds"`
	}
	if err := json.Unmarshal(body, &cfg); err != nil {
		t.Fatal(err)
	}
	rules := cfg.Routing.Rules
	if len(rules) != 6 {
		t.Fatalf("want the api rule, two for the server itself and three operator rules, got %d", len(rules))
	}
	rules = append(rules[:1:1], rules[3:]...)
	checks := []struct{ out, inbound string }{
		{APITag, APITag},
		{"block", "inbound-7"},
		{"warp", "custom"}, // names its own inbound: untouched
		{"direct", "inbound-8"},
	}
	for i, c := range checks {
		if rules[i].OutboundTag != c.out || len(rules[i].InboundTag) != 1 || rules[i].InboundTag[0] != c.inbound {
			t.Errorf("rule %d: %+v, want outbound %s on inbound %s", i, rules[i], c.out, c.inbound)
		}
	}
	if cfg.Routing.DomainStrategy != "IPIfNonMatch" {
		t.Errorf("domainStrategy = %q, want the first inbound's", cfg.Routing.DomainStrategy)
	}
	var tags []string
	protoOf := map[string]string{}
	for _, o := range cfg.Outbounds {
		tags = append(tags, o.Tag)
		protoOf[o.Tag] = o.Protocol
	}
	if got := len(tags); got != 4 { // direct, block, warp, other
		t.Fatalf("outbounds %v, want direct, warp, other and one block with no duplicate tag", tags)
	}
	if protoOf["warp"] != "socks" {
		t.Errorf("the duplicate warp tag must keep the first inbound's outbound, got %q", protoOf["warp"])
	}
}

// An empty state still makes a valid config: just the control inbound.
func TestConfigWithNoInterfaces(t *testing.T) {
	body, err := Config(&xrayconf.State{}, 10085)
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Inbounds []any `json:"inbounds"`
	}
	if err := json.Unmarshal(body, &cfg); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Inbounds) != 1 {
		t.Fatalf("want only the api inbound, got %d", len(cfg.Inbounds))
	}
}

// Geo-data is prepared once for the whole engine: any inbound needing it makes
// it needed, and the first mode set wins.
func TestGeoAcrossInterfaces(t *testing.T) {
	st := twoInterfaces()
	if !NeedsGeo(st) {
		t.Error("the first inbound's geosite rule should make geo needed")
	}
	if mode, _ := GeoPolicy(st); mode != "" {
		t.Errorf("no inbound set a geo mode, got %q", mode)
	}
	st.Interfaces[1].Inbound = json.RawMessage(`{"variant":"vmess","transport":"tcp","security":"none","geo":{"mode":"auto","source":"s"}}`)
	if mode, src := GeoPolicy(st); mode != "auto" || src != "s" {
		t.Errorf("GeoPolicy = %q,%q, want the second inbound's auto,s", mode, src)
	}
}

// The form's own defaults route by geoip:private, and a new server has no
// geoip.dat: written out, it needs none, while any other list still does.
func TestPrivateRangesNeedNoGeoFile(t *testing.T) {
	in := `{"variant":"vless","transport":"tcp","security":"none","routing":{"rules":[{"outboundTag":"block","ip":["%s"]}]}}`
	st := stateWith(fmt.Sprintf(in, "geoip:private"))
	if NeedsGeo(st) {
		t.Error("geoip:private asks for a geo file")
	}
	body, err := Config(st, 10085)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "geoip:") || !strings.Contains(string(body), "192.168.0.0/16") {
		t.Errorf("not written out: %s", body)
	}
	if !NeedsGeo(stateWith(fmt.Sprintf(in, "geoip:ir"))) {
		t.Error("a country's list asks for no geo file")
	}
}

// What xray sends for a customer is marked as theirs, whoever wrote the
// outbound, so the kernel can keep it off this server itself.
func TestACustomersSocketsAreMarked(t *testing.T) {
	body, err := Config(stateWith(`{"variant":"vless","transport":"tcp","security":"none","routing":{"outbounds":[{"tag":"mine","protocol":"freedom"}]}}`), 10085)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := parse(t, body)
	for _, o := range cfg["outbounds"].([]any) {
		ob := o.(map[string]any)
		if ob["protocol"] != "freedom" {
			continue
		}
		raw, _ := json.Marshal(ob["streamSettings"])
		if want := fmt.Sprintf(`{"sockopt":{"mark":%d}}`, enginekit.MarkXray); string(raw) != want {
			t.Errorf("%v leaves unmarked: %s", ob["tag"], raw)
		}
	}
}
