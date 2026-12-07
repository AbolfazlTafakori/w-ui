import { describe, expect, it } from 'vitest'
import { createPayload, importPayload, quotaPayload, quotaUpdate } from './payload.js'
import { exportable } from './rows.js'

// The json names of service.CreateInterfaceInput. The server refuses any
// other, so a form field of the UI's own must never reach it.
const SERVER = new Set(['xray', 'name', 'protocol', 'listenPort', 'subnet', 'endpointHost', 'mtu', 'dns', 'natInterface', 'mode',
  'nodeId', 'transport', 'enabled', 'psk', 'l2tpPlain', 'ikev2Modes', 'openconnect', 'awg', 'awgLevel', 'wgAdvanced',
  'transportPort', 'transportWs', 'xrayNative', 'hysteria2', 'tuic', 'anytls', 'shadowtls', 'masque',
  'dataLimitBytes', 'resetCycle', 'expiresAtMs', 'preserveClientTraffic'])

// The form as InterfaceForm.vue opens it for a new tunnel, every field set.
const form = (over) => ({
  name: 't', protocol: 'wireguard', listenPort: '51820', subnet: '10.8.0.0/24', endpointHost: 'vpn.example.com', mtu: '1420',
  dns: '1.1.1.1', natInterface: 'eth0', mode: 'standard', nodeId: 0, transport: 'udp', transportPort: '',
  ws: { host: '', path: '', decoy: '' }, psk: 'k', l2tpPlain: true, ikev2Modes: ['eap'],
  oc: { dtls: true, camouflage: true, camouflageSecret: '', usePanelCert: true },
  awg: null, awgLevel: 'modern', awgMode: 'auto',
  wgAdvanced: { keepalive: '25', allowedIps: '', mtu: '', postUp: '', postDown: '' }, enabled: true, ...over,
})

const cases = {
  wireguard: {},
  'wireguard over a stealth transport': { transport: 'anchor', transportPort: '443' },
  'amneziawg, auto': { mode: 'amnezia', awgMode: 'auto' },
  'amneziawg, manual': { mode: 'amnezia', awgMode: 'manual', awg: { jc: 4 } },
  'openvpn udp': { protocol: 'openvpn', mode: '' },
  'openvpn tcp': { protocol: 'openvpn', transport: 'tcp', mode: '' },
  l2tp: { protocol: 'l2tp' },
  ikev2: { protocol: 'ikev2' },
  openconnect: { protocol: 'openconnect' },
  pptp: { protocol: 'pptp' },
}

describe('a new interface, as sent', () => {
  for (const [name, over] of Object.entries(cases)) {
    it(`carries only fields the server knows: ${name}`, () => {
      const unknown = Object.keys(createPayload(form(over))).filter((k) => !SERVER.has(k))
      expect(unknown).toEqual([])
    })
  }

  it('keeps each protocol’s own fields on that protocol', () => {
    expect(createPayload(form({ protocol: 'openvpn', transport: 'tcp' }))).toMatchObject({ transport: 'tcp' })
    expect(createPayload(form({ protocol: 'openvpn' }))).not.toHaveProperty('psk')
    expect(createPayload(form({ protocol: 'l2tp' }))).toMatchObject({ psk: 'k', l2tpPlain: true })
    expect(createPayload(form({ mode: 'amnezia' }))).toMatchObject({ awgLevel: 'modern' })
    expect(createPayload(form({ mode: 'amnezia', awg: { jc: 4 } }))).toMatchObject({ awg: { jc: 4 } })
    expect(createPayload(form({}))).toMatchObject({ listenPort: 51820, mtu: 1420, wgAdvanced: { keepalive: 25 } })
  })
})

