// How a tunnel reads in its list: its protocol and transport tags, what it is
// moving, the order the headers sort it in, the totals over the list, its row
// menu, and the shape it is exported in. Pure functions of the tunnels.
import { bytes } from '../format.js'
import { store, t } from '../store.js'

// What a tunnel carries its traffic over, as the table tags it: OpenVPN's
// choice, PPTP's TCP (its data is GRE), OpenConnect's TLS on TCP with DTLS
// on UDP beside it, WireGuard's stealth transport beside its UDP, and UDP
// for the rest. A 3x-ui inbound shows what it is
// there: VLESS over TCP with Reality, say.
export function protoTag(i) {
  // A native xray inbound reads as its own protocol -- VLESS, VMess, Trojan or
  // Shadowsocks -- not the generic "xray-native", so a panel holder tells one
  // row from the next at a glance, the way the sing-box protocols already do.
  if (i.protocol === 'xray-native') return i.xray?.variant || 'xray'
  return i.protocol === 'xray' ? (i.xui?.kind || 'xray') : i.protocol
}
export function transportTag(i) {
  if (i.protocol === 'xray') {
    const net = (i.xui?.network || 'tcp').toUpperCase()
    const sec = i.xui?.security && i.xui.security !== 'none' ? ' · ' + i.xui.security : ''
    return net + sec
  }
  // Native xray listens on TCP by default -- VLESS/Reality, VMess, Shadowsocks
  // all ride TCP; only mKCP and QUIC are UDP. It was falling through to the UDP
  // catch-all below and tagging every native inbound "UDP", which is wrong.
  if (i.protocol === 'xray-native') {
    const net = xrayNet(i.xray?.transport)
    const sec = i.xray?.security && i.xray.security !== 'none' ? ' · ' + i.xray.security : ''
    return net + sec
  }
  if (i.protocol === 'openvpn') return (i.openvpn?.transport || 'udp').toUpperCase()
  if (i.protocol === 'pptp') return 'TCP'
  if (i.protocol === 'openconnect') return i.openconnect?.dtls ? 'TCP + UDP' : 'TCP'
  // The sing-box engine's protocols: AnyTLS and ShadowTLS ride TLS over TCP;
  // Hysteria2, TUIC and MASQUE are QUIC over UDP.
  if (i.protocol === 'anytls' || i.protocol === 'shadowtls') return 'TCP'
  if (i.protocol === 'hysteria2' || i.protocol === 'tuic' || i.protocol === 'masque') return 'UDP'
  // WireGuard with a stealth transport is on plain UDP and that one both.
  if (i.protocol === 'wireguard' && i.stealth?.transport) return 'UDP + ' + i.stealth.transport
  return 'UDP'
}

// xrayNet maps a native-xray stream transport to how it reads on the wire.
// Most are TCP; mKCP and QUIC are the UDP-based ones.
function xrayNet(transport) {
  switch ((transport || 'tcp').toLowerCase()) {
    case 'kcp':
    case 'mkcp':
      return 'mKCP'
    case 'quic':
      return 'QUIC'
    case 'grpc':
      return 'gRPC'
    case 'ws':
      return 'WS'
    case 'httpupgrade':
      return 'HTTPUpgrade'
    case 'xhttp':
    case 'splithttp':
      return 'XHTTP'
    case 'raw':
    case 'tcp':
      return 'TCP'
    default:
      return (transport || 'tcp').toUpperCase()
  }
}

// What a tunnel's files are moving right now, each way; the server leaves
// it out while they move nothing.
export function speedOf(i) {
  return i.speed ? (i.speed.up || 0) + (i.speed.down || 0) : 0
}
export const speedActive = (i) => speedOf(i) > 0
export function speedText(i) {
  const rate = (v) => `${bytes(v || 0, store.locale)}/s`
  return `↑ ${rate(i.speed.up)} / ↓ ${rate(i.speed.down)}`
}

export const cmpText = (a, b) => String(a || '').localeCompare(String(b || ''), undefined, { numeric: true, sensitivity: 'base' })
const sorters = {
  id: (a, b) => a.id - b.id,
  remark: (a, b) => cmpText(a.name, b.name),
  node: (a, b) => cmpText(a.nodeName, b.nodeName),
  port: (a, b) => a.listenPort - b.listenPort,
  protocol: (a, b) => cmpText(a.protocol, b.protocol),
  clients: (a, b) => (a.clients || 0) - (b.clients || 0),
  traffic: (a, b) => (a.usedBytes || 0) - (b.usedBytes || 0),
  speed: (a, b) => speedOf(a) - speedOf(b),
  expiry: () => 0,
}

