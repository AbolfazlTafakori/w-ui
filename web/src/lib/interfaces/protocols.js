// The protocol dropdown's presentation layer.
//
// The sing-box engine serves four protocols -- Hysteria2, TUIC, AnyTLS and
// ShadowTLS -- each a separate backend protocol with its own model column and
// driver. MASQUE is served by its own engine today, but it is presented in the
// same family: in the next release, once sing-box's MASQUE inbound is stable,
// the two engines are meant to become one, so the UI already groups MASQUE
// with the sing-box protocols.
//
// In the menu the operator thinks of them as one family, the way xray's
// VLESS/VMess/Trojan/Shadowsocks are one "Xray" entry with a variant beneath
// it. So the menu collapses the family into a single "Sing-box" entry and
// offers the variant separately; the value the form stores and sends stays the
// real protocol (hysteria2/tuic/anytls/shadowtls/masque), so nothing on the
// server changes and MASQUE keeps its own engine until the two are unified.
import { SINGBOX_PROTOCOLS, isSingboxProtocol } from './rows.js'

// The synthetic menu value standing for the whole family. It is never stored
// or sent; choosing it resolves to a real variant.
export const SINGBOX_GROUP = 'sing-box'

// The family as the menu presents it: the four sing-box protocols, then MASQUE.
// This is UI only -- distinct from rows.js's SINGBOX_PROTOCOLS, which names the
// four protocols the sing-box engine actually serves and drives the payload's
// lone-listener handling. MASQUE is grouped here but stays its own engine, and
// is overlay-addressed, so it must not join that backend set.
export const SINGBOX_MENU_VARIANTS = [...SINGBOX_PROTOCOLS, 'masque']

export { SINGBOX_PROTOCOLS, isSingboxProtocol }

// Whether a protocol is shown under the Sing-box family in the menu.
export const inSingboxMenu = (p) => SINGBOX_MENU_VARIANTS.includes(p)

// The menu value for a stored protocol: the group entry for any family member,
// the protocol itself otherwise.
export function protocolChoice(protocol) {
  return inSingboxMenu(protocol) ? SINGBOX_GROUP : protocol
}

// The family variants actually registered, in family order (MASQUE last). A
// panel that registers only some of them (or none) offers only those.
export function singboxVariants(registered) {
  return SINGBOX_MENU_VARIANTS.filter((p) => registered.includes(p))
}

// The menu entries for a ranked protocol list: every family member is replaced
// by one SINGBOX_GROUP entry, placed where the first member stood, and the
// others drop out. Order is otherwise preserved, and no entry repeats.
export function groupProtocols(registered) {
  const out = []
  let grouped = false
  for (const p of registered) {
    if (inSingboxMenu(p)) {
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
// variant when it is already a family member, else the first registered
// variant; any other value is itself.
export function resolveProtocol(choice, current, registered) {
  if (choice !== SINGBOX_GROUP) return choice
  if (inSingboxMenu(current)) return current
  return singboxVariants(registered)[0] || ''
}
