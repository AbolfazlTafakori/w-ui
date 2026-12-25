<script setup>
// A tunnel's form, in the same dress as a customer's: Ant's labels with a
// question mark where there is more to say, rather than a paragraph under
// every field, and the settings only one protocol has gathered under that
// protocol's own heading.
import { computed, nextTick, ref, watch } from 'vue'
import XrayInboundForm from './XrayInboundForm.vue'
import XrayRoutingEditor from './XrayRoutingEditor.vue'
import SingboxTlsFields from './SingboxTlsFields.vue'
import { api } from '../lib/api.js'
import { store, t, notify } from '../lib/store.js'
import AntIcon from './AntIcon.vue'
import HelpTip from './HelpTip.vue'
import Toggle from './Toggle.vue'
import DateField from './DateField.vue'
import AwgEditor from './AwgEditor.vue'
import { fronted, proven, wsOf } from '../lib/interfaces/rows.js'
import { SINGBOX_GROUP, protocolChoice, singboxVariants, groupProtocols, resolveProtocol } from '../lib/interfaces/protocols.js'
import { freeDefaults } from '../lib/interfaces/defaults.js'
import { copyText } from '../lib/clipboard.js'

const props = defineProps({
  // When present the dialog edits that interface instead of creating one.
  iface: { type: Object, default: null },
  // The servers a tunnel can be placed on. Empty or one means there is nothing
  // to choose, and the field is not shown at all.
  nodes: { type: Array, default: () => [] },
  // The tunnels already on the panel, so a new one is offered a name, subnet
  // and port none of them has.
  existing: { type: Array, default: () => [] },
})
const emit = defineEmits(['close', 'submit'])

const editing = computed(() => !!props.iface)

// Whether a profile uses AmneziaWG 1.5 and 2.0: ranges, or packets before
// the handshake. It decides the kind of profile a new draw keeps to.
function usesAwg2(p) {
  if (!p) return false
  return [1, 2, 3, 4].some((n) => p[`h${n}Max`] > p[`h${n}`]) || [1, 2, 3, 4, 5].some((n) => p[`i${n}`])
}

const defaults = {
  wireguard: { name: 'wg0', listenPort: 51820, subnet: '10.66.0.0/16', mtu: 1420 },
  openvpn: { name: 'ovpn0', listenPort: 1194, subnet: '10.8.0.0/16', mtu: 1500 },
  // The standard port, which the clients built into the devices use; another
  // is redirected to it.
  l2tp: { name: 'l2tp0', listenPort: 1701, subnet: '10.77.0.0/16', mtu: 1400 },
  // TCP 1723, which every built-in client dials.
  pptp: { name: 'pptp0', listenPort: 1723, subnet: '10.78.0.0/16', mtu: 1400 },
  // UDP 500 and 4500, fixed as well.
  ikev2: { name: 'ike0', listenPort: 500, subnet: '10.79.0.0/16', mtu: 1400 },
  // Any port; 443, where it looks like the web, unless something holds it.
  openconnect: { name: 'oc0', listenPort: 443, subnet: '10.81.0.0/16', mtu: 1400 },
  // Native xray: VLESS behind Reality on 443, the common choice.
  'xray-native': { name: 'xray0', listenPort: 443, subnet: '10.90.0.0/16', mtu: 1420 },
  // The sing-box engine's protocols: each a single listener on 443, where it
  // hides behind QUIC or a cover handshake. They carry no overlay subnet, so the
  // subnet is placeholder bookkeeping the form never sends.
  hysteria2: { name: 'hy0', listenPort: 443, subnet: '10.91.0.0/16', mtu: 1420 },
  tuic: { name: 'tuic0', listenPort: 443, subnet: '10.92.0.0/16', mtu: 1420 },
  anytls: { name: 'anytls0', listenPort: 443, subnet: '10.93.0.0/16', mtu: 1420 },
  shadowtls: { name: 'stls0', listenPort: 443, subnet: '10.94.0.0/16', mtu: 1420 },
  // MASQUE is overlay-addressed like WireGuard: it carries a real subnet the
  // operator sets, and each device is handed an address from it.
  masque: { name: 'masque0', listenPort: 443, subnet: '10.95.0.0/16', mtu: 1280 },
}

// A native xray inbound as the form holds it: the panel draws the Reality keys,
// so the operator chooses only the transport, the security and the site Reality
// borrows a handshake from.
// The socket options a native inbound may carry, blank by default so an
// untouched inbound sends none. Numbers are kept as strings: an empty box reads
// as "xray's default", not as zero.
const XRAY_STREAM_DEFAULTS = () => ({
  proxyProtocol: false,
  tcpHeaderHttp: false, httpHost: '', httpPath: '',
  wsHeaders: '', heartbeat: '',
  grpcMultiMode: false, grpcAuthority: '',
  kcpMtu: '', kcpTti: '', kcpUp: '', kcpDown: '', kcpCongestion: false,
  xhttpExtra: '',
})
const XRAY_SOCKOPT_DEFAULTS = () => ({
  on: false,
  acceptProxyProtocol: false, tcpFastOpen: false, mark: '', tproxy: '',
  tcpMptcp: false, domainStrategy: '', dialerProxy: '',
  tcpKeepAliveIdle: '', tcpKeepAliveInterval: '', tcpUserTimeout: '',
  tcpcongestion: '', v6only: false, interface: '', tcpMaxSeg: '',
})
// The full sniffing policy. The four destOverride protocols are kept as
// booleans; http/tls/quic default on to match the old bare-toggle behaviour.
const XRAY_SNIFF_DEFAULTS = () => ({
  overHttp: true, overTls: true, overQuic: true, overFakedns: false,
  metadataOnly: false, routeOnly: false, domainsExcluded: '', ipsExcluded: '',
})
// One fallback row as the form holds it.
const xrayFallbackRow = () => ({ name: '', alpn: '', path: '', dest: '', xver: '' })
const xrayExternalProxyRow = () => ({ dest: '', port: '', forceTls: '', remark: '', sni: '', fp: '', alpn: '' })
// The operator's raw per-section overrides as the form holds them: three JSON
// textareas, each empty by default so an untouched inbound carries no raw block.
const XRAY_RAW_DEFAULTS = () => ({ settings: '', stream: '', sniffing: '' })
const XRAY_PQ_SITE = 'dl.google.com'
const XRAY_DEFAULTS = { variant: 'vless', transport: 'tcp', security: 'reality', listen: '', disableFlow: false, shareAddrStrategy: 'node', shareAddr: '', subSortIndex: 0, excludeFromSub: false, site: 'www.speedtest.net', tlsServerName: '', path: '', host: '', serviceName: '', usePanelCert: true, method: '2022-blake3-aes-128-gcm', fingerprint: 'chrome', alpn: '', spiderX: '', headerType: 'none', seed: '', fallbackDest: '', xhttpMode: 'auto', sniffing: false, vlessEnc: false, ech: false, echPublicName: '', routingMode: 'global', routing: null, geoMode: 'manual', geoSource: '', stream: XRAY_STREAM_DEFAULTS(), sockopt: XRAY_SOCKOPT_DEFAULTS(),
  // TLS detail beyond serverName/alpn/ECH: version bounds, cipher suites, the
  // operator certificate (inline PEM or file paths when the panel's own is off),
  // OCSP stapling and chain building. Blank by default.
  tlsMinVersion: '', tlsMaxVersion: '', tlsCipherSuites: '', tlsRejectUnknownSni: false,
  certMode: 'inline', cert: '', key: '', certFile: '', keyFile: '', ocspStapling: '', buildChain: false,
  // Reality detail beyond the SNI and spiderX: the handshake log, the PROXY
  // version in front of the target, the client-version bounds and clock skew.
  realityShow: false, realityPq: false, realityXver: '', minClientVer: '', maxClientVer: '', maxTimeDiff: '',
  // Shadowsocks network and replay check, and the full sniffing policy and
  // multi-fallback list.
  ssNetwork: 'tcp,udp', ivCheck: false, sniffOpts: XRAY_SNIFF_DEFAULTS(), fallbacks: [], raw: XRAY_RAW_DEFAULTS(),
  // Port allocation: "" the single listen port, "random" a rotating span. The
  // refresh (minutes) and port count apply only to a random span.
  allocateStrategy: '', allocateRefresh: '', allocateConcurrency: '',
  // External-proxy fronts: extra share links, each dialing a reverse proxy, CDN
  // edge or tunnel that forwards to this inbound.
  externalProxy: [] }

// A map of request headers reads back as "Key: Value" lines, and is parsed the
// same way on the way out. One per line; the first colon splits each.
const headersToText = (m) => Object.entries(m || {}).map(([k, v]) => `${k}: ${v}`).join('\n')
// An instant as the local day it falls on (YYYY-MM-DD), for the date picker,
// and today the same way, the earliest an inbound may be set to expire.
const localDay = (iso) => {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}
const todayLocal = () => localDay(new Date().toISOString())
// The inbound's stored allowance as the form holds it: bytes read back as GB
// (blank for uncapped), so the field shows the figure the operator typed.
const gbFromBytes = (b) => (b ? b / 1073741824 : '')
// The listener's sockopt reads back from the stored stream.sockopt; "on" is
// true when the stored inbound carried any socket option at all.
const sockoptForm = (so) => {
  const base = XRAY_SOCKOPT_DEFAULTS()
  if (!so) return base
  const num = (n) => (n ? String(n) : '')
  return {
    on: Object.keys(so).length > 0,
    acceptProxyProtocol: !!so.acceptProxyProtocol,
    tcpFastOpen: !!so.tcpFastOpen,
    mark: num(so.mark),
    tproxy: so.tproxy || '',
    tcpMptcp: !!so.tcpMptcp,
    domainStrategy: so.domainStrategy || '',
    dialerProxy: so.dialerProxy || '',
    tcpKeepAliveIdle: num(so.tcpKeepAliveIdle),
    tcpKeepAliveInterval: num(so.tcpKeepAliveInterval),
    tcpUserTimeout: num(so.tcpUserTimeout),
    tcpcongestion: so.tcpcongestion || '',
    v6only: !!so.v6only,
    interface: so.interface || '',
    tcpMaxSeg: num(so.tcpMaxSeg),
  }
}
// A fresh copy of the defaults, with its own stream/sockopt objects so two
// forms never share a nested object.
const freshXray = () => ({ ...XRAY_DEFAULTS, stream: XRAY_STREAM_DEFAULTS(), sockopt: XRAY_SOCKOPT_DEFAULTS(), sniffOpts: XRAY_SNIFF_DEFAULTS(), fallbacks: [], raw: XRAY_RAW_DEFAULTS(), externalProxy: [] })
// The sniffing policy as the form holds it. An inbound saved with only the bare
// Sniffing bool reads back with the default http/tls/quic protocols checked, so
// re-saving it generates the same config.
const sniffForm = (x) => {
  const base = XRAY_SNIFF_DEFAULTS()
  const sn = x?.sniffingOpts
  if (!sn) return base
  const over = sn.destOverride || []
  return {
    overHttp: over.includes('http'), overTls: over.includes('tls'),
    overQuic: over.includes('quic'), overFakedns: over.includes('fakedns'),
    metadataOnly: !!sn.metadataOnly, routeOnly: !!sn.routeOnly,
    domainsExcluded: (sn.domainsExcluded || []).join(', '),
    ipsExcluded: (sn.ipsExcluded || []).join(', '),
  }
}
const streamForm = (st) => {
  const base = XRAY_STREAM_DEFAULTS()
  if (!st) return base
  const num = (n) => (n ? String(n) : '')
  return {
    proxyProtocol: !!st.proxyProtocol,
    tcpHeaderHttp: !!st.tcpHeaderHttp,
    httpHost: (st.httpHost || []).join(', '),
    httpPath: (st.httpPath || []).join(', '),
    wsHeaders: headersToText(st.wsHeaders),
    heartbeat: num(st.heartbeat),
    grpcMultiMode: !!st.grpcMultiMode,
    grpcAuthority: st.grpcAuthority || '',
    kcpMtu: num(st.kcpMtu), kcpTti: num(st.kcpTti),
    kcpUp: num(st.kcpUp), kcpDown: num(st.kcpDown),
    kcpCongestion: !!st.kcpCongestion,
    xhttpExtra: rawJsonText(st.xhttpExtra),
  }
}
// A stored raw-JSON field (json.RawMessage) reads back as pretty text for an
// editable textarea, and empty when unset. Invalid bytes fall through verbatim.
const rawJsonText = (v) => {
  if (v === undefined || v === null || v === '') return ''
  const s = typeof v === 'string' ? v : JSON.stringify(v)
  try {
    return JSON.stringify(JSON.parse(s), null, 2)
  } catch {
    return s
  }
}
const rawForm = (r) => {
  const base = XRAY_RAW_DEFAULTS()
  if (!r) return base
  return { settings: rawJsonText(r.settings), stream: rawJsonText(r.stream), sniffing: rawJsonText(r.sniffing) }
}
// The transports a Reality handshake can wrap: it reads a TLS ClientHello, which
// the UDP and WebSocket streams do not carry.
const XRAY_REALITY_NETWORKS = ['tcp', 'grpc', 'xhttp']
// The sockopt choices: transparent-proxy modes, congestion algorithms, and the
// per-connection domain-resolution strategies, each with a blank "xray default".
const XRAY_SOCKOPT_TPROXY = ['off', 'redirect', 'tproxy']
const XRAY_SOCKOPT_CONGESTION = ['bbr', 'cubic', 'reno']
const XRAY_SOCKOPT_DOMAINSTRAT = ['AsIs', 'UseIP', 'UseIPv4', 'UseIPv6', 'UseIPv6v4', 'UseIPv4v6', 'ForceIP', 'ForceIPv4', 'ForceIPv6', 'ForceIPv6v4', 'ForceIPv4v6']
// The TLS versions an inbound may pin its floor or ceiling to.
const XRAY_TLS_VERSIONS = ['1.0', '1.1', '1.2', '1.3']
const xrayForm = (x) =>
  x
    ? {
        variant: x.variant || 'vless',
        transport: x.transport || 'tcp',
        security: x.security || 'reality',
        listen: x.listen || '',
        disableFlow: !!x.disableFlow,
        shareAddrStrategy: x.sub?.addrStrategy || 'node',
        shareAddr: x.sub?.addr || '',
        subSortIndex: x.sub?.sortIndex || 0,
        excludeFromSub: !!x.sub?.exclude,
        method: x.method || '2022-blake3-aes-128-gcm',
        site: (x.reality?.serverNames || []).join(', ') || XRAY_DEFAULTS.site,
        // Until the field was there, a TLS inbound was saved with the Reality
        // site's default as its name. It is nobody's: shown empty, it is put
        // right by the next save.
        tlsServerName: x.tls?.serverName === XRAY_DEFAULTS.site ? '' : x.tls?.serverName || '',
        path: x.path || '',
        host: x.host || '',
        serviceName: x.serviceName || '',
        usePanelCert: x.tls ? !!x.tls.usePanelCert : true,
        fingerprint: x.fingerprint || 'chrome',
        alpn: (x.tls?.alpn || []).join(', '),
        spiderX: x.reality?.spiderX || '',
        headerType: x.headerType || 'none',
        seed: x.seed || '',
        fallbackDest: x.fallbackDest || '',
        xhttpMode: x.xhttpMode || 'auto',
        sniffing: !!(x.sniffingOpts?.enabled || x.sniffing),
        vlessEnc: !!x.vlessEnc?.on,
        ech: !!x.tls?.ech?.on,
        echPublicName: x.tls?.ech?.publicName || '',
        // An inbound saved before routing existed reads back as "off" ("") and
        // stays byte-identical unless the operator changes it. "custom" keeps
        // its own routing object, carried through untouched by the form.
        routingMode: x.routingMode || '',
        routing: x.routing || null,
        geoMode: x.geo?.mode || 'manual',
        geoSource: x.geo?.source || '',
        stream: streamForm(x.stream),
        sockopt: sockoptForm(x.stream?.sockopt),
        tlsMinVersion: x.tls?.minVersion || '',
        tlsMaxVersion: x.tls?.maxVersion || '',
        tlsCipherSuites: x.tls?.cipherSuites || '',
        tlsRejectUnknownSni: !!x.tls?.rejectUnknownSni,
        certMode: x.tls?.certFile || x.tls?.keyFile ? 'file' : 'inline',
        cert: x.tls?.cert || '',
        key: x.tls?.key || '',
        certFile: x.tls?.certFile || '',
        keyFile: x.tls?.keyFile || '',
        ocspStapling: x.tls?.ocspStapling ? String(x.tls.ocspStapling) : '',
        buildChain: !!x.tls?.buildChain,
        realityShow: !!x.reality?.show,
        realityPq: !!x.reality?.postQuantum,
        realityXver: x.reality?.xver ? String(x.reality.xver) : '',
        minClientVer: x.reality?.minClientVer || '',
        maxClientVer: x.reality?.maxClientVer || '',
        maxTimeDiff: x.reality?.maxTimeDiff ? String(x.reality.maxTimeDiff) : '',
        ssNetwork: x.ssNetwork || 'tcp,udp',
        ivCheck: !!x.ivCheck,
        sniffOpts: sniffForm(x),
        fallbacks: (x.fallbacks || []).map((f) => ({ name: f.name || '', alpn: f.alpn || '', path: f.path || '', dest: f.dest || '', xver: f.xver ? String(f.xver) : '' })),
        raw: rawForm(x.raw),
        allocateStrategy: x.allocate?.strategy || '',
        allocateRefresh: x.allocate?.refresh ? String(x.allocate.refresh) : '',
        allocateConcurrency: x.allocate?.concurrency ? String(x.allocate.concurrency) : '',
        externalProxy: (x.externalProxy || []).map((e) => ({ dest: e.dest || '', port: e.port ? String(e.port) : '', forceTls: e.forceTls || '', remark: e.remark || '', sni: e.sni || '', fp: e.fp || '', alpn: (e.alpn || []).join(', ') })),
      }
    : freshXray()

// --- The sing-box engine's protocols as the form holds them -----------------
// Each is a small sub-form on top of a shared TLS face. The panel draws the
// secrets (the self-signed certificate, the obfs/cover passwords, the inner
// key) on create, so the operator sets only the plain choices; numbers are
// kept as strings so an empty box reads as "sing-box's default", not zero.
const sbTlsForm = (tls) => ({
  serverName: tls?.serverName || '',
  alpn: (tls?.alpn || []).join(', '),
  minVersion: tls?.minVersion || '',
  maxVersion: tls?.maxVersion || '',
  cipherSuites: (tls?.cipherSuites || []).join(', '),
  certMode: tls?.certMode || 'self',
  certPath: tls?.certPath || '',
  keyPath: tls?.keyPath || '',
  cert: tls?.cert || '',
  key: tls?.key || '',
})
const freshSbTls = () => ({ serverName: '', alpn: '', minVersion: '', maxVersion: '', cipherSuites: '', certMode: 'self', certPath: '', keyPath: '', cert: '', key: '' })
// The QUIC congestion controllers TUIC and Hysteria2's server may use, and
// TUIC's UDP relay mode; the blank option leaves sing-box's own default.
const TUIC_CONGESTION = ['', 'cubic', 'new_reno', 'bbr']
const TUIC_RELAY_MODES = ['', 'native', 'quic']
// The inner Shadowsocks 2022 ciphers a ShadowTLS inbound carries.
const SHADOWTLS_METHODS = ['2022-blake3-aes-128-gcm', '2022-blake3-aes-256-gcm', '2022-blake3-chacha20-poly1305']
const SHADOWTLS_WILDCARD = ['', 'authed', 'all']

const hysteria2Form = (h) => ({
  tls: sbTlsForm(h?.tls),
  obfs: {
    type: h?.obfs?.type || '', password: h?.obfs?.password || '',
    minPacketSize: h?.obfs?.minPacketSize ? String(h.obfs.minPacketSize) : '',
    maxPacketSize: h?.obfs?.maxPacketSize ? String(h.obfs.maxPacketSize) : '',
  },
  masquerade: {
    type: h?.masquerade?.type || '',
    url: h?.masquerade?.url || '',
    directory: h?.masquerade?.directory || '',
    status: h?.masquerade?.status ? String(h.masquerade.status) : '',
    content: h?.masquerade?.content || '',
    headersText: headersToText(h?.masquerade?.headers),
  },
  upMbps: h?.upMbps ? String(h.upMbps) : '',
  downMbps: h?.downMbps ? String(h.downMbps) : '',
  ignoreClientBandwidth: !!h?.ignoreClientBandwidth,
  bbrProfile: h?.bbrProfile || '',
})
const freshHysteria2 = () => ({
  tls: freshSbTls(), obfs: { type: '', password: '', minPacketSize: '', maxPacketSize: '' },
  masquerade: { type: '', url: '', directory: '', status: '', content: '', headersText: '' },
  upMbps: '', downMbps: '', ignoreClientBandwidth: false, bbrProfile: '',
})
const tuicForm = (x) => ({
  tls: sbTlsForm(x?.tls),
  congestionControl: x?.congestionControl || '',
  udpRelayMode: x?.udpRelayMode || '',
  zeroRttHandshake: !!x?.zeroRttHandshake,
  heartbeatSeconds: x?.heartbeatSeconds ? String(x.heartbeatSeconds) : '',
  authTimeoutSeconds: x?.authTimeoutSeconds ? String(x.authTimeoutSeconds) : '',
})
const freshTuic = () => ({ tls: freshSbTls(), congestionControl: '', udpRelayMode: '', zeroRttHandshake: false, heartbeatSeconds: '', authTimeoutSeconds: '' })
const anytlsForm = (x) => ({ tls: sbTlsForm(x?.tls), paddingScheme: (x?.paddingScheme || []).join('\n') })
const freshAnytls = () => ({ tls: freshSbTls(), paddingScheme: '' })
const shadowtlsSniRow = (h) => ({
  serverName: h?.serverName || '',
  server: h?.server || '',
  port: h?.port ? String(h.port) : '',
})
const shadowtlsForm = (x) => ({
  handshake: { server: x?.handshake?.server || '', port: x?.handshake?.port ? String(x.handshake.port) : '' },
  method: x?.method || '2022-blake3-aes-128-gcm',
  wildcardSni: x?.wildcardSni || '',
  relaxedMode: !!x?.relaxedMode,
  handshakeForServerName: (x?.handshakeForServerName || []).map(shadowtlsSniRow),
})
const freshShadowtls = () => ({ handshake: { server: '', port: '' }, method: '2022-blake3-aes-128-gcm', wildcardSni: '', relaxedMode: false, handshakeForServerName: [] })
// MASQUE carries only a server TLS face; the same TLS sub-form the sing-box
// protocols use renders it.
const masqueForm = (m) => ({ tls: sbTlsForm(m?.tls) })
const freshMasque = () => ({ tls: freshSbTls() })

// The four ways into an IKEv2 tunnel, each a type in a device's own VPN
// settings.
const IKE_MODES = ['mschapv2', 'psk', 'rsa', 'eap-tls']
const ikeModesOf = (p) => {
  if (!p) return [...IKE_MODES]
  const on = { mschapv2: p.mschapv2, psk: p.psk, rsa: p.rsa, 'eap-tls': p.eapTls }
  return IKE_MODES.filter((m) => on[m])
}