// Their sortable headers. A click goes ascending, another descending, a
// third back to the order the server gave, exactly as Ant's Table cycles.
export function nextSort(cur, key) {
  if (cur.key !== key) return { key, dir: 'asc' }
  if (cur.dir === 'asc') return { key, dir: 'desc' }
  return { key: '', dir: '' }
}
export function sortRows(rows, { key, dir }) {
  if (!key || !sorters[key]) return rows
  const out = [...rows].sort(sorters[key])
  return dir === 'desc' ? out.reverse() : out
}

// The strip the classic panel puts above its inbound table: what the whole
// set is carrying.
export function totals(list) {
  const sum = (f) => list.reduce((a, i) => a + (i[f] || 0), 0)
  return {
    used: sum('usedBytes'), up: sum('upBytes'), down: sum('downBytes'), clients: sum('clients'),
    devices: sum('devices'), allocated: sum('allocated'), capacity: sum('capacity'), count: list.length,
  }
}

// Their row menu, item for item: what the classic panel shows for an inbound
// that carries many customers (every one of ours does). Restart is the one
// addition; a kernel tunnel can be bounced, an Xray inbound cannot.
export function rowItems(i) {
  const items = [
    { key: 'urls', icon: 'ExportOutlined', label: t('iface.menu.exportUrls') },
    { key: 'export', icon: 'CopyOutlined', label: t('iface.menu.exportInbound') },
    { key: 'reset', icon: 'RetweetOutlined', label: t('outbound.resetTraffic') },
    { key: 'clone', icon: 'BlockOutlined', label: t('interface.clone') },
    { key: 'restart', icon: 'ReloadOutlined', label: t('interface.restart') },
    { key: 'attachExisting', icon: 'UsergroupAddOutlined', label: t('iface.menu.attachExisting') },
  ]
  if (i.protocol === 'openvpn') items.splice(2, 0, { key: 'profile', icon: 'ExportOutlined', label: t('interface.downloadProfile') })
  if (i.clients > 0) {
    items.push(
      { key: 'attachTo', icon: 'UsergroupAddOutlined', label: t('iface.menu.attachTo') },
      { key: 'detach', icon: 'UsergroupDeleteOutlined', label: t('iface.menu.detachClients') },
      { key: 'group', icon: 'TagsOutlined', label: t('iface.menu.addToGroup') },
      { divider: true },
      { key: 'delAll', icon: 'UsergroupDeleteOutlined', label: t('iface.menu.delAllClients'), danger: true },
    )
  } else {
    items.push({ divider: true })
  }
  items.push({ key: 'delete', icon: 'DeleteOutlined', label: t('action.delete'), danger: true })
  // A 3x-ui inbound is changed on its own panel: here it only holds
  // customers, and is deleted only once it is gone there.
  if (i.protocol === 'xray') {
    const keep = new Set(['urls', 'attachExisting', 'attachTo', 'detach', 'group', 'delAll'])
    if (i.xui?.gone) keep.add('delete')
    return items.filter((m) => m.divider || keep.has(m.key))
  }
  return items
}

// The General Actions menu over the list.
export function generalItems() {
  return [
    { key: 'import', icon: 'ImportOutlined', label: t('iface.menu.import') },
    { key: 'export', icon: 'ExportOutlined', label: t('iface.menu.exportUrls') },
    { key: 'exportAll', icon: 'CopyOutlined', label: t('iface.menu.exportAll') },
    { key: 'resetAll', icon: 'ReloadOutlined', label: t('iface.menu.resetAll') },
  ]
}

// Export: the tunnel as the JSON the API creates one from -- what "Import an
// Interface" reads back, field for field. The stored AmneziaWG and OpenVPN
// blocks are not part of it: the create call takes neither, refuses a field
// it does not know, and makes both afresh; the transport, the one part of
// them it does take, travels on its own.
export function exportable(i) {
  return {
    name: i.name, protocol: i.protocol, enabled: i.enabled, listenPort: i.listenPort, subnet: i.subnet,
    endpointHost: i.endpointHost, mtu: i.mtu, dns: i.dns, natInterface: i.natInterface, mode: i.mode,
    transport: i.protocol === 'openvpn' && i.openvpn?.transport ? i.openvpn.transport : undefined,
    // Top level, as the API takes it: a tunnel made from this keeps the key
    // every device already has.
    psk: i.protocol === 'l2tp' ? i.l2tp?.psk : undefined,
    l2tpPlain: i.protocol === 'l2tp' && i.l2tp?.allowPlain ? true : undefined,
    ...(i.protocol === 'wireguard' && i.stealth?.transport ? { transport: i.stealth.transport, transportPort: i.stealth.port } : {}),
    // anchor's, drift's, relay's or bare's name, path and decoy travel too;
    // its keys do not, and a tunnel made from this draws its own.
    ...(i.protocol === 'wireguard' && hasWsFields(i.stealth?.transport) ? { transportWs: wsPayload(wsOf(i.stealth)) } : {}),
    // The ways into an IKEv2 tunnel, and an OpenConnect tunnel's settings
    // with its camouflage secret, which every device's link carries, so a
    // tunnel made from this lets the same devices in the same way.
    ...(i.protocol === 'ikev2' && i.ikev2 ? { ikev2Modes: ikev2ModesOf(i.ikev2) } : {}),
    ...(i.protocol === 'openconnect' && i.openconnect ? { openconnect: ocPayload(i.openconnect) } : {}),
    ...(i.protocol === 'wireguard' && i.wgAdvanced && Object.keys(i.wgAdvanced).length ? { wgAdvanced: i.wgAdvanced } : {}),
  }
}

