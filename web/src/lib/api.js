// Thin wrapper over fetch that carries the session token and turns API errors
// into thrown Errors with the server's message, so views can show what actually
// went wrong instead of "request failed".

import { capacityMessage } from './capacity.js'
import { t } from './store.js'

const TOKEN_KEY = 'wui.token'

// Where the panel is mounted, taken from the <base> tag the server writes.
//
// The panel can be served under a random path prefix, so an API path may not
// begin at the root of the host. Resolving against document.baseURI is what
// makes every call in this file work unchanged either way -- and it has to be
// baseURI rather than location, because on /prefix/clients/12 a relative URL
// would otherwise resolve against /prefix/clients/.
export function apiURL(path) {
  return new URL(String(path).replace(/^\/+/, ''), document.baseURI).toString()
}

export function getToken() {
  try {
    return localStorage.getItem(TOKEN_KEY)
  } catch {
    return null
  }
}

export function setToken(token) {
  try {
    if (token) localStorage.setItem(TOKEN_KEY, token)
    else localStorage.removeItem(TOKEN_KEY)
  } catch {
    /* private browsing: the session simply does not survive a reload */
  }
}

export class ApiError extends Error {
  constructor(message, status, kind = 'server', field = '', code = '') {
    // A capacity refusal is said in the operator's language, with its
    // numbers; anything else as the server put it.
    super(capacityMessage(message, t, code))
    // The server's fixed name for what went wrong (capacity.insufficient,
    // operator.paused, ...): what a page tells cases apart by.
    this.code = code
    this.name = 'ApiError'
    this.status = status
    // Which input the server was complaining about, when it said. Lets a form
    // put the message under the field it belongs to instead of in a toast that
    // names nothing.
    this.field = field
    // kind separates the three things a caller may want to do differently:
    // 'network' — the panel could not be reached at all, so retrying may work
    // 'timeout' — it was reached and did not answer
    // 'server'  — it answered, and said no
    this.kind = kind
  }

  get retryable() {
    return this.kind !== 'server' || this.status >= 500 || this.status === 429
  }
}

// requestTimeout bounds every call. Without one a request to a server that
// accepted the connection and then stopped answering hangs until the browser
// gives up, which is minutes — and the page sits on a spinner the whole time
// with no way to tell that anything is wrong.
const requestTimeout = 30_000

// Work the operator is waiting for.
//
// The bar is driven from here rather than from the router, because a route
// change is usually instant and it is the data behind it that takes time. It is
// also held back briefly: a request that finishes in 80ms would otherwise flash
// a bar, and a flash reads as a glitch rather than as progress.
let inFlight = 0
let showTimer = null
const SHOW_AFTER = 160

function started(background) {
  if (background) return
  inFlight++
  if (inFlight === 1 && !showTimer) {
    showTimer = setTimeout(() => {
      showTimer = null
      if (inFlight > 0) window.dispatchEvent(new CustomEvent('wui:busy', { detail: true }))
    }, SHOW_AFTER)
  }
}

function finished(background) {
  if (background) return
  inFlight = Math.max(0, inFlight - 1)
  if (inFlight === 0) {
    if (showTimer) {
      clearTimeout(showTimer)
      showTimer = null
    }
    window.dispatchEvent(new CustomEvent('wui:busy', { detail: false }))
  }
}

async function request(method, path, body, opts = {}) {
  // Polling refreshes must not light the bar: a page that re-reads itself every
  // few seconds would keep it on permanently, and it would stop meaning
  // anything.
  const background = !!opts.background
  started(background)
  try {
    return await send(method, path, body)
  } finally {
    finished(background)
  }
}