const form = ref(
  editing.value
    ? {
        name: props.iface.name,
        protocol: props.iface.protocol,
        listenPort: props.iface.listenPort,
        subnet: props.iface.subnet,
        endpointHost: props.iface.endpointHost,
        mtu: props.iface.mtu,
        dns: props.iface.dns || '',
        natInterface: props.iface.natInterface || '',
        mode: props.iface.mode,
        nodeId: props.iface.nodeId ?? 0,
        // Nested under openvpn on the way out of the API, because that is
        // where it is stored; the scrubbed view keeps it and drops the keys.
        // OpenVPN's udp or tcp; WireGuard's udp, or a stealth transport
        // beside it on a port of its own.
        transport: props.iface.protocol === 'wireguard' ? props.iface.stealth?.transport || 'udp' : props.iface.openvpn?.transport || 'udp',
        transportPort: props.iface.stealth?.port || '',
        // anchor's, drift's, relay's or bare's name, path and decoy; the
        // transport's keys never leave the server.
        ws: wsOf(props.iface.stealth),
        psk: props.iface.l2tp?.psk || '',
        l2tpPlain: !!props.iface.l2tp?.allowPlain,
        ikev2Modes: ikeModesOf(props.iface.ikev2),
        oc: {
          dtls: props.iface.openconnect ? !!props.iface.openconnect.dtls : true,
          camouflage: props.iface.openconnect ? !!props.iface.openconnect.camouflage : true,
          camouflageSecret: props.iface.openconnect?.camouflageSecret || '',
          usePanelCert: props.iface.openconnect ? !!props.iface.openconnect.usePanelCert : true,
        },
        // Native xray's inbound as the form holds it, read from the stored
        // settings; empty for any other protocol.
        xray: xrayForm(props.iface.protocol === 'xray-native' ? props.iface.xray : null),
        // The sing-box engine's inbounds as the form holds them, read from the
        // stored params; fresh for any other protocol.
        hysteria2: hysteria2Form(props.iface.protocol === 'hysteria2' ? props.iface.hysteria2 : null),
        tuic: tuicForm(props.iface.protocol === 'tuic' ? props.iface.tuic : null),
        anytls: anytlsForm(props.iface.protocol === 'anytls' ? props.iface.anytls : null),
        shadowtls: shadowtlsForm(props.iface.protocol === 'shadowtls' ? props.iface.shadowtls : null),
        // The MASQUE inbound as the form holds it; fresh for any other protocol.
        masque: masqueForm(props.iface.protocol === 'masque' ? props.iface.masque : null),
        // A copy to edit; what is sent is compared with the tunnel's own.
        awg: { ...(props.iface.awg || {}) },
        awgLevel: usesAwg2(props.iface.awg) ? 'modern' : 'classic',
        // An existing tunnel opens in Manual: its drawn values are on show to
        // read or adjust, never re-rolled out from under its customers.
        awgMode: 'manual',
        // The advanced client-config overrides, blank unless the tunnel sets
        // them. Kept as strings so an empty box reads as "the default".
        wgAdvanced: {
          keepalive: props.iface.wgAdvanced?.keepalive || '',
          allowedIps: props.iface.wgAdvanced?.allowedIps || '',
          mtu: props.iface.wgAdvanced?.mtu || '',
          postUp: props.iface.wgAdvanced?.postUp || '',
          postDown: props.iface.wgAdvanced?.postDown || '',
        },
        enabled: props.iface.enabled,
        // The native inbound's own allowance and lifetime (zero/blank on every
        // other protocol): the cap read back as GB, the reset cycle, the expiry
        // as a local datetime, and whether a reset keeps each device's figures.
        dataLimitGb: gbFromBytes(props.iface.dataLimitBytes),
        resetCycle: props.iface.resetCycle && props.iface.resetCycle !== 'none' ? props.iface.resetCycle : 'none',
        expiresAt: localDay(props.iface.expiresAt),
        preserveClientTraffic: !!props.iface.preserveClientTraffic,
      }
    : {
        ...freeDefaults('wireguard', defaults.wireguard, props.existing),
        protocol: 'wireguard',
        endpointHost: '',
        dns: '1.1.1.1',
        natInterface: 'eth0',
        mode: 'standard',
        nodeId: 0,
        transport: 'udp',
        transportPort: '',
        ws: wsOf(null),
        psk: '',
        l2tpPlain: false,
        ikev2Modes: [...IKE_MODES],
        // OpenConnect's own: DTLS for speed, camouflage against scanners
        // (its secret drawn by the server unless one is typed), and the
        // panel's own certificate when it covers the address.
        oc: { dtls: true, camouflage: true, camouflageSecret: '', usePanelCert: true },
        // Native xray's inbound; the panel draws the Reality keys on create.
        xray: freshXray(),
        // The sing-box engine's inbounds; the panel draws their secrets on
        // create.
        hysteria2: freshHysteria2(),
        tuic: freshTuic(),
        anytls: freshAnytls(),
        shadowtls: freshShadowtls(),
        masque: freshMasque(),
        // Drawn by the panel for this server the moment AmneziaWG is chosen.
        awg: null,
        awgLevel: 'modern',
        // A new tunnel starts in Auto: the panel draws a profile fitted to the
        // server the moment AmneziaWG is chosen.
        awgMode: 'auto',
        wgAdvanced: { keepalive: '', allowedIps: '', mtu: '', postUp: '', postDown: '' },
        enabled: true,
        // A new inbound is uncapped and never expires, as every tunnel was.
        dataLimitGb: '',
        resetCycle: 'none',
        expiresAt: '',
        preserveClientTraffic: false,
      },
)
const busy = ref(false)


// The protocols in the order they are usually chosen, whatever order the
// server lists them in; one it adds later goes at the end.
const ORDER = ['wireguard', 'openvpn', 'xray-native', 'hysteria2', 'tuic', 'anytls', 'shadowtls', 'masque', 'openconnect', 'ikev2', 'l2tp', 'pptp']
const rank = (p) => (ORDER.includes(p) ? ORDER.indexOf(p) : ORDER.length)
const ownProtocols = computed(() => [...(store.meta?.protocols || ['wireguard'])].sort((a, b) => rank(a) - rank(b)))
// A 3x-ui or Pasarguard node serves what its xray does, not what this panel
// runs: the list is that server's, and its inbound is made there.
const chosenNode = computed(() => props.nodes.find((n) => n.id === form.value.nodeId) || props.nodes[0])
// A 3x-ui or Pasarguard node serves what its xray does: its inbound is made
// by XrayInboundForm, with that panel's own protocols and fields.
const xrayNode = computed(() => !editing.value && ['xui', 'pasarguard'].includes(chosenNode.value?.kind))
const isXray = xrayNode
// The menu collapses the sing-box variants into one "Sing-box" entry; the
// variant is chosen beneath it. The stored protocol stays the real variant.
const protocolMenu = computed(() => groupProtocols(ownProtocols.value))
const sbVariants = computed(() => singboxVariants(ownProtocols.value))
const protocolSelected = computed(() => protocolChoice(form.value.protocol))
const protocolLabel = (p) => (p === SINGBOX_GROUP ? t('protocol.singbox') : t(`protocol.${p}`))
// A menu pick: the group resolves to a sing-box variant, anything else is itself.
function chooseMenu(choice) {
  chooseProtocol(resolveProtocol(choice, form.value.protocol, ownProtocols.value))
}
const xin = ref(null)

// The native xray inbound is a dense form, so it is split into tabs the way the
// operator thinks about an inbound. The choices that define it -- what it is,
// how it is carried -- stay on Basics in plain sight, with the fields each
// choice needs; the heavier concerns get a tab of their own: how it is secured,
// what it reads, where it sends traffic. A thin tab holding a single select
// only hides the choice, so there are none. Each panel is kept mounted (v-show,
// not v-if) so switching tabs never drops a half-filled field or the routing
// editor's state.
const XRAY_TABS = [
  { key: 'basics', icon: 'ProfileOutlined' },
  { key: 'transport', icon: 'DeploymentUnitOutlined' },
  { key: 'security', icon: 'SafetyCertificateOutlined' },
  { key: 'sniffing', icon: 'EyeOutlined' },
  { key: 'routing', icon: 'ShareAltOutlined' },
  { key: 'advanced', icon: 'CodeOutlined' },
]
const xrayTab = ref('basics')
// Which tab owns a field, so a server refusal opens the tab the bad field is on
// rather than leaving the operator on a panel that looks fine.
const XRAY_FIELD_TAB = {
  name: 'basics', endpointHost: 'basics', subnet: 'basics', listenPort: 'basics', mtu: 'basics',
  dataLimitBytes: 'basics', resetCycle: 'basics', expiresAtMs: 'basics',
  xrayNative: 'security',
}
// Not every variant needs every tab. Shadowsocks carries its own encryption
// over plain TCP, so it has no transport-security layer to configure: its
// Security tab would hold nothing, so it is dropped rather than shown empty.
const xrayVisibleTabs = computed(() =>
  form.value.xray?.variant === 'shadowsocks'
    ? XRAY_TABS.filter((tb) => tb.key !== 'security')
    : XRAY_TABS,
)
// Keep the variant and its security consistent as the operator switches
// variant: Reality is VLESS's and Trojan's alone, so a VMess (or anything
// else) left on Reality falls back to plain TLS; and a hidden tab never stays
// selected, so Shadowsocks leaving its Security tab lands back on Basics.
watch(() => form.value.xray?.variant, (variant) => {
  if (!variant) return
  if (form.value.xray.security === 'reality' && variant !== 'vless' && variant !== 'trojan') {
    form.value.xray.security = 'tls'
  }
  if (!xrayVisibleTabs.value.some((tb) => tb.key === xrayTab.value)) {
    xrayTab.value = 'basics'
  }
})
// The post-quantum signature travels in the borrowed site's certificate, which
// has to be long enough to hold it (about 3500 bytes). The default site's is
// not, so turned on beside it no app ever connected; one the operator chose is
// theirs.
watch(() => form.value.xray?.realityPq, (on) => {
  const x = form.value.xray
  if (on && x && x.site === XRAY_DEFAULTS.site) x.site = XRAY_PQ_SITE
})
// None of this panel's own tunnel sections belongs to an xray node's
// inbound; going back to a W-UI server starts it as a new tunnel again.
watch(xrayNode, (x) => {
  if (x) form.value.protocol = 'xray'
  else if (form.value.protocol === 'xray') {
    form.value.protocol = ''
    chooseProtocol('wireguard')
  }
}, { immediate: true })

// Only worth asking when there is more than one answer. A panel that has
// never added a node would otherwise show a select with a single option.
const canChooseNode = computed(() => props.nodes.length > 1)
const isWireGuard = computed(() => form.value.protocol === 'wireguard')
const isOpenVPN = computed(() => form.value.protocol === 'openvpn')
const isL2TP = computed(() => form.value.protocol === 'l2tp')
const isPPTP = computed(() => form.value.protocol === 'pptp')
const isIKEv2 = computed(() => form.value.protocol === 'ikev2')
const isOC = computed(() => form.value.protocol === 'openconnect')
const isXrayNative = computed(() => form.value.protocol === 'xray-native')
// The sing-box engine's protocols. Like the native xray inbound they are a lone
// listener with no overlay subnet; unlike it they are not tabbed, each being a
// small sub-form.
const isHysteria2 = computed(() => form.value.protocol === 'hysteria2')
const isTuic = computed(() => form.value.protocol === 'tuic')
const isAnytls = computed(() => form.value.protocol === 'anytls')
const isShadowtls = computed(() => form.value.protocol === 'shadowtls')
const isSingbox = computed(() => isHysteria2.value || isTuic.value || isAnytls.value || isShadowtls.value)
// MASQUE is served by its own engine: overlay-addressed like WireGuard (so it
// keeps the network section) yet self-metered (so it carries the allowance
// block), with its own small TLS sub-form.
const isMasque = computed(() => form.value.protocol === 'masque')
// The whole Sing-box family as the menu groups it: the four sing-box protocols
// plus MASQUE, which shares the family card and variant selector even though it
// runs on its own engine for now.
const isSingboxGroup = computed(() => isSingbox.value || isMasque.value)
// The sing-box family is a dense form too, so it is tabbed the same way as the
// native xray inbound: identity and allowance on Basics, the cover layer on
// Security, the per-protocol tuning on Advanced. Panels stay mounted (v-show),
// so switching tabs never drops a half-filled field.
const SINGBOX_TABS = [
  { key: 'basics', icon: 'ProfileOutlined' },
  { key: 'security', icon: 'SafetyCertificateOutlined' },
  { key: 'advanced', icon: 'CodeOutlined' },
]
const singboxTab = ref('basics')
// Which tab owns a field, so a server refusal opens the tab the bad field is on
// rather than leaving the operator on a panel that looks fine.
const SINGBOX_FIELD_TAB = {
  name: 'basics', endpointHost: 'basics', subnet: 'basics', listenPort: 'basics',
  nodeId: 'basics', dataLimitBytes: 'basics', resetCycle: 'basics', expiresAtMs: 'basics',
}
// ShadowTLS and MASQUE carry no per-protocol tuning, so their Advanced tab would
// be empty: it is dropped rather than shown bare.
const singboxVisibleTabs = computed(() =>
  isShadowtls.value || isMasque.value
    ? SINGBOX_TABS.filter((tb) => tb.key !== 'advanced')
    : SINGBOX_TABS,
)
// A hidden tab never stays selected: switching to a variant that lacks the
// current tab lands back on Basics.
watch(() => form.value.protocol, () => {
  if (!singboxVisibleTabs.value.some((tb) => tb.key === singboxTab.value)) {
    singboxTab.value = 'basics'
  }
})
// The subscription share address is a custom host, so its field joins the row.
const shareIsCustom = computed(() => form.value.xray?.shareAddrStrategy === 'custom')
// The uTLS fingerprints a device may present, so a TLS or Reality handshake
// looks like a real browser's.
const xrayFingerprints = ['chrome', 'firefox', 'safari', 'ios', 'android', 'edge', '360', 'qq', 'random', 'randomized']
// Each variant's security is its own: Trojan cannot ride Reality (it has no
// handshake of its own to hide), and Shadowsocks carries its own encryption
// over plain TCP, so it takes no transport security at all.
watch(() => form.value.xray?.variant, (v) => {
  if (v === 'trojan' && form.value.xray.security === 'reality') form.value.xray.security = 'tls'
  if (v === 'shadowsocks') {
    form.value.xray.security = 'none'
    form.value.xray.transport = 'tcp'
  }
})
// Reality can wrap only some streams; moving to a transport it cannot falls
// back to TLS, the layer every transport takes.
watch(() => form.value.xray?.transport, (net) => {
  if (form.value.xray?.security === 'reality' && !XRAY_REALITY_NETWORKS.includes(net)) form.value.xray.security = 'tls'
})
// A camouflage secret drawn here, from the same alphabet the server draws
// from: letters and digits.
function drawCamouflage() {
  form.value.oc.camouflageSecret = randomPSK(16)
  clearError('openconnect.camouflageSecret')
}
// A port the clients cannot be told to change.
const fixedPort = computed(() => isL2TP.value || isPPTP.value || isIKEv2.value)
// The port a fixed-port protocol's daemon holds; another is redirected to it.
const standardPort = computed(() => (isL2TP.value ? 1701 : isPPTP.value ? 1723 : isIKEv2.value ? 500 : 0))
const ownPort = computed(() => fixedPort.value && Number(form.value.listenPort) > 0 && Number(form.value.listenPort) !== standardPort.value)

// The AmneziaWG profile is drawn by the panel, for the server the tunnel is
// on and unlike its other tunnels there: when AmneziaWG is chosen, when the
// server or the kind of profile changes, and on asking. Shown filled in, and
// sent back with the tunnel as the operator leaves it.
const drawing = ref(false)
// The MTU of the server's way out, as the draw read it; and whether the
// operator typed an MTU of their own, which the draw then sizes for rather
// than replacing.
const linkMtu = ref(0)
const mtuTouched = ref(false)
// Set when AmneziaWG 3 was asked for but the server could only take 2: the
// editor says so, and the choice snaps to what was actually drawn.
const downgraded = ref(false)
let drawSeq = 0
async function drawAwg(level = form.value.awgLevel) {
  const seq = ++drawSeq
  drawing.value = true
  try {
    // A new tunnel whose MTU nobody typed asks for the one that fits the
    // server, and takes it.
    const fit = !editing.value && !mtuTouched.value
    const q = new URLSearchParams({
      nodeId: String(form.value.nodeId || 0),
      mtu: fit ? '0' : String(Number(form.value.mtu) || 1420),
      level,
      except: String(props.iface?.id || 0),
    })
    const { linkMtu: link, mtu, level: drawnLevel, ...p } = await api.get(`/api/interfaces/awg-draw?${q}`)
    if (seq !== drawSeq) return
    linkMtu.value = link || 0
    if (fit && mtu) form.value.mtu = mtu
    // The server may have handed back the lighter profile; show what it drew.
    downgraded.value = !!drawnLevel && drawnLevel !== level
    form.value.awgLevel = drawnLevel || level
    form.value.awg = p
    for (const k of Object.keys(p)) clearError(`awg.${k}`)
  } catch (e) {
    if (seq === drawSeq) notify(e.message, 'error')
  } finally {
    if (seq === drawSeq) drawing.value = false
  }
}
const showsAwg = computed(() => isWireGuard.value && form.value.mode === 'amnezia')
// WireGuard's transport menu: plain UDP, or veil, anchor, drift,
// relay or bare beside it. The stealth transports read standard WireGuard only;
// AmneziaWG's packets are its own.
const wgTransports = computed(() => isWireGuard.value && form.value.mode !== 'amnezia')
const showsTransport = computed(() => !xrayNode.value && (isOpenVPN.value || wgTransports.value))
const stealthChosen = computed(() => wgTransports.value && form.value.transport !== 'udp')
// anchor, drift, relay and bare share a name, a path and a decoy.
// drift, relay and bare are behind the operator's front and have
// its fields too; relay is drift's settings for a CDN without WebSocket;
// bare has no TLS, so its port is 80, its decoy is required, and its
// token travels in a cookie of its own. anchor is the server itself, on its
// own port, with a decoy that must be an http:// address and a certificate.
const wsChosen = computed(() => stealthChosen.value && proven(form.value.transport))
const frontChosen = computed(() => stealthChosen.value && fronted(form.value.transport))
const plainChosen = computed(() => stealthChosen.value && form.value.transport === 'bare')
const tlsChosen = computed(() => stealthChosen.value && form.value.transport === 'anchor')
const pollChosen = computed(() => stealthChosen.value && form.value.transport === 'relay')
const shapeChosen = computed(() => stealthChosen.value && form.value.transport === 'mold')
// mirror is the server on its own port that borrows a real site: no
// front, no path, no decoy -- only the borrowed site's host:port.
const fakeChosen = computed(() => stealthChosen.value && form.value.transport === 'mirror')
// The advanced card gathers routing and MTU, and a WireGuard or OpenVPN
// tunnel's mode and transport. Xray has none of these; everything else does.
const showsAdvanced = computed(() => !isXray.value && !isXrayNative.value && !isSingbox.value && !isMasque.value)
// The line under the protocol select, a word on what it is.
const protoHint = computed(() => t(isWireGuard.value ? 'interface.protoHintWg' : 'interface.protoHintGeneric'))
// Whose certificate a saved anchor tunnel serves, when it is still the one
// shown.
const tlsCertSource = computed(() => (editing.value && tlsChosen.value && props.iface.stealth?.transport === 'anchor' ? props.iface.stealth?.certSource || '' : ''))
function chooseTransport() {
  clearError('transport')
  clearError('transportPort')
  // A port to start from, beside the tunnel's own; the operator may move it.
  if (stealthChosen.value && !form.value.transportPort) form.value.transportPort = (Number(form.value.listenPort) || 51820) + 1
  // A path and a cookie are a transport's own: one switched to starts
  // without and draws its own, and the tunnel's come back with its own
  // transport. Nothing bare showed in the clear goes on to drift.
  if (wsChosen.value) {
    const saved = props.iface?.stealth
    const own = saved?.transport === form.value.transport ? wsOf(saved) : null
    form.value.ws.path = own?.path || ''
    form.value.ws.cookie = own?.cookie || ''
    form.value.ws.shape = own?.shape || 'get-poll'
  }
}
const transportHint = computed(() => {
  if (isWireGuard.value) {
    if (form.value.transport === 'anchor') return t('interface.transportAnchorHint')
    if (form.value.transport === 'drift') return t('interface.transportDriftHint')
    if (form.value.transport === 'relay') return t('interface.transportRelayHint')
    if (form.value.transport === 'mold') return t('interface.transportMoldHint')
    if (form.value.transport === 'bare') return t('interface.transportBareHint')
    if (form.value.transport === 'mirror') return t('interface.transportMirrorHint')
    return form.value.transport === 'udp' ? t('interface.transportWgUdpHint') : t('interface.transportVeilHint')
  }
  return form.value.transport === 'tcp' ? t('interface.transportTcpHint') : t('interface.transportUdpHint')
})
watch(
  () => [showsAwg.value, form.value.nodeId],
  ([on]) => {
    // Auto only: Manual keeps the operator's own values rather than drawing
    // over them when the server changes.
    if (on && !editing.value && form.value.awgMode === 'auto') drawAwg()
  },
)
watch(
  () => form.value.mode,
  (m) => {
    // An existing tunnel switched to AmneziaWG has no profile yet: draw one and
    // open in Auto so there is something filled to start from.
    if (editing.value && m === 'amnezia' && props.iface.mode !== 'amnezia') {
      form.value.awgMode = 'auto'
      drawAwg()
    }
  },
)
// A larger MTU leaves less room for the data packets' padding: the drawn
// profile is fitted again, unless it is the operator's own by now.
watch(
  () => form.value.mtu,
  (m) => {
    if (!showsAwg.value || !form.value.awg || editing.value || form.value.awgMode !== 'auto') return
    // The link less IPv4, UDP and WireGuard's own header, less the MTU.
    const room = Math.max(0, (linkMtu.value || 1500) - 60 - Number(m))
    if ((form.value.awg.s4 || 0) > room) drawAwg()
  },
)

// A tunnel lets devices in at least one way: the last one on cannot be
// switched off.
function toggleIkeMode(m, on) {
  const now = new Set(form.value.ikev2Modes)
  if (on) now.add(m)
  else if (now.size > 1) now.delete(m)
  form.value.ikev2Modes = IKE_MODES.filter((x) => now.has(x))
  clearError('ikev2Modes')
}

// The devices an L2TP tunnel serves, read once when the form first shows
// one: with IPsec always, and those without when the switch is on.
const l2tpDevices = ref([])
watch(
  isL2TP,
  async (on) => {
    if (!on || l2tpDevices.value.length) return
    try {
      l2tpDevices.value = await api.l2tpDevices()
    } catch {
      /* the list is a convenience; the form works without it */
    }
  },
  { immediate: true },
)
const deviceName = (d) => (store.locale === 'fa' && d.name.fa) || d.name.en
const ipsecDevices = computed(() => l2tpDevices.value.filter((d) => d.supports.includes('l2tp')))
const plainDevices = computed(() => l2tpDevices.value.filter((d) => d.supports.includes('l2tp-plain') && !d.supports.includes('l2tp')))
const devicesOpen = ref(false)

// Below this a key is said to be weak: kept for devices that already hold
// it, never the panel's own choice. From this on it is as strong as the one
// the server draws.
const WEAK_PSK = 8
const STRONG_PSK = 16
const pskStrength = computed(() => {
  const n = form.value.psk.length
  if (!n) return null
  if (n < WEAK_PSK) return { cls: 'orange', key: 'interface.pskWeakTag' }
  if (n < STRONG_PSK) return { cls: 'gold', key: 'interface.pskFairTag' }
  return { cls: 'green', key: 'interface.pskStrongTag' }
})

