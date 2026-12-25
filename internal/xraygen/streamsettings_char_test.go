package xraygen

import (
	"encoding/json"
	"testing"
)

// streamCases is a representative matrix across every transport and security
// branch of streamSettings, with each branch's distinctive fields set, so the
// golden snapshot below pins the whole shape of the output. It is the safety
// net for splitting streamSettings into transportSettings/securitySettings:
// the generated config must stay byte-identical.
func streamCases() []inbound {
	st := inboundStream{
		WSHeaders:     map[string]string{"X-A": "b"},
		Heartbeat:     7,
		ProxyProtocol: true,
		XHTTPExtra:    json.RawMessage(`{"k":1}`),
		GRPCMultiMode: true,
		GRPCAuthority: "auth.example",
		KCPMTU:        1350, KCPTTI: 20, KCPUp: 5, KCPDown: 20, KCPCongestion: true,
		Sockopt: inboundSockopt{Mark: 255},
	}
	base := func(transport, security string) inbound {
		in := inbound{Transport: transport, Security: security, Stream: st,
			Path: "/p", Host: "h.example", ServiceName: "svc", Seed: "sd",
			XHTTPMode: "packet-up", HeaderType: "utp"}
		in.TLS = inboundTLS{ServerName: "sni.example", ALPN: []string{"h2"},
			Cert: "CERT", Key: "KEY", OCSPStapling: 3600, BuildChain: true,
			MinVersion: "1.2", MaxVersion: "1.3", CipherSuites: "X", RejectUnknownSNI: true}
		in.TLS.ECH.On = true
		in.TLS.ECH.ServerKeys = "ECHKEY"
		in.Reality = inboundReal{Show: true, Dest: "dest:443",
			ServerNames: []string{"a.example"}, PrivateKey: "PK",
			ShortIDs: []string{"ab"}, Xver: 1, MinClientVer: "1.8.0",
			MaxClientVer: "9.9.9", MaxTimeDiff: 60, MLDSA65Seed: "SEED"}
		return in
	}
	var out []inbound
	for _, tr := range []string{"tcp", "ws", "httpupgrade", "xhttp", "grpc", "kcp"} {
		for _, sec := range []string{"none", "tls", "reality"} {
			out = append(out, base(tr, sec))
		}
	}
	return out
}