async function send(method, path, body) {
  const headers = {}
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`
  if (body !== undefined) headers['Content-Type'] = 'application/json'

  const abort = new AbortController()
  const timer = setTimeout(() => abort.abort(), requestTimeout)

  let res
  try {
    res = await fetch(apiURL(path), {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      // Half the session lives in a cookie the server marks HttpOnly, so that a
      // token read out of this page is not a session on its own. This is
      // fetch's default for a same-origin request; it is written out because
      // sign-in stops working the day somebody changes it without knowing that.
      credentials: 'same-origin',
      signal: abort.signal,
    })
  } catch (err) {
    // fetch rejects for exactly two reasons worth telling apart, and its own
    // message ("Failed to fetch") says neither.
    if (err?.name === 'AbortError') {
      throw new ApiError(
        'The server did not answer in time. It may be busy or restarting.',
        0,
        'timeout',
      )
    }
    throw new ApiError(
      'Could not reach the panel. Check that it is running and that your connection is up.',
      0,
      'network',
    )
  } finally {
    clearTimeout(timer)
  }

  if (res.status === 401 && !path.endsWith('/auth/login')) {
    // The session is gone. Every request in flight is about to fail for this
    // one reason, so it is announced once here rather than by each page that
    // happens to catch it first — which is how the operator ended up reading
    // whichever message won the race.
    setToken(null)
    window.dispatchEvent(new CustomEvent('wui:unauthorized'))
    throw new ApiError('', 401, 'session')
  }

  if (res.status === 204) return null

  const text = await res.text()
  let payload = null
  if (text) {
    try {
      payload = JSON.parse(text)
    } catch {
      payload = { error: text }
    }
  }

  if (!res.ok) {
    // A throttled caller is told how long to wait rather than left to guess.
    if (res.status === 429) {
      const after = Number(res.headers.get('Retry-After'))
      const wait = Number.isFinite(after) && after > 0 ? ` Try again in ${after} seconds.` : ''
      throw new ApiError((payload?.error || 'Too many attempts.') + wait, 429)
    }
    if (res.status >= 500) {
      throw new ApiError(
        payload?.error || 'The panel hit an error handling that. Its log will say more.',
        res.status,
        'server',
        '',
        payload?.code || '',
      )
    }
    throw new ApiError(
      payload?.error || `Request failed (${res.status})`,
      res.status,
      'server',
      payload?.field || '',
      payload?.code || '',
    )
  }
  return payload
}

// Saving a file the panel produces.
//
// Never an <a href> pointing at the API. Two things go wrong with one, and both
// did: the path it links to is not the right one when the panel is served under
// a prefix, which every install has by default, and a plain link carries no
// Authorization header — so it either 404s or 401s. These files hold private
// keys, so serving them unauthenticated to make a link work is not the trade to
// make. Fetched with the session and handed to the browser as a blob instead.
export async function saveFile(path, fallbackName) {
  const res = await fetch(apiURL(path), {
    headers: { Authorization: `Bearer ${getToken()}` },
    credentials: 'same-origin',
  })

  if (res.status === 401) {
    setToken(null)
    window.dispatchEvent(new CustomEvent('wui:unauthorized'))
    throw new ApiError('', 401, 'session')
  }
  if (!res.ok) {
    const text = await res.text().catch(() => '')
    let message = text
    try {
      message = JSON.parse(text)?.error || text
    } catch {
      /* not JSON: the body is the message */
    }
    throw new ApiError(message || `Download failed (${res.status})`, res.status)
  }

  // The server names the file; falling back to a given name beats saving
  // something called "download".
  const named = /filename="([^"]+)"/.exec(res.headers.get('Content-Disposition') || '')
  handOver(await res.blob(), named ? named[1] : fallbackName)
}

// saveText hands the browser a file made here, for the exports that are
// written by the page rather than fetched.
export function saveText(text, name, type = 'text/plain;charset=utf-8') {
  handOver(new Blob([text], { type }), name)
}

// handOver saves a blob under a name. The link is put in the page while it is
// clicked, and the blob kept for a moment after: a link that is not in the
// document saves nothing in some browsers, and revoking the address in the same
// breath as the click can cancel the save before it has read a byte.
function handOver(blob, name) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = name
  a.style.display = 'none'
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 60_000)
}

// uploadBackup sends an archive to the panel and resolves with what it
// stored ({name, ...}). Sent with XMLHttpRequest for its upload progress,
// which fetch does not report: an archive of a hundred megabytes over a slow
// link is minutes of a bar that moves, or minutes of wondering. onProgress,
// when given, is told the share sent, 0 to 100.
export function uploadBackup(file, onProgress) {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', apiURL('/api/backups/upload'))
    const token = getToken()
    if (token) xhr.setRequestHeader('Authorization', `Bearer ${token}`)
    xhr.withCredentials = true
    xhr.upload.onprogress = (e) => {
      if (onProgress && e.lengthComputable) onProgress(Math.round((e.loaded / e.total) * 100))
    }
    xhr.onload = () => {
      let body = null
      try {
        body = JSON.parse(xhr.responseText)
      } catch {
        body = null
      }
      if (xhr.status === 401) {
        setToken(null)
        window.dispatchEvent(new CustomEvent('wui:unauthorized'))
        reject(new ApiError('', 401, 'session'))
        return
      }
      if (xhr.status >= 200 && xhr.status < 300 && body?.name) resolve(body)
      else reject(new ApiError(body?.error || '', xhr.status || 0, 'server', body?.field || '', body?.code || ''))
    }
    xhr.onerror = () => reject(new ApiError('', 0, 'network'))
    const form = new FormData()
    form.append('archive', file)
    xhr.send(form)
  })
}

// answers is whether the panel answers at all, signed in or not: /api/meta
// needs no session, and any answer below 500 means the process is up. For
// following a restart.
export async function answers() {
  try {
    const res = await fetch(apiURL('/api/meta'), { credentials: 'same-origin', cache: 'no-store' })
    return res.status < 500
  } catch {
    return false
  }
}

// subscriptionText is what a customer's subscription link hands a proxy app.
// The link is the customer's own address, not the API, so no session goes
// with it.
export async function subscriptionText(link) {
  let res
  try {
    res = await fetch(link, { cache: 'no-store' })
  } catch {
    throw new ApiError('Could not reach the subscription address.', 0, 'network')
  }
  if (!res.ok) throw new ApiError(res.statusText || `Request failed (${res.status})`, res.status)
  return res.text()
}

// The most customers the server serves on one page. A page asked to be larger
// is not served at that size: it comes back with the default 25, and a list
// read that way silently stops at the 25th customer.
const CLIENT_PAGE_MAX = 200

// allClients is every customer a query matches, read page by page. For the
// actions that take all of them -- a tunnel's customers, everyone's links, a
// picker -- where a list that stops short does the job for some and says
// nothing about the rest.
async function allClients(params = {}, opts = { background: true }) {
  const out = []
  for (let page = 1; ; page++) {
    const q = new URLSearchParams()
    for (const [k, v] of Object.entries(params)) {
      if (v !== '' && v != null) q.set(k, v)
    }
    q.set('page', page)
    q.set('perPage', CLIENT_PAGE_MAX)
    const res = await request('GET', `/api/clients?${q}`, undefined, opts)
    const items = res?.items || []
    out.push(...items)
    if (items.length < CLIENT_PAGE_MAX || out.length >= (res?.total ?? 0)) return out
  }
}

// subscriptionLinks is each customer's subscription address, in the order of
// the ids given: '' for one that could not be read, so the order still lines
// up. A few at a time, which is several times quicker than one by one on a
// long list and still gentle on the server.
async function subscriptionLinks(ids, at = 4) {
  const links = new Array(ids.length).fill('')
  let next = 0
  async function worker() {
    while (next < ids.length) {
      const i = next++
      try {
        const r = await request('GET', `/api/clients/${ids[i]}/subscription`, undefined, { background: true })
        links[i] = r?.link || ''
      } catch {
        /* left empty: the caller says which */
      }
    }
  }
  await Promise.all(Array.from({ length: Math.min(at, ids.length) }, worker))
  return links
}

export const api = {
  // opts.background marks a poll: it does work but the operator is not waiting
  // on it, so it must not light the progress bar.
  get: (path, opts) => request('GET', path, undefined, opts),
  post: (path, body) => request('POST', path, body ?? {}),
  patch: (path, body) => request('PATCH', path, body ?? {}),
  put: (path, body) => request('PUT', path, body ?? {}),
  del: (path) => request('DELETE', path),

  login: (username, password, code) =>
    request('POST', '/api/auth/login', { username, password, code: code || '' }),
  me: () => request('GET', '/api/auth/me'),
  updateMe: (input) => request('PATCH', '/api/auth/me', input),
  changePassword: (currentPassword, newPassword) =>
    request('POST', '/api/auth/password', { currentPassword, newPassword }),
  system: () => request('GET', '/api/system'),
  meta: (opts) => request('GET', '/api/meta', undefined, opts),
  messages: (locale) => request('GET', `/api/i18n/${locale}`),
  overview: (opts) => request('GET', '/api/overview', undefined, opts),
  fullOverview: (opts) => request('GET', '/api/overview/full', undefined, opts),

  interfaces: (opts) => request('GET', '/api/interfaces', undefined, opts),
  createInterface: (input) => request('POST', '/api/interfaces', input),
  updateInterface: (id, input) => request('PATCH', `/api/interfaces/${id}`, input),
  deleteInterface: (id) => request('DELETE', `/api/interfaces/${id}`),

  clients: (params = {}, opts) => {
    const q = new URLSearchParams()
    for (const [k, v] of Object.entries(params)) {
      if (v !== '' && v != null) q.set(k, v)
    }
    const qs = q.toString()
    return request('GET', `/api/clients${qs ? `?${qs}` : ''}`, undefined, opts)
  },
  client: (id) => request('GET', `/api/clients/${id}`),
  createClient: (input) => request('POST', '/api/clients', input),
  updateClient: (id, input) => request('PATCH', `/api/clients/${id}`, input),
  deleteClient: (id) => request('DELETE', `/api/clients/${id}`),
  resetTraffic: (id) => request('POST', `/api/clients/${id}/reset`, {}),
  bulkClients: (action, ids) => request('POST', '/api/clients/bulk', { action, ids }),
  adjustClients: (input) => request('POST', '/api/clients/adjust', input),
  // Time or traffic for the selected customers, added or taken back; with
  // dryRun, what would happen.
  extendClients: (input) => request('POST', '/api/clients/extend', input),
  // Every customer the list's filter matches, across every page.
  matchingClientIds: (params = {}) => {
    const q = new URLSearchParams()
    for (const [k, v] of Object.entries(params)) {
      if (v !== '' && v != null) q.set(k, v)
    }
    const qs = q.toString()
    return request('GET', `/api/clients/ids${qs ? `?${qs}` : ''}`)
  },
  resetAllTraffic: () => request('POST', '/api/clients/reset-all', {}),
  purgeClients: (status) => request('POST', '/api/clients/purge', { status }),
  createBatch: (input) => request('POST', '/api/clients/batch', input),
  rotateKeys: (id, input) => request('POST', `/api/clients/${id}/rotate-keys`, input || {}),
  addDevice: (id, name) => request('POST', `/api/clients/${id}/devices`, { name }),

  groups: (opts) => request('GET', '/api/groups', undefined, opts),
  groupNames: () => request('GET', '/api/groups/names'),
  renameGroup: (from, to) => request('POST', '/api/groups/rename', { from, to }),
  assignGroup: (group, ids) => request('POST', '/api/groups/assign', { group, ids }),
  groupAction: (op) => request('POST', '/api/groups/action', op),

  admins: (opts) => request('GET', '/api/admins', undefined, opts),
  createAdmin: (input) => request('POST', '/api/admins', input),
  updateAdmin: (id, input) => request('PATCH', `/api/admins/${id}`, input),
  deleteAdmin: (id, clients) => request('DELETE', `/api/admins/${id}?clients=${clients}`),
  resetAdminUsage: (id) => request('POST', `/api/admins/${id}/reset-usage`, {}),
  moveAdmin: (id, input) => request('POST', `/api/admins/${id}/move`, input),
  bulkAdmins: (input) => request('POST', '/api/admins/bulk', input),

  removeDevice: (id) => request('DELETE', `/api/devices/${id}`),
  profile: (id) => request('GET', `/api/devices/${id}/profile`),
  downloadProfile: (id) => saveFile(`/api/devices/${id}/profile?download=1`, `device-${id}.conf`),
  downloadClients: () => saveFile('/api/clients/export', 'clients.json'),
  // Every device an L2TP sign-in has a guide for, and which list it is in.
  l2tpDevices: () => request('GET', '/api/l2tp/devices'),
  uploadBackup,
  allClients,
  subscriptionLinks,
}
