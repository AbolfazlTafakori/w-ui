// The protocol dropdown's presentation layer.
//
// The sing-box engine serves four protocols -- Hysteria2, TUIC, AnyTLS and
// ShadowTLS -- each a separate backend protocol with its own model column and
// driver. In the menu, though, the operator thinks of them as one family, the
// way xray's VLESS/VMess/Trojan/Shadowsocks are one "Xray" entry with a
// variant beneath it. So the menu collapses the four into a single "Sing-box"
// entry and offers the variant separately; the value the form stores and sends
// stays the real protocol (hysteria2/tuic/anytls/shadowtls), so nothing on the
// server changes. MASQUE is its own engine and keeps its own top-level entry.
import { SINGBOX_PROTOCOLS, isSingboxProtocol } from './rows.js'

// The synthetic menu value standing for the whole sing-box family. It is never
// stored or sent; choosing it resolves to a real variant.
export const SINGBOX_GROUP = 'sing-box'

export { SINGBOX_PROTOCOLS, isSingboxProtocol }

// The menu value for a stored protocol: the group entry for any sing-box
// variant, the protocol itself otherwise.
export function protocolChoice(protocol) {
  return isSingboxProtocol(protocol) ? SINGBOX_GROUP : protocol
}

// The sing-box variants actually registered, in the given list's order. A
// panel that registers only some of them (or none) offers only those.
export function singboxVariants(registered) {
  return SINGBOX_PROTOCOLS.filter((p) => registered.includes(p))
}

// The menu entries for a ranked protocol list: every sing-box variant is
// replaced by one SINGBOX_GROUP entry, placed where the first variant stood,
// and the other variants drop out. Order is otherwise preserved, and no entry
// repeats.
export function groupProtocols(registered) {
  const out = []
  let grouped = false
  for (const p of registered) {
    if (isSingboxProtocol(p)) {
      if (!grouped) {
        out.push(SINGBOX_GROUP)
        grouped = true
      }
      continue
    }
    out.push(p)
  }
  return out
}

// The protocol a menu value resolves to. The group resolves to the current
// variant when it is already a sing-box one, else the first registered
// variant; any other value is itself.
export function resolveProtocol(choice, current, registered) {
  if (choice !== SINGBOX_GROUP) return choice
  if (isSingboxProtocol(current)) return current
  return singboxVariants(registered)[0] || ''
}
