// The language is applied the moment it changes, and an account's own language
// is not lost to a failed fetch or a slower, older answer.
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { computed, nextTick, watch } from 'vue'

const catalogs = {
  en: { 'nav.clients': 'Customers' },
  fa: { 'nav.clients': 'مشتریان' },
}
const api = vi.hoisted(() => ({
  meta: vi.fn(),
  me: vi.fn(),
  messages: vi.fn(),
  updateMe: vi.fn(),
  get: vi.fn(async () => ({ settings: {} })),
  login: vi.fn(),
}))
vi.mock('./api.js', () => ({ api, getToken: () => 'tok', setToken: vi.fn() }))

import { store, t, bootstrap, loadMessages, setLocale } from './store.js'

beforeEach(() => {
  localStorage.clear()
  store.admin = null
  store.locale = 'en'
  store.messages = {}
  api.meta.mockReset().mockResolvedValue({ locales: ['en', 'fa'] })
  api.me.mockReset().mockResolvedValue({ username: 'a', locale: 'fa' })
  api.updateMe.mockReset().mockImplementation(async (b) => ({ username: 'a', ...b }))
  api.messages.mockReset().mockImplementation(async (l) => ({ messages: catalogs[l] }))
})

describe('a label read through t()', () => {
  it('follows the language when it is computed, not when it is captured once', async () => {
    await loadMessages('en')
    const captured = t('nav.clients')
    const live = computed(() => t('nav.clients'))
    const seen = []
    watch(live, (v) => seen.push(v))
    expect(live.value).toBe('Customers')

    await loadMessages('fa')
    await nextTick()
    expect(live.value).toBe('مشتریان')
    expect(seen).toEqual(['مشتریان'])
    // The shape every setup-time constant had: it stays in the old language,
    // which is why such lists are computed.
    expect(captured).toBe('Customers')
  })
})

describe('the account language on startup', () => {
  it('is applied even though the remembered one is English', async () => {
    await bootstrap()
    expect(store.locale).toBe('fa')
    expect(t('nav.clients')).toBe('مشتریان')
  })

  it('is still applied, and the operator kept signed in, when the first catalog fails', async () => {
    api.messages.mockImplementationOnce(async () => {
      throw new Error('boom')
    })
    await bootstrap()
    expect(store.admin?.username).toBe('a')
    expect(store.locale).toBe('fa')
    expect(t('nav.clients')).toBe('مشتریان')
  })

  it('does not sign the operator out when the account catalog cannot load', async () => {
    api.messages.mockImplementation(async (l) => {
      if (l === 'fa') throw new Error('boom')
      return { messages: catalogs[l] }
    })
    await bootstrap()
    expect(store.admin?.username).toBe('a')
    expect(t('nav.clients')).toBe('Customers')
  })
})

describe('switching', () => {
  it('lets the latest choice win when answers arrive out of order', async () => {
    let releaseFa
    api.messages.mockImplementation((l) =>
      l === 'fa' ? new Promise((r) => (releaseFa = () => r({ messages: catalogs.fa }))) : Promise.resolve({ messages: catalogs[l] }),
    )
    const slow = loadMessages('fa')
    await loadMessages('en')
    releaseFa()
    await slow
    expect(store.locale).toBe('en')
    expect(t('nav.clients')).toBe('Customers')
  })

  it('applies at once and is written to the account', async () => {
    store.admin = { username: 'a', locale: 'en' }
    await loadMessages('en')
    await setLocale('fa')
    expect(t('nav.clients')).toBe('مشتریان')
    expect(api.updateMe).toHaveBeenCalledWith({ locale: 'fa' })
    expect(store.admin.locale).toBe('fa')
  })
})
