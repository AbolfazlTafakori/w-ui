import { describe, it, expect } from 'vitest'
import {
  SINGBOX_GROUP,
  SINGBOX_PROTOCOLS,
  isSingboxProtocol,
  protocolChoice,
  singboxVariants,
  groupProtocols,
  resolveProtocol,
} from './protocols.js'

// The full list the panel registers, in dropdown order.
const FULL = ['wireguard', 'openvpn', 'xray-native', 'hysteria2', 'tuic', 'anytls', 'shadowtls', 'masque', 'openconnect', 'ikev2', 'l2tp', 'pptp']

describe('the sing-box family', () => {
  it('names exactly the four sing-box protocols', () => {
    expect(SINGBOX_PROTOCOLS).toEqual(['hysteria2', 'tuic', 'anytls', 'shadowtls'])
  })

  it('recognises each variant and nothing else', () => {
    for (const p of SINGBOX_PROTOCOLS) expect(isSingboxProtocol(p)).toBe(true)
    for (const p of ['wireguard', 'xray-native', 'masque', 'openvpn', SINGBOX_GROUP, '']) {
      expect(isSingboxProtocol(p)).toBe(false)
    }
  })
})

describe('the menu value for a stored protocol', () => {
  it('shows the group for any sing-box variant', () => {
    for (const p of SINGBOX_PROTOCOLS) expect(protocolChoice(p)).toBe(SINGBOX_GROUP)
  })

  it('shows the protocol itself for everything else', () => {
    for (const p of ['wireguard', 'xray-native', 'masque', 'l2tp']) {
      expect(protocolChoice(p)).toBe(p)
    }
  })
})

describe('the menu entries', () => {
  it('collapse the four variants into one group entry where the first stood', () => {
    expect(groupProtocols(FULL)).toEqual([
      'wireguard', 'openvpn', 'xray-native', SINGBOX_GROUP, 'masque', 'openconnect', 'ikev2', 'l2tp', 'pptp',
    ])
  })

  it('keep masque as its own entry, never folded into the group', () => {
    const entries = groupProtocols(FULL)
    expect(entries).toContain('masque')
    expect(entries.filter((p) => p === SINGBOX_GROUP)).toHaveLength(1)
  })

  it('emit no group entry when no sing-box variant is registered', () => {
    expect(groupProtocols(['wireguard', 'masque'])).toEqual(['wireguard', 'masque'])
  })

  it('emit one group entry even if the variants are scattered', () => {
    const entries = groupProtocols(['hysteria2', 'wireguard', 'tuic'])
    expect(entries).toEqual([SINGBOX_GROUP, 'wireguard'])
  })

  it('preserve the given order for non-sing-box entries', () => {
    expect(groupProtocols(['masque', 'wireguard'])).toEqual(['masque', 'wireguard'])
  })
})

describe('the registered variants', () => {
  it('are the family members present, in family order', () => {
    expect(singboxVariants(FULL)).toEqual(['hysteria2', 'tuic', 'anytls', 'shadowtls'])
  })

  it('narrow to only those registered', () => {
    expect(singboxVariants(['wireguard', 'tuic', 'shadowtls'])).toEqual(['tuic', 'shadowtls'])
  })

  it('are empty when none is registered', () => {
    expect(singboxVariants(['wireguard', 'masque'])).toEqual([])
  })
})

describe('resolving a chosen menu value to a protocol', () => {
  it('leaves a plain protocol untouched', () => {
    expect(resolveProtocol('wireguard', 'masque', FULL)).toBe('wireguard')
    expect(resolveProtocol('masque', 'wireguard', FULL)).toBe('masque')
  })

  it('keeps the current variant when the group is re-chosen', () => {
    expect(resolveProtocol(SINGBOX_GROUP, 'tuic', FULL)).toBe('tuic')
  })

  it('falls to the first registered variant when the group is chosen fresh', () => {
    expect(resolveProtocol(SINGBOX_GROUP, 'wireguard', FULL)).toBe('hysteria2')
    expect(resolveProtocol(SINGBOX_GROUP, 'wireguard', ['wireguard', 'anytls', 'tuic'])).toBe('tuic')
  })

  it('resolves to nothing when the group is chosen but no variant is registered', () => {
    expect(resolveProtocol(SINGBOX_GROUP, 'wireguard', ['wireguard', 'masque'])).toBe('')
  })
})