describe('a sing-box inbound, as sent', () => {
  // The sing-box sub-objects as InterfaceForm.vue holds them, pared to what a
  // test sets; the builders fill the rest. The panel draws the secrets, so none
  // are set here.
  const sb = (protocol, over) => createPayload({
    ...form({ protocol, listenPort: '443' }),
    hysteria2: { tls: { serverName: 'cdn.example.com', certMode: 'self' }, obfs: { type: 'salamander', password: '' }, masquerade: { type: 'proxy', url: 'https://a.example.com' }, upMbps: '50', downMbps: '', ignoreClientBandwidth: false },
    tuic: { tls: { serverName: '', certMode: 'self' }, congestionControl: 'bbr', udpRelayMode: 'quic', zeroRttHandshake: true, heartbeatSeconds: '10', authTimeoutSeconds: '' },
    anytls: { tls: { serverName: '', certMode: 'self' }, paddingScheme: 'stop=8\n0=30-30\n' },
    shadowtls: { handshake: { server: 'www.microsoft.com', port: '443' }, method: '2022-blake3-aes-256-gcm', wildcardSni: '' },
    dataLimitGb: '5', resetCycle: 'monthly',
    ...over,
  })

  it('carries no overlay subnet and only fields the server knows', () => {
    for (const p of ['hysteria2', 'tuic', 'anytls', 'shadowtls']) {
      const out = sb(p)
      expect(out).not.toHaveProperty('subnet')
      expect(out).not.toHaveProperty('mtu')
      expect(Object.keys(out).filter((k) => !SERVER.has(k))).toEqual([])
    }
  })

  it('puts each protocol’s params on its own field, with the allowance', () => {
    const hy = sb('hysteria2')
    expect(hy.hysteria2).toMatchObject({ tls: { serverName: 'cdn.example.com' }, obfs: { type: 'salamander' }, masquerade: { type: 'proxy', url: 'https://a.example.com' }, upMbps: 50 })
    expect(hy.hysteria2.tls).not.toHaveProperty('certMode') // self is the default, so it is not sent
    expect(hy).toMatchObject({ dataLimitBytes: 5 * 1073741824, resetCycle: 'monthly' })
    expect(hy).not.toHaveProperty('tuic')

    expect(sb('tuic').tuic).toMatchObject({ congestionControl: 'bbr', udpRelayMode: 'quic', zeroRttHandshake: true, heartbeatSeconds: 10 })
    expect(sb('tuic').tuic).not.toHaveProperty('authTimeoutSeconds') // blank stays for the panel's default
    expect(sb('anytls').anytls).toEqual({ tls: {}, paddingScheme: ['stop=8', '0=30-30'] })
    expect(sb('shadowtls').shadowtls).toEqual({ handshake: { server: 'www.microsoft.com', port: 443 }, method: '2022-blake3-aes-256-gcm' })
    expect(sb('shadowtls').shadowtls).not.toHaveProperty('wildcardSni') // off is not sent
  })

  it('carries the TUIC auth timeout and the ShadowTLS wildcard SNI when set', () => {
    const t = sb('tuic', { tuic: { tls: {}, congestionControl: '', udpRelayMode: '', zeroRttHandshake: false, heartbeatSeconds: '', authTimeoutSeconds: '5' } })
    expect(t.tuic).toMatchObject({ authTimeoutSeconds: 5 })

    const s = sb('shadowtls', { shadowtls: { handshake: { server: 'www.apple.com', port: '443' }, method: '2022-blake3-aes-128-gcm', wildcardSni: 'authed' } })
    expect(s.shadowtls).toMatchObject({ wildcardSni: 'authed' })
    // 'off' is the same inbound as unset, so it is never sent.
    const off = sb('shadowtls', { shadowtls: { handshake: { server: 'www.apple.com', port: '443' }, method: '2022-blake3-aes-128-gcm', wildcardSni: 'off' } })
    expect(off.shadowtls).not.toHaveProperty('wildcardSni')
  })

  it('omits the salamander password and bandwidth when left for the panel', () => {
    const hy = sb('hysteria2', { hysteria2: { tls: {}, obfs: { type: 'salamander', password: '' }, masquerade: { type: '' }, upMbps: '', downMbps: '', ignoreClientBandwidth: true } })
    expect(hy.hysteria2.obfs).toEqual({ type: 'salamander' })
    expect(hy.hysteria2).not.toHaveProperty('masquerade')
    expect(hy.hysteria2).toMatchObject({ ignoreClientBandwidth: true })
    expect(hy.hysteria2).not.toHaveProperty('upMbps')
  })

  it('carries gecko obfs with packet sizes, string masquerade headers and the bbr profile', () => {
    const hy = sb('hysteria2', { hysteria2: { tls: {}, obfs: { type: 'gecko', password: 'g', minPacketSize: '600', maxPacketSize: '1100' }, masquerade: { type: 'string', status: '404', content: 'no', headersText: 'Server: nginx\nX-A: b' }, upMbps: '', downMbps: '', ignoreClientBandwidth: false, bbrProfile: 'aggressive' } })
    expect(hy.hysteria2.obfs).toEqual({ type: 'gecko', password: 'g', minPacketSize: 600, maxPacketSize: 1100 })
    expect(hy.hysteria2.masquerade).toMatchObject({ type: 'string', status: 404, headers: { Server: 'nginx', 'X-A': 'b' } })
    expect(hy.hysteria2).toMatchObject({ bbrProfile: 'aggressive' })
  })

  it('omits gecko packet sizes for salamander, and headers when none are given', () => {
    const hy = sb('hysteria2', { hysteria2: { tls: {}, obfs: { type: 'salamander', password: '', minPacketSize: '600', maxPacketSize: '1100' }, masquerade: { type: 'string', headersText: '' }, upMbps: '', downMbps: '', ignoreClientBandwidth: false } })
    expect(hy.hysteria2.obfs).toEqual({ type: 'salamander' })
    expect(hy.hysteria2.masquerade).not.toHaveProperty('headers')
  })

  it('carries shadowtls relaxed mode and per-name handshakes, dropping blank rows', () => {
    const s = sb('shadowtls', { shadowtls: { handshake: { server: 'www.apple.com', port: '443' }, method: '2022-blake3-aes-128-gcm', wildcardSni: '', relaxedMode: true, handshakeForServerName: [{ serverName: 'a.example', server: 'b.example', port: '8443' }, { serverName: '', server: 'x', port: '' }] } })
    expect(s.shadowtls).toMatchObject({ relaxedMode: true, handshakeForServerName: [{ serverName: 'a.example', server: 'b.example', port: 8443 }] })
    expect(s.shadowtls.handshakeForServerName).toHaveLength(1)
  })

  it('omits shadowtls relaxed mode and the per-name list when unset', () => {
    const s = sb('shadowtls', { shadowtls: { handshake: { server: 'www.apple.com', port: '443' }, method: '2022-blake3-aes-128-gcm', wildcardSni: '', relaxedMode: false, handshakeForServerName: [] } })
    expect(s.shadowtls).not.toHaveProperty('relaxedMode')
    expect(s.shadowtls).not.toHaveProperty('handshakeForServerName')
  })

  it('carries the advanced TLS handshake fields when set, as lists and bounds', () => {
    const tls = { serverName: 'cdn.example.com', alpn: 'h3, h2 http/1.1', minVersion: '1.2', maxVersion: '1.3', cipherSuites: 'TLS_AES_128_GCM_SHA256,TLS_CHACHA20_POLY1305_SHA256' }
    const hy = sb('hysteria2', { hysteria2: { tls, obfs: { type: '' }, masquerade: { type: '' }, upMbps: '', downMbps: '', ignoreClientBandwidth: false } })
    expect(hy.hysteria2.tls).toMatchObject({
      serverName: 'cdn.example.com',
      alpn: ['h3', 'h2', 'http/1.1'],
      minVersion: '1.2',
      maxVersion: '1.3',
      cipherSuites: ['TLS_AES_128_GCM_SHA256', 'TLS_CHACHA20_POLY1305_SHA256'],
    })
  })

  it('omits the advanced TLS fields when left blank', () => {
    const an = sb('anytls', { anytls: { tls: { serverName: '', alpn: '', minVersion: '', maxVersion: '', cipherSuites: '' }, paddingScheme: '' } })
    expect(an.anytls.tls).toEqual({})
  })
})