// A key from the same alphabet the server draws one from when the field is
// left empty: letters and digits, which every device's VPN settings take.
function randomPSK(n = 24) {
  const alphabet = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789'
  // Bytes past the last whole multiple of the alphabet are drawn again, so
  // every character is as likely as every other.
  const limit = 256 - (256 % alphabet.length)
  let out = ''
  while (out.length < n) {
    const bytes = new Uint8Array(n)
    crypto.getRandomValues(bytes)
    for (const b of bytes) if (b < limit && out.length < n) out += alphabet[b % alphabet.length]
  }
  return out
}

async function copy(v) {
  try {
    await copyText(v)
    notify(t('action.copied'), 'success')
  } catch {
    notify(t('action.copyFailed'), 'error')
  }
}

// Switching protocol swaps in that protocol's conventional port and subnet, so
// the operator is not left with a WireGuard port on an OpenVPN interface.
function chooseProtocol(p) {
  if (editing.value || form.value.protocol === p) return
  form.value.protocol = p
  clearError('protocol')
  Object.assign(form.value, freeDefaults(p, defaults[p], props.existing))
  if (p !== 'wireguard') form.value.mode = 'standard'
  // Each protocol's transports are its own.
  form.value.transport = 'udp'
  form.value.transportPort = ''
  form.value.ws = wsOf(null)
  form.value.xray = freshXray()
  form.value.hysteria2 = freshHysteria2()
  form.value.tuic = freshTuic()
  form.value.anytls = freshAnytls()
  form.value.shadowtls = freshShadowtls()
  form.value.masque = freshMasque()
}

const fieldError = ref('')
const fieldName = ref('')

function clearError(name) {
  if (fieldName.value === name) {
    fieldName.value = ''
    fieldError.value = ''
  }
}

async function submit() {
  busy.value = true
  fieldName.value = ''
  fieldError.value = ''
  try {
    if (xrayNode.value) {
      let xray
      try {
        xray = xin.value.payload()
      } catch (e) {
        fieldError.value = e.message
        return
      }
      await emit('submit', { name: form.value.name, nodeId: form.value.nodeId, listenPort: form.value.listenPort, xray })
      return
    }
    await emit('submit', { ...form.value })
  } finally {
    busy.value = false
  }
}

// Called by the page when the server refused the submission.
function showError(err) {
  if (err?.field) {
    fieldName.value = err.field
    fieldError.value = err.message
    // On a tabbed xray form the bad field may be on a panel that is not showing;
    // open its tab first, then focus it.
    if (isXrayNative.value && XRAY_FIELD_TAB[err.field]) xrayTab.value = XRAY_FIELD_TAB[err.field]
    if (isSingboxGroup.value && SINGBOX_FIELD_TAB[err.field]) singboxTab.value = SINGBOX_FIELD_TAB[err.field]
    // Put the operator in the field being complained about, so the fix is one
    // keystroke away rather than a hunt down the form.
    nextTick(() => {
      const el = document.querySelector(`[data-field="${err.field}"]`)
      el?.focus()
      el?.scrollIntoView({ block: 'center', behavior: 'smooth' })
    })
  }
}

defineExpose({ showError })
</script>

