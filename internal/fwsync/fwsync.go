// Package fwsync opens the tunnels' ports in the server's own firewall, ufw
// or firewalld, when one is on.
//
// Letting the port in is not all of it. ufw drops what a server passes on, its
// default from the start, so a customer connected, was shown as online, and
// had no internet; and it dropped their questions to the panel's own resolver,
// which answers on the tunnel's address. A tunnel's range is let through for
// both.
//
// The panel's own nftables tables let a tunnel's traffic through, but a
// firewall with a drop policy drops it in a table of its own, and nothing
// the panel adds can overrule that. A tunnel made on such a server was
// created, reported as working, and reachable by nobody. The panel runs
// unprivileged and cannot change the firewall, so it writes the ports its
// tunnels need to a file, and a root helper started on every change of it
// (wui-firewall.path) opens them.
//
// Only what the helper opened itself is ever closed. A rule that was there
// before -- the operator's own -- is left alone when the tunnel goes, and
// the record of what is the helper's is kept where only root can write: a
// panel that could write it could have root delete any rule, SSH's
// included.
package fwsync

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"sort"
	"strings"

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/l2tpconf"
)

// DesiredFile is where, under the panel's data directory, the ports are
// written.
const DesiredFile = "firewall/ports.json"

// maxRules is far past what a server's tunnels need; a file with more is
// not one the panel wrote.
const maxRules = 1024

// Rule is one thing to let in: a port on TCP or UDP, or a whole protocol --
// GRE for PPTP's data, ESP for IPsec's. Or, for a tunnel's customers, From
// being its range: "route", what they send on through this server, and "dns",
// what they ask the resolver on their gateway.
type Rule struct {
	Proto string `json:"proto"`
	Port  int    `json:"port,omitempty"`
	From  string `json:"from,omitempty"`
}

func (r Rule) valid() bool {
	switch r.Proto {
	case "tcp", "udp":
		return r.Port >= 1 && r.Port <= 65535 && r.From == ""
	case "gre", "esp":
		return r.Port == 0 && r.From == ""
	case "route", "dns":
		// A range as the panel gives a tunnel, never "everybody": root acts on
		// this.
		p, err := netip.ParsePrefix(r.From)
		return err == nil && r.Port == 0 && p.Bits() >= 8 && p.Masked().String() == r.From
	}
	return false
}

// gateway is the address the panel's resolver answers a tunnel's customers on:
// the first of its range.
func (r Rule) gateway() string {
	p, err := netip.ParsePrefix(r.From)
	if err != nil {
		return ""
	}
	return p.Masked().Addr().Next().String()
}

func (r Rule) String() string {
	if r.From != "" {
		return r.Proto + " from " + r.From
	}
	if r.Port == 0 {
		return r.Proto
	}
	return fmt.Sprintf("%d/%s", r.Port, r.Proto)
}

type file struct {
	Version int    `json:"version"`
	Open    []Rule `json:"open"`
}

// ForInterfaces is what a server's tunnels need let in. A tunnel on a port
// of its own (an L2TP, PPTP or IKEv2 one) is redirected to its daemon's
// standard port before the firewall sees it, so the standard port is the
// one opened.
func ForInterfaces(ifaces []model.Interface) []Rule {
	var out []Rule
	add := func(r ...Rule) { out = append(out, r...) }
	ipsec := []Rule{{Proto: "udp", Port: l2tpconf.PortIKE}, {Proto: "udp", Port: l2tpconf.PortNATT}, {Proto: "esp"}}
	for _, i := range ifaces {
		if !i.Enabled {
			continue
		}
		// Every tunnel that has customers' traffic pass through this server. A
		// proxy's comes out of the proxy itself, and is not passed on.
		if i.Protocol != model.ProtocolXray && i.Protocol != model.ProtocolXrayNative && !i.Protocol.BySingbox() {
			if p, err := netip.ParsePrefix(strings.TrimSpace(i.Subnet)); err == nil {
				from := p.Masked().String()
				add(Rule{Proto: "route", From: from}, Rule{Proto: "dns", From: from})
			}
		}
		switch i.Protocol {
		case model.ProtocolWireGuard:
			add(Rule{Proto: "udp", Port: i.ListenPort})
			// Its stealth transport, beside it, when it is reached from
			// outside: drift or relay behind a web server on this
			// machine is not.
			if name, p := i.StealthTransport(); p != 0 && i.StealthOpen() {
				add(Rule{Proto: model.TransportNetwork(name), Port: p})
			}
		case model.ProtocolOpenVPN:
			if i.OpenVPN.V.Transport == "tcp" {
				add(Rule{Proto: "tcp", Port: i.ListenPort})
			} else {
				add(Rule{Proto: "udp", Port: i.ListenPort})
			}
		case model.ProtocolOpenConnect:
			add(Rule{Proto: "tcp", Port: i.ListenPort})
			if i.OpenConnect.V.DTLS {
				add(Rule{Proto: "udp", Port: i.ListenPort})
			}
		case model.ProtocolL2TP:
			// 1701 whether or not L2TP is taken without IPsec: what comes out
			// of IPsec goes through the firewall once more, as L2TP, and was
			// dropped there. What did not come out of it the agent's own
			// table drops (l2tpagent), unless the tunnel allows it.
			add(ipsec...)
			add(Rule{Proto: "udp", Port: l2tpconf.PortL2TP})
		case model.ProtocolIKEv2:
			add(ipsec...)
		case model.ProtocolPPTP:
			add(Rule{Proto: "tcp", Port: l2tpconf.PortPPTP}, Rule{Proto: "gre"})
		case model.ProtocolXrayNative, model.ProtocolHysteria2, model.ProtocolTUIC,
			model.ProtocolAnyTLS, model.ProtocolShadowTLS, model.ProtocolMASQUE:
			// A proxy inbound, on what it listens on. One bound to this
			// machine alone stands behind something here that is let in.
			if i.Protocol == model.ProtocolXrayNative && i.Xray.V.ListensLocally() {
				continue
			}
			for _, n := range i.Networks() {
				add(Rule{Proto: n, Port: i.ListenPort})
			}
		}
	}
	return normalize(out)
}

// normalize drops what is not a rule and what is there twice, and sorts, so
// the file only changes when the ports do.
func normalize(in []Rule) []Rule {
	seen := map[Rule]bool{}
	out := []Rule{}
	for _, r := range in {
		if r.valid() && !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Proto != out[j].Proto {
			return out[i].Proto < out[j].Proto
		}
		if out[i].Port != out[j].Port {
			return out[i].Port < out[j].Port
		}
		return out[i].From < out[j].From
	})
	return out
}

// Encode is the file the panel writes.
func Encode(rules []Rule) []byte {
	// Marshalling plain data the panel built (maps, strings, numbers): it cannot fail.
	b, _ := json.MarshalIndent(file{Version: 1, Open: normalize(rules)}, "", "  ")
	return append(b, '\n')
}

var errBadFile = errors.New("fwsync: not a ports file the panel writes")

// Decode reads it, refusing anything the panel would not have written.
func Decode(b []byte) ([]Rule, error) {
	var f file
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%w: %v", errBadFile, err)
	}
	if f.Version != 1 || len(f.Open) > maxRules {
		return nil, errBadFile
	}
	for _, r := range f.Open {
		if !r.valid() {
			return nil, fmt.Errorf("%w: %+v", errBadFile, r)
		}
	}
	return normalize(f.Open), nil
}