describe('a MASQUE inbound, as sent', () => {
  // MASQUE is overlay-addressed like WireGuard yet self-metered, so it carries
  // both the overlay the operator set and the allowance.
  const mq = (over) => createPayload({
    ...form({ protocol: 'masque', listenPort: '443', subnet: '10.95.0.0/16', mtu: '1280', dns: '1.1.1.1', natInterface: 'eth0' }),
    masque: { tls: { serverName: 'vpn.example.com', certMode: 'self' } },
    dataLimitGb: '5', resetCycle: 'monthly',
    ...over,
  })

  it('keeps the overlay subnet and sends only fields the server knows', () => {
    const out = mq()
    expect(out).toMatchObject({ subnet: '10.95.0.0/16', mtu: 1280, dns: '1.1.1.1', natInterface: 'eth0' })
    expect(Object.keys(out).filter((k) => !SERVER.has(k))).toEqual([])
  })

  it('puts the TLS on its own field with the allowance, drawing the certificate', () => {
    const out = mq()
    expect(out.masque).toEqual({ tls: { serverName: 'vpn.example.com' } }) // self mode is the default, so certMode is not sent
    expect(out).toMatchObject({ dataLimitBytes: 5 * 1073741824, resetCycle: 'monthly' })
    expect(out).not.toHaveProperty('hysteria2')
  })

  it('never sends the advanced sing-box TLS fields, which MASQUE has no form for', () => {
    // Even if a stale value rode along on the object, MASQUE's TLS has no ALPN
    // or version bounds, so the builder emits only the common fields.
    const out = mq({ masque: { tls: { serverName: 'vpn.example.com', alpn: '', minVersion: '', maxVersion: '', cipherSuites: '' } } })
    expect(out.masque.tls).toEqual({ serverName: 'vpn.example.com' })
  })
})