<template>
  <div class="amodal-backdrop" @click.self="emit('close')">
    <div class="amodal w720" role="dialog" aria-modal="true" aria-labelledby="if-title">
      <div class="amodal-head if-head">
        <div class="if-head-main">
          <span class="if-head-badge" aria-hidden="true"><AntIcon name="DeploymentUnitOutlined" /></span>
          <div class="if-head-text">
            <h2 id="if-title" class="amodal-title">{{ editing ? t('interface.edit') : t('interface.create') }}</h2>
            <p class="if-head-sub">{{ t('interface.formSubtitle') }}</p>
          </div>
        </div>
        <button class="amodal-close" :aria-label="t('action.cancel')" @click="emit('close')"><AntIcon name="CloseOutlined" /></button>
      </div>

      <div class="amodal-body if-body">
        <form id="iface-form" class="if-form" @submit.prevent="submit">
          <div v-if="fieldError && !fieldName" class="aalert error" role="alert"><AntIcon name="CloseCircleFilled" /><span>{{ fieldError }}</span></div>

          <!-- For a native xray inbound the tabs are the form's own navigation,
               so the base choices (enabled, server, protocol) move inside the
               Basics tab and this top block is hidden; every other protocol
               keeps it. -->
          <div v-if="editing && !isXrayNative && !isSingboxGroup" class="aform-item enabled-line">
            <Toggle v-model="form.enabled" :label="t('table.enabled')" />
            <span class="enabled-text">{{ t('table.enabled') }}</span>
            <HelpTip :text="t('interface.enabledHint')" />
          </div>

          <div v-if="!isXrayNative && !isSingboxGroup" class="section-head"><span>{{ t('interface.sectionBase') }}</span><span class="section-rule"></span></div>

          <div v-if="!isXrayNative && !isSingboxGroup" class="arow16">
            <!-- The server that terminates this tunnel. Fixed after creation,
                 because moving a live tunnel between machines would strand
                 every customer on it. -->
            <div v-if="!xrayNode" class="acol12">
              <div class="aform-item">
                <label class="aform-label" for="if-node">{{ t('interface.node') }} <HelpTip v-if="editing" :text="t('interface.nodeLocked')" /></label>
                <div class="aselect has-ic" :class="{ disabled: editing || !canChooseNode, invalid: fieldName === 'nodeId' }">
                  <span class="in-ic"><AntIcon name="CloudServerOutlined" /></span>
                  <select id="if-node" v-model="form.nodeId" data-field="nodeId" :disabled="editing || !canChooseNode" @change="clearError('nodeId')">
                    <option v-for="n in nodes" :key="n.id" :value="n.id">{{ n.name }}{{ n.kind === 'local' ? ` — ${t('interface.thisServer')}` : '' }}</option>
                  </select>
                </div>
                <p v-if="fieldName === 'nodeId'" class="field-error" role="alert">{{ fieldError }}</p>
                <p v-else class="field-hint">{{ t('interface.serverHint') }}</p>
              </div>
            </div>
            <div v-if="!xrayNode" class="acol12">
              <div class="aform-item">
                <label class="aform-label required proto-label" for="if-proto">
                  <span>{{ t('client.protocol') }}</span>
                  <span v-if="isWireGuard" class="proto-badge">{{ t('interface.protoBadge') }}</span>
                </label>
                <div class="aselect has-ic" :class="{ disabled: editing, invalid: fieldName === 'protocol' }">
                  <span class="in-ic ok"><AntIcon name="SafetyCertificateOutlined" /></span>
                  <select id="if-proto" :value="protocolSelected" data-field="protocol" :disabled="editing" @change="chooseMenu($event.target.value)">
                    <option v-for="p in protocolMenu" :key="p" :value="p">{{ protocolLabel(p) }}</option>
                  </select>
                </div>
                <p v-if="fieldName === 'protocol'" class="field-error" role="alert">{{ fieldError }}</p>
                <p v-else class="field-hint">{{ protoHint }}</p>
              </div>
            </div>

          </div>

          <div v-if="!isSingboxGroup" class="arow16">
            <div v-if="!isXray && !isXrayNative" class="acol12">
              <div class="aform-item">
                <label class="aform-label required" for="if-name">{{ t('interface.name') }}</label>
                <label class="ainput block has-ic" :class="{ invalid: fieldName === 'name' }">
                  <span class="in-ic mono-ic">#</span>
                  <input id="if-name" v-model="form.name" data-field="name" class="ltr" required @input="clearError('name')" />
                </label>
                <p v-if="fieldName === 'name'" class="field-error" role="alert">{{ fieldError }}</p>
                <p v-else class="field-hint">{{ t('interface.nameHint') }}</p>
              </div>
            </div>
            <div v-if="!isXray && !isXrayNative" class="acol12">
              <div class="aform-item">
                <label class="aform-label required" for="if-host">{{ t('interface.endpoint') }} <HelpTip :text="t('interface.endpointHint')" /></label>
                <label class="ainput block has-ic" :class="{ invalid: fieldName === 'endpointHost' }">
                  <span class="in-ic"><AntIcon name="LinkOutlined" /></span>
                  <input id="if-host" v-model="form.endpointHost" data-field="endpointHost" class="ltr" placeholder="vpn.example.com" required @input="clearError('endpointHost')" />
                </label>
                <p v-if="fieldName === 'endpointHost'" class="field-error" role="alert">{{ fieldError }}</p>
                <p v-else class="field-hint">{{ t('interface.endpointSub') }}</p>
              </div>
            </div>
          </div>

          <div v-if="!isXray && !isXrayNative && !isSingbox && !isMasque" class="section-head"><span>{{ t('interface.sectionNetwork') }}</span><span class="section-rule"></span></div>

          <div v-if="!isXray && !isXrayNative && !isSingbox && !isMasque" class="arow16">
            <div class="acol12">
              <div class="aform-item">
                <label class="aform-label required" for="if-subnet">{{ t('interface.subnet') }} <HelpTip :text="t('interface.subnetHint')" /></label>
                <label class="ainput block has-ic" :class="{ invalid: fieldName === 'subnet' }">
                  <span class="in-ic"><AntIcon name="DeploymentUnitOutlined" /></span>
                  <input id="if-subnet" v-model="form.subnet" data-field="subnet" class="ltr" required @input="clearError('subnet')" />
                </label>
                <p v-if="fieldName === 'subnet'" class="field-error" role="alert">{{ fieldError }}</p>
                <p v-else class="field-hint">{{ t('interface.subnetSub') }}</p>
              </div>
            </div>
            <div class="acol6">
              <div class="aform-item">
                <label class="aform-label required" for="if-port">{{ t('interface.port') }} <HelpTip v-if="fixedPort" :text="t(isPPTP ? 'interface.pptpPortHint' : isIKEv2 ? 'interface.ikev2PortHint' : 'interface.l2tpPortHint')" /></label>
                <label class="ainput number" :class="{ invalid: fieldName === 'listenPort' }">
                  <input id="if-port" v-model="form.listenPort" data-field="listenPort" type="number" min="1" max="65535" class="ltr" required @input="clearError('listenPort')" />
                </label>
                <p v-if="fieldName === 'listenPort'" class="field-error" role="alert">{{ fieldError }}</p>
                <p v-else-if="ownPort" class="aalert warning slim port-own"><AntIcon name="WarningOutlined" /><span>{{ t('interface.portNotStandard', { port: form.listenPort, std: standardPort }) }}</span></p>
                <p v-else class="field-hint">{{ t('interface.portSub') }}</p>
              </div>
            </div>
            <div class="acol6">
              <div class="aform-item">
                <label class="aform-label" for="if-nat">{{ t('interface.natInterface') }}</label>
                <label class="ainput block"><input id="if-nat" v-model="form.natInterface" class="ltr" placeholder="eth0" /></label>
                <p class="field-hint">{{ t('interface.egressSub') }}</p>
              </div>
            </div>
          </div>

          <XrayInboundForm v-if="xrayNode" ref="xin" :node="chosenNode" :port="form.listenPort"
            @port="(v) => (form.listenPort = v)" @name="(v) => (form.name = v)" @error="(m) => (fieldError = m)" />

          <div v-if="showsAdvanced" class="tune-box">
            <div class="tune-head">
              <span class="tune-head-main">
                <svg class="tune-ic" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
                  <line x1="4" y1="7" x2="20" y2="7" /><circle cx="9" cy="7" r="2.3" fill="var(--surface-2)" />
                  <line x1="4" y1="12" x2="20" y2="12" /><circle cx="15" cy="12" r="2.3" fill="var(--surface-2)" />
                  <line x1="4" y1="17" x2="20" y2="17" /><circle cx="8" cy="17" r="2.3" fill="var(--surface-2)" />
                </svg>
                {{ t('interface.sectionAdvanced') }}
              </span>
              <span class="tune-head-tag">{{ t('interface.sectionAdvancedTag') }}</span>
            </div>

          <!-- Mode and transport side by side, as the comp has them. Mode is
               WireGuard's alone; transport is WireGuard's and OpenVPN's. -->
          <div v-if="(!xrayNode && isWireGuard) || showsTransport" class="arow16">
            <div v-if="!xrayNode && isWireGuard" class="acol12">
              <div class="aform-item">
                <label class="aform-label" for="if-mode">{{ t('interface.mode') }} <HelpTip :text="t('interface.modeHint')" /></label>
                <div class="aselect" :class="{ invalid: fieldName === 'mode' }">
                  <select id="if-mode" v-model="form.mode" data-field="mode" @change="clearError('mode')">
                    <option value="standard">{{ t('interface.mode.standard') }}</option>
                    <option value="amnezia">{{ t('interface.mode.amnezia') }}</option>
                  </select>
                </div>
                <p v-if="fieldName === 'mode'" class="field-error" role="alert">{{ fieldError }}</p>
              </div>
            </div>
            <div v-if="showsTransport" :class="(!xrayNode && isWireGuard) ? 'acol12' : 'acol24'">
              <div class="aform-item">
                <label class="aform-label" for="if-transport">{{ t('interface.transport') }} <HelpTip :text="transportHint" /></label>
                <div class="aselect" :class="{ invalid: fieldName === 'transport' }">
                  <select id="if-transport" v-model="form.transport" data-field="transport" @change="chooseTransport">
                    <template v-if="isWireGuard">
                      <option value="udp">{{ t('interface.transportWgUdp') }}</option>
                      <option value="veil">{{ t('interface.transportVeil') }}</option>
                      <option value="anchor">{{ t('interface.transportAnchor') }}</option>
                      <option value="drift">{{ t('interface.transportDrift') }}</option>
                      <option value="relay">{{ t('interface.transportRelay') }}</option>
                      <option value="mold">{{ t('interface.transportMold') }}</option>
                      <option value="bare">{{ t('interface.transportBare') }}</option>
                      <option value="mirror">{{ t('interface.transportMirror') }}</option>
                    </template>
                    <template v-else>
                      <option value="udp">{{ t('interface.transportUdp') }}</option>
                      <option value="tcp">{{ t('interface.transportTcp') }}</option>
                    </template>
                  </select>
                </div>
                <p v-if="fieldName === 'transport'" class="field-error" role="alert">{{ fieldError }}</p>
              </div>
            </div>
          </div>

          <!-- The stealth transport's own port, beside the tunnel's. -->
          <div v-if="stealthChosen" class="arow16">
            <div class="acol12">
              <div class="aform-item">
                <label class="aform-label" for="if-transport-port">
                  {{ tlsChosen ? t('interface.transportPortTls') : plainChosen ? t('interface.transportPortPlain') : pollChosen ? t('interface.transportPortPoll') : shapeChosen ? t('interface.transportPortShape') : fakeChosen ? t('interface.transportPortFakeTLS') : wsChosen ? t('interface.transportPortWs') : t('interface.transportPort') }}
                  <HelpTip :text="tlsChosen ? t('interface.transportPortTlsHint') : plainChosen ? t('interface.transportPortPlainHint') : pollChosen ? t('interface.transportPortPollHint') : shapeChosen ? t('interface.transportPortShapeHint') : fakeChosen ? t('interface.transportPortFakeTLSHint') : wsChosen ? t('interface.transportPortWsHint') : t('interface.transportPortHint')" />
                </label>
                <label class="ainput number" :class="{ invalid: fieldName === 'transportPort' }">
                  <input id="if-transport-port" v-model="form.transportPort" data-field="transportPort" type="number" min="1" max="65535" class="ltr" @input="clearError('transportPort')" />
                </label>
                <p v-if="fieldName === 'transportPort'" class="field-error" role="alert">{{ fieldError }}</p>
              </div>
            </div>
          </div>

          <!-- An AmneziaWG tunnel's profile, every value editable. A tunnel
               being made gets one drawn for it; it is edited once it exists. -->
          <AwgEditor
            v-if="showsAwg && form.awg"
            v-model="form.awg"
            v-model:level="form.awgLevel"
            v-model:mode="form.awgMode"
            :drawing="drawing"
            :downgraded="downgraded"
            :editing="editing && props.iface.mode === 'amnezia'"
            :field-name="fieldName"
            :field-error="fieldError"
            @draw="(lv) => drawAwg(lv || form.awgLevel)"
            @clear="clearError"
          />
          <div v-else-if="showsAwg && drawing" class="awg-wait"><AntIcon name="LoadingOutlined" class="spin" />{{ t('interface.awgDrawing') }}</div>

          <div v-if="!isXray" class="arow16">
            <div class="acol12">
              <div class="aform-item">
                <label class="aform-label" for="if-dns">DNS</label>
                <label class="ainput block has-ic">
                  <span class="in-ic"><AntIcon name="GlobalOutlined" /></span>
                  <input id="if-dns" v-model="form.dns" class="ltr" placeholder="1.1.1.1" />
                </label>
                <p class="field-hint">{{ t('interface.dnsSub') }}</p>
              </div>
            </div>
            <div class="acol12">
              <div class="aform-item">
                <label class="aform-label" for="if-mtu">MTU</label>
                <label class="ainput number" :class="{ invalid: fieldName === 'mtu' }">
                  <input id="if-mtu" v-model="form.mtu" data-field="mtu" type="number" min="576" max="9000" class="ltr" @input="clearError('mtu'); mtuTouched = true" />
                </label>
                <p v-if="fieldName === 'mtu'" class="field-error" role="alert">{{ fieldError }}</p>
                <p v-else-if="showsAwg && linkMtu" class="aform-extra">{{ t('interface.awgLinkMtu').replace('{n}', linkMtu) }}</p>
                <p v-else class="field-hint">{{ t('interface.mtuSub') }}</p>
              </div>
            </div>
          </div>

          <!-- WireGuard client-config overrides. Left blank they are the
               defaults clients always had; set, they ride into every device's
               config (and the guide beside it) for this tunnel. -->
          <template v-if="isWireGuard">
            <div class="section-head"><span>{{ t('interface.sectionWgAdvanced') }}</span><span class="section-rule"></span></div>
            <div class="arow16">
              <div class="acol12">
                <div class="aform-item">
                  <label class="aform-label" for="if-keepalive">{{ t('interface.keepalive') }} <HelpTip :text="t('interface.keepaliveSub')" /></label>
                  <label class="ainput number" :class="{ invalid: fieldName === 'wgAdvanced.keepalive' }">
                    <input id="if-keepalive" v-model="form.wgAdvanced.keepalive" data-field="wgAdvanced.keepalive" type="number" min="0" max="65535" class="ltr" placeholder="25" @input="clearError('wgAdvanced.keepalive')" />
                  </label>
                  <p v-if="fieldName === 'wgAdvanced.keepalive'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
              <div class="acol12">
                <div class="aform-item">
                  <label class="aform-label" for="if-cmtu">{{ t('interface.clientMtu') }} <HelpTip :text="t('interface.clientMtuSub')" /></label>
                  <label class="ainput number" :class="{ invalid: fieldName === 'wgAdvanced.mtu' }">
                    <input id="if-cmtu" v-model="form.wgAdvanced.mtu" data-field="wgAdvanced.mtu" type="number" min="576" max="9000" class="ltr" :placeholder="String(form.mtu || 1420)" @input="clearError('wgAdvanced.mtu')" />
                  </label>
                  <p v-if="fieldName === 'wgAdvanced.mtu'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
            </div>
            <div class="arow16">
              <div class="acol24">
                <div class="aform-item">
                  <label class="aform-label" for="if-aips">{{ t('interface.clientAllowedIps') }} <HelpTip :text="t('interface.clientAllowedIpsSub')" /></label>
                  <label class="ainput block" :class="{ invalid: fieldName === 'wgAdvanced.allowedIps' }">
                    <input id="if-aips" v-model="form.wgAdvanced.allowedIps" data-field="wgAdvanced.allowedIps" class="ltr" placeholder="0.0.0.0/0, ::/0" @input="clearError('wgAdvanced.allowedIps')" />
                  </label>
                  <p v-if="fieldName === 'wgAdvanced.allowedIps'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
            </div>
            <div class="arow16">
              <div class="acol24">
                <div class="aform-item">
                  <label class="aform-label" for="if-postup">PostUp <HelpTip :text="t('interface.postUpSub')" /></label>
                  <textarea id="if-postup" v-model="form.wgAdvanced.postUp" data-field="wgAdvanced.postUp" class="hook-area ltr" :class="{ invalid: fieldName === 'wgAdvanced.postUp' }" rows="3" spellcheck="false" placeholder="iptables -A FORWARD -i %i -j ACCEPT" @input="clearError('wgAdvanced.postUp')"></textarea>
                  <p v-if="fieldName === 'wgAdvanced.postUp'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
            </div>
            <div class="arow16">
              <div class="acol24">
                <div class="aform-item">
                  <label class="aform-label" for="if-postdown">PostDown <HelpTip :text="t('interface.postDownSub')" /></label>
                  <textarea id="if-postdown" v-model="form.wgAdvanced.postDown" data-field="wgAdvanced.postDown" class="hook-area ltr" :class="{ invalid: fieldName === 'wgAdvanced.postDown' }" rows="3" spellcheck="false" placeholder="iptables -D FORWARD -i %i -j ACCEPT" @input="clearError('wgAdvanced.postDown')"></textarea>
                  <p v-if="fieldName === 'wgAdvanced.postDown'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
            </div>
            <p class="field-hint hook-hint">{{ t('interface.hookHint') }}</p>
          </template>

          <!-- mirror: the borrowed site every stranger is relayed to,
               and whose name a device's hello asks for. -->
          <template v-if="fakeChosen">
            <div class="arow16">
              <div class="acol24">
                <div class="aform-item">
                  <label class="aform-label required" for="if-fake-site">{{ t('interface.fakeSite') }} <HelpTip :text="t('interface.fakeSiteHint')" /></label>
                  <label class="ainput block" :class="{ invalid: fieldName === 'transportWs.site' }">
                    <input id="if-fake-site" v-model.trim="form.ws.site" data-field="transportWs.site" class="ltr" placeholder="www.wikipedia.org:443" required @input="clearError('transportWs.site')" />
                  </label>
                  <p v-if="fieldName === 'transportWs.site'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
            </div>
          </template>

          <!-- anchor, drift, relay and bare: the name devices
               reach, the path they send on, and the site every stranger sees.
               The path is drawn when left empty; the operator's web server
               needs it, so it shows once saved. drift, relay and
               bare add their front's
               settings, bare its cookie's name, and anchor whose
               certificate it serves. -->
          <template v-if="wsChosen">
            <div class="arow16">
              <div class="acol12">
                <div class="aform-item">
                  <label class="aform-label" for="if-ws-host">{{ tlsChosen ? t('interface.tlsHost') : t('interface.wsHost') }} <HelpTip :text="tlsChosen ? t('interface.tlsHostHint') : plainChosen ? t('interface.plainHostHint') : t('interface.wsHostHint')" /></label>
                  <label class="ainput block" :class="{ invalid: fieldName === 'transportWs.host' }">
                    <input id="if-ws-host" v-model.trim="form.ws.host" data-field="transportWs.host" class="ltr" :placeholder="tlsChosen ? 'edge.example.com' : 'cdn.example.com'" @input="clearError('transportWs.host')" />
                  </label>
                  <p v-if="fieldName === 'transportWs.host'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
              <div v-if="frontChosen" class="acol12">
                <div class="aform-item">
                  <label class="aform-label" for="if-ws-front-port">{{ t('interface.wsFrontPort') }} <HelpTip :text="plainChosen ? t('interface.plainFrontPortHint') : t('interface.wsFrontPortHint')" /></label>
                  <label class="ainput number" :class="{ invalid: fieldName === 'transportWs.frontPort' }">
                    <input id="if-ws-front-port" v-model="form.ws.frontPort" data-field="transportWs.frontPort" type="number" min="1" max="65535" class="ltr" :placeholder="plainChosen ? '80' : '443'" @input="clearError('transportWs.frontPort')" />
                  </label>
                  <p v-if="fieldName === 'transportWs.frontPort'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
            </div>
            <div class="arow16">
              <div class="acol12">
                <div class="aform-item">
                  <label class="aform-label" for="if-ws-path">{{ t('interface.wsPath') }} <HelpTip :text="pollChosen ? t('interface.pollPathHint') : t('interface.wsPathHint')" /></label>
                  <label class="ainput block" :class="{ invalid: fieldName === 'transportWs.path' }">
                    <input id="if-ws-path" v-model.trim="form.ws.path" data-field="transportWs.path" class="ltr" :placeholder="t('interface.wsPathDrawn')" @input="clearError('transportWs.path')" />
                  </label>
                  <p v-if="fieldName === 'transportWs.path'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
              <div v-if="shapeChosen" class="acol12">
                <div class="aform-item">
                  <label class="aform-label" for="if-ws-shape">{{ t('interface.wsShape') }} <HelpTip :text="t('interface.wsShapeHint')" /></label>
                  <div class="aselect" :class="{ invalid: fieldName === 'transportWs.shape' }">
                    <select id="if-ws-shape" v-model="form.ws.shape" data-field="transportWs.shape" @change="clearError('transportWs.shape')">
                      <option value="get-poll">{{ t('interface.shapeGetPoll') }}</option>
                      <option value="put-poll">{{ t('interface.shapePutPoll') }}</option>
                      <option value="get-stream">{{ t('interface.shapeGetStream') }}</option>
                      <option value="post-stream">{{ t('interface.shapePostStream') }}</option>
                    </select>
                  </div>
                  <p v-if="fieldName === 'transportWs.shape'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
              <div class="acol12">
                <div class="aform-item">
                  <label class="aform-label" for="if-ws-origin">{{ t('interface.wsOrigin') }} <HelpTip :text="tlsChosen ? t('interface.tlsOriginHint') : plainChosen ? t('interface.plainOriginHint') : t('interface.wsOriginHint')" /></label>
                  <label class="ainput block" :class="{ invalid: fieldName === 'transportWs.origin' }">
                    <input id="if-ws-origin" v-model.trim="form.ws.origin" data-field="transportWs.origin" class="ltr" placeholder="http://127.0.0.1:8080" :required="plainChosen || tlsChosen" @input="clearError('transportWs.origin')" />
                  </label>
                  <p v-if="fieldName === 'transportWs.origin'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
            </div>
            <div v-if="frontChosen" class="arow16">
              <div class="acol12">
                <div class="aform-item">
                  <label class="aform-label" for="if-ws-proxies">{{ t('interface.wsProxies') }} <HelpTip :text="t('interface.wsProxiesHint')" /></label>
                  <label class="ainput block" :class="{ invalid: fieldName === 'transportWs.proxies' }">
                    <input id="if-ws-proxies" v-model.trim="form.ws.proxies" data-field="transportWs.proxies" class="ltr" :placeholder="t('interface.wsProxiesNone')" @input="clearError('transportWs.proxies')" />
                  </label>
                  <p v-if="fieldName === 'transportWs.proxies'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
              <div class="acol12">
                <div class="aform-item">
                  <label class="aform-label" for="if-ws-header">{{ t('interface.wsClientHeader') }} <HelpTip :text="t('interface.wsClientHeaderHint')" /></label>
                  <label class="ainput block" :class="{ invalid: fieldName === 'transportWs.clientHeader' }">
                    <input id="if-ws-header" v-model.trim="form.ws.clientHeader" data-field="transportWs.clientHeader" class="ltr" placeholder="X-Forwarded-For" @input="clearError('transportWs.clientHeader')" />
                  </label>
                  <p v-if="fieldName === 'transportWs.clientHeader'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
            </div>
            <div v-if="plainChosen" class="arow16">
              <div class="acol12">
                <div class="aform-item">
                  <label class="aform-label" for="if-ws-cookie">{{ t('interface.plainCookie') }} <HelpTip :text="t('interface.plainCookieHint')" /></label>
                  <label class="ainput block" :class="{ invalid: fieldName === 'transportWs.cookie' }">
                    <input id="if-ws-cookie" v-model.trim="form.ws.cookie" data-field="transportWs.cookie" class="ltr" maxlength="32" :placeholder="t('interface.wsPathDrawn')" @input="clearError('transportWs.cookie')" />
                  </label>
                  <p v-if="fieldName === 'transportWs.cookie'" class="field-error" role="alert">{{ fieldError }}</p>
                </div>
              </div>
            </div>
            <template v-if="tlsChosen">
              <div class="aform-item">
                <div class="opt-card" :class="{ on: form.ws.usePanelCert }" data-field="transportWs.usePanelCert">
                  <div class="opt-text">
                    <div class="opt-title">{{ t('interface.tlsPanelCert') }}</div>
                    <div class="opt-desc">{{ t('interface.tlsPanelCertDesc') }}</div>
                  </div>
                  <Toggle v-model="form.ws.usePanelCert" :label="t('interface.tlsPanelCert')" @update:model-value="clearError('transportWs.usePanelCert')" />
                </div>
                <p v-if="fieldName === 'transportWs.usePanelCert'" class="field-error" role="alert">{{ fieldError }}</p>
                <div v-if="tlsCertSource" class="aalert slim" :class="tlsCertSource === 'panel' ? 'success' : 'info'">
                  <AntIcon :name="tlsCertSource === 'panel' ? 'CheckCircleOutlined' : 'InfoCircleOutlined'" />
                  <span>{{ t(tlsCertSource === 'panel' ? 'interface.tlsCertPanel' : 'interface.tlsCertOwn') }}</span>
                </div>
              </div>
              <div class="aform-item">
                <div class="opt-card" :class="{ on: form.ws.proxyProtocol }">
                  <div class="opt-text">
                    <div class="opt-title">{{ t('interface.tlsProxyProtocol') }}</div>
                    <div class="opt-desc">{{ t('interface.tlsProxyProtocolDesc') }}</div>
                  </div>
                  <Toggle v-model="form.ws.proxyProtocol" :label="t('interface.tlsProxyProtocol')" />
                </div>
              </div>
            </template>
          </template>
          </div>

          <!-- L2TP only: the key every device types beside its own sign-in,
               the routers that have no IPsec, and what customers connect
               from -- under one heading, since none of it is anyone else's. -->
          <section v-if="isL2TP" class="l2tp-box" aria-labelledby="if-l2tp">
            <div id="if-l2tp" class="l2tp-head"><AntIcon name="SafetyCertificateOutlined" />{{ t('interface.l2tpSection') }}</div>

            <div class="aform-item">
              <label class="aform-label" for="if-psk">
                {{ t('interface.psk') }} <HelpTip :text="t('interface.pskHint')" />
                <span v-if="pskStrength" class="atag psk-tag" :class="pskStrength.cls">{{ t(pskStrength.key) }}</span>
              </label>
              <div class="acompact">
                <label class="ainput block" :class="{ invalid: fieldName === 'psk' }">
                  <input
                    id="if-psk"
                    v-model="form.psk"
                    data-field="psk"
                    class="mono"
                    :dir="form.psk || store.locale !== 'fa' ? 'ltr' : 'rtl'"
                    autocomplete="off"
                    spellcheck="false"
                    maxlength="64"
                    :placeholder="t('interface.pskAuto')"
                    @input="clearError('psk')"
                  />
                </label>
                <button v-if="form.psk" type="button" class="abtn icon" :title="t('action.copy')" :aria-label="t('action.copy')" @click="copy(form.psk)"><AntIcon name="CopyOutlined" /></button>
                <button type="button" class="abtn icon" :title="t('client.generate')" :aria-label="t('client.generate')" @click="form.psk = randomPSK(); clearError('psk')"><AntIcon name="ReloadOutlined" /></button>
              </div>
              <p v-if="fieldName === 'psk'" class="field-error" role="alert">{{ fieldError }}</p>
              <Transition name="reveal">
                <div v-if="fieldName !== 'psk' && form.psk && form.psk.length < WEAK_PSK" class="aalert warning slim"><AntIcon name="WarningOutlined" /><span>{{ t('interface.pskWeak') }}</span></div>
              </Transition>
              <Transition name="reveal">
                <div v-if="fieldName !== 'psk' && form.psk.length > 32" class="aalert info slim"><AntIcon name="InfoCircleOutlined" /><span>{{ t('interface.pskLong') }}</span></div>
              </Transition>
            </div>

            <!-- Routers whose L2TP client has no IPsec. Off unless turned on,
                 and while it is on the form says what it costs. -->
            <div class="aform-item">
              <div class="opt-card" :class="{ on: form.l2tpPlain }" data-field="l2tpPlain" tabindex="-1">
                <div class="opt-text">
                  <div class="opt-title">{{ t('interface.l2tpPlain') }} <HelpTip :text="t('interface.l2tpPlainHint')" /></div>
                  <div class="opt-desc">{{ t('interface.l2tpPlainShort') }}</div>
                </div>
                <Toggle v-model="form.l2tpPlain" :label="t('interface.l2tpPlain')" @update:model-value="clearError('l2tpPlain')" />
              </div>
              <p v-if="fieldName === 'l2tpPlain'" class="field-error" role="alert">{{ fieldError }}</p>
              <Transition name="reveal">
                <div v-if="form.l2tpPlain" class="aalert warning slim"><AntIcon name="WarningOutlined" /><span>{{ t('interface.l2tpPlainWarn') }}</span></div>
              </Transition>
            </div>

            <!-- What the customers of this tunnel can connect from: each gets
                 their own device's steps on their page. Folded, since it is
                 something to look up rather than to set. -->
            <div v-if="l2tpDevices.length" class="acollapse dev-collapse">
              <div class="acollapse-item" :class="{ open: devicesOpen }">
                <button type="button" class="acollapse-header" :aria-expanded="devicesOpen" @click="devicesOpen = !devicesOpen">
                  <span class="acollapse-expand"><AntIcon name="RightOutlined" class="dir-icon" /></span>
                  <span class="acollapse-label">{{ t('interface.l2tpDevices') }}</span>
                  <span class="acollapse-extra dev-counts">
                    <span class="atag green"><AntIcon name="LockOutlined" /> {{ ipsecDevices.length }}</span>
                    <span v-if="form.l2tpPlain" class="atag orange"><AntIcon name="WarningOutlined" /> {{ plainDevices.length }}</span>
                  </span>
                </button>
                <Transition name="reveal">
                  <div v-if="devicesOpen" class="acollapse-content">
                    <div class="acollapse-box dev-box">
                      <p class="dev-lead">{{ t('interface.l2tpDevicesLead') }}</p>
                      <div class="dev-group">
                        <div class="dev-label"><AntIcon name="LockOutlined" class="ok" />{{ t('interface.l2tpWithIPsec') }}</div>
                        <div class="dev-tags">
                          <span v-for="d in ipsecDevices" :key="d.id" class="atag" dir="auto">{{ deviceName(d) }}</span>
                        </div>
                      </div>
                      <div class="dev-group" :class="{ off: !form.l2tpPlain }">
                        <div class="dev-label">
                          <AntIcon name="WarningOutlined" class="warn" />{{ t('interface.l2tpWithoutIPsec') }}
                          <span v-if="!form.l2tpPlain" class="dev-off">{{ t('interface.l2tpPlainOffNote') }}</span>
                        </div>
                        <div class="dev-tags">
                          <span v-for="d in plainDevices" :key="d.id" class="atag" dir="auto">{{ deviceName(d) }}</span>
                        </div>
                      </div>
                    </div>
                  </div>
                </Transition>
              </div>
            </div>
          </section>

          <!-- OpenConnect: what Cisco Secure Client dials. -->
          <section v-if="isOC" class="l2tp-box" aria-labelledby="if-oc">
            <div id="if-oc" class="l2tp-head"><AntIcon name="SafetyCertificateOutlined" />{{ t('interface.ocSection') }}</div>
            <div class="aform-item">
              <div class="opt-card" :class="{ on: form.oc.dtls }">
                <div class="opt-text">
                  <div class="opt-title">DTLS</div>
                  <div class="opt-desc">{{ t('interface.ocDtlsDesc') }}</div>
                </div>
                <Toggle v-model="form.oc.dtls" label="DTLS" @update:model-value="clearError('listenPort')" />
              </div>
            </div>
            <div class="aform-item">
              <div class="opt-card" :class="{ on: form.oc.camouflage }">
                <div class="opt-text">
                  <div class="opt-title">{{ t('interface.ocCamouflage') }} <HelpTip :text="t('interface.ocCamouflageHint')" /></div>
                  <div class="opt-desc">{{ t('interface.ocCamouflageDesc') }}</div>
                </div>
                <Toggle v-model="form.oc.camouflage" :label="t('interface.ocCamouflage')" />
              </div>
              <Transition name="reveal">
                <div v-if="form.oc.camouflage" class="acompact oc-secret">
                  <label class="ainput block" :class="{ invalid: fieldName === 'openconnect.camouflageSecret' }">
                    <input v-model="form.oc.camouflageSecret" data-field="openconnect.camouflageSecret" class="mono ltr" autocomplete="off" spellcheck="false" maxlength="64" :placeholder="t('interface.ocSecretAuto')" @input="clearError('openconnect.camouflageSecret')" />
                  </label>
                  <button type="button" class="abtn icon" :title="t('client.generate')" :aria-label="t('client.generate')" @click="drawCamouflage"><AntIcon name="ReloadOutlined" /></button>
                </div>
              </Transition>
              <p v-if="fieldName === 'openconnect.camouflageSecret'" class="field-error" role="alert">{{ fieldError }}</p>
            </div>
            <div class="aform-item">
              <div class="opt-card" :class="{ on: form.oc.usePanelCert }">
                <div class="opt-text">
                  <div class="opt-title">{{ t('interface.ocPanelCert') }}</div>
                  <div class="opt-desc">{{ t('interface.ocPanelCertDesc') }}</div>
                </div>
                <Toggle v-model="form.oc.usePanelCert" :label="t('interface.ocPanelCert')" />
              </div>
              <div v-if="editing && props.iface.openconnect?.certSource" class="aalert slim" :class="props.iface.openconnect.certSource === 'panel' ? 'success' : 'info'">
                <AntIcon :name="props.iface.openconnect.certSource === 'panel' ? 'CheckCircleOutlined' : 'InfoCircleOutlined'" />
                <span>{{ t(props.iface.openconnect.certSource === 'panel' ? 'interface.ocCertPanel' : 'interface.ocCertOwn') }}</span>
              </div>
            </div>
          </section>

          <!-- Native xray: a VLESS inbound this panel runs, in tabs the way an
               operator thinks about one -- what it is, the protocol, how it is
               carried and secured, what it reads, where it routes. The panel
               draws the keys on create. All panels stay mounted (v-show) so a
               half-filled field or the routing editor's state survives a tab
               switch. -->
          <section v-if="isXrayNative" class="xray-tabs" aria-labelledby="if-xray">
            <h3 id="if-xray" class="sr-only">{{ t('interface.xraySection') }}</h3>
            <div class="tabs" role="tablist" :aria-label="t('interface.xraySection')">
              <button
                v-for="tb in xrayVisibleTabs"
                :key="tb.key"
                type="button"
                role="tab"
                class="tab"
                :class="{ on: xrayTab === tb.key }"
                :aria-selected="xrayTab === tb.key"
                @click="xrayTab = tb.key"
              >
                <AntIcon :name="tb.icon" />{{ t(`interface.xrayTab.${tb.key}`) }}
              </button>
            </div>

            <!-- Basics: what it is and where it listens. The base choices
                 (enabled, server, protocol) lead the tab, since the tabs are
                 the form's navigation and this is the first one. -->
            <div v-show="xrayTab === 'basics'" class="xray-panel" role="tabpanel">
              <div v-if="editing" class="aform-item enabled-line">
                <Toggle v-model="form.enabled" :label="t('table.enabled')" />
                <span class="enabled-text">{{ t('table.enabled') }}</span>
                <HelpTip :text="t('interface.enabledHint')" />
              </div>
              <div class="arow16">
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-node">{{ t('interface.node') }} <HelpTip v-if="editing" :text="t('interface.nodeLocked')" /></label>
                    <div class="aselect has-ic" :class="{ disabled: editing || !canChooseNode, invalid: fieldName === 'nodeId' }">
                      <span class="in-ic"><AntIcon name="CloudServerOutlined" /></span>
                      <select id="if-xray-node" v-model="form.nodeId" data-field="nodeId" :disabled="editing || !canChooseNode" @change="clearError('nodeId')">
                        <option v-for="n in nodes" :key="n.id" :value="n.id">{{ n.name }}{{ n.kind === 'local' ? ` — ${t('interface.thisServer')}` : '' }}</option>
                      </select>
                    </div>
                    <p v-if="fieldName === 'nodeId'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ t('interface.serverHint') }}</p>
                  </div>
                </div>
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label required" for="if-xray-proto">{{ t('client.protocol') }}</label>
                    <div class="aselect has-ic" :class="{ disabled: editing, invalid: fieldName === 'protocol' }">
                      <span class="in-ic ok"><AntIcon name="SafetyCertificateOutlined" /></span>
                      <select id="if-xray-proto" :value="protocolSelected" data-field="protocol" :disabled="editing" @change="chooseMenu($event.target.value)">
                        <option v-for="p in protocolMenu" :key="p" :value="p">{{ protocolLabel(p) }}</option>
                      </select>
                    </div>
                    <p v-if="fieldName === 'protocol'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ protoHint }}</p>
                  </div>
                </div>
              </div>
              <div class="arow16">
                <div class="acol8">
                  <div class="aform-item">
                    <label class="aform-label required" for="if-xray-name">{{ t('interface.xrayRemark') }}</label>
                    <label class="ainput block has-ic" :class="{ invalid: fieldName === 'name' }">
                      <span class="in-ic mono-ic">#</span>
                      <input id="if-xray-name" v-model="form.name" data-field="name" class="ltr" @input="clearError('name')" />
                    </label>
                    <p v-if="fieldName === 'name'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ t('interface.xrayRemarkHint') }}</p>
                  </div>
                </div>
                <div class="acol8">
                  <div class="aform-item">
                    <label class="aform-label required" for="if-xray-host">{{ t('interface.endpoint') }} <HelpTip :text="t('interface.endpointHint')" /></label>
                    <label class="ainput block has-ic" :class="{ invalid: fieldName === 'endpointHost' }">
                      <span class="in-ic"><AntIcon name="LinkOutlined" /></span>
                      <input id="if-xray-host" v-model="form.endpointHost" data-field="endpointHost" class="ltr" placeholder="vpn.example.com" @input="clearError('endpointHost')" />
                    </label>
                    <p v-if="fieldName === 'endpointHost'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ t('interface.endpointSub') }}</p>
                  </div>
                </div>
                <div class="acol8">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-listen">{{ t('interface.xrayListen') }} <HelpTip :text="t('interface.xrayListenHint')" /></label>
                    <label class="ainput block has-ic" :class="{ invalid: fieldName === 'xrayNative' }">
                      <span class="in-ic"><AntIcon name="GlobalOutlined" /></span>
                      <input id="if-xray-listen" v-model="form.xray.listen" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.xrayListenPlaceholder')" @input="clearError('xrayNative')" />
                    </label>
                    <p class="field-hint">{{ t('interface.xrayListenSub') }}</p>
                  </div>
                </div>
              </div>
              <!-- The choices that define the inbound: variant, how it is
                   carried, and the port it listens on, in one row. Shadowsocks
                   carries its own cipher over plain TCP, so its second column is
                   the cipher, not a transport. A native inbound has no overlay
                   (subnet, NAT, DNS, MTU): the panel fills those itself, so they
                   are not shown. -->
              <div class="section-head"><span>{{ t('interface.xrayConnectHead') }}</span><span class="section-rule"></span></div>
              <div class="arow16">
                <div class="acol8">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-variant">{{ t('interface.xrayVariant') }}</label>
                    <div class="aselect has-ic">
                      <span class="in-ic ok"><AntIcon name="ApiOutlined" /></span>
                      <select id="if-xray-variant" v-model="form.xray.variant">
                        <option value="vless">VLESS</option>
                        <option value="vmess">VMess</option>
                        <option value="trojan">Trojan</option>
                        <option value="shadowsocks">Shadowsocks</option>
                      </select>
                    </div>
                    <p class="field-hint">{{ t(`interface.xrayVariantHint.${form.xray.variant}`) }}</p>
                  </div>
                </div>
                <div class="acol8">
                  <div v-if="form.xray.variant === 'shadowsocks'" class="aform-item">
                    <label class="aform-label" for="if-xray-method">{{ t('interface.xrayMethod') }}</label>
                    <div class="aselect has-ic">
                      <span class="in-ic ok"><AntIcon name="SafetyCertificateOutlined" /></span>
                      <select id="if-xray-method" v-model="form.xray.method">
                        <option value="2022-blake3-aes-128-gcm">2022-blake3-aes-128-gcm</option>
                        <option value="2022-blake3-aes-256-gcm">2022-blake3-aes-256-gcm</option>
                      </select>
                    </div>
                    <p class="field-hint">{{ t('interface.xrayMethodHint') }}</p>
                  </div>
                  <div v-else class="aform-item">
                    <label class="aform-label" for="if-xray-net">{{ t('interface.xrayTransport') }}</label>
                    <div class="aselect has-ic">
                      <span class="in-ic ok"><AntIcon name="DeploymentUnitOutlined" /></span>
                      <select id="if-xray-net" v-model="form.xray.transport">
                        <option value="tcp">TCP</option>
                        <option value="ws">WebSocket</option>
                        <option value="grpc">gRPC</option>
                        <option value="httpupgrade">HTTPUpgrade</option>
                        <option value="xhttp">XHTTP</option>
                        <option value="kcp">mKCP</option>
                      </select>
                    </div>
                    <p class="field-hint">{{ t(`interface.xrayTransportHint.${form.xray.transport}`) }}</p>
                  </div>
                </div>
                <div class="acol8">
                  <div class="aform-item">
                    <label class="aform-label required" for="if-xray-port">{{ t('interface.port') }}</label>
                    <label class="ainput number" :class="{ invalid: fieldName === 'listenPort' }">
                      <input id="if-xray-port" v-model="form.listenPort" data-field="listenPort" type="number" min="1" max="65535" class="ltr" @input="clearError('listenPort')" />
                    </label>
                    <p v-if="fieldName === 'listenPort'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ t('interface.portSub') }}</p>
                  </div>
                </div>
              </div>

              <!-- Shadowsocks network and replay check. -->
              <div v-if="form.xray.variant === 'shadowsocks'" class="arow16">
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-ssnet">{{ t('interface.xraySsNetwork') }}</label>
                    <div class="aselect has-ic">
                      <span class="in-ic ok"><AntIcon name="DeploymentUnitOutlined" /></span>
                      <select id="if-xray-ssnet" v-model="form.xray.ssNetwork">
                        <option value="tcp,udp">TCP + UDP</option>
                        <option value="tcp">TCP</option>
                        <option value="udp">UDP</option>
                      </select>
                    </div>
                  </div>
                </div>
                <div class="acol12">
                  <div class="aform-item">
                    <div class="opt-card" :class="{ on: form.xray.ivCheck }">
                      <div class="opt-text">
                        <div class="opt-title">{{ t('interface.xrayIvCheck') }}</div>
                        <div class="opt-desc">{{ t('interface.xrayIvCheckDesc') }}</div>
                      </div>
                      <Toggle v-model="form.xray.ivCheck" :label="t('interface.xrayIvCheck')" />
                    </div>
                  </div>
                </div>
              </div>

              <!-- VLESS post-quantum encryption: VLESS only. -->
              <div v-if="form.xray.variant === 'vless'" class="aform-item">
                <div class="opt-card" :class="{ on: form.xray.vlessEnc }">
                  <div class="opt-text">
                    <div class="opt-title">{{ t('interface.xrayVlessEnc') }}</div>
                    <div class="opt-desc">{{ t('interface.xrayVlessEncDesc') }}</div>
                  </div>
                  <Toggle v-model="form.xray.vlessEnc" :label="t('interface.xrayVlessEnc')" />
                </div>
              </div>

              <!-- Disable the vision flow: only where one would otherwise apply
                   (VLESS over raw TCP with TLS or Reality). -->
              <div v-if="form.xray.variant === 'vless' && form.xray.transport === 'tcp' && form.xray.security !== 'none'" class="aform-item">
                <div class="opt-card" :class="{ on: form.xray.disableFlow }">
                  <div class="opt-text">
                    <div class="opt-title">{{ t('interface.xrayDisableFlow') }}</div>
                    <div class="opt-desc">{{ t('interface.xrayDisableFlowDesc') }}</div>
                  </div>
                  <Toggle v-model="form.xray.disableFlow" :label="t('interface.xrayDisableFlow')" />
                </div>
              </div>

              <!-- Transport settings, each only where its transport is chosen. -->
              <div v-if="['ws', 'httpupgrade', 'xhttp'].includes(form.xray.transport) && form.xray.variant !== 'shadowsocks'" class="arow16">
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-path">{{ t('interface.xrayPath') }}</label>
                    <label class="ainput block"><input id="if-xray-path" v-model="form.xray.path" class="ltr" autocomplete="off" spellcheck="false" placeholder="/" /></label>
                  </div>
                </div>
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-host2">{{ t('interface.xrayHost') }}</label>
                    <label class="ainput block"><input id="if-xray-host2" v-model="form.xray.host" class="ltr" autocomplete="off" spellcheck="false" placeholder="cdn.example.com" /></label>
                  </div>
                </div>
              </div>
              <div v-else-if="form.xray.transport === 'grpc' && form.xray.variant !== 'shadowsocks'" class="aform-item">
                <label class="aform-label" for="if-xray-svc">{{ t('interface.xrayServiceName') }}</label>
                <label class="ainput block"><input id="if-xray-svc" v-model="form.xray.serviceName" class="ltr" autocomplete="off" spellcheck="false" placeholder="grpc" /></label>
              </div>
              <div v-else-if="form.xray.transport === 'kcp' && form.xray.variant !== 'shadowsocks'" class="arow16">
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-kcp-hdr">{{ t('interface.xrayHeaderType') }}</label>
                    <div class="aselect has-ic">
                      <span class="in-ic ok"><AntIcon name="ApiOutlined" /></span>
                      <select id="if-xray-kcp-hdr" v-model="form.xray.headerType">
                        <option v-for="h in ['none', 'srtp', 'utp', 'wechat-video', 'dtls', 'wireguard']" :key="h" :value="h">{{ h }}</option>
                      </select>
                    </div>
                  </div>
                </div>
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-seed">{{ t('interface.xraySeed') }}</label>
                    <label class="ainput block"><input id="if-xray-seed" v-model="form.xray.seed" class="ltr" autocomplete="off" spellcheck="false" /></label>
                  </div>
                </div>
              </div>
              <div v-if="form.xray.transport === 'xhttp' && form.xray.variant !== 'shadowsocks'" class="aform-item">
                <label class="aform-label" for="if-xray-xmode">{{ t('interface.xrayXhttpMode') }}</label>
                <div class="aselect has-ic">
                  <span class="in-ic ok"><AntIcon name="ApiOutlined" /></span>
                  <select id="if-xray-xmode" v-model="form.xray.xhttpMode">
                    <option v-for="m in ['auto', 'packet-up', 'stream-up', 'stream-one']" :key="m" :value="m">{{ m }}</option>
                  </select>
                </div>
              </div>

              <!-- Fallbacks couple protocol and transport: VLESS or Trojan over
                   raw TCP can hand an unrecognised handshake to other ports, so
                   the inbound shares its port with a real site. An ordered list,
                   matched top to bottom on SNI, ALPN and path. -->
              <div v-if="(form.xray.variant === 'vless' || form.xray.variant === 'trojan') && form.xray.transport === 'tcp'" class="aform-item">
                <div class="section-head"><span>{{ t('interface.xrayFallbacks') }}</span><span class="section-rule"></span></div>
                <p class="field-hint fb-intro">{{ t('interface.xrayFallbacksHint') }}</p>
                <div v-for="(fb, i) in form.xray.fallbacks" :key="i" class="fb-row">
                  <div class="fb-grid">
                    <label class="ainput block sm"><input v-model="fb.name" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.xrayFbName')" /></label>
                    <label class="ainput block sm"><input v-model="fb.alpn" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.xrayFbAlpn')" /></label>
                    <label class="ainput block sm"><input v-model="fb.path" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.xrayFbPath')" /></label>
                    <label class="ainput block sm"><input v-model="fb.dest" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.xrayFbDest')" /></label>
                    <label class="ainput number sm"><input v-model="fb.xver" type="number" min="0" max="2" class="ltr" :placeholder="t('interface.xrayFbXver')" /></label>
                  </div>
                  <button type="button" class="abtn icon ghost" :aria-label="t('action.remove')" @click="form.xray.fallbacks.splice(i, 1)"><AntIcon name="DeleteOutlined" /></button>
                </div>
                <button type="button" class="abtn sm add-fb" @click="form.xray.fallbacks.push(xrayFallbackRow())"><AntIcon name="PlusOutlined" />{{ t('interface.xrayFbAdd') }}</button>
              </div>

              <!-- Subscription: how this inbound shows in a customer's links --
                   the address they advertise, where it sorts, whether it shows.
                   The two selects sit together; the custom address joins them as
                   a third only when it is in use, so the row always fills. -->
              <div class="section-head"><span>{{ t('interface.xraySubSection') }}</span><span class="section-rule"></span></div>
              <div class="arow16">
                <div :class="shareIsCustom ? 'acol8' : 'acol12'">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-share-strategy">{{ t('interface.xrayShareStrategy') }} <HelpTip :text="t('interface.xrayShareStrategyHint')" /></label>
                    <div class="aselect has-ic">
                      <span class="in-ic ok"><AntIcon name="ShareAltOutlined" /></span>
                      <select id="if-xray-share-strategy" v-model="form.xray.shareAddrStrategy">
                        <option value="node">{{ t('interface.xrayShareNode') }}</option>
                        <option value="listen">{{ t('interface.xrayShareListen') }}</option>
                        <option value="custom">{{ t('interface.xrayShareCustom') }}</option>
                      </select>
                    </div>
                    <p class="field-hint">{{ t('interface.xrayShareStrategySub') }}</p>
                  </div>
                </div>
                <div v-if="shareIsCustom" class="acol8">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-share-addr">{{ t('interface.xrayShareAddr') }}</label>
                    <label class="ainput block has-ic">
                      <span class="in-ic"><AntIcon name="GlobalOutlined" /></span>
                      <input id="if-xray-share-addr" v-model="form.xray.shareAddr" class="ltr" autocomplete="off" spellcheck="false" placeholder="edge.example.com" />
                    </label>
                    <p class="field-hint">{{ t('interface.xrayShareAddrSub') }}</p>
                  </div>
                </div>
                <div :class="shareIsCustom ? 'acol8' : 'acol12'">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-subsort">{{ t('interface.xraySubSort') }} <HelpTip :text="t('interface.xraySubSortHint')" /></label>
                    <label class="ainput block has-ic">
                      <span class="in-ic"><AntIcon name="SortAscendingOutlined" /></span>
                      <input id="if-xray-subsort" v-model.number="form.xray.subSortIndex" type="number" min="0" class="ltr" />
                    </label>
                    <p class="field-hint">{{ t('interface.xraySubSortSub') }}</p>
                  </div>
                </div>
              </div>
              <div class="aform-item">
                <div class="opt-card" :class="{ on: form.xray.excludeFromSub }">
                  <div class="opt-text">
                    <div class="opt-title">{{ t('interface.xrayExcludeSub') }}</div>
                    <div class="opt-desc">{{ t('interface.xrayExcludeSubDesc') }}</div>
                  </div>
                  <Toggle v-model="form.xray.excludeFromSub" :label="t('interface.xrayExcludeSub')" />
                </div>
              </div>

              <!-- Allowance & lifetime: the inbound's own transfer cap, how it
                   renews, when the inbound stops, and whether a reset keeps each
                   device's figures. The three controls share a row, as Variant,
                   Transport and Port do; the keep-usage switch takes its own
                   full-width card below. All off by default -- the tunnel is
                   uncapped and never expires, as every tunnel was. -->
              <div class="section-head"><span>{{ t('interface.xrayLimitsSection') }}</span><span class="section-rule"></span></div>
              <div class="arow16">
                <div class="acol8">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-limit">{{ t('interface.xrayDataLimit') }} (GB) <HelpTip :text="t('interface.xrayDataLimitHint')" /></label>
                    <label class="ainput block has-ic">
                      <span class="in-ic"><AntIcon name="DashboardOutlined" /></span>
                      <input id="if-xray-limit" v-model="form.dataLimitGb" data-field="dataLimitBytes" type="number" min="0" step="0.1" class="ltr" :placeholder="t('interface.xrayDataLimitNone')" @input="clearError('dataLimitBytes')" />
                    </label>
                    <p class="field-hint">{{ t('interface.xrayDataLimitSub') }}</p>
                  </div>
                </div>
                <div class="acol8">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-reset">{{ t('interface.xrayResetCycle') }} <HelpTip :text="t('interface.xrayResetCycleHint')" /></label>
                    <div class="aselect has-ic">
                      <span class="in-ic"><AntIcon name="SyncOutlined" /></span>
                      <select id="if-xray-reset" v-model="form.resetCycle" data-field="resetCycle" @change="clearError('resetCycle')">
                        <option value="none">{{ t('interface.xrayResetNone') }}</option>
                        <option value="hourly">{{ t('interface.xrayResetHourly') }}</option>
                        <option value="daily">{{ t('interface.xrayResetDaily') }}</option>
                        <option value="weekly">{{ t('interface.xrayResetWeekly') }}</option>
                        <option value="monthly">{{ t('interface.xrayResetMonthly') }}</option>
                      </select>
                    </div>
                    <p class="field-hint">{{ t('interface.xrayResetCycleSub') }}</p>
                  </div>
                </div>
                <div class="acol8">
                  <div class="aform-item" data-field="expiresAtMs">
                    <label class="aform-label" for="if-xray-expires">{{ t('interface.xrayExpires') }} <HelpTip :text="t('interface.xrayExpiresHint')" /></label>
                    <DateField id="if-xray-expires" v-model="form.expiresAt" :min="todayLocal()" :placeholder="t('interface.xrayExpiresNone')" @update:model-value="clearError('expiresAtMs')" />
                    <p class="field-hint">{{ t('interface.xrayExpiresSub') }}</p>
                  </div>
                </div>
              </div>
              <div class="aform-item">
                <div class="opt-card" :class="{ on: form.preserveClientTraffic }">
                  <div class="opt-text">
                    <div class="opt-title">{{ t('interface.xrayPreserveTraffic') }}</div>
                    <div class="opt-desc">{{ t('interface.xrayPreserveTrafficDesc') }}</div>
                  </div>
                  <Toggle v-model="form.preserveClientTraffic" :label="t('interface.xrayPreserveTraffic')" />
                </div>
              </div>
            </div>

            <!-- Transport: the PROXY protocol, per-transport detail, and the
                 listener's socket options. -->
            <div v-show="xrayTab === 'transport'" class="xray-panel" role="tabpanel">
              <div v-if="form.xray.variant === 'shadowsocks'" class="aalert info slim"><AntIcon name="InfoCircleOutlined" /><span>{{ t('interface.xrayTransportSsNote') }}</span></div>
              <template v-else>
                <!-- PROXY protocol: where a fronting CDN or balancer prepends it. -->
                <div v-if="['tcp', 'ws', 'httpupgrade'].includes(form.xray.transport)" class="aform-item">
                  <div class="opt-card" :class="{ on: form.xray.stream.proxyProtocol }">
                    <div class="opt-text">
                      <div class="opt-title">{{ t('interface.xrayProxyProtocol') }}</div>
                      <div class="opt-desc">{{ t('interface.xrayProxyProtocolDesc') }}</div>
                    </div>
                    <Toggle v-model="form.xray.stream.proxyProtocol" :label="t('interface.xrayProxyProtocol')" />
                  </div>
                </div>

                <!-- raw-tcp HTTP masquerade. -->
                <template v-if="form.xray.transport === 'tcp'">
                  <div class="aform-item">
                    <div class="opt-card" :class="{ on: form.xray.stream.tcpHeaderHttp }">
                      <div class="opt-text">
                        <div class="opt-title">{{ t('interface.xrayTcpMasq') }}</div>
                        <div class="opt-desc">{{ t('interface.xrayTcpMasqDesc') }}</div>
                      </div>
                      <Toggle v-model="form.xray.stream.tcpHeaderHttp" :label="t('interface.xrayTcpMasq')" />
                    </div>
                  </div>
                  <div v-if="form.xray.stream.tcpHeaderHttp" class="arow16">
                    <div class="acol12">
                      <div class="aform-item">
                        <label class="aform-label" for="if-xray-masqhost">{{ t('interface.xrayMasqHost') }}</label>
                        <label class="ainput block"><input id="if-xray-masqhost" v-model="form.xray.stream.httpHost" class="ltr" autocomplete="off" spellcheck="false" placeholder="a.example.com, b.example.com" /></label>
                        <p class="field-hint">{{ t('interface.xrayMasqHostHint') }}</p>
                      </div>
                    </div>
                    <div class="acol12">
                      <div class="aform-item">
                        <label class="aform-label" for="if-xray-masqpath">{{ t('interface.xrayMasqPath') }}</label>
                        <label class="ainput block"><input id="if-xray-masqpath" v-model="form.xray.stream.httpPath" class="ltr" autocomplete="off" spellcheck="false" placeholder="/, /assets" /></label>
                        <p class="field-hint">{{ t('interface.xrayMasqPathHint') }}</p>
                      </div>
                    </div>
                  </div>
                </template>

                <!-- ws / httpupgrade extra request headers, and the ws heartbeat. -->
                <template v-if="['ws', 'httpupgrade'].includes(form.xray.transport)">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-wshdr">{{ t('interface.xrayWsHeaders') }}</label>
                    <label class="ainput block area"><textarea id="if-xray-wshdr" v-model="form.xray.stream.wsHeaders" class="ltr" rows="2" autocomplete="off" spellcheck="false" placeholder="X-Header: value"></textarea></label>
                    <p class="field-hint">{{ t('interface.xrayWsHeadersHint') }}</p>
                  </div>
                  <div v-if="form.xray.transport === 'ws'" class="aform-item">
                    <label class="aform-label" for="if-xray-hb">{{ t('interface.xrayHeartbeat') }}</label>
                    <label class="ainput number"><input id="if-xray-hb" v-model="form.xray.stream.heartbeat" type="number" min="0" class="ltr" placeholder="0" /></label>
                    <p class="field-hint">{{ t('interface.xrayHeartbeatHint') }}</p>
                  </div>
                </template>

                <!-- grpc multi-mode and the authority header. -->
                <template v-if="form.xray.transport === 'grpc'">
                  <div class="aform-item">
                    <div class="opt-card" :class="{ on: form.xray.stream.grpcMultiMode }">
                      <div class="opt-text">
                        <div class="opt-title">{{ t('interface.xrayGrpcMultiMode') }}</div>
                        <div class="opt-desc">{{ t('interface.xrayGrpcMultiModeDesc') }}</div>
                      </div>
                      <Toggle v-model="form.xray.stream.grpcMultiMode" :label="t('interface.xrayGrpcMultiMode')" />
                    </div>
                  </div>
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-authority">{{ t('interface.xrayGrpcAuthority') }}</label>
                    <label class="ainput block"><input id="if-xray-authority" v-model="form.xray.stream.grpcAuthority" class="ltr" autocomplete="off" spellcheck="false" placeholder="grpc.example.com" /></label>
                  </div>
                </template>

                <!-- mKCP capacity tuning. -->
                <template v-if="form.xray.transport === 'kcp'">
                  <div class="arow16">
                    <div class="acol6"><div class="aform-item"><label class="aform-label" for="if-xray-kmtu">{{ t('interface.xrayKcpMtu') }}</label><label class="ainput number"><input id="if-xray-kmtu" v-model="form.xray.stream.kcpMtu" type="number" class="ltr" placeholder="1350" /></label></div></div>
                    <div class="acol6"><div class="aform-item"><label class="aform-label" for="if-xray-ktti">{{ t('interface.xrayKcpTti') }}</label><label class="ainput number"><input id="if-xray-ktti" v-model="form.xray.stream.kcpTti" type="number" class="ltr" placeholder="50" /></label></div></div>
                    <div class="acol6"><div class="aform-item"><label class="aform-label" for="if-xray-kup">{{ t('interface.xrayKcpUp') }}</label><label class="ainput number"><input id="if-xray-kup" v-model="form.xray.stream.kcpUp" type="number" class="ltr" placeholder="5" /></label></div></div>
                    <div class="acol6"><div class="aform-item"><label class="aform-label" for="if-xray-kdown">{{ t('interface.xrayKcpDown') }}</label><label class="ainput number"><input id="if-xray-kdown" v-model="form.xray.stream.kcpDown" type="number" class="ltr" placeholder="20" /></label></div></div>
                  </div>
                  <div class="aform-item">
                    <div class="opt-card" :class="{ on: form.xray.stream.kcpCongestion }">
                      <div class="opt-text">
                        <div class="opt-title">{{ t('interface.xrayKcpCongestion') }}</div>
                        <div class="opt-desc">{{ t('interface.xrayKcpCongestionDesc') }}</div>
                      </div>
                      <Toggle v-model="form.xray.stream.kcpCongestion" :label="t('interface.xrayKcpCongestion')" />
                    </div>
                  </div>
                </template>
              </template>

              <!-- Socket options on the listener, for any transport. -->
              <div class="section-head"><span>{{ t('interface.xraySockopt') }}</span><span class="section-rule"></span></div>
              <div class="aform-item">
                <div class="opt-card" :class="{ on: form.xray.sockopt.on }">
                  <div class="opt-text">
                    <div class="opt-title">{{ t('interface.xraySockoptOn') }}</div>
                    <div class="opt-desc">{{ t('interface.xraySockoptDesc') }}</div>
                  </div>
                  <Toggle v-model="form.xray.sockopt.on" :label="t('interface.xraySockoptOn')" />
                </div>
              </div>
              <template v-if="form.xray.sockopt.on">
                <div class="opt-grid">
                  <div class="opt-card sm" :class="{ on: form.xray.sockopt.acceptProxyProtocol }"><span class="opt-title">{{ t('interface.xraySockoptAcceptProxy') }}</span><Toggle v-model="form.xray.sockopt.acceptProxyProtocol" :label="t('interface.xraySockoptAcceptProxy')" /></div>
                  <div class="opt-card sm" :class="{ on: form.xray.sockopt.tcpFastOpen }"><span class="opt-title">{{ t('interface.xraySockoptFastOpen') }}</span><Toggle v-model="form.xray.sockopt.tcpFastOpen" :label="t('interface.xraySockoptFastOpen')" /></div>
                  <div class="opt-card sm" :class="{ on: form.xray.sockopt.tcpMptcp }"><span class="opt-title">{{ t('interface.xraySockoptMptcp') }}</span><Toggle v-model="form.xray.sockopt.tcpMptcp" :label="t('interface.xraySockoptMptcp')" /></div>
                  <div class="opt-card sm" :class="{ on: form.xray.sockopt.v6only }"><span class="opt-title">{{ t('interface.xraySockoptV6only') }}</span><Toggle v-model="form.xray.sockopt.v6only" :label="t('interface.xraySockoptV6only')" /></div>
                </div>
                <div class="arow16">
                  <div class="acol8">
                    <div class="aform-item">
                      <label class="aform-label" for="if-xray-tproxy">{{ t('interface.xraySockoptTproxy') }}</label>
                      <div class="aselect"><select id="if-xray-tproxy" v-model="form.xray.sockopt.tproxy"><option value="">{{ t('interface.xraySockoptAuto') }}</option><option v-for="m in XRAY_SOCKOPT_TPROXY" :key="m" :value="m">{{ m }}</option></select></div>
                    </div>
                  </div>
                  <div class="acol8">
                    <div class="aform-item">
                      <label class="aform-label" for="if-xray-sockds">{{ t('interface.xraySockoptDomainStrategy') }}</label>
                      <div class="aselect"><select id="if-xray-sockds" v-model="form.xray.sockopt.domainStrategy"><option value="">{{ t('interface.xraySockoptAuto') }}</option><option v-for="m in XRAY_SOCKOPT_DOMAINSTRAT" :key="m" :value="m">{{ m }}</option></select></div>
                    </div>
                  </div>
                  <div class="acol8">
                    <div class="aform-item">
                      <label class="aform-label" for="if-xray-sockcong">{{ t('interface.xraySockoptCongestion') }}</label>
                      <div class="aselect"><select id="if-xray-sockcong" v-model="form.xray.sockopt.tcpcongestion"><option value="">{{ t('interface.xraySockoptAuto') }}</option><option v-for="m in XRAY_SOCKOPT_CONGESTION" :key="m" :value="m">{{ m }}</option></select></div>
                    </div>
                  </div>
                </div>
                <div class="arow16">
                  <div class="acol8"><div class="aform-item"><label class="aform-label" for="if-xray-sockmark">{{ t('interface.xraySockoptMark') }}</label><label class="ainput number"><input id="if-xray-sockmark" v-model="form.xray.sockopt.mark" type="number" class="ltr" placeholder="0" /></label></div></div>
                  <div class="acol8"><div class="aform-item"><label class="aform-label" for="if-xray-sockif">{{ t('interface.xraySockoptInterface') }}</label><label class="ainput block"><input id="if-xray-sockif" v-model="form.xray.sockopt.interface" class="ltr" autocomplete="off" spellcheck="false" placeholder="eth0" /></label></div></div>
                  <div class="acol8"><div class="aform-item"><label class="aform-label" for="if-xray-sockdp">{{ t('interface.xraySockoptDialerProxy') }}</label><label class="ainput block"><input id="if-xray-sockdp" v-model="form.xray.sockopt.dialerProxy" class="ltr" autocomplete="off" spellcheck="false" /></label></div></div>
                </div>
                <div class="arow16">
                  <div class="acol6"><div class="aform-item"><label class="aform-label" for="if-xray-ski">{{ t('interface.xraySockoptKeepIdle') }}</label><label class="ainput number"><input id="if-xray-ski" v-model="form.xray.sockopt.tcpKeepAliveIdle" type="number" class="ltr" placeholder="0" /></label></div></div>
                  <div class="acol6"><div class="aform-item"><label class="aform-label" for="if-xray-skv">{{ t('interface.xraySockoptKeepInterval') }}</label><label class="ainput number"><input id="if-xray-skv" v-model="form.xray.sockopt.tcpKeepAliveInterval" type="number" class="ltr" placeholder="0" /></label></div></div>
                  <div class="acol6"><div class="aform-item"><label class="aform-label" for="if-xray-sut">{{ t('interface.xraySockoptUserTimeout') }}</label><label class="ainput number"><input id="if-xray-sut" v-model="form.xray.sockopt.tcpUserTimeout" type="number" class="ltr" placeholder="0" /></label></div></div>
                  <div class="acol6"><div class="aform-item"><label class="aform-label" for="if-xray-sms">{{ t('interface.xraySockoptMaxSeg') }}</label><label class="ainput number"><input id="if-xray-sms" v-model="form.xray.sockopt.tcpMaxSeg" type="number" class="ltr" placeholder="0" /></label></div></div>
                </div>
              </template>
            </div>

            <!-- Security: how the handshake is disguised and encrypted. -->
            <div v-show="xrayTab === 'security'" class="xray-panel" role="tabpanel">
                <div class="aform-item">
                  <label class="aform-label" for="if-xray-sec">{{ t('interface.xraySecurity') }}</label>
                  <div class="aselect has-ic">
                    <span class="in-ic ok"><AntIcon name="SafetyCertificateOutlined" /></span>
                    <select id="if-xray-sec" v-model="form.xray.security">
                      <option v-if="form.xray.variant === 'vless' || form.xray.variant === 'trojan'" value="reality">Reality</option>
                      <option value="tls">TLS</option>
                      <option value="none">{{ t('interface.xrayNone') }}</option>
                    </select>
                  </div>
                </div>

                <div v-if="form.xray.security === 'reality' || form.xray.security === 'tls'" class="aform-item">
                  <label class="aform-label" for="if-xray-fp">{{ t('interface.xrayFingerprint') }}</label>
                  <div class="aselect has-ic">
                    <span class="in-ic ok"><AntIcon name="SafetyCertificateOutlined" /></span>
                    <select id="if-xray-fp" v-model="form.xray.fingerprint">
                      <option v-for="fp in xrayFingerprints" :key="fp" :value="fp">{{ fp }}</option>
                    </select>
                  </div>
                  <p class="field-hint">{{ t('interface.xrayFingerprintHint') }}</p>
                </div>

                <template v-if="form.xray.security === 'reality'">
                  <div class="aform-item">
                    <label class="aform-label required" for="if-xray-site">{{ t('interface.xraySni') }}</label>
                    <label class="ainput block has-ic" :class="{ invalid: fieldName === 'xrayNative' }">
                      <span class="in-ic mono-ic">@</span>
                      <input id="if-xray-site" v-model="form.xray.site" class="ltr" autocomplete="off" spellcheck="false" placeholder="www.speedtest.net" @input="clearError('xrayNative')" />
                    </label>
                    <p v-if="fieldName === 'xrayNative'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ t('interface.xraySniHint') }}</p>
                  </div>
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-spx">{{ t('interface.xraySpiderX') }}</label>
                    <label class="ainput block"><input id="if-xray-spx" v-model="form.xray.spiderX" class="ltr" autocomplete="off" spellcheck="false" placeholder="/" /></label>
                  </div>
                  <div class="arow16">
                    <div class="acol8"><div class="aform-item"><label class="aform-label" for="if-xray-rxver">{{ t('interface.xrayRealityXver') }}</label><div class="aselect"><select id="if-xray-rxver" v-model="form.xray.realityXver"><option value="">{{ t('interface.xraySockoptAuto') }}</option><option value="1">1</option><option value="2">2</option></select></div></div></div>
                    <div class="acol8"><div class="aform-item"><label class="aform-label" for="if-xray-rmincv">{{ t('interface.xrayMinClientVer') }}</label><label class="ainput block"><input id="if-xray-rmincv" v-model="form.xray.minClientVer" class="ltr" autocomplete="off" spellcheck="false" placeholder="1.8.0" /></label></div></div>
                    <div class="acol8"><div class="aform-item"><label class="aform-label" for="if-xray-rmaxcv">{{ t('interface.xrayMaxClientVer') }}</label><label class="ainput block"><input id="if-xray-rmaxcv" v-model="form.xray.maxClientVer" class="ltr" autocomplete="off" spellcheck="false" /></label></div></div>
                  </div>
                  <div class="arow16">
                    <div class="acol12"><div class="aform-item"><label class="aform-label" for="if-xray-rtd">{{ t('interface.xrayMaxTimeDiff') }}</label><label class="ainput number"><input id="if-xray-rtd" v-model="form.xray.maxTimeDiff" type="number" min="0" class="ltr" placeholder="0" /></label><p class="field-hint">{{ t('interface.xrayMaxTimeDiffHint') }}</p></div></div>
                    <div class="acol12"><div class="aform-item"><div class="opt-card" :class="{ on: form.xray.realityShow }"><div class="opt-text"><div class="opt-title">{{ t('interface.xrayRealityShow') }}</div><div class="opt-desc">{{ t('interface.xrayRealityShowDesc') }}</div></div><Toggle v-model="form.xray.realityShow" :label="t('interface.xrayRealityShow')" /></div></div></div>
                  </div>
                  <div class="aform-item">
                    <div class="opt-card" :class="{ on: form.xray.realityPq }">
                      <div class="opt-text">
                        <div class="opt-title">{{ t('interface.xrayRealityPq') }}</div>
                        <div class="opt-desc">{{ t('interface.xrayRealityPqDesc') }}</div>
                      </div>
                      <Toggle v-model="form.xray.realityPq" :label="t('interface.xrayRealityPq')" />
                    </div>
                  </div>
                  <div class="aalert info slim"><AntIcon name="InfoCircleOutlined" /><span>{{ t('interface.xrayKeysNote') }}</span></div>
                </template>

                <template v-else-if="form.xray.security === 'tls'">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-sni">{{ t('interface.singboxServerName') }}</label>
                    <label class="ainput block has-ic" :class="{ invalid: fieldName === 'xrayNative' }">
                      <span class="in-ic mono-ic">@</span>
                      <input id="if-xray-sni" v-model="form.xray.tlsServerName" data-field="xrayNative" class="ltr" autocomplete="off" spellcheck="false" :placeholder="form.endpointHost || 'vpn.example.com'" @input="clearError('xrayNative')" />
                    </label>
                    <p v-if="fieldName === 'xrayNative'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ t('interface.xrayTlsNameHint') }}</p>
                  </div>
                  <div class="aform-item">
                    <div class="opt-card" :class="{ on: form.xray.usePanelCert }">
                      <div class="opt-text">
                        <div class="opt-title">{{ t('interface.ocPanelCert') }}</div>
                        <div class="opt-desc">{{ t('interface.xrayPanelCertDesc') }}</div>
                      </div>
                      <Toggle v-model="form.xray.usePanelCert" :label="t('interface.ocPanelCert')" />
                    </div>
                  </div>

                  <!-- The operator's own certificate, when the panel's is off:
                       inline PEM or file paths xray reads on the server. -->
                  <template v-if="!form.xray.usePanelCert">
                    <div class="aform-item">
                      <label class="aform-label" for="if-xray-certmode">{{ t('interface.xrayCertMode') }}</label>
                      <div class="aselect"><select id="if-xray-certmode" v-model="form.xray.certMode"><option value="inline">{{ t('interface.xrayCertInline') }}</option><option value="file">{{ t('interface.xrayCertFile') }}</option></select></div>
                    </div>
                    <template v-if="form.xray.certMode === 'file'">
                      <div class="arow16">
                        <div class="acol12"><div class="aform-item"><label class="aform-label" for="if-xray-certfile">{{ t('interface.xrayCertFilePath') }}</label><label class="ainput block"><input id="if-xray-certfile" v-model="form.xray.certFile" class="ltr" autocomplete="off" spellcheck="false" placeholder="/etc/ssl/cert.pem" /></label></div></div>
                        <div class="acol12"><div class="aform-item"><label class="aform-label" for="if-xray-keyfile">{{ t('interface.xrayKeyFilePath') }}</label><label class="ainput block"><input id="if-xray-keyfile" v-model="form.xray.keyFile" class="ltr" autocomplete="off" spellcheck="false" placeholder="/etc/ssl/key.pem" /></label></div></div>
                      </div>
                    </template>
                    <template v-else>
                      <div class="aform-item"><label class="aform-label" for="if-xray-cert">{{ t('interface.xrayCertPem') }}</label><label class="ainput block area"><textarea id="if-xray-cert" v-model="form.xray.cert" class="ltr" rows="3" autocomplete="off" spellcheck="false" placeholder="-----BEGIN CERTIFICATE-----"></textarea></label></div>
                      <div class="aform-item"><label class="aform-label" for="if-xray-key">{{ t('interface.xrayKeyPem') }}</label><label class="ainput block area"><textarea id="if-xray-key" v-model="form.xray.key" class="ltr" rows="3" autocomplete="off" spellcheck="false" placeholder="-----BEGIN PRIVATE KEY-----"></textarea></label></div>
                    </template>
                    <div class="arow16">
                      <div class="acol12"><div class="aform-item"><label class="aform-label" for="if-xray-ocsp">{{ t('interface.xrayOcsp') }}</label><label class="ainput number"><input id="if-xray-ocsp" v-model="form.xray.ocspStapling" type="number" min="0" class="ltr" placeholder="0" /></label><p class="field-hint">{{ t('interface.xrayOcspHint') }}</p></div></div>
                      <div class="acol12"><div class="aform-item"><div class="opt-card" :class="{ on: form.xray.buildChain }"><div class="opt-text"><div class="opt-title">{{ t('interface.xrayBuildChain') }}</div><div class="opt-desc">{{ t('interface.xrayBuildChainDesc') }}</div></div><Toggle v-model="form.xray.buildChain" :label="t('interface.xrayBuildChain')" /></div></div></div>
                    </div>
                  </template>

                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-alpn">{{ t('interface.xrayAlpn') }}</label>
                    <label class="ainput block"><input id="if-xray-alpn" v-model="form.xray.alpn" class="ltr" autocomplete="off" spellcheck="false" placeholder="h2, http/1.1" /></label>
                  </div>
                  <div class="arow16">
                    <div class="acol8"><div class="aform-item"><label class="aform-label" for="if-xray-minver">{{ t('interface.xrayTlsMinVersion') }}</label><div class="aselect"><select id="if-xray-minver" v-model="form.xray.tlsMinVersion"><option value="">{{ t('interface.xraySockoptAuto') }}</option><option v-for="v in XRAY_TLS_VERSIONS" :key="v" :value="v">{{ v }}</option></select></div></div></div>
                    <div class="acol8"><div class="aform-item"><label class="aform-label" for="if-xray-maxver">{{ t('interface.xrayTlsMaxVersion') }}</label><div class="aselect"><select id="if-xray-maxver" v-model="form.xray.tlsMaxVersion"><option value="">{{ t('interface.xraySockoptAuto') }}</option><option v-for="v in XRAY_TLS_VERSIONS" :key="v" :value="v">{{ v }}</option></select></div></div></div>
                    <div class="acol8"><div class="aform-item"><label class="aform-label">&nbsp;</label><div class="opt-card sm" :class="{ on: form.xray.tlsRejectUnknownSni }"><span class="opt-title">{{ t('interface.xrayRejectUnknownSni') }}</span><Toggle v-model="form.xray.tlsRejectUnknownSni" :label="t('interface.xrayRejectUnknownSni')" /></div></div></div>
                  </div>
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-cipher">{{ t('interface.xrayCipherSuites') }}</label>
                    <label class="ainput block"><input id="if-xray-cipher" v-model="form.xray.tlsCipherSuites" class="ltr" autocomplete="off" spellcheck="false" placeholder="TLS_AES_128_GCM_SHA256" /></label>
                    <p class="field-hint">{{ t('interface.xrayCipherSuitesHint') }}</p>
                  </div>
                  <div class="aform-item">
                    <div class="opt-card" :class="{ on: form.xray.ech }">
                      <div class="opt-text">
                        <div class="opt-title">{{ t('interface.xrayEch') }}</div>
                        <div class="opt-desc">{{ t('interface.xrayEchDesc') }}</div>
                      </div>
                      <Toggle v-model="form.xray.ech" :label="t('interface.xrayEch')" />
                    </div>
                  </div>
                  <div v-if="form.xray.ech" class="aform-item">
                    <label class="aform-label" for="if-xray-ech-name">{{ t('interface.xrayEchPublicName') }}</label>
                    <label class="ainput block"><input id="if-xray-ech-name" v-model="form.xray.echPublicName" class="ltr" autocomplete="off" spellcheck="false" placeholder="cloudflare-ech.com" /></label>
                  </div>
                </template>
            </div>

            <!-- Sniffing: whether xray reads the real destination, and how. -->
            <div v-show="xrayTab === 'sniffing'" class="xray-panel" role="tabpanel">
              <div class="aform-item">
                <div class="opt-card" :class="{ on: form.xray.sniffing }">
                  <div class="opt-text">
                    <div class="opt-title">{{ t('interface.xraySniffing') }}</div>
                    <div class="opt-desc">{{ t('interface.xraySniffingDesc') }}</div>
                  </div>
                  <Toggle v-model="form.xray.sniffing" :label="t('interface.xraySniffing')" />
                </div>
                <p class="field-hint">{{ t('interface.xraySniffingRoutingNote') }}</p>
              </div>
              <template v-if="form.xray.sniffing">
                <div class="section-head"><span>{{ t('interface.xraySniffProtocols') }}</span><span class="section-rule"></span></div>
                <div class="opt-grid">
                  <div class="opt-card sm" :class="{ on: form.xray.sniffOpts.overHttp }"><span class="opt-title">HTTP</span><Toggle v-model="form.xray.sniffOpts.overHttp" label="HTTP" /></div>
                  <div class="opt-card sm" :class="{ on: form.xray.sniffOpts.overTls }"><span class="opt-title">TLS</span><Toggle v-model="form.xray.sniffOpts.overTls" label="TLS" /></div>
                  <div class="opt-card sm" :class="{ on: form.xray.sniffOpts.overQuic }"><span class="opt-title">QUIC</span><Toggle v-model="form.xray.sniffOpts.overQuic" label="QUIC" /></div>
                  <div class="opt-card sm" :class="{ on: form.xray.sniffOpts.overFakedns }"><span class="opt-title">FakeDNS</span><Toggle v-model="form.xray.sniffOpts.overFakedns" label="FakeDNS" /></div>
                </div>
                <div class="arow16">
                  <div class="acol12"><div class="aform-item"><div class="opt-card" :class="{ on: form.xray.sniffOpts.metadataOnly }"><div class="opt-text"><div class="opt-title">{{ t('interface.xraySniffMetadataOnly') }}</div><div class="opt-desc">{{ t('interface.xraySniffMetadataOnlyDesc') }}</div></div><Toggle v-model="form.xray.sniffOpts.metadataOnly" :label="t('interface.xraySniffMetadataOnly')" /></div></div></div>
                  <div class="acol12"><div class="aform-item"><div class="opt-card" :class="{ on: form.xray.sniffOpts.routeOnly }"><div class="opt-text"><div class="opt-title">{{ t('interface.xraySniffRouteOnly') }}</div><div class="opt-desc">{{ t('interface.xraySniffRouteOnlyDesc') }}</div></div><Toggle v-model="form.xray.sniffOpts.routeOnly" :label="t('interface.xraySniffRouteOnly')" /></div></div></div>
                </div>
                <div class="aform-item">
                  <label class="aform-label" for="if-xray-sniff-dom">{{ t('interface.xraySniffDomainsExcluded') }}</label>
                  <label class="ainput block"><input id="if-xray-sniff-dom" v-model="form.xray.sniffOpts.domainsExcluded" class="ltr" autocomplete="off" spellcheck="false" placeholder="example.com, ads.example.net" /></label>
                  <p class="field-hint">{{ t('interface.xraySniffExcludedHint') }}</p>
                </div>
                <div class="aform-item">
                  <label class="aform-label" for="if-xray-sniff-ips">{{ t('interface.xraySniffIpsExcluded') }}</label>
                  <label class="ainput block"><input id="if-xray-sniff-ips" v-model="form.xray.sniffOpts.ipsExcluded" class="ltr" autocomplete="off" spellcheck="false" placeholder="10.0.0.0/8, 192.168.0.0/16" /></label>
                </div>
              </template>
            </div>

            <!-- Routing: where this inbound sends traffic, and its geo data. -->
            <div v-show="xrayTab === 'routing'" class="xray-panel" role="tabpanel">
              <div class="aform-item">
                <label class="aform-label" for="if-xray-routing">{{ t('interface.xrayRouting') }}</label>
                <div class="aselect has-ic">
                  <span class="in-ic ok"><AntIcon name="ShareAltOutlined" /></span>
                  <select id="if-xray-routing" v-model="form.xray.routingMode">
                    <option value="">{{ t('interface.xrayRoutingOff') }}</option>
                    <option value="global">{{ t('interface.xrayRoutingGlobal') }}</option>
                    <option value="custom">{{ t('interface.xrayRoutingCustom') }}</option>
                  </select>
                </div>
                <p class="field-hint">{{ t(`interface.xrayRoutingHint.${form.xray.routingMode || 'off'}`) }}</p>
              </div>

              <div v-if="form.xray.routingMode === 'custom'" class="xr-box">
                <XrayRoutingEditor v-model="form.xray.routing" />
              </div>

              <template v-if="form.xray.routingMode">
                <div class="aform-item">
                  <label class="aform-label" for="if-xray-geo">{{ t('interface.xrayGeo') }}</label>
                  <div class="aselect has-ic">
                    <span class="in-ic ok"><AntIcon name="GlobalOutlined" /></span>
                    <select id="if-xray-geo" v-model="form.xray.geoMode">
                      <option value="manual">{{ t('interface.xrayGeoManual') }}</option>
                      <option value="auto">{{ t('interface.xrayGeoAuto') }}</option>
                    </select>
                  </div>
                  <p class="field-hint">{{ t(`interface.xrayGeoHint.${form.xray.geoMode}`) }}</p>
                </div>
                <div v-if="form.xray.geoMode === 'auto'" class="aform-item">
                  <label class="aform-label" for="if-xray-geo-src">{{ t('interface.xrayGeoSource') }}</label>
                  <label class="ainput block"><input id="if-xray-geo-src" v-model="form.xray.geoSource" class="ltr" autocomplete="off" spellcheck="false" placeholder="https://github.com/.../releases/latest/download/" /></label>
                  <p class="field-hint">{{ t('interface.xrayGeoSourceHint') }}</p>
                </div>
              </template>
            </div>

            <div v-show="xrayTab === 'advanced'" class="xray-panel" role="tabpanel">
              <div class="section-head"><span>{{ t('interface.xrayRawSection') }}</span><span class="section-rule"></span></div>
              <p class="field-hint fb-intro">{{ t('interface.xrayRawIntro') }}</p>
              <div class="aform-item">
                <label class="aform-label" for="if-xray-raw-settings">{{ t('interface.xrayRawSettings') }}</label>
                <label class="ainput block area"><textarea id="if-xray-raw-settings" v-model="form.xray.raw.settings" class="ltr" rows="4" spellcheck="false" placeholder='{ "clients": [] }'></textarea></label>
                <p class="field-hint">{{ t('interface.xrayRawSettingsHint') }}</p>
              </div>
              <div class="aform-item">
                <label class="aform-label" for="if-xray-raw-stream">{{ t('interface.xrayRawStream') }}</label>
                <label class="ainput block area"><textarea id="if-xray-raw-stream" v-model="form.xray.raw.stream" class="ltr" rows="4" spellcheck="false" placeholder='{ "sockopt": {} }'></textarea></label>
                <p class="field-hint">{{ t('interface.xrayRawStreamHint') }}</p>
              </div>
              <div class="aform-item">
                <label class="aform-label" for="if-xray-raw-sniffing">{{ t('interface.xrayRawSniffing') }}</label>
                <label class="ainput block area"><textarea id="if-xray-raw-sniffing" v-model="form.xray.raw.sniffing" class="ltr" rows="3" spellcheck="false" placeholder='{ "enabled": true }'></textarea></label>
                <p class="field-hint">{{ t('interface.xrayRawSniffingHint') }}</p>
              </div>
              <div v-if="form.xray.transport === 'xhttp'" class="aform-item">
                <label class="aform-label" for="if-xray-xhttp-extra">{{ t('interface.xrayXhttpExtra') }}</label>
                <label class="ainput block area"><textarea id="if-xray-xhttp-extra" v-model="form.xray.stream.xhttpExtra" class="ltr" rows="4" spellcheck="false" placeholder='{ "xmux": {} }'></textarea></label>
                <p class="field-hint">{{ t('interface.xrayXhttpExtraHint') }}</p>
              </div>

              <!-- Port allocation: the single listen port, or a rotating span
                   that outlasts per-port blocking (mKCP above all). -->
              <div class="section-head"><span>{{ t('interface.xrayAllocate') }}</span><span class="section-rule"></span></div>
              <div class="arow16">
                <div class="acol8">
                  <div class="aform-item">
                    <label class="aform-label" for="if-xray-alloc-strat">{{ t('interface.xrayAllocateStrategy') }}</label>
                    <div class="aselect"><select id="if-xray-alloc-strat" v-model="form.xray.allocateStrategy"><option value="">{{ t('interface.xrayAllocateSingle') }}</option><option value="always">always</option><option value="random">random</option></select></div>
                    <p class="field-hint">{{ t('interface.xrayAllocateHint') }}</p>
                  </div>
                </div>
                <template v-if="form.xray.allocateStrategy === 'random'">
                  <div class="acol8"><div class="aform-item"><label class="aform-label" for="if-xray-alloc-refresh">{{ t('interface.xrayAllocateRefresh') }}</label><label class="ainput number"><input id="if-xray-alloc-refresh" v-model="form.xray.allocateRefresh" type="number" min="0" class="ltr" placeholder="5" /></label></div></div>
                  <div class="acol8"><div class="aform-item"><label class="aform-label" for="if-xray-alloc-conc">{{ t('interface.xrayAllocateConcurrency') }}</label><label class="ainput number"><input id="if-xray-alloc-conc" v-model="form.xray.allocateConcurrency" type="number" min="0" class="ltr" placeholder="3" /></label></div></div>
                </template>
              </div>

              <!-- External proxies: extra share links, each dialing a reverse
                   proxy, CDN edge or tunnel that forwards to this inbound. A
                   link-side fan-out; the server generates nothing from it. -->
              <div class="aform-item">
                <div class="section-head"><span>{{ t('interface.xrayExtProxy') }}</span><span class="section-rule"></span></div>
                <p class="field-hint fb-intro">{{ t('interface.xrayExtProxyHint') }}</p>
                <div v-for="(ep, i) in form.xray.externalProxy" :key="i" class="fb-row">
                  <div class="ep-grid">
                    <label class="ainput block sm"><input v-model="ep.dest" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.xrayExtProxyDest')" /></label>
                    <label class="ainput number sm"><input v-model="ep.port" type="number" min="0" max="65535" class="ltr" :placeholder="t('interface.xrayExtProxyPort')" /></label>
                    <div class="aselect sm"><select v-model="ep.forceTls" :aria-label="t('interface.xrayExtProxyForceTls')"><option value="">{{ t('interface.xrayExtProxyTlsSame') }}</option><option value="none">none</option><option value="tls">tls</option></select></div>
                    <label class="ainput block sm"><input v-model="ep.remark" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.xrayExtProxyRemark')" /></label>
                    <label class="ainput block sm"><input v-model="ep.sni" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.xrayExtProxySni')" /></label>
                    <div class="aselect sm"><select v-model="ep.fp" :aria-label="t('interface.xrayExtProxyFp')"><option value="">fp</option><option v-for="f in xrayFingerprints" :key="f" :value="f">{{ f }}</option></select></div>
                    <label class="ainput block sm"><input v-model="ep.alpn" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.xrayExtProxyAlpn')" /></label>
                  </div>
                  <button type="button" class="abtn icon ghost" :aria-label="t('action.remove')" @click="form.xray.externalProxy.splice(i, 1)"><AntIcon name="DeleteOutlined" /></button>
                </div>
                <button type="button" class="abtn sm add-fb" @click="form.xray.externalProxy.push(xrayExternalProxyRow())"><AntIcon name="PlusOutlined" />{{ t('interface.xrayExtProxyAdd') }}</button>
              </div>
            </div>
          </section>

          <!-- IKEv2: the ways a device may sign in, each a type in its own
               VPN settings. -->
          <section v-if="isIKEv2" class="l2tp-box" aria-labelledby="if-ikev2">
            <div id="if-ikev2" class="l2tp-head"><AntIcon name="SafetyCertificateOutlined" />{{ t('interface.ikev2Section') }}</div>
            <div class="aform-item" data-field="ikev2Modes" tabindex="-1">
              <div v-for="m in IKE_MODES" :key="m" class="opt-card ike-mode" :class="{ on: form.ikev2Modes.includes(m) }">
                <div class="opt-text">
                  <div class="opt-title">{{ t(`interface.ikev2Mode.${m}`) }}</div>
                  <div class="opt-desc">{{ t(`interface.ikev2ModeDesc.${m}`) }}</div>
                </div>
                <Toggle
                  :model-value="form.ikev2Modes.includes(m)"
                  :label="t(`interface.ikev2Mode.${m}`)"
                  :disabled="form.ikev2Modes.length === 1 && form.ikev2Modes.includes(m)"
                  @update:model-value="(on) => toggleIkeMode(m, on)"
                />
              </div>
              <p v-if="fieldName === 'ikev2Modes'" class="field-error" role="alert">{{ fieldError }}</p>
              <div class="aalert info slim"><AntIcon name="InfoCircleOutlined" /><span>{{ t('interface.ikev2Note') }}</span></div>
            </div>
          </section>

          <!-- The sing-box engine's protocols: a lone listener with a cover TLS
               face (Hysteria2, TUIC, AnyTLS) or a cover handshake (ShadowTLS),
               and the same allowance and lifetime the native xray inbound
               carries. No overlay subnet -- the port is the only address. -->
          <section v-if="isSingboxGroup" class="xray-tabs" aria-labelledby="if-sb">
            <h3 id="if-sb" class="sr-only">{{ t('protocol.singbox') }}</h3>
            <div class="tabs" role="tablist" :aria-label="t('protocol.singbox')">
              <button
                v-for="tb in singboxVisibleTabs"
                :key="tb.key"
                type="button"
                role="tab"
                class="tab"
                :class="{ on: singboxTab === tb.key }"
                :aria-selected="singboxTab === tb.key"
                @click="singboxTab = tb.key"
              >
                <AntIcon :name="tb.icon" />{{ t(`interface.singboxTab.${tb.key}`) }}
              </button>
            </div>

            <!-- Basics: what it is, where it listens, and the allowance. The base
                 choices lead the tab, the way the native xray inbound's Basics
                 does, since the tabs are the form's own navigation. -->
            <div v-show="singboxTab === 'basics'" class="xray-panel" role="tabpanel">
              <div v-if="editing" class="aform-item enabled-line">
                <Toggle v-model="form.enabled" :label="t('table.enabled')" />
                <span class="enabled-text">{{ t('table.enabled') }}</span>
                <HelpTip :text="t('interface.enabledHint')" />
              </div>
              <div class="arow16">
                <div v-if="!xrayNode" class="acol12">
                  <div class="aform-item">
                    <label class="aform-label" for="if-sb-node">{{ t('interface.node') }} <HelpTip v-if="editing" :text="t('interface.nodeLocked')" /></label>
                    <div class="aselect has-ic" :class="{ disabled: editing || !canChooseNode, invalid: fieldName === 'nodeId' }">
                      <span class="in-ic"><AntIcon name="CloudServerOutlined" /></span>
                      <select id="if-sb-node" v-model="form.nodeId" data-field="nodeId" :disabled="editing || !canChooseNode" @change="clearError('nodeId')">
                        <option v-for="n in nodes" :key="n.id" :value="n.id">{{ n.name }}{{ n.kind === 'local' ? ` — ${t('interface.thisServer')}` : '' }}</option>
                      </select>
                    </div>
                    <p v-if="fieldName === 'nodeId'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ t('interface.serverHint') }}</p>
                  </div>
                </div>
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label required proto-label" for="if-sb-proto"><span>{{ t('client.protocol') }}</span></label>
                    <div class="aselect has-ic" :class="{ disabled: editing, invalid: fieldName === 'protocol' }">
                      <span class="in-ic ok"><AntIcon name="SafetyCertificateOutlined" /></span>
                      <select id="if-sb-proto" :value="protocolSelected" data-field="protocol" :disabled="editing" @change="chooseMenu($event.target.value)">
                        <option v-for="p in protocolMenu" :key="p" :value="p">{{ protocolLabel(p) }}</option>
                      </select>
                    </div>
                    <p v-if="fieldName === 'protocol'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ protoHint }}</p>
                  </div>
                </div>
              </div>
              <div class="arow16">
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label required" for="if-sb-name">{{ t('interface.name') }}</label>
                    <label class="ainput block has-ic" :class="{ invalid: fieldName === 'name' }">
                      <span class="in-ic mono-ic">#</span>
                      <input id="if-sb-name" v-model="form.name" data-field="name" class="ltr" required @input="clearError('name')" />
                    </label>
                    <p v-if="fieldName === 'name'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ t('interface.nameHint') }}</p>
                  </div>
                </div>
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label required" for="if-sb-host">{{ t('interface.endpoint') }} <HelpTip :text="t('interface.endpointHint')" /></label>
                    <label class="ainput block has-ic" :class="{ invalid: fieldName === 'endpointHost' }">
                      <span class="in-ic"><AntIcon name="LinkOutlined" /></span>
                      <input id="if-sb-host" v-model="form.endpointHost" data-field="endpointHost" class="ltr" placeholder="vpn.example.com" required @input="clearError('endpointHost')" />
                    </label>
                    <p v-if="fieldName === 'endpointHost'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ t('interface.endpointSub') }}</p>
                  </div>
                </div>
              </div>

              <div class="section-head"><span>{{ t('interface.singboxProtoSection') }}</span><span class="section-rule"></span></div>
              <!-- The family's variant. Hysteria2, TUIC, AnyTLS and ShadowTLS are
                   the sing-box engine's; MASQUE is its own engine for now but is
                   grouped here, to become one with sing-box in a later release.
                   The stored protocol is the variant, so switching rebuilds the
                   form for it. Locked once created, like the protocol itself. -->
              <div class="arow16">
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label required" for="if-sb-variant">{{ t('interface.singboxVariant') }} <HelpTip :text="t('interface.singboxVariantHint')" /></label>
                    <div class="aselect has-ic" :class="{ disabled: editing }">
                      <span class="in-ic ok"><AntIcon name="DeploymentUnitOutlined" /></span>
                      <select id="if-sb-variant" :value="form.protocol" :disabled="editing" @change="chooseProtocol($event.target.value)">
                        <option v-for="p in sbVariants" :key="p" :value="p">{{ t(`protocol.${p}`) }}</option>
                      </select>
                    </div>
                    <p class="field-hint">{{ t('interface.singboxVariantSub') }}</p>
                  </div>
                </div>
                <div class="acol12">
                  <div class="aform-item">
                    <label class="aform-label required" for="if-sb-port">{{ t('interface.port') }}</label>
                    <label class="ainput number has-ic" :class="{ invalid: fieldName === 'listenPort' }">
                      <span class="in-ic"><AntIcon name="ApiOutlined" /></span>
                      <input id="if-sb-port" v-model="form.listenPort" data-field="listenPort" type="number" min="1" max="65535" class="ltr" required @input="clearError('listenPort')" />
                    </label>
                    <p v-if="fieldName === 'listenPort'" class="field-error" role="alert">{{ fieldError }}</p>
                    <p v-else class="field-hint">{{ t('interface.singboxPortSub') }}</p>
                  </div>
                </div>
              </div>

              <!-- MASQUE is overlay-addressed like WireGuard: it carries a real
                   subnet and egress, set here inside Basics; its TLS face lives
                   on the Security tab with the rest of the cover layers. -->
              <template v-if="isMasque">
                <div class="aalert info slim"><AntIcon name="InfoCircleOutlined" /><span>{{ t('interface.masqueSub') }}</span></div>
                <div class="arow16">
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label required" for="if-masq-subnet">{{ t('interface.subnet') }} <HelpTip :text="t('interface.subnetHint')" /></label>
                      <label class="ainput block has-ic" :class="{ invalid: fieldName === 'subnet' }">
                        <span class="in-ic"><AntIcon name="DeploymentUnitOutlined" /></span>
                        <input id="if-masq-subnet" v-model="form.subnet" data-field="subnet" class="ltr" required @input="clearError('subnet')" />
                      </label>
                      <p v-if="fieldName === 'subnet'" class="field-error" role="alert">{{ fieldError }}</p>
                      <p v-else class="field-hint">{{ t('interface.subnetSub') }}</p>
                    </div>
                  </div>
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-masq-nat">{{ t('interface.natInterface') }} <HelpTip :text="t('interface.egressHint')" /></label>
                      <label class="ainput block has-ic"><span class="in-ic"><AntIcon name="GlobalOutlined" /></span><input id="if-masq-nat" v-model="form.natInterface" class="ltr" placeholder="eth0" /></label>
                      <p class="field-hint">{{ t('interface.egressSub') }}</p>
                    </div>
                  </div>
                </div>
              </template>

              <!-- Allowance & lifetime, the same the self-metered inbounds carry:
                   every protocol in this card, MASQUE included, meters through the
                   same self-metered path. -->
              <div class="section-head"><span>{{ t('interface.xrayLimitsSection') }}</span><span class="section-rule"></span></div>
              <div class="arow16">
                <div class="acol8">
                  <div class="aform-item">
                    <label class="aform-label" for="if-sb-limit">{{ t('interface.xrayDataLimit') }} (GB) <HelpTip :text="t('interface.xrayDataLimitHint')" /></label>
                    <label class="ainput block has-ic">
                      <span class="in-ic"><AntIcon name="DashboardOutlined" /></span>
                      <input id="if-sb-limit" v-model="form.dataLimitGb" data-field="dataLimitBytes" type="number" min="0" step="0.1" class="ltr" :placeholder="t('interface.xrayDataLimitNone')" @input="clearError('dataLimitBytes')" />
                    </label>
                    <p class="field-hint">{{ t('interface.xrayDataLimitSub') }}</p>
                  </div>
                </div>
                <div class="acol8">
                  <div class="aform-item">
                    <label class="aform-label" for="if-sb-reset">{{ t('interface.xrayResetCycle') }} <HelpTip :text="t('interface.xrayResetCycleHint')" /></label>
                    <div class="aselect has-ic">
                      <span class="in-ic"><AntIcon name="SyncOutlined" /></span>
                      <select id="if-sb-reset" v-model="form.resetCycle" data-field="resetCycle" @change="clearError('resetCycle')">
                        <option value="none">{{ t('interface.xrayResetNone') }}</option>
                        <option value="hourly">{{ t('interface.xrayResetHourly') }}</option>
                        <option value="daily">{{ t('interface.xrayResetDaily') }}</option>
                        <option value="weekly">{{ t('interface.xrayResetWeekly') }}</option>
                        <option value="monthly">{{ t('interface.xrayResetMonthly') }}</option>
                      </select>
                    </div>
                    <p class="field-hint">{{ t('interface.xrayResetCycleSub') }}</p>
                  </div>
                </div>
                <div class="acol8">
                  <div class="aform-item" data-field="expiresAtMs">
                    <label class="aform-label" for="if-sb-expires">{{ t('interface.xrayExpires') }} <HelpTip :text="t('interface.xrayExpiresHint')" /></label>
                    <DateField id="if-sb-expires" v-model="form.expiresAt" :min="todayLocal()" :placeholder="t('interface.xrayExpiresNone')" @update:model-value="clearError('expiresAtMs')" />
                    <p class="field-hint">{{ t('interface.xrayExpiresSub') }}</p>
                  </div>
                </div>
              </div>
              <div class="aform-item">
                <div class="opt-card" :class="{ on: form.preserveClientTraffic }">
                  <div class="opt-text">
                    <div class="opt-title">{{ t('interface.xrayPreserveTraffic') }}</div>
                    <div class="opt-desc">{{ t('interface.xrayPreserveTrafficDesc') }}</div>
                  </div>
                  <Toggle v-model="form.preserveClientTraffic" :label="t('interface.xrayPreserveTraffic')" />
                </div>
              </div>
            </div>

            <!-- Security: the cover layer each variant wears -- its TLS face, the
                 obfuscation over it, or the real handshake it relays. -->
            <div v-show="singboxTab === 'security'" class="xray-panel" role="tabpanel">
              <template v-if="isMasque">
                <SingboxTlsFields v-model="form.masque.tls" id-prefix="if-masq-tls" />
              </template>

              <!-- Hysteria2: a cover TLS face and an optional Salamander obfs. -->
              <template v-if="isHysteria2">
                <SingboxTlsFields v-model="form.hysteria2.tls" id-prefix="if-hy2-tls" advanced />

                <div class="section-head"><span>{{ t('interface.hy2ObfsSection') }}</span><span class="section-rule"></span></div>
                <div class="arow16">
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-hy2-obfs">{{ t('interface.hy2Obfs') }} <HelpTip :text="t('interface.hy2ObfsHint')" /></label>
                      <div class="aselect">
                        <select id="if-hy2-obfs" v-model="form.hysteria2.obfs.type">
                          <option value="">{{ t('interface.hy2ObfsNone') }}</option>
                          <option value="salamander">{{ t('interface.hy2ObfsSalamander') }}</option>
                          <option value="gecko">{{ t('interface.hy2ObfsGecko') }}</option>
                        </select>
                      </div>
                      <p class="field-hint">{{ t('interface.hy2ObfsSub') }}</p>
                    </div>
                  </div>
                  <div v-if="form.hysteria2.obfs.type" class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-hy2-obfspw">{{ t('interface.hy2ObfsPassword') }} <HelpTip :text="t('interface.hy2ObfsPasswordHint')" /></label>
                      <label class="ainput block"><input id="if-hy2-obfspw" v-model="form.hysteria2.obfs.password" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.singboxDrawn')" /></label>
                      <p class="field-hint">{{ t('interface.hy2ObfsPasswordSub') }}</p>
                    </div>
                  </div>
                </div>
                <!-- Gecko shapes the on-wire packet size between a min and a max. -->
                <div v-if="form.hysteria2.obfs.type === 'gecko'" class="arow16">
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-hy2-obfsmin">{{ t('interface.hy2ObfsMinPacket') }} <HelpTip :text="t('interface.hy2ObfsPacketHint')" /></label>
                      <label class="ainput number"><input id="if-hy2-obfsmin" v-model="form.hysteria2.obfs.minPacketSize" type="number" min="0" class="ltr" placeholder="512" /></label>
                    </div>
                  </div>
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-hy2-obfsmax">{{ t('interface.hy2ObfsMaxPacket') }} <HelpTip :text="t('interface.hy2ObfsPacketHint')" /></label>
                      <label class="ainput number"><input id="if-hy2-obfsmax" v-model="form.hysteria2.obfs.maxPacketSize" type="number" min="0" class="ltr" placeholder="1200" /></label>
                    </div>
                  </div>
                </div>
              </template>

              <!-- TUIC and AnyTLS each wear a plain cover TLS face. -->
              <template v-if="isTuic">
                <SingboxTlsFields v-model="form.tuic.tls" id-prefix="if-tuic-tls" advanced />
              </template>
              <template v-if="isAnytls">
                <SingboxTlsFields v-model="form.anytls.tls" id-prefix="if-anytls-tls" advanced />
              </template>

              <!-- ShadowTLS: no TLS face of its own -- it relays a real site's
                   handshake and carries an inner Shadowsocks 2022 proxy beneath. -->
              <template v-if="isShadowtls">
                <div class="aalert info slim"><AntIcon name="InfoCircleOutlined" /><span>{{ t('interface.stlsNote') }}</span></div>

                <div class="section-head"><span>{{ t('interface.stlsHandshakeSection') }}</span><span class="section-rule"></span></div>
                <div class="arow16">
                  <div class="acol16">
                    <div class="aform-item">
                      <label class="aform-label" for="if-stls-server">{{ t('interface.stlsServer') }} <HelpTip :text="t('interface.stlsServerHint')" /></label>
                      <label class="ainput block"><input id="if-stls-server" v-model="form.shadowtls.handshake.server" class="ltr" autocomplete="off" spellcheck="false" placeholder="www.microsoft.com" /></label>
                      <p class="field-hint">{{ t('interface.stlsServerSub') }}</p>
                    </div>
                  </div>
                  <div class="acol8">
                    <div class="aform-item">
                      <label class="aform-label" for="if-stls-port">{{ t('interface.stlsPort') }}</label>
                      <label class="ainput number"><input id="if-stls-port" v-model="form.shadowtls.handshake.port" type="number" min="1" max="65535" class="ltr" placeholder="443" /></label>
                    </div>
                  </div>
                </div>
                <div class="arow16">
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-stls-wildcard">{{ t('interface.stlsWildcard') }} <HelpTip :text="t('interface.stlsWildcardHint')" /></label>
                      <div class="aselect">
                        <select id="if-stls-wildcard" v-model="form.shadowtls.wildcardSni">
                          <option v-for="w in SHADOWTLS_WILDCARD" :key="w || 'off'" :value="w">{{ w ? w : t('interface.stlsWildcardOff') }}</option>
                        </select>
                      </div>
                      <p class="field-hint">{{ t('interface.stlsWildcardSub') }}</p>
                    </div>
                  </div>
                </div>

                <div class="section-head"><span>{{ t('interface.stlsInnerSection') }}</span><span class="section-rule"></span></div>
                <div class="arow16">
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-stls-method">{{ t('interface.stlsMethod') }} <HelpTip :text="t('interface.stlsMethodHint')" /></label>
                      <div class="aselect">
                        <select id="if-stls-method" v-model="form.shadowtls.method">
                          <option v-for="m in SHADOWTLS_METHODS" :key="m" :value="m">{{ m }}</option>
                        </select>
                      </div>
                      <p class="field-hint">{{ t('interface.stlsMethodSub') }}</p>
                    </div>
                  </div>
                </div>

                <div class="section-head"><span>{{ t('interface.stlsCoverSection') }}</span><span class="section-rule"></span></div>
                <div class="aform-item">
                  <div class="opt-card" :class="{ on: form.shadowtls.relaxedMode }">
                    <div class="opt-text">
                      <div class="opt-title">{{ t('interface.stlsRelaxed') }}</div>
                      <div class="opt-desc">{{ t('interface.stlsRelaxedDesc') }}</div>
                    </div>
                    <Toggle v-model="form.shadowtls.relaxedMode" :label="t('interface.stlsRelaxed')" />
                  </div>
                </div>
                <!-- Per-SNI handshakes route a specific requested name to its own
                     cover site, instead of the one default handshake target. -->
                <div class="aform-item">
                  <label class="aform-label">{{ t('interface.stlsPerSni') }} <HelpTip :text="t('interface.stlsPerSniHint')" /></label>
                  <p class="field-hint">{{ t('interface.stlsPerSniSub') }}</p>
                  <div v-for="(row, i) in form.shadowtls.handshakeForServerName" :key="i" class="fb-row">
                    <div class="sni-grid">
                      <label class="ainput sm"><input v-model="row.serverName" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.stlsPerSniName')" /></label>
                      <label class="ainput sm"><input v-model="row.server" class="ltr" autocomplete="off" spellcheck="false" :placeholder="t('interface.stlsPerSniServer')" /></label>
                      <label class="ainput sm number"><input v-model="row.port" type="number" min="1" max="65535" class="ltr" placeholder="443" /></label>
                    </div>
                    <button type="button" class="abtn icon ghost" :aria-label="t('action.remove')" @click="form.shadowtls.handshakeForServerName.splice(i, 1)"><AntIcon name="DeleteOutlined" /></button>
                  </div>
                  <button type="button" class="abtn sm add-fb" @click="form.shadowtls.handshakeForServerName.push(shadowtlsSniRow())"><AntIcon name="PlusOutlined" />{{ t('interface.stlsPerSniAdd') }}</button>
                </div>
              </template>
            </div>

            <!-- Advanced: the per-protocol tuning. ShadowTLS and MASQUE have none,
                 so their tab is dropped (singboxVisibleTabs) and this never shows. -->
            <div v-show="singboxTab === 'advanced'" class="xray-panel" role="tabpanel">
              <!-- Hysteria2: an HTTP masquerade for probes and the bandwidth view. -->
              <template v-if="isHysteria2">
                <div class="section-head"><span>{{ t('interface.hy2MasqSection') }}</span><span class="section-rule"></span></div>
                <div class="arow16">
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-hy2-masq">{{ t('interface.hy2Masq') }} <HelpTip :text="t('interface.hy2MasqHint')" /></label>
                      <div class="aselect">
                        <select id="if-hy2-masq" v-model="form.hysteria2.masquerade.type">
                          <option value="">{{ t('interface.hy2MasqNone') }}</option>
                          <option value="proxy">{{ t('interface.hy2MasqProxy') }}</option>
                          <option value="file">{{ t('interface.hy2MasqFile') }}</option>
                          <option value="string">{{ t('interface.hy2MasqString') }}</option>
                        </select>
                      </div>
                      <p class="field-hint">{{ t('interface.hy2MasqSub') }}</p>
                    </div>
                  </div>
                  <div v-if="form.hysteria2.masquerade.type === 'proxy'" class="acol12">
                    <div class="aform-item">
                      <label class="aform-label required" for="if-hy2-masqurl">{{ t('interface.hy2MasqUrl') }}</label>
                      <label class="ainput block"><input id="if-hy2-masqurl" v-model="form.hysteria2.masquerade.url" class="ltr" autocomplete="off" spellcheck="false" placeholder="https://news.example.com" /></label>
                    </div>
                  </div>
                  <div v-if="form.hysteria2.masquerade.type === 'file'" class="acol12">
                    <div class="aform-item">
                      <label class="aform-label required" for="if-hy2-masqdir">{{ t('interface.hy2MasqDir') }}</label>
                      <label class="ainput block"><input id="if-hy2-masqdir" v-model="form.hysteria2.masquerade.directory" class="ltr" autocomplete="off" spellcheck="false" placeholder="/var/www/html" /></label>
                    </div>
                  </div>
                </div>
                <div v-if="form.hysteria2.masquerade.type === 'string'" class="arow16">
                  <div class="acol8">
                    <div class="aform-item">
                      <label class="aform-label" for="if-hy2-masqstatus">{{ t('interface.hy2MasqStatus') }}</label>
                      <label class="ainput number"><input id="if-hy2-masqstatus" v-model="form.hysteria2.masquerade.status" type="number" min="100" max="599" class="ltr" placeholder="404" /></label>
                    </div>
                  </div>
                  <div class="acol16">
                    <div class="aform-item">
                      <label class="aform-label" for="if-hy2-masqcontent">{{ t('interface.hy2MasqContent') }}</label>
                      <label class="ainput block"><input id="if-hy2-masqcontent" v-model="form.hysteria2.masquerade.content" class="ltr" autocomplete="off" spellcheck="false" placeholder="Not Found" /></label>
                    </div>
                  </div>
                </div>
                <div v-if="form.hysteria2.masquerade.type === 'string'" class="aform-item">
                  <label class="aform-label" for="if-hy2-masqheaders">{{ t('interface.hy2MasqHeaders') }} <HelpTip :text="t('interface.hy2MasqHeadersHint')" /></label>
                  <label class="ainput block area"><textarea id="if-hy2-masqheaders" v-model="form.hysteria2.masquerade.headersText" class="ltr" rows="3" autocomplete="off" spellcheck="false" :placeholder="t('interface.hy2MasqHeadersPlaceholder')"></textarea></label>
                  <p class="field-hint">{{ t('interface.hy2MasqHeadersSub') }}</p>
                </div>

                <div class="section-head"><span>{{ t('interface.hy2BandwidthSection') }}</span><span class="section-rule"></span></div>
                <div class="aform-item">
                  <div class="opt-card" :class="{ on: form.hysteria2.ignoreClientBandwidth }">
                    <div class="opt-text">
                      <div class="opt-title">{{ t('interface.hy2IgnoreBw') }}</div>
                      <div class="opt-desc">{{ t('interface.hy2IgnoreBwDesc') }}</div>
                    </div>
                    <Toggle v-model="form.hysteria2.ignoreClientBandwidth" :label="t('interface.hy2IgnoreBw')" />
                  </div>
                </div>
                <div v-if="!form.hysteria2.ignoreClientBandwidth" class="arow16">
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-hy2-up">{{ t('interface.hy2Up') }} <HelpTip :text="t('interface.hy2BandwidthHint')" /></label>
                      <label class="ainput number"><input id="if-hy2-up" v-model="form.hysteria2.upMbps" type="number" min="0" class="ltr" placeholder="0" /></label>
                    </div>
                  </div>
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-hy2-down">{{ t('interface.hy2Down') }} <HelpTip :text="t('interface.hy2BandwidthHint')" /></label>
                      <label class="ainput number"><input id="if-hy2-down" v-model="form.hysteria2.downMbps" type="number" min="0" class="ltr" placeholder="0" /></label>
                    </div>
                  </div>
                </div>
                <div class="arow16">
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-hy2-bbr">{{ t('interface.hy2BbrProfile') }} <HelpTip :text="t('interface.hy2BbrProfileHint')" /></label>
                      <div class="aselect">
                        <select id="if-hy2-bbr" v-model="form.hysteria2.bbrProfile">
                          <option value="">{{ t('interface.singboxDefault') }}</option>
                          <option value="conservative">conservative</option>
                          <option value="standard">standard</option>
                          <option value="aggressive">aggressive</option>
                        </select>
                      </div>
                      <p class="field-hint">{{ t('interface.hy2BbrProfileSub') }}</p>
                    </div>
                  </div>
                </div>
              </template>

              <!-- TUIC: the QUIC tuning the share link states. -->
              <template v-if="isTuic">
                <div class="section-head"><span>{{ t('interface.tuicTuningSection') }}</span><span class="section-rule"></span></div>
                <div class="arow16">
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-tuic-cc">{{ t('interface.tuicCongestion') }} <HelpTip :text="t('interface.tuicCongestionHint')" /></label>
                      <div class="aselect">
                        <select id="if-tuic-cc" v-model="form.tuic.congestionControl">
                          <option v-for="c in TUIC_CONGESTION" :key="c || 'default'" :value="c">{{ c ? c : t('interface.singboxDefault') }}</option>
                        </select>
                      </div>
                    </div>
                  </div>
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-tuic-relay">{{ t('interface.tuicRelayMode') }} <HelpTip :text="t('interface.tuicRelayModeHint')" /></label>
                      <div class="aselect">
                        <select id="if-tuic-relay" v-model="form.tuic.udpRelayMode">
                          <option v-for="m in TUIC_RELAY_MODES" :key="m || 'default'" :value="m">{{ m ? m : t('interface.singboxDefault') }}</option>
                        </select>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="arow16">
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-tuic-hb">{{ t('interface.tuicHeartbeat') }} <HelpTip :text="t('interface.tuicHeartbeatHint')" /></label>
                      <label class="ainput number"><input id="if-tuic-hb" v-model="form.tuic.heartbeatSeconds" type="number" min="0" class="ltr" placeholder="0" /></label>
                    </div>
                  </div>
                  <div class="acol12">
                    <div class="aform-item">
                      <label class="aform-label" for="if-tuic-auth">{{ t('interface.tuicAuthTimeout') }} <HelpTip :text="t('interface.tuicAuthTimeoutHint')" /></label>
                      <label class="ainput number"><input id="if-tuic-auth" v-model="form.tuic.authTimeoutSeconds" type="number" min="0" class="ltr" placeholder="3" /></label>
                    </div>
                  </div>
                </div>
                <div class="aform-item">
                  <div class="opt-card" :class="{ on: form.tuic.zeroRttHandshake }">
                    <div class="opt-text">
                      <div class="opt-title">{{ t('interface.tuicZeroRtt') }}</div>
                      <div class="opt-desc">{{ t('interface.tuicZeroRttDesc') }}</div>
                    </div>
                    <Toggle v-model="form.tuic.zeroRttHandshake" :label="t('interface.tuicZeroRtt')" />
                  </div>
                </div>
              </template>

              <!-- AnyTLS: an optional packet-padding scheme. -->
              <template v-if="isAnytls">
                <div class="section-head"><span>{{ t('interface.anytlsPaddingSection') }}</span><span class="section-rule"></span></div>
                <div class="aform-item">
                  <label class="aform-label" for="if-anytls-pad">{{ t('interface.anytlsPadding') }} <HelpTip :text="t('interface.anytlsPaddingHint')" /></label>
                  <label class="ainput block area"><textarea id="if-anytls-pad" v-model="form.anytls.paddingScheme" class="ltr" rows="4" autocomplete="off" spellcheck="false" :placeholder="t('interface.anytlsPaddingPlaceholder')"></textarea></label>
                  <p class="field-hint">{{ t('interface.anytlsPaddingSub') }}</p>
                </div>
              </template>
            </div>
          </section>

          <!-- PPTP: said plainly before it is made, and every time it is
               opened, so it is never chosen by accident. -->
          <div v-if="isPPTP" class="aalert warning slim pptp-warn"><AntIcon name="WarningOutlined" /><span>{{ t('interface.pptpWarn') }}</span></div>

          <!-- Port, subnet and mode are baked into every config already handed
               out: changing them is allowed, and said to cost every customer a
               new configuration, so it is done knowingly. -->
          <div v-if="editing" class="aalert info edit-note"><AntIcon name="InfoCircleOutlined" /><span>{{ t('interface.editHint') }}</span></div>
        </form>
      </div>

      <div class="amodal-foot if-foot">
        <span class="if-status"><span class="if-status-dot" :class="{ busy }"></span>{{ busy ? t('interface.formSaving') : t('interface.formReady') }}</span>
        <div class="if-foot-actions">
          <button class="abtn" type="button" @click="emit('close')">{{ t('action.cancel') }}</button>
          <button class="abtn primary" type="submit" form="iface-form" :disabled="busy">
            <AntIcon v-if="busy" name="LoadingOutlined" class="spin" />
            <template v-else><AntIcon v-if="!editing" name="PlusOutlined" />{{ editing ? t('action.save') : t('action.create') }}</template>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.amodal.w720 { width: min(720px, calc(100vw - 32px)); }
