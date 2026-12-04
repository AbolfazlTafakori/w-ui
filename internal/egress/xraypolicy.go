package egress

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/listfield"
)

// XrayPolicy projects the panel's own routing -- the outbounds, rules and the
// basic block/direct lists the operator manages on the Routing page -- into the
// neutral model.XrayRouting a native xray inbound is generated from. It is what
// an inbound set to RoutingMode "global" is handed, so the native engine
// honours the same policy as the rest of the panel, expressed in xray's terms.
//
// It never resolves a name to an address the way the kernel policy must: xray
// matches on the name itself, so the raw rule fields are mapped straight to
// xray selectors, a customer or group rule to the devices' xray emails, and an
// interface rule to inbound tags. An outbound xray cannot carry (OpenVPN, or
// Hysteria, which is sing-box's) is left out, and a rule pointing at an
// outbound that is missing or disabled is dropped rather than emitted against a
// tag that is not in the config.
//
// Split-tunnel modes and the panel's own DNS resolver are deliberately not
// projected here yet: each needs to match the kernel path's semantics exactly,
// and a half-right projection would route traffic wrongly. An inbound that
// needs either can still carry its own under RoutingMode "custom".
func (s *Routing) XrayPolicy(ctx context.Context) (model.XrayRouting, error) {
	var out model.XrayRouting

	var obs []model.Outbound
	if err := s.db.WithContext(ctx).Order("position, id").Find(&obs).Error; err != nil {
		return out, fmt.Errorf("service: read outbounds for xray: %w", err)
	}
	// The tags a rule may name: the two built-ins the generator always has, plus
	// every operator outbound xray can actually carry.
	available := map[string]bool{TagDirect: true, TagBlocked: true}
	for _, ob := range obs {
		if ob.Kind == model.OutboundDirect || ob.Kind == model.OutboundBlock {
			available[ob.Tag] = true
			continue
		}
		if !ob.Enabled {
			continue
		}
		xob, ok := xrayOutboundFor(ob)
		if !ok {
			s.log.Warn("an outbound is left out of native xray routing; xray cannot carry it",
				"outbound", ob.Tag, "kind", ob.Kind)
			continue
		}
		out.Outbounds = append(out.Outbounds, xob)
		available[ob.Tag] = true
	}

	basic, err := s.Basic(ctx)
	if err != nil {
		return out, err
	}
	out.Rules = append(out.Rules, basicRules(basic)...)

	rules, err := s.ListRules(ctx)
	if err != nil {
		return out, err
	}
	for _, r := range rules {
		if !r.Enabled {
			continue
		}
		if !available[r.OutboundTag] {
			s.log.Warn("a routing rule is left out of native xray; its outbound is gone or disabled",
				"rule", r.Name, "outbound", r.OutboundTag)
			continue
		}
		xr, ok := s.xrayRuleFor(ctx, r)
		if ok {
			out.Rules = append(out.Rules, xr)
		}
	}

	// The default outbound, when it is not direct, is a trailing catch-all so
	// traffic that matched no rule still leaves the chosen way -- the same as
	// moving a hop to the top of the list does for the kernel path.
	if d := strings.TrimSpace(basic.DefaultOutbound); d != "" && d != TagDirect && available[d] {
		out.Rules = append(out.Rules, model.XrayRoutingRule{OutboundTag: xrayTag(d), Network: "tcp,udp"})
	}

	return out, nil
}

// xrayOutboundFor turns one panel outbound into an xray outbound, or reports
// that xray cannot carry it. It mirrors the per-kind conversion the foreign-node
// egress uses (see internal/nodes/xuiegress.go): a WireGuard hop becomes an
// xray wireguard outbound, an xray-family hop is its stored outbound object
// verbatim (with the panel's own keys stripped), and OpenVPN or Hysteria -- which
// xray-core has no outbound for -- is refused.
func xrayOutboundFor(ob model.Outbound) (model.XrayOutbound, bool) {
	switch ob.Kind {
	case model.OutboundWireGuard:
		peer := map[string]any{
			"publicKey":  ob.PeerPubKey,
			"endpoint":   ob.Address,
			"allowedIPs": []string{"0.0.0.0/0", "::/0"},
		}
		if ob.PresharedKey != "" {
			peer["preSharedKey"] = ob.PresharedKey
		}
		if ob.Keepalive > 0 {
			peer["keepAlive"] = ob.Keepalive
		}
		settings := map[string]any{"secretKey": ob.PrivateKey, "peers": []any{peer}}
		if addrs := listfield.Split(ob.HopAddress); len(addrs) > 0 {
			settings["address"] = addrs
		}
		if ob.HopMTU > 0 {
			settings["mtu"] = ob.HopMTU
		}
		b, err := json.Marshal(settings)
		if err != nil {
			return model.XrayOutbound{}, false
		}
		return model.XrayOutbound{Tag: ob.Tag, Protocol: "wireguard", Settings: b}, true
	case model.OutboundOpenVPN, model.OutboundHysteria:
		// No xray-core outbound carries these.
		return model.XrayOutbound{}, false
	default:
		var cfg map[string]any
		if json.Unmarshal([]byte(ob.Config), &cfg) != nil || cfg == nil {
			return model.XrayOutbound{}, false
		}
		// Keys the panel adds for its own hops are not xray's.
		delete(cfg, "panelSkipVerify")
		if st, ok := cfg["streamSettings"].(map[string]any); ok {
			if ts, ok := st["tlsSettings"].(map[string]any); ok {
				delete(ts, "allowInsecure")
			}
		}
		proto, _ := cfg["protocol"].(string)
		if proto == "" {
			proto = string(ob.Kind)
		}
		xob := model.XrayOutbound{Tag: ob.Tag, Protocol: proto}
		if v, ok := cfg["settings"]; ok {
			if b, err := json.Marshal(v); err == nil {
				xob.Settings = b
			}
		}
		if v, ok := cfg["streamSettings"]; ok {
			if b, err := json.Marshal(v); err == nil {
				xob.Stream = b
			}
		}
		return xob, true
	}
}