describe('the inbound allowance and lifetime', () => {
  const GiB = 1073741824

  it('sends nothing for an uncapped, never-expiring inbound', () => {
    expect(quotaPayload({ dataLimitGb: '', resetCycle: 'none', expiresAt: '', preserveClientTraffic: false })).toEqual({})
  })

  it('turns GB into bytes, keeps the cycle, the expiry and the keep-usage flag', () => {
    const p = quotaPayload({ dataLimitGb: '2', resetCycle: 'monthly', expiresAt: '2027-01-01', preserveClientTraffic: true })
    expect(p.dataLimitBytes).toBe(2 * GiB)
    expect(p.resetCycle).toBe('monthly')
    expect(p.preserveClientTraffic).toBe(true)
    expect(p.expiresAtMs).toBe(new Date('2027-01-01T23:59:59').getTime())
  })

  it('reaches the create payload only for the native xray inbound', () => {
    const out = createPayload({ ...form({ protocol: 'xray-native' }), xray: { variant: 'vless', transport: 'tcp', security: 'reality' }, dataLimitGb: '5', resetCycle: 'daily' })
    expect(out.dataLimitBytes).toBe(5 * GiB)
    expect(out.resetCycle).toBe('daily')
    expect(createPayload(form({})).dataLimitBytes).toBeUndefined()
  })

  it('on update, sends only what the operator moved', () => {
    // iface.expiresAt is the stored end-of-day instant; the form holds the day
    // the picker read back from it, and quotaUpdate compares the two as days.
    const iface = { dataLimitBytes: 2 * GiB, resetCycle: 'monthly', preserveClientTraffic: false, expiresAt: '2027-01-01T23:59:59' }
    // Nothing moved: the same values read back send an empty patch.
    expect(quotaUpdate({ dataLimitGb: 2, resetCycle: 'monthly', preserveClientTraffic: false, expiresAt: '2027-01-01' }, iface)).toEqual({})
    // The cap and cycle changed; the expiry day held.
    expect(quotaUpdate({ dataLimitGb: 3, resetCycle: 'none', preserveClientTraffic: true, expiresAt: '2027-01-01' }, iface))
      .toEqual({ dataLimitBytes: 3 * GiB, resetCycle: 'none', preserveClientTraffic: true })
    // A new day sends that day's end; clearing the expiry sends zero.
    expect(quotaUpdate({ dataLimitGb: 2, resetCycle: 'monthly', preserveClientTraffic: false, expiresAt: '2027-02-01' }, iface))
      .toEqual({ expiresAtMs: new Date('2027-02-01T23:59:59').getTime() })
    expect(quotaUpdate({ dataLimitGb: 2, resetCycle: 'monthly', preserveClientTraffic: false, expiresAt: '' }, iface)).toEqual({ expiresAtMs: 0 })
  })
})