// An IKEv2 tunnel's ways in, as the create call names them.
const IKEV2_MODES = ['mschapv2', 'psk', 'rsa', 'eap-tls']
export function ikev2ModesOf(p) {
  const on = { mschapv2: p?.mschapv2, psk: p?.psk, rsa: p?.rsa, 'eap-tls': p?.eapTls }
  return IKEV2_MODES.filter((m) => on[m])
}

// What an OpenConnect tunnel's form sends: a secret left empty is drawn by
// the server.
export function ocPayload(oc) {
  if (!oc) return undefined
  const out = { dtls: !!oc.dtls, camouflage: !!oc.camouflage, usePanelCert: !!oc.usePanelCert }
  if ((oc.camouflageSecret || '').trim()) out.camouflageSecret = oc.camouflageSecret.trim()
  return out
}

// The protocols the panel's own sing-box engine serves. They listen on a port
// like the native xray inbound and carry no overlay subnet, so the form treats
// them the same way: no subnet, MTU, DNS or NAT device.
export const SINGBOX_PROTOCOLS = ['hysteria2', 'tuic', 'anytls', 'shadowtls']
export const isSingboxProtocol = (p) => SINGBOX_PROTOCOLS.includes(p)

// A sing-box inbound's TLS face as the form sends it (model.SingboxTLS). The
// certificate and key are the panel's to draw in the self mode, so only the
// server name and the cert mode -- and, in the file or inline modes, the
// material the operator supplies -- travel. ShadowTLS has no TLS block of its
// own (it relays a real site's handshake), so this is for Hysteria2, TUIC and
// AnyTLS.
export function singboxTlsPayload(t) {
  const out = {}
  const sni = (t?.serverName || '').trim()
  if (sni) out.serverName = sni
  // The advanced TLS handshake fields, left to sing-box's own defaults when
  // untouched: the offered ALPN, the TLS version bounds and the TLS 1.2 cipher
  // set. ALPN and the cipher list are comma or space separated.
  const csv = (s) => (s || '').split(/[,\s]+/).map((v) => v.trim()).filter(Boolean)
  const alpn = csv(t?.alpn)
  if (alpn.length) out.alpn = alpn
  if ((t?.minVersion || '').trim()) out.minVersion = t.minVersion.trim()
  if ((t?.maxVersion || '').trim()) out.maxVersion = t.maxVersion.trim()
  const ciphers = csv(t?.cipherSuites)
  if (ciphers.length) out.cipherSuites = ciphers
  const mode = t?.certMode || 'self'
  if (mode !== 'self') out.certMode = mode
  if (mode === 'file') {
    out.certPath = (t?.certPath || '').trim()
    out.keyPath = (t?.keyPath || '').trim()
  } else if (mode === 'inline') {
    out.cert = (t?.cert || '').trim()
    out.key = (t?.key || '').trim()
  }
  return out
}

// A Hysteria2 inbound as the form sends it (model.Hysteria2Params). The TLS
// certificate and the salamander obfs password are the panel's to draw, so they
// are not sent; everything the operator chose is.
export function hysteria2Payload(h) {
  const out = { tls: singboxTlsPayload(h?.tls) }
  if (h?.obfs?.type === 'salamander' || h?.obfs?.type === 'gecko') {
    out.obfs = { type: h.obfs.type }
    if ((h.obfs.password || '').trim()) out.obfs.password = h.obfs.password.trim()
    // The packet-size shaping is gecko's alone.
    if (h.obfs.type === 'gecko') {
      if (num(h.obfs.minPacketSize) !== undefined) out.obfs.minPacketSize = num(h.obfs.minPacketSize)
      if (num(h.obfs.maxPacketSize) !== undefined) out.obfs.maxPacketSize = num(h.obfs.maxPacketSize)
    }
  }
  const mt = h?.masquerade?.type
  if (mt === 'proxy') out.masquerade = { type: 'proxy', url: (h.masquerade.url || '').trim() }
  else if (mt === 'file') out.masquerade = { type: 'file', directory: (h.masquerade.directory || '').trim() }
  else if (mt === 'string') {
    out.masquerade = { type: 'string' }
    if (num(h.masquerade.status) !== undefined) out.masquerade.status = num(h.masquerade.status)
    if ((h.masquerade.content || '').trim()) out.masquerade.content = h.masquerade.content.trim()
    const headers = parseHeaderLines(h.masquerade.headersText)
    if (Object.keys(headers).length) out.masquerade.headers = headers
  }
  if (h?.ignoreClientBandwidth) out.ignoreClientBandwidth = true
  else {
    if (num(h?.upMbps) !== undefined) out.upMbps = num(h.upMbps)
    if (num(h?.downMbps) !== undefined) out.downMbps = num(h.downMbps)
  }
  if (h?.bbrProfile) out.bbrProfile = h.bbrProfile
  return out
}