// basicRules turns the switch-and-list routing into field rules. Direct comes
// before block, so a pinned destination is never caught by a block below it;
// the generator appends these after xray's api rule, so the control inbound is
// still reached first.
func basicRules(b BasicRouting) []model.XrayRoutingRule {
	var rules []model.XrayRoutingRule
	if len(b.DirectDomains) > 0 {
		rules = append(rules, model.XrayRoutingRule{OutboundTag: TagDirect, Domain: b.DirectDomains})
	}
	if len(b.DirectIPs) > 0 {
		rules = append(rules, model.XrayRoutingRule{OutboundTag: TagDirect, IP: b.DirectIPs})
	}
	if b.BlockBitTorrent {
		// Needs the inbound's sniffing on to match; the inbound carries that.
		rules = append(rules, model.XrayRoutingRule{OutboundTag: xrayBlockTag, Protocol: []string{"bittorrent"}})
	}
	if len(b.BlockDomains) > 0 {
		rules = append(rules, model.XrayRoutingRule{OutboundTag: xrayBlockTag, Domain: b.BlockDomains})
	}
	if len(b.BlockIPs) > 0 {
		rules = append(rules, model.XrayRoutingRule{OutboundTag: xrayBlockTag, IP: b.BlockIPs})
	}
	if len(b.BlockPorts) > 0 {
		rules = append(rules, model.XrayRoutingRule{OutboundTag: xrayBlockTag, Port: strings.Join(b.BlockPorts, ",")})
	}
	return rules
}

// xrayBlockTag is xray-core's blackhole tag, which the generator adds the first
// time a rule names it. The panel's own block outbound is tagged "blocked"
// (TagBlocked), so a rule or default pointing at it is translated by xrayTag.
const xrayBlockTag = "block"

// xrayTag maps a panel outbound tag to the tag the generated xray config uses.
// Only the block built-in differs; every hop keeps its own tag, and "direct" is
// the same on both sides.
func xrayTag(panelTag string) string {
	if panelTag == TagBlocked {
		return xrayBlockTag
	}
	return panelTag
}

// xrayRuleFor maps one operator rule to an xray field rule. It returns false
// when the rule cannot be expressed without broadening it -- a customer or
// group rule that resolves to no device, or a network xray's rule has no word
// for -- so a rule is never emitted as something wider than the operator wrote.
func (s *Routing) xrayRuleFor(ctx context.Context, r model.RoutingRule) (model.XrayRoutingRule, bool) {
	xr := model.XrayRoutingRule{OutboundTag: xrayTag(r.OutboundTag)}
	if v := listfield.Split(r.Domains); len(v) > 0 {
		xr.Domain = v
	}
	if v := listfield.Split(r.DestIPs); len(v) > 0 {
		xr.IP = v
	}
	if v := listfield.Split(r.SourceIPs); len(v) > 0 {
		xr.Source = v
	}
	if r.Ports != "" {
		xr.Port = strings.Join(listfield.Split(r.Ports), ",")
	}
	if r.SourcePorts != "" {
		xr.SourcePort = strings.Join(listfield.Split(r.SourcePorts), ",")
	}
	switch r.Network {
	case "", "tcp", "udp":
		xr.Network = r.Network
	case "tcp,udp":
		xr.Network = r.Network
	default:
		// icmp, or anything xray's rule has no network for: dropping the field
		// would widen the rule, so the rule is left out instead.
		return model.XrayRoutingRule{}, false
	}
	for _, id := range listfield.Split(r.Interfaces) {
		xr.InboundTag = append(xr.InboundTag, "inbound-"+id)
	}
	if r.Clients != "" || r.Groups != "" {
		emails := s.accountEmailsFor(ctx, r)
		if len(emails) == 0 {
			return model.XrayRoutingRule{}, false
		}
		xr.User = emails
	}
	return xr, true
}

// accountEmailsFor resolves a client or group rule to the xray emails of the
// devices it covers. It mirrors addressesFor, but plucks the account id so the
// native engine can match by "user" rather than by tunnel address.
func (s *Routing) accountEmailsFor(ctx context.Context, r model.RoutingRule) []string {
	q := s.db.WithContext(ctx).Model(&model.Account{}).
		Joins("JOIN clients ON clients.id = accounts.client_id")

	ids := listfield.Split(r.Clients)
	groups := listfield.Split(r.Groups)
	switch {
	case len(ids) > 0 && len(groups) > 0:
		q = q.Where("accounts.client_id IN ? OR clients.id IN (SELECT client_id FROM client_groups WHERE name IN ?)", ids, groups)
	case len(ids) > 0:
		q = q.Where("accounts.client_id IN ?", ids)
	case len(groups) > 0:
		q = q.Where("clients.id IN (SELECT client_id FROM client_groups WHERE name IN ?)", groups)
	default:
		return nil
	}

	var accIDs []uint
	if err := q.Pluck("accounts.id", &accIDs).Error; err != nil {
		s.log.Warn("could not read device emails for a routing rule", "rule", r.Name, "error", err)
		return nil
	}
	out := make([]string, 0, len(accIDs))
	for _, id := range accIDs {
		out = append(out, model.XrayEmail(id))
	}
	return out
}
