// What the interface form sends to the server. The form holds fields that are
// its own (the AmneziaWG editor's Auto/Manual, the stealth transport's
// settings while it is plain UDP, the protocols not chosen), and the server
// refuses a field it does not know, so a request is built from the fields the
// server takes, named one by one, never from the form with a few taken out.
import { anytlsPayload, hysteria2Payload, isSingboxProtocol, masquePayload, ocPayload, proven, shadowtlsPayload, tuicPayload, wsOf, wsPayload, xrayPayload } from './rows.js'

// A WireGuard tunnel's transport as the form asks for it: plain UDP, or a
// stealth one and its port, and anchor's, drift's, relay's or bare's name, path and
// decoy. AmneziaWG has only plain UDP.
export function wgTransportOf(input) {
  if (input.mode === 'amnezia' || !input.transport || input.transport === 'udp') return { transport: 'udp', transportPort: 0 }
  const out = { transport: input.transport, transportPort: Number(input.transportPort) || 0 }
  if (proven(input.transport) || input.transport === 'mirror') out.transportWs = wsPayload(input.ws)
  return out
}
export function wgTransportChanged(input, iface) {
  const want = wgTransportOf(input)
  if (want.transport !== (iface.stealth?.transport || 'udp') || want.transportPort !== (iface.stealth?.port || 0)) return true
  // An empty path or cookie keeps the one there is, so it is no change.
  if (!want.transportWs) return false
  const had = wsPayload(wsOf(iface.stealth))
  const kept = (k) => (k === 'path' || k === 'cookie') && want.transportWs[k] === ''
  return Object.keys(want.transportWs).some((k) => !kept(k) && want.transportWs[k] !== had[k])
}

// The advanced WireGuard overrides, as the server takes them: blanks become
// zeros, which it reads as "use the default". A zero keepalive and MTU and an
// empty AllowedIPs are exactly the defaults, so clearing a field restores them.
export function wgAdvancedForSend(a) {
  return {
    keepalive: Number(a?.keepalive) || 0,
    allowedIps: (a?.allowedIps || '').trim(),
    mtu: Number(a?.mtu) || 0,
    postUp: (a?.postUp || '').trim(),
    postDown: (a?.postDown || '').trim(),
  }
}
export function wgAdvancedNonEmpty(a) {
  const v = wgAdvancedForSend(a)
  return !!(v.keepalive || v.mtu || v.allowedIps || v.postUp || v.postDown)
}
export function wgAdvancedChanged(input, iface) {
  const want = wgAdvancedForSend(input.wgAdvanced)
  const had = wgAdvancedForSend(iface.wgAdvanced)
  return (
    want.keepalive !== had.keepalive ||
    want.allowedIps !== had.allowedIps ||
    want.mtu !== had.mtu ||
    want.postUp !== had.postUp ||
    want.postDown !== had.postDown
  )
}
// A new interface made from an export: this panel's (exportable in rows.js),
// or one written before the export took that shape, which carried the stored
// OpenVPN block whole. Read into the form's shape and sent as the form sends
// it, so an import carries everything the form would -- a WireGuard tunnel's
// stealth transport, IKEv2's ways in, OpenConnect's settings -- and nothing
// the server does not take. An AmneziaWG profile is not in an export: the
// new tunnel draws its own, as it does its keys.
export function importPayload(raw) {
  const transport = raw.transport || raw.openvpn?.transport || ''
  const out = createPayload({
    ...raw,
    transport,
    ws: raw.transportWs,
    oc: raw.openconnect,
    awg: null,
    awgLevel: undefined,
  })
  // A blank or absent value is the server's default, not a value to send.
  for (const [k, v] of Object.entries(out)) {
    if (v === undefined || v === null || v === '' || Number.isNaN(v)) delete out[k]
  }
  return out
}

const GiB = 1073741824