// parseHeaderLines turns a "Name: value" per-line block into a header object,
// splitting each line on the first colon and dropping blank or keyless lines.
export function parseHeaderLines(text) {
  const out = {}
  for (const line of (text || '').split(/\r?\n/)) {
    const i = line.indexOf(':')
    if (i < 0) continue
    const name = line.slice(0, i).trim()
    if (!name) continue
    out[name] = line.slice(i + 1).trim()
  }
  return out
}

// A TUIC inbound as the form sends it (model.TUICParams). The device's UUID and
// password are per-account; the inbound carries the cover TLS and the tuning.
export function tuicPayload(t) {
  const out = { tls: singboxTlsPayload(t?.tls) }
  if (t?.congestionControl) out.congestionControl = t.congestionControl
  if (t?.udpRelayMode) out.udpRelayMode = t.udpRelayMode
  if (t?.zeroRttHandshake) out.zeroRttHandshake = true
  if (num(t?.heartbeatSeconds) !== undefined) out.heartbeatSeconds = num(t.heartbeatSeconds)
  if (num(t?.authTimeoutSeconds) !== undefined) out.authTimeoutSeconds = num(t.authTimeoutSeconds)
  return out
}

// An AnyTLS inbound as the form sends it (model.AnyTLSParams). The padding
// scheme is one rule per line; empty leaves sing-box's built-in default.
export function anytlsPayload(a) {
  const out = { tls: singboxTlsPayload(a?.tls) }
  const lines = (a?.paddingScheme || '').split(/\r?\n/).map((l) => l.trim()).filter(Boolean)
  if (lines.length) out.paddingScheme = lines
  return out
}

// A ShadowTLS inbound as the form sends it (model.ShadowTLSParams). The cover
// password and the inner Shadowsocks server key are the panel's to draw, so the
// operator sets only the handshake target and the inner cipher.
export function shadowtlsPayload(s) {
  const out = { handshake: {} }
  if ((s?.handshake?.server || '').trim()) out.handshake.server = s.handshake.server.trim()
  if (num(s?.handshake?.port) !== undefined) out.handshake.port = num(s.handshake.port)
  if (s?.method) out.method = s.method
  if (s?.wildcardSni && s.wildcardSni !== 'off') out.wildcardSni = s.wildcardSni
  if (s?.relaxedMode) out.relaxedMode = true
  const perSni = (s?.handshakeForServerName || [])
    .map((h) => {
      const row = { serverName: (h.serverName || '').trim() }
      if ((h.server || '').trim()) row.server = h.server.trim()
      if (num(h.port) !== undefined) row.port = num(h.port)
      return row
    })
    .filter((h) => h.serverName)
  if (perSni.length) out.handshakeForServerName = perSni
  return out
}

// A MASQUE inbound as the form sends it (model.MASQUEParams). MASQUE is served
// by the panel's own MASQUE engine, separate from sing-box, but its TLS face has
// the same shape, so the sing-box TLS builder renders it. The certificate is the
// panel's to draw in the self mode; only the server name and cert mode -- and,
// in the file or inline modes, the operator's own material -- travel.
export function masquePayload(m) {
  return { tls: singboxTlsPayload(m?.tls) }
}

// A comma/space/newline separated list, trimmed and emptied of blanks.
const list = (s) => (s || '').split(/[,\s]+/).map((v) => v.trim()).filter(Boolean)
// "Key: Value" lines to a header map; the first colon splits each line.
const headerMap = (s) => {
  const out = {}
  for (const line of (s || '').split(/\r?\n/)) {
    const i = line.indexOf(':')
    if (i < 0) continue
    const k = line.slice(0, i).trim()
    const v = line.slice(i + 1).trim()
    if (k) out[k] = v
  }
  return out
}
// A number from a form string, or undefined so an empty box writes nothing.
const num = (s) => {
  const n = parseInt(String(s ?? '').trim(), 10)
  return Number.isFinite(n) && String(s).trim() !== '' ? n : undefined
}

