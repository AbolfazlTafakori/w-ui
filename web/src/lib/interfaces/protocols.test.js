import { describe, it, expect } from 'vitest'
import {
  SINGBOX_GROUP,
  SINGBOX_PROTOCOLS,
  SINGBOX_MENU_VARIANTS,
  isSingboxProtocol,
  inSingboxMenu,
  protocolChoice,
  singboxVariants,
  groupProtocols,
  resolveProtocol,
} from './protocols.js'

// The full list the panel registers, in dropdown order.
const FULL = ['wireguard', 'openvpn', 'xray-native', 'hysteria2', 'tuic', 'anytls', 'shadowtls', 'masque', 'openconnect', 'ikev2', 'l2tp', 'pptp']

describe('the sing-box family', () => {
  it('names exactly the four sing-box-engine protocols as the backend set', () => {
    expect(SINGBOX_PROTOCOLS).toEqual(['hysteria2', 'tuic', 'anytls', 'shadowtls'])
  })

  it('shows those four plus MASQUE as the menu family, MASQUE last', () => {
    expect(SINGBOX_MENU_VARIANTS).toEqual(['hysteria2', 'tuic', 'anytls', 'shadowtls', 'masque'])
  })

  it('keeps MASQUE out of the backend sing-box set (own engine, overlay-addressed)', () => {
    expect(isSingboxProtocol('masque')).toBe(false)
    expect(SINGBOX_PROTOCOLS).not.toContain('masque')
  })

  it('counts every family member, MASQUE included, as in the menu group', () => {
    for (const p of SINGBOX_MENU_VARIANTS) expect(inSingboxMenu(p)).toBe(true)
    for (const p of ['wireguard', 'xray-native', 'openvpn', SINGBOX_GROUP, '']) {
      expect(inSingboxMenu(p)).toBe(false)
    }
  })
})

describe('the menu value for a stored protocol', () => {
  it('shows the group for any family member, MASQUE included', () => {
    for (const p of SINGBOX_MENU_VARIANTS) expect(protocolChoice(p)).toBe(SINGBOX_GROUP)
  })

  it('shows the protocol itself for everything else', () => {
    for (const p of ['wireguard', 'xray-native', 'openvpn', 'l2tp']) {
      expect(protocolChoice(p)).toBe(p)
    }
  })
})

describe('the menu entries', () => {
  it('collapse the family (incl. MASQUE) into one group entry where the first stood', () => {
    expect(groupProtocols(FULL)).toEqual([
      'wireguard', 'openvpn', 'xray-native', SINGBOX_GROUP, 'openconnect', 'ikev2', 'l2tp', 'pptp',
    ])
  })

  it('fold MASQUE into the group, never a separate top-level entry', () => {
    const entries = groupProtocols(FULL)
    expect(entries).not.toContain('masque')
    expect(entries.filter((p) => p === SINGBOX_GROUP)).toHaveLength(1)
  })

  it('emit no group entry when no family member is registered', () => {
    expect(groupProtocols(['wireguard', 'openvpn'])).toEqual(['wireguard', 'openvpn'])
  })

  it('emit one group entry even when MASQUE is the only family member', () => {
    expect(groupProtocols(['wireguard', 'masque'])).toEqual(['wireguard', SINGBOX_GROUP])
  })

  it('emit one group entry even if the members are scattered', () => {
    expect(groupProtocols(['hysteria2', 'wireguard', 'masque', 'tuic'])).toEqual([SINGBOX_GROUP, 'wireguard'])
  })
})

describe('the registered variants', () => {
  it('are the family members present, in family order with MASQUE last', () => {
    expect(singboxVariants(FULL)).toEqual(['hysteria2', 'tuic', 'anytls', 'shadowtls', 'masque'])
  })

  it('narrow to only those registered', () => {
    expect(singboxVariants(['wireguard', 'tuic', 'masque'])).toEqual(['tuic', 'masque'])
  })

  it('are empty when none is registered', () => {
    expect(singboxVariants(['wireguard', 'openvpn'])).toEqual([])
  })
})

describe('resolving a chosen menu value to a protocol', () => {
  it('leaves a plain protocol untouched', () => {
    expect(resolveProtocol('wireguard', 'masque', FULL)).toBe('wireguard')
    expect(resolveProtocol('openvpn', 'wireguard', FULL)).toBe('openvpn')
  })

  it('keeps the current variant when the group is re-chosen, MASQUE included', () => {
    expect(resolveProtocol(SINGBOX_GROUP, 'tuic', FULL)).toBe('tuic')
    expect(resolveProtocol(SINGBOX_GROUP, 'masque', FULL)).toBe('masque')
  })

  it('falls to the first registered variant when the group is chosen fresh', () => {
    expect(resolveProtocol(SINGBOX_GROUP, 'wireguard', FULL)).toBe('hysteria2')
    expect(resolveProtocol(SINGBOX_GROUP, 'wireguard', ['wireguard', 'anytls', 'masque'])).toBe('anytls')
    expect(resolveProtocol(SINGBOX_GROUP, 'wireguard', ['wireguard', 'masque'])).toBe('masque')
  })

  it('resolves to nothing when the group is chosen but no variant is registered', () => {
    expect(resolveProtocol(SINGBOX_GROUP, 'wireguard', ['wireguard', 'openvpn'])).toBe('')
  })
})
