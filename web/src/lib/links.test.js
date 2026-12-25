import { describe, expect, it } from 'vitest'
import { scannable } from './links.js'

describe('scannable', () => {
  it('takes one proxy link', () => {
    expect(scannable('hysteria2://secret@vpn.example.com:443?insecure=1#hy0')).toBe(true)
    expect(scannable('vless://id@h:443#x\n')).toBe(true)
  })
  it('refuses several links, a file, and what no phone resolves', () => {
    expect(scannable('vless://a@h:1#x\nvless://b@h:2#y')).toBe(false)
    expect(scannable('{\n  "server": "https://x"\n}')).toBe(false)
    expect(scannable(`vless://id@h:443?pqv=${'a'.repeat(1600)}`)).toBe(false)
    expect(scannable('')).toBe(false)
    expect(scannable(undefined)).toBe(false)
  })
})