// A raw-JSON textarea folded to the json.RawMessage the server field expects.
// Empty sends nothing. Valid JSON goes as the parsed value so it travels as
// JSON, not a quoted string; invalid text goes verbatim so the server rejects it
// with a message rather than the form swallowing it silently.
function rawJson(text) {
  const s = (text || '').trim()
  if (!s) return undefined
  try {
    return JSON.parse(s)
  } catch {
    return s
  }
}

// The operator's raw per-section overrides, as model.XrayRaw. Each section is
// sent only when filled; an all-empty raw block is omitted entirely, so an
// untouched inbound stays byte-identical.
function rawPayload(x) {
  const r = x?.raw || {}
  const out = {}
  const settings = rawJson(r.settings)
  const stream = rawJson(r.stream)
  const sniffing = rawJson(r.sniffing)
  if (settings !== undefined) out.settings = settings
  if (stream !== undefined) out.stream = stream
  if (sniffing !== undefined) out.sniffing = sniffing
  return Object.keys(out).length ? out : undefined
}

// The socket options the form carries, emitted only when the operator turned
// sockopt on and set something; a zero sockopt writes nothing, so an inbound
// that never touched it is byte-identical.
function sockoptPayload(so) {
  if (!so || !so.on) return undefined
  const out = {}
  if (so.acceptProxyProtocol) out.acceptProxyProtocol = true
  if (so.tcpFastOpen) out.tcpFastOpen = true
  if (num(so.mark) !== undefined) out.mark = num(so.mark)
  if (so.tproxy) out.tproxy = so.tproxy
  if (so.tcpMptcp) out.tcpMptcp = true
  if (so.domainStrategy) out.domainStrategy = so.domainStrategy
  if ((so.dialerProxy || '').trim()) out.dialerProxy = so.dialerProxy.trim()
  if (num(so.tcpKeepAliveIdle) !== undefined) out.tcpKeepAliveIdle = num(so.tcpKeepAliveIdle)
  if (num(so.tcpKeepAliveInterval) !== undefined) out.tcpKeepAliveInterval = num(so.tcpKeepAliveInterval)
  if (num(so.tcpUserTimeout) !== undefined) out.tcpUserTimeout = num(so.tcpUserTimeout)
  if (so.tcpcongestion) out.tcpcongestion = so.tcpcongestion
  if (so.v6only) out.v6only = true
  if ((so.interface || '').trim()) out.interface = so.interface.trim()
  if (num(so.tcpMaxSeg) !== undefined) out.tcpMaxSeg = num(so.tcpMaxSeg)
  return Object.keys(out).length ? out : undefined
}

// The extra stream tuning the form carries, folded to model.XrayStream and
// emitted only where a field is set. Each knob is kept to the transports it
// belongs to, so switching transport never carries a stale setting across.
function streamPayload(x, transport) {
  const st = x?.stream || {}
  const out = {}
  if (['tcp', 'ws', 'httpupgrade'].includes(transport) && st.proxyProtocol) out.proxyProtocol = true
  if (transport === 'tcp' && st.tcpHeaderHttp) {
    out.tcpHeaderHttp = true
    const host = list(st.httpHost)
    const path = list(st.httpPath)
    if (host.length) out.httpHost = host
    if (path.length) out.httpPath = path
  }
  if (['ws', 'httpupgrade'].includes(transport)) {
    const hdrs = headerMap(st.wsHeaders)
    if (Object.keys(hdrs).length) out.wsHeaders = hdrs
  }
  if (transport === 'ws' && num(st.heartbeat) !== undefined) out.heartbeat = num(st.heartbeat)
  if (transport === 'grpc') {
    if (st.grpcMultiMode) out.grpcMultiMode = true
    if ((st.grpcAuthority || '').trim()) out.grpcAuthority = st.grpcAuthority.trim()
  }
  if (transport === 'kcp') {
    if (num(st.kcpMtu) !== undefined) out.kcpMtu = num(st.kcpMtu)
    if (num(st.kcpTti) !== undefined) out.kcpTti = num(st.kcpTti)
    if (num(st.kcpUp) !== undefined) out.kcpUp = num(st.kcpUp)
    if (num(st.kcpDown) !== undefined) out.kcpDown = num(st.kcpDown)
    if (st.kcpCongestion) out.kcpCongestion = true
  }
  if (transport === 'xhttp') {
    const extra = rawJson(st.xhttpExtra)
    if (extra !== undefined) out.xhttpExtra = extra
  }
  const sock = sockoptPayload(x?.sockopt)
  if (sock) out.sockopt = sock
  return Object.keys(out).length ? out : undefined
}

