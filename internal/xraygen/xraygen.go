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
// `xray api statsquery` talk to. The served inbound is built from the panel's
// XrayParams, carried opaque through xrayconf and parsed here.
package xraygen

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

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
	Variant      string      `json:"variant"`
	Transport    string      `json:"transport"`
	Security     string      `json:"security"`
	Flow         string      `json:"flow"`
	FallbackDest string      `json:"fallbackDest"`
	Path         string      `json:"path"`
	Host         string      `json:"host"`
	ServiceName  string      `json:"serviceName"`
	HeaderType   string      `json:"headerType"`
	Seed         string      `json:"seed"`
	XHTTPMode    string      `json:"xhttpMode"`
	Method       string      `json:"method"`
	SSPassword   string      `json:"ssPassword"`
	Sniffing     bool        `json:"sniffing"`
	TLS          inboundTLS  `json:"tls"`
	Reality      inboundReal `json:"reality"`
	VlessEnc     inboundVEnc `json:"vlessEnc"`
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
	ServerName string     `json:"serverName"`
	Cert       string     `json:"cert"`
	Key        string     `json:"key"`
	ALPN       []string   `json:"alpn"`
	ECH        inboundECH `json:"ech"`
}

type inboundECH struct {
	On         bool   `json:"on"`
	PublicName string `json:"publicName"`
	ConfigList string `json:"configList"`
	ServerKeys string `json:"serverKeys"`
}

type inboundReal struct {
	Dest        string   `json:"dest"`
	ServerNames []string `json:"serverNames"`
	PrivateKey  string   `json:"privateKey"`
	ShortIDs    []string `json:"shortIds"`
}

// Config builds the xray config.json for one inbound and its devices. apiPort
// is where the control inbound listens on the loopback, chosen by the agent so
// it does not collide.
//
// VLESS is served now; the other variants return an error until their phase,
// rather than a config xray would reject in a way that names nothing.
func Config(state *xrayconf.State, apiPort int) ([]byte, error) {
	if state == nil {
		return nil, fmt.Errorf("xraygen: no state")
	}
	var in inbound
	if len(state.Interface.Inbound) > 0 {
		if err := json.Unmarshal(state.Interface.Inbound, &in); err != nil {
			return nil, fmt.Errorf("xraygen: inbound is not readable: %w", err)
		}
	}

	served, err := servedInbound(state.Interface, in)
	if err != nil {
		return nil, err
	}
	if in.Sniffing {
		// Read the real destination for routing; off, the inbound forwards
		// everything blind, which is what a plain VPN inbound wants.
		served["sniffing"] = map[string]any{
			"enabled":      true,
			"destOverride": []string{"http", "tls", "quic"},
		}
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
		"inbounds": []any{
			map[string]any{
				"tag":      APITag,
				"listen":   apiListen,
				"port":     apiPort,
				"protocol": "dokodemo-door",
				"settings": map[string]any{"address": apiListen},
			},
			served,
		},
		"outbounds": []any{
			map[string]any{"protocol": "freedom", "tag": "direct"},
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
	return json.Marshal(cfg)
}

// AddUserDoc is the document `xray api adu` reads a user out of: the served
// inbound, with its listener and settings, carrying the one device to add in
// its clients. adu builds the whole inbound detour from it, so it needs the
// real shape -- which is exactly servedInbound's -- not a bare user list.
// state carries the one account being added.
func AddUserDoc(state *xrayconf.State) ([]byte, error) {
	if state == nil {
		return nil, fmt.Errorf("xraygen: no state")
	}
	var in inbound
	if len(state.Interface.Inbound) > 0 {
		if err := json.Unmarshal(state.Interface.Inbound, &in); err != nil {
			return nil, fmt.Errorf("xraygen: inbound is not readable: %w", err)
		}
	}
	served, err := servedInbound(state.Interface, in)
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
		addFallback(settings, in.FallbackDest)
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
		addFallback(settings, in.FallbackDest)
	case "shadowsocks":
		// SS 2022 multi-user: the inbound-wide server key at the top, each
		// device's own key in its client. tcp and udp both, as SS carries UDP.
		clients := make([]any, 0, len(iface.Accounts))
		for _, a := range iface.Accounts {
			clients = append(clients, map[string]any{"password": a.Secret, "email": a.Email})
		}
		settings = map[string]any{
			"method":   in.Method,
			"password": in.SSPassword,
			"network":  "tcp,udp",
			"clients":  clients,
		}
	default:
		return nil, fmt.Errorf("xraygen: variant %q is not served yet", in.Variant)
	}

	return map[string]any{
		"tag":            fmt.Sprintf("inbound-%d", iface.ID),
		"listen":         "0.0.0.0",
		"port":           iface.Port,
		"protocol":       string(in.Variant),
		"settings":       settings,
		"streamSettings": stream,
	}, nil
}

// streamSettings is the network and security layer the inbound rides.
func streamSettings(in inbound) (map[string]any, error) {
	s := map[string]any{"network": in.Transport}

	switch in.Transport {
	case "tcp":
		// nothing extra
	case "ws":
		ws := map[string]any{}
		if in.Path != "" {
			ws["path"] = in.Path
		}
		if in.Host != "" {
			ws["host"] = in.Host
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
		s["xhttpSettings"] = xh
	case "grpc":
		s["grpcSettings"] = map[string]any{"serviceName": in.ServiceName}
	case "kcp":
		header := in.HeaderType
		if header == "" {
			header = "none"
		}
		kcp := map[string]any{"header": map[string]any{"type": header}}
		if in.Seed != "" {
			kcp["seed"] = in.Seed
		}
		s["kcpSettings"] = kcp
	default:
		return nil, fmt.Errorf("xraygen: transport %q is not served yet", in.Transport)
	}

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
		if in.TLS.Cert != "" && in.TLS.Key != "" {
			tls["certificates"] = []any{map[string]any{
				"certificate": pemLines(in.TLS.Cert),
				"key":         pemLines(in.TLS.Key),
			}}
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
		s["realitySettings"] = map[string]any{
			"show":        false,
			"dest":        in.Reality.Dest,
			"serverNames": in.Reality.ServerNames,
			"privateKey":  in.Reality.PrivateKey,
			"shortIds":    shortIDs,
		}
	default:
		return nil, fmt.Errorf("xraygen: security %q is not served yet", in.Security)
	}
	return s, nil
}

// addFallback adds a single fallback to an inbound's settings, where a
// connection that is not one of the inbound's own is handed on. A bare number
// is a port; anything else is an address or a unix socket path.
func addFallback(settings map[string]any, dest string) {
	dest = strings.TrimSpace(dest)
	if dest == "" {
		return
	}
	var d any = dest
	if n, err := strconv.Atoi(dest); err == nil {
		d = n
	}
	settings["fallbacks"] = []any{map[string]any{"dest": d, "xver": 0}}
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