// streamGolden is the canonical JSON streamSettings must produce for each
// transport/security pair, captured before the function was split. A diff here
// is a change in the generated xray config and must be deliberate.
var streamGolden = map[string]string{
	"tcp/none":            `{"network":"tcp","security":"none","sockopt":{"mark":255},"tcpSettings":{"acceptProxyProtocol":true}}`,
	"tcp/tls":             `{"network":"tcp","security":"tls","sockopt":{"mark":255},"tcpSettings":{"acceptProxyProtocol":true},"tlsSettings":{"alpn":["h2"],"certificates":[{"buildChain":true,"certificate":["CERT"],"key":["KEY"],"ocspStapling":3600}],"cipherSuites":"X","echServerKeys":"ECHKEY","maxVersion":"1.3","minVersion":"1.2","rejectUnknownSni":true,"serverName":"sni.example"}}`,
	"tcp/reality":         `{"network":"tcp","realitySettings":{"dest":"dest:443","maxClientVer":"9.9.9","maxTimeDiff":60,"minClientVer":"1.8.0","mldsa65Seed":"SEED","privateKey":"PK","serverNames":["a.example"],"shortIds":["ab"],"show":true,"xver":1},"security":"reality","sockopt":{"mark":255},"tcpSettings":{"acceptProxyProtocol":true}}`,
	"ws/none":             `{"network":"ws","security":"none","sockopt":{"mark":255},"wsSettings":{"acceptProxyProtocol":true,"headers":{"X-A":"b"},"heartbeatPeriod":7,"host":"h.example","path":"/p"}}`,
	"ws/tls":              `{"network":"ws","security":"tls","sockopt":{"mark":255},"tlsSettings":{"alpn":["h2"],"certificates":[{"buildChain":true,"certificate":["CERT"],"key":["KEY"],"ocspStapling":3600}],"cipherSuites":"X","echServerKeys":"ECHKEY","maxVersion":"1.3","minVersion":"1.2","rejectUnknownSni":true,"serverName":"sni.example"},"wsSettings":{"acceptProxyProtocol":true,"headers":{"X-A":"b"},"heartbeatPeriod":7,"host":"h.example","path":"/p"}}`,
	"ws/reality":          `{"network":"ws","realitySettings":{"dest":"dest:443","maxClientVer":"9.9.9","maxTimeDiff":60,"minClientVer":"1.8.0","mldsa65Seed":"SEED","privateKey":"PK","serverNames":["a.example"],"shortIds":["ab"],"show":true,"xver":1},"security":"reality","sockopt":{"mark":255},"wsSettings":{"acceptProxyProtocol":true,"headers":{"X-A":"b"},"heartbeatPeriod":7,"host":"h.example","path":"/p"}}`,
	"httpupgrade/none":    `{"httpupgradeSettings":{"acceptProxyProtocol":true,"headers":{"X-A":"b"},"host":"h.example","path":"/p"},"network":"httpupgrade","security":"none","sockopt":{"mark":255}}`,
	"httpupgrade/tls":     `{"httpupgradeSettings":{"acceptProxyProtocol":true,"headers":{"X-A":"b"},"host":"h.example","path":"/p"},"network":"httpupgrade","security":"tls","sockopt":{"mark":255},"tlsSettings":{"alpn":["h2"],"certificates":[{"buildChain":true,"certificate":["CERT"],"key":["KEY"],"ocspStapling":3600}],"cipherSuites":"X","echServerKeys":"ECHKEY","maxVersion":"1.3","minVersion":"1.2","rejectUnknownSni":true,"serverName":"sni.example"}}`,
	"httpupgrade/reality": `{"httpupgradeSettings":{"acceptProxyProtocol":true,"headers":{"X-A":"b"},"host":"h.example","path":"/p"},"network":"httpupgrade","realitySettings":{"dest":"dest:443","maxClientVer":"9.9.9","maxTimeDiff":60,"minClientVer":"1.8.0","mldsa65Seed":"SEED","privateKey":"PK","serverNames":["a.example"],"shortIds":["ab"],"show":true,"xver":1},"security":"reality","sockopt":{"mark":255}}`,
	"xhttp/none":          `{"network":"xhttp","security":"none","sockopt":{"mark":255},"xhttpSettings":{"extra":{"k":1},"host":"h.example","mode":"packet-up","path":"/p"}}`,
	"xhttp/tls":           `{"network":"xhttp","security":"tls","sockopt":{"mark":255},"tlsSettings":{"alpn":["h2"],"certificates":[{"buildChain":true,"certificate":["CERT"],"key":["KEY"],"ocspStapling":3600}],"cipherSuites":"X","echServerKeys":"ECHKEY","maxVersion":"1.3","minVersion":"1.2","rejectUnknownSni":true,"serverName":"sni.example"},"xhttpSettings":{"extra":{"k":1},"host":"h.example","mode":"packet-up","path":"/p"}}`,
	"xhttp/reality":       `{"network":"xhttp","realitySettings":{"dest":"dest:443","maxClientVer":"9.9.9","maxTimeDiff":60,"minClientVer":"1.8.0","mldsa65Seed":"SEED","privateKey":"PK","serverNames":["a.example"],"shortIds":["ab"],"show":true,"xver":1},"security":"reality","sockopt":{"mark":255},"xhttpSettings":{"extra":{"k":1},"host":"h.example","mode":"packet-up","path":"/p"}}`,
	"grpc/none":           `{"grpcSettings":{"authority":"auth.example","multiMode":true,"serviceName":"svc"},"network":"grpc","security":"none","sockopt":{"mark":255}}`,
	"grpc/tls":            `{"grpcSettings":{"authority":"auth.example","multiMode":true,"serviceName":"svc"},"network":"grpc","security":"tls","sockopt":{"mark":255},"tlsSettings":{"alpn":["h2"],"certificates":[{"buildChain":true,"certificate":["CERT"],"key":["KEY"],"ocspStapling":3600}],"cipherSuites":"X","echServerKeys":"ECHKEY","maxVersion":"1.3","minVersion":"1.2","rejectUnknownSni":true,"serverName":"sni.example"}}`,
	"grpc/reality":        `{"grpcSettings":{"authority":"auth.example","multiMode":true,"serviceName":"svc"},"network":"grpc","realitySettings":{"dest":"dest:443","maxClientVer":"9.9.9","maxTimeDiff":60,"minClientVer":"1.8.0","mldsa65Seed":"SEED","privateKey":"PK","serverNames":["a.example"],"shortIds":["ab"],"show":true,"xver":1},"security":"reality","sockopt":{"mark":255}}`,
	"kcp/none":            `{"finalmask":{"udp":[{"type":"header-utp"},{"settings":{"password":"sd"},"type":"mkcp-aes128gcm"}]},"kcpSettings":{"congestion":true,"downlinkCapacity":20,"mtu":1350,"tti":20,"uplinkCapacity":5},"network":"kcp","security":"none","sockopt":{"mark":255}}`,
	"kcp/tls":             `{"finalmask":{"udp":[{"type":"header-utp"},{"settings":{"password":"sd"},"type":"mkcp-aes128gcm"}]},"kcpSettings":{"congestion":true,"downlinkCapacity":20,"mtu":1350,"tti":20,"uplinkCapacity":5},"network":"kcp","security":"tls","sockopt":{"mark":255},"tlsSettings":{"alpn":["h2"],"certificates":[{"buildChain":true,"certificate":["CERT"],"key":["KEY"],"ocspStapling":3600}],"cipherSuites":"X","echServerKeys":"ECHKEY","maxVersion":"1.3","minVersion":"1.2","rejectUnknownSni":true,"serverName":"sni.example"}}`,
	"kcp/reality":         `{"finalmask":{"udp":[{"type":"header-utp"},{"settings":{"password":"sd"},"type":"mkcp-aes128gcm"}]},"kcpSettings":{"congestion":true,"downlinkCapacity":20,"mtu":1350,"tti":20,"uplinkCapacity":5},"network":"kcp","realitySettings":{"dest":"dest:443","maxClientVer":"9.9.9","maxTimeDiff":60,"minClientVer":"1.8.0","mldsa65Seed":"SEED","privateKey":"PK","serverNames":["a.example"],"shortIds":["ab"],"show":true,"xver":1},"security":"reality","sockopt":{"mark":255}}`,
}

func TestStreamSettingsCharacterization(t *testing.T) {
	for _, in := range streamCases() {
		key := in.Transport + "/" + in.Security
		s, err := streamSettings(in)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatalf("marshal %s: %v", key, err)
		}
		want, ok := streamGolden[key]
		if !ok {
			t.Fatalf("no golden for %s", key)
		}
		if string(b) != want {
			t.Errorf("%s stream settings changed:\n got %s\nwant %s", key, b, want)
		}
	}
}