// The sniffing policy the form carries, as model.XraySniffing. Emitted only
// when sniffing is on; destOverride lists the checked protocols.
function sniffingPayload(x) {
  if (!x?.sniffing) return undefined
  const sn = x.sniffOpts || {}
  const over = []
  if (sn.overHttp) over.push('http')
  if (sn.overTls) over.push('tls')
  if (sn.overQuic) over.push('quic')
  if (sn.overFakedns) over.push('fakedns')
  const out = { enabled: true }
  if (over.length) out.destOverride = over
  if (sn.metadataOnly) out.metadataOnly = true
  if (sn.routeOnly) out.routeOnly = true
  const dom = list(sn.domainsExcluded)
  const ips = list(sn.ipsExcluded)
  if (dom.length) out.domainsExcluded = dom
  if (ips.length) out.ipsExcluded = ips
  return out
}

// The fallback list the form carries, as []model.XrayFallback. Each row keeps
// only its set fields; a row with no destination is dropped.
function fallbacksPayload(x) {
  const rows = (x?.fallbacks || []).map((f) => {
    const out = {}
    if ((f.name || '').trim()) out.name = f.name.trim()
    if ((f.alpn || '').trim()) out.alpn = f.alpn.trim()
    if ((f.path || '').trim()) out.path = f.path.trim()
    if ((f.dest || '').trim()) out.dest = f.dest.trim()
    if (num(f.xver) !== undefined) out.xver = num(f.xver)
    return out
  }).filter((f) => f.dest)
  return rows.length ? rows : undefined
}

// The external-proxy fronts the form carries, as []model.XrayExternalProxy.
// Each row keeps only its set fields; a row with no destination is dropped, so a
// half-filled row never reaches the server.
function externalProxyPayload(x) {
  const rows = (x?.externalProxy || []).map((e) => {
    const out = { dest: (e.dest || '').trim() }
    if (num(e.port) !== undefined) out.port = num(e.port)
    if (e.forceTls === 'none' || e.forceTls === 'tls') out.forceTls = e.forceTls
    if ((e.remark || '').trim()) out.remark = e.remark.trim()
    if ((e.sni || '').trim()) out.sni = e.sni.trim()
    if ((e.fp || '').trim()) out.fp = e.fp.trim()
    const alpn = (e.alpn || '').split(/[,\s]+/).map((s) => s.trim()).filter(Boolean)
    if (alpn.length) out.alpn = alpn
    return out
  }).filter((e) => e.dest)
  return rows.length ? rows : undefined
}

// A native xray inbound as the server's model.XrayParams takes it. The panel
// draws a Reality inbound's keys, so the form sends only the site Reality
// borrows a handshake from, as the dest and the one server name. A flow is
// VLESS's alone, and rides TCP where xtls-rprx-vision belongs.
// subPayload is the inbound's subscription presentation, emitted only for a
// non-default field so an untouched inbound carries no sub block: the
// share-address strategy (and its custom host), the sort order, and the
// exclude flag.
function subPayload(x) {
  const sub = {}
  const strat = x?.shareAddrStrategy || 'node'
  if (strat !== 'node') sub.addrStrategy = strat
  if (strat === 'custom') {
    const a = (x?.shareAddr || '').trim()
    if (a) sub.addr = a
  }
  const sort = num(x?.subSortIndex)
  if (sort !== undefined && sort !== 0) sub.sortIndex = sort
  if (x?.excludeFromSub) sub.exclude = true
  return Object.keys(sub).length ? sub : null
}

// The port-allocation policy the form carries, as model.XrayAllocate. Emitted
// only when a strategy is chosen; "random" carries its span controls, "always"
// (the explicit single port) carries only the strategy. The server fills the
// panel's defaults for a random span left blank.
function allocatePayload(x) {
  const strat = (x?.allocateStrategy || '').trim()
  if (strat !== 'always' && strat !== 'random') return undefined
  const out = { strategy: strat }
  if (strat === 'random') {
    if (num(x?.allocateRefresh) !== undefined) out.refresh = num(x.allocateRefresh)
    if (num(x?.allocateConcurrency) !== undefined) out.concurrency = num(x.allocateConcurrency)
  }
  return out
}