// A tunnel as the interface list returns it, keys already taken out.
const row = (over) => ({
  id: 7, name: 'wg-s', protocol: 'wireguard', enabled: true, listenPort: 51820, subnet: '10.8.0.0/24',
  endpointHost: 'vpn.example.com', mtu: 1420, dns: '1.1.1.1', natInterface: 'eth0', mode: 'standard', ...over,
})

describe('an exported tunnel, imported', () => {
  const roundTrip = (r) => importPayload(JSON.parse(JSON.stringify(exportable(r))))

  it('keeps a WireGuard tunnel’s stealth transport, its port and its settings', () => {
    const got = roundTrip(row({ stealth: { transport: 'anchor', port: 443, host: 'cdn.example.com', path: '/x' } }))
    expect(got).toMatchObject({ transport: 'anchor', transportPort: 443, transportWs: { host: 'cdn.example.com', path: '/x' } })
  })

  it('keeps IKEv2’s ways in and OpenConnect’s settings', () => {
    expect(roundTrip(row({ protocol: 'ikev2', mode: '', ikev2: { mschapv2: true, psk: false, rsa: true, eapTls: false } })))
      .toMatchObject({ ikev2Modes: ['mschapv2', 'rsa'] })
    expect(roundTrip(row({ protocol: 'openconnect', mode: '', openconnect: { dtls: false, camouflage: true, camouflageSecret: 'Sec', usePanelCert: true } })))
      .toMatchObject({ openconnect: { dtls: false, camouflage: true, camouflageSecret: 'Sec', usePanelCert: true } })
  })

  it('keeps an L2TP key, an OpenVPN transport and WireGuard’s overrides', () => {
    expect(roundTrip(row({ protocol: 'l2tp', mode: '', l2tp: { psk: 'K', allowPlain: true } }))).toMatchObject({ psk: 'K', l2tpPlain: true })
    expect(roundTrip(row({ protocol: 'openvpn', mode: '', openvpn: { transport: 'tcp' } }))).toMatchObject({ transport: 'tcp' })
    expect(roundTrip(row({ wgAdvanced: { keepalive: 25 } }))).toMatchObject({ wgAdvanced: { keepalive: 25 } })
  })

  it('reads an export from before it took this shape', () => {
    expect(importPayload({ name: 'o', protocol: 'openvpn', listenPort: 1194, openvpn: { transport: 'tcp', caCert: 'x' } }))
      .toEqual({ name: 'o', protocol: 'openvpn', listenPort: 1194, transport: 'tcp' })
  })

  for (const over of [{}, { stealth: { transport: 'drift', port: 8443 } }, { mode: 'amnezia', awg: { jc: 3 } },
    { protocol: 'ikev2', ikev2: { psk: true } }, { protocol: 'openconnect', openconnect: { dtls: true } },
    { protocol: 'l2tp', l2tp: { psk: 'K' } }, { protocol: 'openvpn', openvpn: { transport: 'udp' } }]) {
    it(`carries only fields the server knows: ${over.protocol || 'wireguard'} ${over.mode || ''}`, () => {
      const unknown = Object.keys(roundTrip(row(over))).filter((k) => !SERVER.has(k))
      expect(unknown).toEqual([])
    })
  }
})
