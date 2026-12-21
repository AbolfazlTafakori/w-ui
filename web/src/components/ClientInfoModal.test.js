// The QR code must be drawn above the dialog that opened it, never inside it.
//
// It was trapped under the form twice (3.4.1, 3.4.2): rendered within the
// dialog's own stacking context, the popup sat behind the very form that
// asked for it. The cure is to teleport it to <body>. jsdom has no real
// stacking, so this guards the structure that makes the cure work: the overlay
// is a child of the body and is not a descendant of the dialog. Take the
// <Teleport> away and it lands inside .amodal, and this fails.
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick } from 'vue'

vi.mock('../lib/api.js', () => {
  const link = { enabled: true, link: 'https://panel.test/sub/abc', token: 'abc' }
  return {
    subscriptionText: vi.fn(async () => ''),
    api: {
      client: vi.fn(async () => ({ id: 7, name: 'Alice', accounts: [] })),
      get: vi.fn(async (path) => {
        if (path.endsWith('/subscription')) return link
        if (path.endsWith('/subscription/users')) return { users: [] }
        return []
      }),
      post: vi.fn(async () => ({})),
    },
  }
})
// The real panel draws a canvas, which jsdom does not have, and what it draws
// is beside the point here.
vi.mock('./QrPanel.vue', async () => {
  const { h } = await import('vue')
  return { default: { name: 'QrPanel', render: () => h('div', { class: 'qr-panel-stub' }) } }
})
vi.mock('./DeviceSetup.vue', async () => {
  const { h } = await import('vue')
  return { default: { name: 'DeviceSetup', render: () => h('div') } }
})

import ClientInfoModal from './ClientInfoModal.vue'

let app = null
let host = null

afterEach(() => {
  app?.unmount()
  host?.remove()
  app = host = null
})

async function settle() {
  for (let i = 0; i < 10; i++) {
    await Promise.resolve()
    await nextTick()
  }
}

describe('ClientInfoModal QR', () => {
  it('is teleported to the body, outside the dialog that opens it', async () => {
    host = document.createElement('div')
    document.body.appendChild(host)
    app = createApp(ClientInfoModal, { client: { id: 7, name: 'Alice', accounts: [] }, interfaces: [] })
    app.mount(host)
    await settle()

    const dialog = document.querySelector('.amodal')
    expect(dialog).not.toBeNull()
    expect(document.querySelector('.qr-overlay')).toBeNull()

    // The subscription row's QR button is the last icon button of its row.
    const qrButton = [...dialog.querySelectorAll('.link-row-actions button')].pop()
    qrButton.click()
    await settle()

    const overlay = document.querySelector('.qr-overlay')
    expect(overlay).not.toBeNull()
    expect(document.body.contains(overlay)).toBe(true)
    expect(dialog.contains(overlay)).toBe(false)
    expect(overlay.closest('.amodal')).toBeNull()
    expect(overlay.closest('.amodal-backdrop')).toBeNull()
    // It hangs straight off the body, which is what lifts it above everything.
    expect(overlay.parentElement).toBe(document.body)
  })
})