export function xrayPayload(x) {
  const variant = x?.variant || 'vless'
  // Shadowsocks carries its own encryption over plain TCP: no transport
  // security, and a cipher instead. The panel draws the keys.
  if (variant === 'shadowsocks') {
    const ss = { variant, transport: 'tcp', security: 'none', method: x?.method || '2022-blake3-aes-128-gcm' }
    if ((x?.listen || '').trim()) ss.listen = x.listen.trim()
    if (x?.ssNetwork && x.ssNetwork !== 'tcp,udp') ss.ssNetwork = x.ssNetwork
    if (x?.ivCheck) ss.ivCheck = true
    const stream = streamPayload(x, 'tcp')
    if (stream) ss.stream = stream
    const sniff = sniffingPayload(x)
    if (sniff) ss.sniffingOpts = sniff
    const raw = rawPayload(x)
    if (raw) ss.raw = raw
    const alloc = allocatePayload(x)
    if (alloc) ss.allocate = alloc
    const eps = externalProxyPayload(x)
    if (eps) ss.externalProxy = eps
    const sub = subPayload(x)
    if (sub) ss.sub = sub
    return ss
  }
  const transport = x?.transport || 'tcp'
  const security = x?.security || 'reality'
  const out = { variant, transport, security }
  // The single bind address, when the operator pinned one; empty binds every IP.
  if ((x?.listen || '').trim()) out.listen = x.listen.trim()
  // A comma or space separated list, trimmed; the first is the handshake's.
  const sites = (x?.site || '').split(/[,\s]+/).map((s) => s.trim()).filter(Boolean)
  if (security === 'reality') {
    out.fingerprint = x?.fingerprint || 'chrome'
    out.reality = { dest: sites[0] ? `${sites[0]}:443` : '', serverNames: sites }
    const spx = (x?.spiderX || '').trim()
    if (spx) out.reality.spiderX = spx
    if (x?.realityShow) out.reality.show = true
    if (num(x?.realityXver) !== undefined) out.reality.xver = num(x.realityXver)
    if ((x?.minClientVer || '').trim()) out.reality.minClientVer = x.minClientVer.trim()
    if ((x?.maxClientVer || '').trim()) out.reality.maxClientVer = x.maxClientVer.trim()
    if (num(x?.maxTimeDiff) !== undefined) out.reality.maxTimeDiff = num(x.maxTimeDiff)
    // The panel draws the ML-DSA-65 pair; the form sends only that it is on.
    if (x?.realityPq) out.reality.postQuantum = true
  } else if (security === 'tls') {
    out.fingerprint = x?.fingerprint || 'chrome'
    const usePanelCert = x?.usePanelCert !== false
    // Its own field: the Reality site is another site's name, and a link
    // that asks this inbound for it is refused by every app that checks.
    out.tls = { usePanelCert, serverName: (x?.tlsServerName || '').trim() }
    const alpn = (x?.alpn || '').split(/[,\s]+/).map((s) => s.trim()).filter(Boolean)
    if (alpn.length) out.tls.alpn = alpn
    // The panel draws the ECH key pair; the form sends only that it is on and
    // the cover name a client shows in the clear.
    if (x?.ech) out.tls.ech = { on: true, publicName: (x?.echPublicName || '').trim() }
    // An operator certificate: inline PEM, or paths xray reads from the server.
    if (!usePanelCert) {
      if (x?.certMode === 'file') {
        if ((x?.certFile || '').trim()) out.tls.certFile = x.certFile.trim()
        if ((x?.keyFile || '').trim()) out.tls.keyFile = x.keyFile.trim()
      } else {
        if ((x?.cert || '').trim()) out.tls.cert = x.cert.trim()
        if ((x?.key || '').trim()) out.tls.key = x.key.trim()
      }
    }
    if ((x?.tlsMinVersion || '').trim()) out.tls.minVersion = x.tlsMinVersion
    if ((x?.tlsMaxVersion || '').trim()) out.tls.maxVersion = x.tlsMaxVersion
    if ((x?.tlsCipherSuites || '').trim()) out.tls.cipherSuites = x.tlsCipherSuites.trim()
    if (x?.tlsRejectUnknownSni) out.tls.rejectUnknownSni = true
    if (num(x?.ocspStapling) !== undefined) out.tls.ocspStapling = num(x.ocspStapling)
    if (x?.buildChain) out.tls.buildChain = true
  }
  // The vision flow is VLESS's over raw TCP with a real TLS layer, unless the
  // operator turned it off for a client that cannot speak it.
  if (variant === 'vless' && security !== 'none' && transport === 'tcp') {
    if (x?.disableFlow) out.disableFlow = true
    else out.flow = 'xtls-rprx-vision'
  }
  if (['ws', 'httpupgrade', 'xhttp'].includes(transport)) {
    out.path = (x?.path || '').trim()
    out.host = (x?.host || '').trim()
  }
  if (transport === 'xhttp' && x?.xhttpMode) out.xhttpMode = x.xhttpMode
  const sniff = sniffingPayload(x)
  if (sniff) out.sniffingOpts = sniff
  // The panel draws the keys; the form sends only that it is on.
  if (variant === 'vless' && x?.vlessEnc) out.vlessEnc = { on: true }
  if (transport === 'grpc') out.serviceName = (x?.serviceName || '').trim()
  // A fallback is a raw-TCP handoff: VLESS or Trojan over tcp only. The ordered
  // list wins; an inbound still carrying only the single FallbackDest keeps it.
  if ((variant === 'vless' || variant === 'trojan') && transport === 'tcp') {
    const fbs = fallbacksPayload(x)
    if (fbs) out.fallbacks = fbs
    else {
      const dest = (x?.fallbackDest || '').trim()
      if (dest) out.fallbackDest = dest
    }
  }
  if (transport === 'kcp') {
    out.headerType = x?.headerType || 'none'
    const seed = (x?.seed || '').trim()
    if (seed) out.seed = seed
  }
  const stream = streamPayload(x, transport)
  if (stream) out.stream = stream
  // Routing. "" (off) sends nothing, so an inbound that follows no policy stays
  // byte-identical to before. "global" has the panel's own routing overlaid at
  // sync time; "custom" keeps the inbound's own stored routing as it is (the
  // per-inbound rule editor is not in the form yet). Geo rides with either, so
  // a beginner can let the agent fetch the geo files and an expert can place
  // their own.
  const mode = x?.routingMode || ''
  if (mode === 'global' || mode === 'custom') {
    out.routingMode = mode
    const geoMode = x?.geoMode === 'auto' ? 'auto' : 'manual'
    out.geo = { mode: geoMode }
    const src = (x?.geoSource || '').trim()
    if (geoMode === 'auto' && src) out.geo.source = src
    if (mode === 'custom' && x?.routing) out.routing = x.routing
  }
  const raw = rawPayload(x)
  if (raw) out.raw = raw
  const alloc = allocatePayload(x)
  if (alloc) out.allocate = alloc
  const eps = externalProxyPayload(x)
  if (eps) out.externalProxy = eps
  const sub = subPayload(x)
  if (sub) out.sub = sub
  return out
}