/* The rows pull 8px past the body's edges for their gutter; the body is
   widened by the same so nothing scrolls sideways or is clipped. */
.if-body { overflow-x: hidden; padding-inline: 8px; margin-inline: -8px; }
.if-form { padding-top: 4px; }

.arow16 { display: grid; grid-template-columns: repeat(24, minmax(0, 1fr)); margin-inline: -8px; }
.arow16 > [class^='acol'] { padding-inline: 8px; min-width: 0; }
.acol24 { grid-column: 1 / -1; }
.acol16 { grid-column: span 16; }
.acol12 { grid-column: span 12; }
.acol8 { grid-column: span 8; }
.acol6 { grid-column: span 6; }
@media (max-width: 768px) {
  .acol16 { grid-column: 1 / -1; }
  .acol12 { grid-column: 1 / -1; }
  .acol8 { grid-column: span 12; }
  .acol6 { grid-column: span 12; }
  .amodal.w720 { width: calc(100vw - 16px); padding: 16px; max-height: calc(100dvh - 32px); }
  .amodal-backdrop { padding: 16px 8px; align-items: flex-start; }
}

/* A compact grid of on/off socket options, and the small card each sits in. */
.opt-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; margin-bottom: 12px; }
.opt-card.sm { padding: 8px 12px; margin-bottom: 0; }
.opt-card.sm .opt-title { flex: 1; }
.ainput.area { padding: 0; }
.ainput.area textarea { width: 100%; border: 0; background: transparent; color: inherit; font: inherit; padding: 8px 12px; resize: vertical; outline: none; }
@media (max-width: 480px) { .opt-grid { grid-template-columns: 1fr; } }