// A picked day (YYYY-MM-DD) as the instant it ends, local time, the way the
// reseller term does; '' for no expiry. And the local day a stored instant
// falls on, to tell a changed expiry from an untouched one.
function endOfDayMs(day) {
  if (!day) return 0
  const ms = new Date(`${day}T23:59:59`).getTime()
  return Number.isNaN(ms) ? 0 : ms
}
function dayOf(iso) {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

// The inbound's own allowance and lifetime, as CreateInterfaceInput takes them.
// On the self-metered inbounds (native xray and the sing-box protocols), and
// only the fields the operator set: an uncapped, never-expiring tunnel sends
// none of them, so it is created exactly as every tunnel was before these
// fields existed.
export function quotaPayload(input) {
  const out = {}
  const gb = Number(input.dataLimitGb)
  if (gb > 0) out.dataLimitBytes = Math.round(gb * GiB)
  if (input.resetCycle && input.resetCycle !== 'none') out.resetCycle = input.resetCycle
  if (input.preserveClientTraffic) out.preserveClientTraffic = true
  const ms = endOfDayMs(input.expiresAt)
  if (ms) out.expiresAtMs = ms
  return out
}

// The same allowance and lifetime as UpdateInterfaceInput takes them: each
// field only when the operator moved it, so an untouched tunnel's PATCH carries
// none and nothing is reset. The expiry is compared to the minute, the
// resolution the datetime field offers. xray-native only.
export function quotaUpdate(input, iface) {
  const out = {}
  const wantBytes = Number(input.dataLimitGb) > 0 ? Math.round(Number(input.dataLimitGb) * GiB) : 0
  if (wantBytes !== (iface.dataLimitBytes || 0)) out.dataLimitBytes = wantBytes
  const want = input.resetCycle && input.resetCycle !== 'none' ? input.resetCycle : 'none'
  const had = iface.resetCycle && iface.resetCycle !== 'none' ? iface.resetCycle : 'none'
  if (want !== had) out.resetCycle = want
  if (!!input.preserveClientTraffic !== !!iface.preserveClientTraffic) out.preserveClientTraffic = !!input.preserveClientTraffic
  // The expiry is a day, compared as one: an untouched date sends nothing,
  // a cleared one sends zero.
  if ((input.expiresAt || '') !== dayOf(iface.expiresAt)) out.expiresAtMs = endOfDayMs(input.expiresAt)
  return out
}

// A new interface as the server's CreateInterfaceInput takes it.
export function createPayload(input) {
  const p = input.protocol
  // A native xray inbound -- and every sing-box inbound -- just listens on a
  // port; its subnet, MTU, DNS and NAT device are overlay bookkeeping the server
  // fills itself, so the form does not send them. Every overlay protocol carries
  // the overlay the operator set.
  const overlay = p === 'xray-native' || isSingboxProtocol(p)
    ? {}
    : { subnet: input.subnet, mtu: Number(input.mtu), dns: input.dns, natInterface: input.natInterface }
  return {
    name: input.name,
    protocol: p,
    listenPort: Number(input.listenPort),
    endpointHost: input.endpointHost,
    ...overlay,
    mode: input.mode,
    nodeId: input.nodeId,
    enabled: input.enabled,
    // Each protocol's own, only on that protocol: the server refuses them
    // elsewhere rather than ignoring them.
    ...(p === 'openvpn' && input.transport ? { transport: input.transport } : {}),
    ...(p === 'l2tp' && input.psk ? { psk: input.psk } : {}),
    ...(p === 'l2tp' && input.l2tpPlain ? { l2tpPlain: true } : {}),
    ...(p === 'ikev2' ? { ikev2Modes: input.ikev2Modes } : {}),
    ...(p === 'openconnect' ? { openconnect: ocPayload(input.oc) } : {}),
    ...(p === 'xray-native' ? { xrayNative: xrayPayload(input.xray), ...quotaPayload(input) } : {}),
    // The sing-box engine's own protocols, each on its own field, with the same
    // allowance and lifetime the native xray inbound carries -- they meter the
    // same way, through the generic self-metered path.
    ...(p === 'hysteria2' ? { hysteria2: hysteria2Payload(input.hysteria2), ...quotaPayload(input) } : {}),
    ...(p === 'tuic' ? { tuic: tuicPayload(input.tuic), ...quotaPayload(input) } : {}),
    ...(p === 'anytls' ? { anytls: anytlsPayload(input.anytls), ...quotaPayload(input) } : {}),
    ...(p === 'shadowtls' ? { shadowtls: shadowtlsPayload(input.shadowtls), ...quotaPayload(input) } : {}),
    // MASQUE is served by its own engine, overlay-addressed like WireGuard (so
    // it keeps the subnet above) yet self-metered, so it carries the same
    // allowance and lifetime the other self-metered inbounds do.
    ...(p === 'masque' ? { masque: masquePayload(input.masque), ...quotaPayload(input) } : {}),
    ...(p === 'wireguard' && wgTransportOf(input).transport !== 'udp' ? wgTransportOf(input) : {}),
    // The profile the form shows, as drawn for this server and perhaps
    // changed: what is created is what the operator saw.
    ...(p === 'wireguard' && input.mode === 'amnezia' ? (input.awg ? { awg: input.awg } : { awgLevel: input.awgLevel }) : {}),
    // Only when the operator set one: a bare tunnel keeps the defaults.
    ...(p === 'wireguard' && wgAdvancedNonEmpty(input.wgAdvanced) ? { wgAdvanced: wgAdvancedForSend(input.wgAdvanced) } : {}),
  }
}
