import { describe, expect, it } from 'vitest'
import { createPayload } from './payload.js'
import { xrayPayload } from './rows.js'

// The json names of service.CreateInterfaceInput; the server refuses any other.
const SERVER = new Set(['xray', 'name', 'protocol', 'listenPort', 'subnet', 'endpointHost', 'mtu', 'dns', 'natInterface',
  'mode', 'nodeId', 'enabled', 'xrayNative'])

// A native xray inbound as InterfaceForm.vue holds it, every tab's field set.
const xform = (xover) => ({
  name: 'in', protocol: 'xray-native', listenPort: '443', subnet: '10.9.0.0/24', endpointHost: 'vpn.example.com',
  mtu: '1420', dns: '1.1.1.1', natInterface: 'eth0', mode: '', nodeId: 0, enabled: true,
  xray: {
    variant: 'vless', transport: 'tcp', security: 'reality', method: '2022-blake3-aes-128-gcm',
    site: 'www.speedtest.net', spiderX: '/', fingerprint: 'chrome', usePanelCert: true, alpn: '', ech: false,
    echPublicName: '', path: '', host: '', serviceName: '', headerType: 'none', seed: '', xhttpMode: 'auto',
    vlessEnc: false, fallbackDest: '', sniffing: false, routingMode: '', geoMode: 'manual', geoSource: '', routing: null,
    ...xover,
  },
})

describe('a native xray inbound, as sent', () => {
  it('carries only fields the server knows, whatever the variant', () => {
    for (const variant of ['vless', 'vmess', 'trojan', 'shadowsocks']) {
      const unknown = Object.keys(createPayload(xform({ variant }))).filter((k) => !SERVER.has(k))
      expect(unknown, variant).toEqual([])
    }
  })

  it('goes down the native path, not the 3x-ui node path', () => {
    const p = createPayload(xform({}))
    expect(p.protocol).toBe('xray-native')
    expect(p).toHaveProperty('xrayNative')
    expect(p).not.toHaveProperty('xray') // the node-inbound key; never both
  })

  it('omits the overlay fields the panel fills itself (subnet, MTU, DNS, NAT)', () => {
    const p = createPayload(xform({}))
    for (const k of ['subnet', 'mtu', 'dns', 'natInterface']) expect(p).not.toHaveProperty(k)
    expect(p).toMatchObject({ endpointHost: 'vpn.example.com', listenPort: 443 })
  })
})