/* The ordered fallback list: a grid of fields per row, with a remove button. */
.fb-intro { margin-top: -4px; margin-bottom: 8px; }
.fb-row { display: flex; align-items: center; gap: 8px; margin-bottom: 8px; }
.fb-grid { flex: 1; display: grid; grid-template-columns: 1.2fr 0.8fr 1fr 1fr 0.6fr; gap: 6px; min-width: 0; }
/* A per-SNI handshake row: the requested name, its cover server, and the port. */
.sni-grid { flex: 1; display: grid; grid-template-columns: 1.3fr 1.3fr 0.6fr; gap: 6px; min-width: 0; align-items: stretch; }
.sni-grid .ainput.sm { min-width: 0; height: 32px; padding-top: 0; padding-bottom: 0; display: flex; align-items: center; }
/* The external-proxy row carries more fields than a fallback: address, port,
   security, remark, sni, fingerprint, alpn. Its own column track keeps each one
   legible, and the selects align to the inputs' height. */
.ep-grid { flex: 1; display: grid; grid-template-columns: 1.4fr 0.7fr 0.9fr 1fr 1.1fr 0.9fr 0.9fr; gap: 6px; min-width: 0; align-items: stretch; }
/* Inputs and selects share one row height, so a mixed row stays on one baseline. */
.ep-grid .ainput.sm { min-width: 0; height: 32px; padding-top: 0; padding-bottom: 0; display: flex; align-items: center; }
.ep-grid .aselect.sm { min-width: 0; }
.ep-grid .aselect.sm select { height: 32px; padding: 4px 24px 4px 10px; }
.ainput.sm { padding: 6px 10px; }
.abtn.sm { height: 32px; padding: 0 12px; display: inline-flex; align-items: center; gap: 6px; }
.abtn.icon.ghost { background: transparent; border-color: transparent; color: var(--faint); flex: none; }
.abtn.icon.ghost:hover { color: var(--bad); background: var(--surface); }
.add-fb { margin-top: 4px; }
@media (max-width: 760px) { .ep-grid { grid-template-columns: 1fr 1fr 1fr; } }
@media (max-width: 640px) { .fb-grid { grid-template-columns: 1fr 1fr; } }

