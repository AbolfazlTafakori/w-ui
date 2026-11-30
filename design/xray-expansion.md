# Design: the native xray engine, in full

Status: proposed. Extends design/xray-engine.md. The engine serves VLESS,
VMess, Trojan and Shadowsocks today over the common transports and security
layers. This is the plan to grow it until the panel exposes what the xray
engine itself can do, built natively in W-UI's own style and layering.

The reference is xray-core's own configuration schema -- the engine the agent
runs -- not any other panel. Nothing here is ported: every field, name and form
is the panel's own, and the inbound the agent writes is derived from the same
XrayParams the panel stores.

## What does not change

The two things that make this engine ours, kept whole at every step:

- **Lean and un-embedded.** The one wui binary links neither xray-core nor
  gRPC. The agent runs the real xray and drives it through `xray api`, so every
  capability below is reached by writing a field into the config the agent
  generates -- not by compiling xray into the panel. This is why the breadth
  below costs the binary nothing: the installed xray already does the work.
- **Unified and non-disruptive.** Everything new is additive on the omitzero
  XrayParams column and inert until used. The four proof gates (contract and
  upgrade goldens, the route golden, migrations-are-additive), archtest, and
  the i18n parity and used-key tests gate every commit, so no existing protocol
  and no existing xray inbound is ever disturbed. The frontend grows inside the
  existing InterfaceForm, in the same section style as every other protocol.

## What the engine can expose, and where each belongs

xray-core's surface, grouped by how it reaches our model. Three buckets by
priority, so the mainstream majority lands first and the experimental tail is
opt-in and clearly flagged.

### A. Mainstream — the capabilities real customers use

- **Transports, the rest:** mKCP and HTTP/2 (h2), beside the tcp, ws, grpc,
  httpupgrade and xhttp already served. Each is a `streamSettings.network`
  with its own small settings block.
- **TLS, in full:** uTLS client fingerprint (chrome, firefox, safari, ios,
  edge, randomized), ALPN, min/max version, and the choice between the panel's
  own certificate and an operator-supplied one -- today only the panel cert and
  a server name are exposed.
- **Reality, in full:** a chosen fingerprint, several server names and several
  short ids, the spiderX path, and xver -- today one of each and a fixed
  fingerprint. The key pair stays panel-drawn.
- **Shadowsocks, the classic ciphers:** aes-256-gcm and
  chacha20-ietf-poly1305 beside the 2022 AES methods, for older clients.
- **Per-client options:** a per-device flow and a limit on how many addresses
  a device may be used from at once (the concurrent-IP cap), folded into the
  sharing machinery the panel already has.
- **Sniffing:** destination override for routing, per inbound, with its own
  toggle; off by default, as a VPN inbound wants.
- **Subscription formats:** a Clash profile and a sing-box / JSON profile
  beside the base64 link list and the panel's own app, so every client app
  reads the subscription.

### B. Advanced — stable, less common

- **Fallbacks:** a VLESS or Trojan inbound sharing its port with a real web
  server, falling back by ALPN or path. This shares 443 with a site.
- **xhttp detail:** the up/down modes, the extra path and host, and the
  download-transport split (xmux), for the newest CDN-fronted transport.
- **ECH (Encrypted Client Hello):** the TLS extension that hides the SNI, where
  the installed xray supports it.
- **Inbound listen address, and an external-proxy address list** for a link
  that points at a front rather than the server.
- **VLESS encryption** (the post-quantum ML-KEM `encryption`/`decryption`
  values), where the installed xray supports it.

### C. Experimental or separate-engine — opt-in, flagged

These are either very new in xray-core or not xray-core protocols at all, and
each carries real risk; none blocks the rest.

- **Not xray-core:** Hysteria2, TUIC, MTProto are their own servers, not xray
  inbounds. They belong to the multi-engine direction as engines of their own
  (their own agent, their own driver), not to this xray engine, and are planned
  separately so the xray engine is not held up by them.
- **xray's own, but niche or bleeding-edge:** MASQUE, the reverse-proxy inbound,
  xray's WireGuard and AmneziaWG inbounds (the panel already serves WireGuard
  and AmneziaWG natively, so these would duplicate what exists) and the XDRIVE
  storage transport. Each is weighed on its own later; most are declined as
  duplicating a better native feature.

## How it reaches the model, without churn

- **XrayParams grows additively.** New optional fields (fingerprint, alpn,
  tls min/max, reality server-name and short-id lists and spiderX, sniffing,
  fallbacks, listen, the per-client ip cap) are added omitzero, so the
  json-shape golden gains only the new names and every existing inbound's JSON
  is unchanged.
- **Validation and defaults** grow in model.XrayParams (ValidateShape /
  Normalize) and the service create path, each field checked where it is set
  and ignored where it does not apply -- the pattern the current fields already
  follow.
- **xraygen** gains the new config fields; **xraylink** gains the new link
  parameters; the agent's `xray api` calls do not change at all, because users
  are still added and removed and metered the same way whatever the inbound's
  shape.
- **The form** grows field by field inside the xray section, each drawn in the
  same house components (aselect, ainput, Toggle, opt-card) every other protocol
  uses, shown only where it applies. i18n keys are added across all five
  locales as each field lands.

## Order

Each step ships on its own, gated and non-breaking, frontend included.

1. **TLS and Reality, in full** -- fingerprint, alpn, versions, several server
   names and short ids, spiderX. The highest-value step: it is what makes a
   connection hardest to detect, and it is pure config and form.
2. **The remaining transports** -- mKCP and h2, with their settings and link
   parameters.
3. **Classic Shadowsocks ciphers**, for older clients.
4. **Per-client flow and the concurrent-IP cap**, folded into the sharing
   machinery.
5. **Sniffing**, per inbound.
6. **Clash and sing-box subscription formats.**
7. **Fallbacks**, and the xhttp detail.
8. **ECH, external proxy, VLESS encryption** -- the advanced tail, each where
   the installed xray supports it.
9. The experimental and separate-engine items (bucket C), each proposed on its
   own, most declined as duplicating a native feature.