// fronted says a WireGuard transport is behind the operator's web server:
// drift, relay, or bare without TLS.
export function fronted(transport) {
  return transport === 'drift' || transport === 'relay' || transport === 'mold' || transport === 'bare'
}

// proven says a WireGuard transport opens with a proof sealed to a key of
// its own, and so has a name, a path and a decoy: anchor, which is the
// server itself, or a fronted one.
export function proven(transport) {
  return transport === 'anchor' || fronted(transport)
}

// hasWsFields says a transport's settings travel in the form's ws block:
// the proven ones, and mirror, which carries its borrowed site there.
export function hasWsFields(transport) {
  return proven(transport) || transport === 'mirror'
}

// anchor's, drift's, relay's or bare's settings as the form holds them, from a
// tunnel's stealth block or none, with mirror's borrowed site. The
// transport's keys are the server's and never reach the form; bare's
// cookie name is no secret.
export function wsOf(stealth) {
  const s = hasWsFields(stealth?.transport) ? stealth : {}
  return {
    host: s.host || '',
    frontPort: s.frontPort || '',
    path: s.path || '',
    origin: s.origin || '',
    proxies: s.proxies || '',
    clientHeader: s.clientHeader || '',
    cookie: s.cookie || '',
    shape: shapePreset(s.shape),
    site: s.site || '',
    usePanelCert: !!s.usePanelCert,
    proxyProtocol: !!s.proxyProtocol,
  }
}

// shapePreset reads mold's stored shape object back to the preset name
// the form offers. The stored shape is a JSON string; anything unexpected is
// get-poll, the mildest.
export function shapePreset(shape) {
  let o = shape
  if (typeof shape === 'string') {
    if (!shape) return 'get-poll'
    try { o = JSON.parse(shape) } catch { return 'get-poll' }
  }
  const method = o?.up?.method, place = o?.up?.in, mode = o?.down?.mode
  if (method === 'POST' && place === 'body' && mode === 'sse') return 'post-stream'
  if (method === 'GET' && place === 'query' && mode === 'sse') return 'get-stream'
  if (method === 'PUT' && place === 'body' && mode === 'poll') return 'put-poll'
  return 'get-poll'
}

// What a WireGuard tunnel's form sends for anchor, drift, relay or bare: a
// path or a cookie left empty is drawn by the server, or kept when it has
// one.
export function wsPayload(ws) {
  return {
    host: (ws?.host || '').trim(),
    frontPort: Number(ws?.frontPort) || 0,
    path: (ws?.path || '').trim(),
    origin: (ws?.origin || '').trim(),
    proxies: (ws?.proxies || '').trim(),
    clientHeader: (ws?.clientHeader || '').trim(),
    cookie: (ws?.cookie || '').trim(),
    shape: (ws?.shape || '').trim(),
    site: (ws?.site || '').trim(),
    usePanelCert: !!ws?.usePanelCert,
    proxyProtocol: !!ws?.proxyProtocol,
  }
}