.ainput.invalid, .ainput.invalid:hover, .aselect.invalid { border-color: var(--bad); }
.ainput-suffix { margin-inline-start: 4px; color: var(--faint); font-size: 13px; }
.ainput.disabled input { cursor: default; }
.acompact .abtn.icon { width: 32px; padding: 0; flex: none; }
.abtn.icon { display: inline-flex; align-items: center; justify-content: center; height: 32px; }
.mono { font-family: var(--mono); letter-spacing: 0.02em; }
.mono::placeholder { font-family: var(--font); letter-spacing: normal; }

/* The protocol as a segmented choice, the width of its column. */
.aradio-group.proto { display: flex; width: 100%; }
.aradio-group.proto .aradio-btn { flex: 1 1 0; min-width: 0; padding: 0 10px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.aradio-btn:disabled { color: var(--faint); background: var(--surface-2); cursor: not-allowed; }

.enabled-line { display: flex; align-items: center; gap: 8px; }
.enabled-text { font-size: 14px; color: var(--ink); }

/* The header: an icon badge and the title on the left, the close button hard
   against the right edge. */
.if-head { align-items: center; justify-content: space-between; gap: 12px; }
.if-head .amodal-close { align-self: center; flex: none; margin-inline-start: auto; }
.if-head-main { display: flex; align-items: center; gap: 12px; min-width: 0; flex: 1; }
.if-head-badge {
  display: inline-flex; align-items: center; justify-content: center;
  width: 36px; height: 36px; flex: none;
  border-radius: 9px;
  background: var(--accent-soft, var(--surface-2));
  border: 1px solid var(--accent-line, var(--line));
  color: var(--accent-text);
  font-size: 18px;
}
.if-head-text { min-width: 0; }
.if-head-sub { margin: 2px 0 0; font-size: 12px; line-height: 16px; color: var(--faint); }
html[lang='fa'] .if-head-sub { unicode-bidi: plaintext; }

/* A section's heading: a small upper-case label and a rule to the edge. */
.section-head {
  display: flex; align-items: center; gap: 12px;
  margin: 4px 0 14px;
  font-size: 11px; font-weight: 600; letter-spacing: 0.06em; text-transform: uppercase;
  color: var(--faint);
}
.section-head:not(:first-child) { margin-top: 20px; }
.section-rule { height: 1px; flex: 1; background: var(--line); }

/* The advanced card gathers mode and transport, set off like the protocol
   sections below it. The rows inside give up their gutter to the padding. */
.tune-box {
  margin-bottom: 20px;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--surface-2);
}
.tune-box .arow16 { margin-inline: 0; }
.tune-box .arow16 > [class^='acol'] { padding-inline: 0; }
.tune-box .arow16 > [class^='acol']:first-child { padding-inline-end: 8px; }
.tune-box .arow16 > [class^='acol']:last-child { padding-inline-start: 8px; }
/* A lone full-width control is flush with the card's edges, so it lines up
   with the left of the first column and the right of the last one below it.
   These match the first/last-child rules' specificity and come after, so the
   8px gutter padding does not apply to it. */