describe('the xray form, folded to the wire', () => {
  it('reduces Shadowsocks to its cipher over TCP, ignoring transport and security', () => {
    // The form fixes these when ss is chosen; the payload must not trust stale values.
    expect(xrayPayload({ variant: 'shadowsocks', transport: 'ws', security: 'reality', method: '2022-blake3-aes-256-gcm' }))
      .toEqual({ variant: 'shadowsocks', transport: 'tcp', security: 'none', method: '2022-blake3-aes-256-gcm' })
  })

  it('gives VLESS over raw TCP with Reality its vision flow and borrowed site', () => {
    const got = xrayPayload({ variant: 'vless', transport: 'tcp', security: 'reality', site: 'www.speedtest.net', fingerprint: 'chrome' })
    expect(got).toMatchObject({ flow: 'xtls-rprx-vision', fingerprint: 'chrome', reality: { dest: 'www.speedtest.net:443', serverNames: ['www.speedtest.net'] } })
  })

  it('drops the flow when the transport is not raw TCP, and carries path and host', () => {
    const got = xrayPayload({ variant: 'vless', transport: 'ws', security: 'tls', site: 'www.speedtest.net', tlsServerName: ' s.example.com ', path: '/x', host: 'cdn.example.com' })
    expect(got).not.toHaveProperty('flow')
    expect(got).toMatchObject({ path: '/x', host: 'cdn.example.com', tls: { serverName: 's.example.com' } })
  })

  it('never gives a TLS inbound the Reality site as its name', () => {
    const got = xrayPayload({ variant: 'vless', transport: 'tcp', security: 'tls', site: 'www.speedtest.net' })
    expect(got.tls.serverName).toBe('')
  })

  it('keeps a fallback only for VLESS or Trojan over raw TCP', () => {
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none', fallbackDest: '80' })).toMatchObject({ fallbackDest: '80' })
    expect(xrayPayload({ variant: 'trojan', transport: 'tcp', security: 'tls', fallbackDest: '8080' })).toMatchObject({ fallbackDest: '8080' })
    expect(xrayPayload({ variant: 'vless', transport: 'ws', security: 'tls', fallbackDest: '80' })).not.toHaveProperty('fallbackDest')
    expect(xrayPayload({ variant: 'vmess', transport: 'tcp', security: 'tls', fallbackDest: '80' })).not.toHaveProperty('fallbackDest')
  })

  it('emits a sub block only for a non-default subscription field', () => {
    // An untouched inbound carries no sub block.
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'reality', site: 'a.com' })).not.toHaveProperty('sub')
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'reality', site: 'a.com', shareAddrStrategy: 'node', subSortIndex: 0, excludeFromSub: false })).not.toHaveProperty('sub')
    // The listen strategy, a sort order, and the exclude flag each show up.
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'reality', site: 'a.com', shareAddrStrategy: 'listen' }).sub).toEqual({ addrStrategy: 'listen' })
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'reality', site: 'a.com', shareAddrStrategy: 'custom', shareAddr: 'edge.example.com' }).sub).toEqual({ addrStrategy: 'custom', addr: 'edge.example.com' })
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'reality', site: 'a.com', subSortIndex: 3 }).sub).toEqual({ sortIndex: 3 })
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'reality', site: 'a.com', excludeFromSub: true }).sub).toEqual({ exclude: true })
    // A custom strategy with no host carries the strategy but no address.
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'reality', site: 'a.com', shareAddrStrategy: 'custom' }).sub).toEqual({ addrStrategy: 'custom' })
    // Shadowsocks carries a sub block too.
    expect(xrayPayload({ variant: 'shadowsocks', transport: 'tcp', security: 'none', method: '2022-blake3-aes-128-gcm', excludeFromSub: true }).sub).toEqual({ exclude: true })
  })

  it('keeps VLESS encryption only on VLESS', () => {
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none', vlessEnc: true })).toMatchObject({ vlessEnc: { on: true } })
    expect(xrayPayload({ variant: 'vmess', transport: 'tcp', security: 'tls', vlessEnc: true })).not.toHaveProperty('vlessEnc')
  })

  it('emits no stream when the transport tab is untouched, so an inbound stays byte-identical', () => {
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none' })).not.toHaveProperty('stream')
    expect(xrayPayload({ variant: 'vless', transport: 'ws', security: 'tls', stream: { proxyProtocol: false }, sockopt: { on: false } })).not.toHaveProperty('stream')
  })

  it('folds the transport tuning to stream, each knob only on its own transport', () => {
    const ws = xrayPayload({ variant: 'vless', transport: 'ws', security: 'none', stream: { proxyProtocol: true, wsHeaders: 'X-A: 1\nX-B: two', heartbeat: '30' } })
    expect(ws.stream).toEqual({ proxyProtocol: true, wsHeaders: { 'X-A': '1', 'X-B': 'two' }, heartbeat: 30 })
    const tcp = xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none', stream: { tcpHeaderHttp: true, httpHost: 'a.com, b.com', httpPath: '/x' } })
    expect(tcp.stream).toEqual({ tcpHeaderHttp: true, httpHost: ['a.com', 'b.com'], httpPath: ['/x'] })
    // A ws-only knob must not survive a switch to grpc.
    const grpc = xrayPayload({ variant: 'vless', transport: 'grpc', security: 'none', stream: { heartbeat: '30', grpcMultiMode: true, grpcAuthority: 'g.com' } })
    expect(grpc.stream).toEqual({ grpcMultiMode: true, grpcAuthority: 'g.com' })
    const kcp = xrayPayload({ variant: 'vless', transport: 'kcp', security: 'none', stream: { kcpMtu: '1350', kcpUp: '5', kcpCongestion: true } })
    expect(kcp.stream).toMatchObject({ kcpMtu: 1350, kcpUp: 5, kcpCongestion: true })
  })

  it('emits sockopt only when turned on and something set', () => {
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none', sockopt: { on: true } })).not.toHaveProperty('stream')
    const p = xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none', sockopt: { on: true, tcpFastOpen: true, mark: '255', tproxy: 'tproxy', tcpcongestion: 'bbr', mptcp: false } })
    expect(p.stream.sockopt).toEqual({ tcpFastOpen: true, mark: 255, tproxy: 'tproxy', tcpcongestion: 'bbr' })
    // Shadowsocks rides tcp, so its sockopt still reaches the wire.
    const ss = xrayPayload({ variant: 'shadowsocks', method: '2022-blake3-aes-128-gcm', sockopt: { on: true, tcpFastOpen: true } })
    expect(ss.stream.sockopt).toEqual({ tcpFastOpen: true })
  })

  it('folds the deeper TLS knobs, and the operator cert by mode', () => {
    const base = { variant: 'vless', transport: 'tcp', security: 'tls', site: 'e.com' }
    const t = xrayPayload({ ...base, tlsMinVersion: '1.2', tlsMaxVersion: '1.3', tlsCipherSuites: 'TLS_AES_128_GCM_SHA256', tlsRejectUnknownSni: true, ocspStapling: '3600', buildChain: true })
    expect(t.tls).toMatchObject({ minVersion: '1.2', maxVersion: '1.3', cipherSuites: 'TLS_AES_128_GCM_SHA256', rejectUnknownSni: true, ocspStapling: 3600, buildChain: true })
    // Panel cert on: no operator cert goes out, whatever the fields hold.
    const panel = xrayPayload({ ...base, usePanelCert: true, certMode: 'file', certFile: '/c.pem', keyFile: '/k.pem' })
    expect(panel.tls).not.toHaveProperty('certFile')
    expect(panel.tls).not.toHaveProperty('cert')
    // Panel cert off, file mode: paths, not inline.
    const file = xrayPayload({ ...base, usePanelCert: false, certMode: 'file', certFile: '/c.pem', keyFile: '/k.pem', cert: 'x', key: 'y' })
    expect(file.tls).toMatchObject({ usePanelCert: false, certFile: '/c.pem', keyFile: '/k.pem' })
    expect(file.tls).not.toHaveProperty('cert')
    // Panel cert off, inline mode: PEM, not paths.
    const inl = xrayPayload({ ...base, usePanelCert: false, certMode: 'inline', cert: 'PEMCERT', key: 'PEMKEY', certFile: '/c.pem' })
    expect(inl.tls).toMatchObject({ cert: 'PEMCERT', key: 'PEMKEY' })
    expect(inl.tls).not.toHaveProperty('certFile')
  })

  it('folds the deeper Reality knobs, emitted only when set', () => {
    const base = { variant: 'vless', transport: 'tcp', security: 'reality', site: 'd.com' }
    expect(xrayPayload(base).reality).toEqual({ dest: 'd.com:443', serverNames: ['d.com'] })
    const r = xrayPayload({ ...base, realityShow: true, realityXver: '1', minClientVer: '1.8.0', maxTimeDiff: '70000' })
    expect(r.reality).toMatchObject({ show: true, xver: 1, minClientVer: '1.8.0', maxTimeDiff: 70000 })
    // Post-quantum sends only the flag; the panel draws the ml-dsa-65 pair.
    expect(xrayPayload(base).reality).not.toHaveProperty('postQuantum')
    expect(xrayPayload({ ...base, realityPq: true }).reality).toMatchObject({ postQuantum: true })
  })

  it('folds the full sniffing policy, emitted only when sniffing is on', () => {
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none', sniffing: false, sniffOpts: { overHttp: true } })).not.toHaveProperty('sniffingOpts')
    const p = xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none', sniffing: true, sniffOpts: { overHttp: true, overTls: false, overQuic: true, overFakedns: true, routeOnly: true, domainsExcluded: 'a.com, b.com', ipsExcluded: '' } })
    expect(p.sniffingOpts).toEqual({ enabled: true, destOverride: ['http', 'quic', 'fakedns'], routeOnly: true, domainsExcluded: ['a.com', 'b.com'] })
    expect(p).not.toHaveProperty('sniffing')
  })

  it('folds a multi-fallback list, dropping rows with no destination; else keeps the single dest', () => {
    const p = xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none', fallbacks: [{ path: '/ws', dest: '8001', xver: '1' }, { name: 'x', dest: '' }] })
    expect(p.fallbacks).toEqual([{ path: '/ws', dest: '8001', xver: 1 }])
    expect(p).not.toHaveProperty('fallbackDest')
    // No list rows -> the legacy single dest still rides.
    const legacy = xrayPayload({ variant: 'trojan', transport: 'tcp', security: 'tls', fallbacks: [], fallbackDest: '80' })
    expect(legacy).toMatchObject({ fallbackDest: '80' })
    expect(legacy).not.toHaveProperty('fallbacks')
  })

  it('carries the Shadowsocks network and ivCheck only when set', () => {
    expect(xrayPayload({ variant: 'shadowsocks', method: '2022-blake3-aes-128-gcm', ssNetwork: 'tcp,udp' })).not.toHaveProperty('ssNetwork')
    const p = xrayPayload({ variant: 'shadowsocks', method: '2022-blake3-aes-128-gcm', ssNetwork: 'tcp', ivCheck: true })
    expect(p).toMatchObject({ ssNetwork: 'tcp', ivCheck: true })
  })

  it('sends routing and geo only once a mode is chosen, so an off inbound stays byte-identical', () => {
    expect(xrayPayload({ variant: 'vless', routingMode: '' })).not.toHaveProperty('routingMode')
    expect(xrayPayload({ variant: 'vless', routingMode: '' })).not.toHaveProperty('geo')
    expect(xrayPayload({ variant: 'vless', routingMode: 'global', geoMode: 'auto', geoSource: 'https://x/' }))
      .toMatchObject({ routingMode: 'global', geo: { mode: 'auto', source: 'https://x/' } })
    const custom = xrayPayload({ variant: 'vless', routingMode: 'custom', geoMode: 'manual', routing: { domainStrategy: 'AsIs' } })
    expect(custom).toMatchObject({ routingMode: 'custom', geo: { mode: 'manual' }, routing: { domainStrategy: 'AsIs' } })
    expect(custom.geo).not.toHaveProperty('source')
  })

  it('omits raw entirely when every override box is empty, so an inbound stays byte-identical', () => {
    expect(xrayPayload({ variant: 'vless', raw: { settings: '', stream: '  ', sniffing: '' } })).not.toHaveProperty('raw')
    expect(xrayPayload({ variant: 'vless' })).not.toHaveProperty('raw')
  })

  it('sends only the filled raw sections, as parsed JSON objects', () => {
    const p = xrayPayload({ variant: 'vless', raw: { settings: '{"decryption":"none"}', stream: '', sniffing: '{"enabled":true}' } })
    expect(p.raw).toEqual({ settings: { decryption: 'none' }, sniffing: { enabled: true } })
    expect(p.raw).not.toHaveProperty('stream')
  })

  it('passes invalid raw JSON through verbatim so the server rejects it with a message', () => {
    const p = xrayPayload({ variant: 'vless', raw: { settings: '{not json' } })
    expect(p.raw.settings).toBe('{not json')
  })

  it('folds the XHTTP extra object into the stream only on xhttp', () => {
    const on = xrayPayload({ variant: 'vless', transport: 'xhttp', path: '/x', stream: { xhttpExtra: '{"xmux":{}}' } })
    expect(on.stream.xhttpExtra).toEqual({ xmux: {} })
    const off = xrayPayload({ variant: 'vless', transport: 'ws', stream: { xhttpExtra: '{"xmux":{}}' } })
    expect(off.stream || {}).not.toHaveProperty('xhttpExtra')
  })

  it('sends allocate only when a strategy is chosen; random carries its span, always only the strategy', () => {
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none' })).not.toHaveProperty('allocate')
    expect(
      xrayPayload({ variant: 'vless', transport: 'kcp', security: 'none', allocateStrategy: 'random', allocateRefresh: '5', allocateConcurrency: '3' }).allocate,
    ).toEqual({ strategy: 'random', refresh: 5, concurrency: 3 })
    expect(
      xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none', allocateStrategy: 'always', allocateRefresh: '9' }).allocate,
    ).toEqual({ strategy: 'always' })
    // The shadowsocks branch carries it too.
    expect(
      xrayPayload({ variant: 'shadowsocks', allocateStrategy: 'random' }).allocate,
    ).toMatchObject({ strategy: 'random' })
  })

  it('folds the external-proxy fronts, dropping rows with no destination and keeping only set fields', () => {
    expect(xrayPayload({ variant: 'vless', transport: 'tcp', security: 'none' })).not.toHaveProperty('externalProxy')
    const out = xrayPayload({
      variant: 'vless', transport: 'tcp', security: 'reality',
      externalProxy: [
        { dest: 'edge.cdn.net', port: '8443', forceTls: 'tls', remark: 'cdn', sni: 'front.example.com', fp: 'safari', alpn: 'h2, http/1.1' },
        { dest: '', port: '2000' },
        { dest: 'relay.example.com', forceTls: 'same' },
      ],
    })
    expect(out.externalProxy).toEqual([
      { dest: 'edge.cdn.net', port: 8443, forceTls: 'tls', remark: 'cdn', sni: 'front.example.com', fp: 'safari', alpn: ['h2', 'http/1.1'] },
      { dest: 'relay.example.com' },
    ])
  })
})