.tune-box .arow16 > .acol24:first-child { padding-inline-end: 0; }
.tune-box .arow16 > .acol24:last-child { padding-inline-start: 0; }
.tune-box .ainput, .tune-box .aselect, .tune-box .opt-card { background: var(--surface); }
.tune-box > .arow16:last-child .aform-item, .tune-box > .aform-item:last-child { margin-bottom: 0; }
.tune-head {
  display: flex; align-items: center; justify-content: space-between;
  margin-bottom: 14px;
}
.tune-head-main { display: inline-flex; align-items: center; gap: 8px; font-size: 11px; font-weight: 600; letter-spacing: 0.06em; text-transform: uppercase; color: var(--faint); }
.tune-head-main .tune-ic { color: var(--accent-text); flex: none; }
.tune-head-tag {
  font-size: 10px; letter-spacing: 0.04em; text-transform: uppercase;
  color: var(--faint); background: var(--surface);
  border: 1px solid var(--line);
  padding: 2px 8px; border-radius: 5px;
  font-family: var(--mono);
}
html[lang='fa'] .tune-head-tag { font-family: inherit; }

/* A line of grey helper text under a field, where no error is shown. */
.field-hint { margin: 5px 0 0; font-size: 11px; line-height: 15px; color: var(--faint); }
html[lang='fa'] .field-hint { unicode-bidi: plaintext; }

/* PostUp/PostDown: a proper multi-line command box, full width and monospace,
   that wraps a long command onto the next line rather than clipping it, and
   can be dragged taller. */
.hook-area {
  width: 100%;
  min-height: 70px;
  padding: 8px 11px;
  font-family: var(--mono);
  font-size: var(--t-xs);
  line-height: 1.6;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  resize: vertical;
}
.hook-area.invalid, .hook-area.invalid:focus { border-color: var(--bad); }
/* One note for both boxes, rather than the same sentence twice under each. */
.hook-hint { margin-top: 2px; }

/* An icon tucked inside an input or select, with the control padded to clear
   it. The page is not mirrored, so the icon stays on the left. */
.ainput.has-ic, .aselect.has-ic { position: relative; }
.ainput.has-ic > .in-ic, .aselect.has-ic > .in-ic {
  position: absolute; left: 11px; top: 50%; transform: translateY(-50%);
  display: inline-flex; align-items: center; justify-content: center;
  color: var(--faint); font-size: 15px; pointer-events: none; z-index: 1;
}
.in-ic.ok { color: var(--tag-green-ink); }
.in-ic.mono-ic { font-family: var(--mono); font-size: 13px; }
.ainput.has-ic > input { padding-inline-start: 30px; }
/* On a select the icon clearance is a text-indent, not padding, so only the
   chosen value is pushed past the icon -- the open option list is not, and
   has no empty gap on its left. */
.aselect.has-ic > select { padding-inline-start: 11px; text-indent: 19px; }
.aselect.has-ic > select option { text-indent: 0; }

/* The "Kernel Accel" badge at the end of the protocol label. The label text
   (and the required asterisk before it) stay left; the badge alone goes right. */
.proto-label { display: flex; align-items: center; gap: 8px; }
.proto-badge {
  margin-inline-start: auto;
  font-size: 10px; letter-spacing: 0.02em;
  color: var(--tag-green-ink);
  background: var(--tag-green-bg, color-mix(in srgb, var(--tag-green-ink) 12%, transparent));
  border: 1px solid var(--tag-green-line, color-mix(in srgb, var(--tag-green-ink) 30%, transparent));
  padding: 1px 7px; border-radius: 5px;
  font-family: var(--mono); font-weight: 500;
}
html[lang='fa'] .proto-badge { font-family: inherit; }

/* The footer: a status on one side, the actions on the other. */
.if-foot { justify-content: space-between; }
.if-foot-actions { display: inline-flex; align-items: center; gap: 12px; }
.if-status { display: inline-flex; align-items: center; gap: 8px; font-size: 12px; color: var(--muted); }
.if-status-dot { width: 8px; height: 8px; border-radius: 50%; background: var(--tag-green-ink, #22c55e); box-shadow: 0 0 0 3px color-mix(in srgb, var(--tag-green-ink, #22c55e) 20%, transparent); }
.if-status-dot.busy { background: var(--accent-text); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent-text) 20%, transparent); }
@media (max-width: 520px) {
  .if-status { display: none; }
}

.field-error { margin: 4px 0 0; font-size: 12px; color: var(--bad); }

/* The settings only an L2TP tunnel has, set off as one block. */
.l2tp-box {
  margin-bottom: 24px;
  padding: 16px 16px 0;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--surface-2);
}
.l2tp-box > .aform-item:last-child { margin-bottom: 16px; }
.l2tp-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
}
.l2tp-head .anticon { color: var(--accent-text); font-size: 16px; }
.l2tp-box .ainput, .l2tp-box .abtn { background: var(--surface); }
.psk-tag { margin-inline: 6px 0; vertical-align: 1px; }

.aalert.slim { margin-top: 8px; padding: 6px 12px; font-size: 13px; line-height: 20px; align-items: flex-start; }
.aalert.slim > .anticon { margin-top: 3px; line-height: 1; }
.pptp-warn { margin: 0 0 24px; }
.ike-mode { margin-bottom: 8px; }
.oc-secret { margin-top: 8px; }
.awg-wait { display: flex; align-items: center; gap: 8px; margin: 0 0 24px; color: var(--muted); }
.awg-wait .spin { animation: awg-wait-spin 0.8s linear infinite; }
@keyframes awg-wait-spin { to { transform: rotate(360deg); } }
.edit-note { margin-bottom: 8px; font-size: 13px; line-height: 20px; align-items: flex-start; }
.edit-note > .anticon { margin-top: 3px; line-height: 1; }
.if-form > .aalert.error { margin-bottom: 16px; }

/* The per-inbound routing editor, set off as its own block inside the xray
   section the way the other grouped settings are. */
.xr-box {
  margin: 4px 0 16px;
  padding: 14px 16px 2px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--surface-2);
}
.xr-box :deep(.ainput), .xr-box :deep(.aselect), .xr-box :deep(.xr-json), .xr-box :deep(.abtn) { background: var(--surface); }

/* The native xray inbound as tabs. The tab strip is the panel's own
   underline-style bar; each panel is a plain stack of fields with no card of
   its own, so the form reads the same inside every tab. */
.xray-tabs { margin-bottom: 8px; }
.xray-tabs .tabs { margin-top: 4px; margin-bottom: 18px; }
.xray-tabs .tab .anticon { font-size: 14px; opacity: 0.85; }
.xray-panel > .aform-item:last-child,
.xray-panel > .arow16:last-child .aform-item { margin-bottom: 0; }
.xray-panel > .aform-item:last-child { margin-bottom: 0; }
.sr-only {
  position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px;
  overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; border: 0;
}

/* An option with its own explanation: the switch at the end of the line. */
.opt-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 12px 14px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--surface);
  transition: border-color 0.2s, background 0.2s;
  outline: none;
}
.opt-card.on { border-color: var(--tag-orange-line); }
.opt-text { flex: 1; min-width: 0; }
.opt-title { font-size: 14px; line-height: 22px; color: var(--ink); }
.opt-desc { margin-top: 2px; font-size: 12px; line-height: 18px; color: var(--faint); }

.dev-collapse { margin-bottom: 16px; background: var(--surface); }
.dev-collapse .acollapse-header { align-items: center; padding: 10px 14px; }
.dev-collapse .acollapse-label { font-size: 14px; }
.dev-counts { display: inline-flex; gap: 4px; }
.dev-counts .atag { margin: 0; }
[dir='rtl'] .dir-icon { transform: scaleX(-1); }
[dir='rtl'] .acollapse-item.open .dir-icon { transform: rotate(90deg); }
.dev-box { display: grid; gap: 14px; padding: 14px; }
.dev-lead { margin: 0; font-size: 12px; line-height: 18px; color: var(--faint); }
.dev-group { display: grid; gap: 8px; transition: opacity 0.2s; }
.dev-group.off { opacity: 0.5; }
.dev-label { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; font-size: 13px; font-weight: 500; color: var(--ink); }
.dev-label .ok { color: var(--tag-green-ink); }
.dev-label .warn { color: var(--tag-orange-ink); }
.dev-off { font-weight: 400; font-size: 12px; color: var(--faint); }
.dev-tags { display: flex; flex-wrap: wrap; gap: 6px; }
.dev-tags .atag { margin: 0; }

/* The page is not mirrored in Persian; each run of text takes its own
   direction, as the panel's labels and paragraphs do. */
html[lang='fa'] .opt-title, html[lang='fa'] .opt-desc, html[lang='fa'] .dev-lead, html[lang='fa'] .dev-label { unicode-bidi: plaintext; }

/* Things that appear and go fade and slide rather than jump. */
.reveal-enter-active, .reveal-leave-active { transition: opacity 0.2s ease, transform 0.2s ease; }
.reveal-enter-from, .reveal-leave-to { opacity: 0; transform: translateY(-4px); }

.anticon.spin { animation: aspin 1s linear infinite; }
@keyframes aspin { to { transform: rotate(360deg); } }

@media (max-width: 480px) {
  .opt-card { padding: 10px 12px; gap: 12px; }
  .dev-counts { display: none; }
}
</style>
