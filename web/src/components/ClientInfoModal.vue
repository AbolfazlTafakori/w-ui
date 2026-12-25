<script setup>
// the classic panel's ClientInfoModal: a 640px modal holding the info table -- one
// 13px label column, a tag per value -- then a Divider and a link row for
// the subscription, and a Divider and a ConfigBlock per tunnel config.
import { computed, onMounted, ref } from 'vue'
import { api, subscriptionText } from '../lib/api.js'
import { store, t, notify } from '../lib/store.js'
import { bytes, dateTime, relative, isOnline } from '../lib/format.js'
import { userNumbers } from '../lib/users.js'
import { groupTone, panelTitle } from '../lib/clientRow.js'
import AntIcon from './AntIcon.vue'
import QrPanel from './QrPanel.vue'
import DeviceSetup from './DeviceSetup.vue'
import { copyText } from '../lib/clipboard.js'
import { scannable } from '../lib/links.js'

const props = defineProps({
  client: { type: Object, required: true },
  interfaces: { type: Array, default: () => [] },
})
const emit = defineEmits(['close'])

const c = ref(props.client)
const sub = ref(null) // { link, token }
// Each user's own link, in a plan for several: their files alone.
const users = ref([]) // { user, device, token, link, tunnels, upBytes, downBytes, lastOnline }
const rotating = ref(0)
// The plan's link is a menu that opens on its users' links.
const subOpen = ref(false)
const configs = ref([]) // { device, body, filename }
const openCfg = ref(new Set())
// Every tunnel is a menu, as on the subscription page: one row per
// tunnel that opens on its users, each with their own actions.
const groups = computed(() => {
  const out = []
  const index = {}
  for (const cf of configs.value) {
    const key = `${cf.protocol}/${cf.tunnel}`
    if (!(key in index)) {
      index[key] = out.length
      out.push({ key, protocol: cf.protocol, tunnel: cf.tunnel, items: [] })
    }
    out[index[key]].items.push(cf)
  }
  return out
})
const qrFor = ref(null) // { key, value, remark }
const devicesOpen = ref(false)
const loading = ref(false)

const INBOUND_CHIP_LIMIT = 1
const ifaceById = computed(() => Object.fromEntries(props.interfaces.map((i) => [i.id, i])))
const online = computed(() => (c.value.accounts || []).some((a) => isOnline(a.lastHandshake)))
const lastOnline = computed(() => {
  const ts = (c.value.accounts || []).map((a) => a.lastHandshake).filter(Boolean).sort()
  return ts.length ? ts[ts.length - 1] : null
})
const used = computed(() => Number(c.value.usedBytes || 0))
const total = computed(() => Number(c.value.quotaBytes || 0))
const remaining = computed(() => (total.value > 0 ? Math.max(0, total.value - used.value) : -1))
const inboundIds = computed(() => [...new Set((c.value.accounts || []).map((a) => a.interfaceId))])
const overflowMore = ref(false)

async function load() {
  loading.value = true
  try {
    // The link answer says whether the service is on; the settings route
    // is the owner's alone, so a reseller cannot ask it.
    const [fresh, link] = await Promise.all([
      api.client(props.client.id),
      api.get(`/api/clients/${props.client.id}/subscription`, { background: true }).catch(() => null),
    ])
    c.value = fresh
    sub.value = link?.enabled ? link : null
    if (link?.enabled) {
      const list = await api.get(`/api/clients/${props.client.id}/subscription/users`, { background: true }).catch(() => null)
      users.value = list?.users || []
    }
    const out = []
    // Files in the order they were issued, each numbered as its user is on
    // the subscription page and their own link.
    const accounts = [...(fresh.accounts || [])].sort((a, b) => a.id - b.id)
    const numbers = userNumbers(accounts)
    const perTunnel = {}
    for (const d of accounts) perTunnel[d.interfaceId] = (perTunnel[d.interfaceId] || 0) + 1
    // Every device's files in one answer, not one request a device.
    const byDevice = {}
    try {
      for (const d of (await api.get(`/api/clients/${props.client.id}/profiles`, { background: true })) || []) byDevice[d.deviceId] = d.profiles || []
    } catch {
      /* the rest of the card is still worth showing */
    }
    for (const d of accounts) {
      const iface = ifaceById.value[d.interfaceId] || {}
      const protocol = iface.protocol || fresh.protocol || 'wireguard'
      const who = perTunnel[d.interfaceId] > 1 ? t('client.userN', { n: numbers[d.id] }) : fresh.name
      // One block per host on the device's inbound, as the subscription
      // hands them out.
      for (const p of byDevice[d.id] || []) {
        out.push({ key: `${d.id}-${p.hostId || 0}`, device: d, who, tunnel: iface.name || '', protocol, hostName: p.hostName || '', body: p.body, filename: p.filename, guides: p.guides || null })
      }
    }
    configs.value = out
  } catch (e) {
    notify(e.message, 'error')
  } finally {
    loading.value = false
  }
}
onMounted(load)

// The files the setup card offers, named as their rows are.
const setupFiles = computed(() =>
  configs.value
    .filter((cf) => cf.guides && cf.guides.length)
    .map((cf) => ({ key: cf.key, label: [cf.tunnel, cf.who, cf.hostName].filter(Boolean).join(' · '), guides: cf.guides })),
)

async function copy(text) {
  try {
    await copyText(String(text))
    notify(t('common.copied'), 'success')
  } catch {
    notify(t('action.copyFailed'), 'error')
  }
}
function downloadText(text, name) {
  const url = URL.createObjectURL(new Blob([text], { type: 'text/plain;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = name
  a.click()
  URL.revokeObjectURL(url)
}
async function downloadSub() {
  if (!sub.value?.link) return
  try {
    downloadText(await subscriptionText(sub.value.link), 'subscription-standard.txt')
  } catch (e) {
    notify(e.message, 'error')
  }
}
async function rotateUser(u) {
  if (!window.confirm(t('client.rotateUserLinkConfirm', { n: u.user }))) return
  rotating.value = u.user
  try {
    const fresh = await api.post(`/api/clients/${props.client.id}/subscription/users/${u.user}/rotate`)
    users.value = users.value.map((x) => (x.user === fresh.user ? fresh : x))
    if (qrFor.value?.key === `user-${u.user}`) qrFor.value = null
    notify(t('client.userLinkRotated', { n: u.user }), 'success')
  } catch (e) {
    notify(e.message, 'error')
  } finally {
    rotating.value = 0
  }
}
function toggleQr(key, value, remark) {
  // Shown centred over a dimmed backdrop, not pinned to the button, so the
  // code is whole and in the middle of the screen on a phone; the backdrop
  // closes it, and the button toggles it off.
  qrFor.value = qrFor.value?.key === key ? null : { key, value, remark }
}
function toggleCfg(key) {
  const next = new Set(openCfg.value)
  next.has(key) ? next.delete(key) : next.add(key)
  openCfg.value = next
}
const protoColor = { wireguard: 'gold', openvpn: 'orange', l2tp: 'purple' }
// The tag a tunnel's files are listed under.
const groupTag = {
  wireguard: { cls: 'cyan', key: 'client.wireguardConfig' },
  openvpn: { cls: 'orange', key: 'client.openvpnConfig' },
  l2tp: { cls: 'purple', key: 'client.l2tpConfig' },
  // A proxy inbound's is a link or an app's file, under the protocol's name.
  ...Object.fromEntries(['xray-native', 'hysteria2', 'tuic', 'anytls', 'shadowtls', 'masque'].map((p) => [p, { cls: 'blue', key: `protocol.${p}` }])),
}
function tagOf(protocol) {
  return groupTag[protocol] || groupTag.openvpn
}
// A device that signs in with a username and password, shown with them.
const withLogin = (cf) => ['openvpn', 'openconnect', 'ikev2', 'l2tp', 'pptp'].includes(cf.protocol) && cf.device.username
function ifaceLabel(id) {
  const i = ifaceById.value[id]
  return i ? i.name : `#${id}`
}
function ifaceColor(id) {
  return protoColor[ifaceById.value[id]?.protocol] || 'default'
}
const expiryText = computed(() => {
  if (!c.value.expiresAt) {
    if (c.value.startOnFirstUse && c.value.durationDays) return `${t('client.delayedStart')}: ${c.value.durationDays}d`
    return ''
  }
  return dateTime(c.value.expiresAt, store.locale)
})
</script>

<template>
  <div class="amodal-backdrop" @click.self="emit('close')">
    <div class="amodal w640" role="dialog" aria-modal="true" aria-labelledby="ci-title">
      <div class="amodal-head">
        <h2 id="ci-title" class="amodal-title">{{ t('client.menu.clientInfo') }} — {{ c.name }}</h2>
        <button class="amodal-close" :aria-label="t('common.close')" @click="emit('close')"><AntIcon name="CloseOutlined" /></button>
      </div>
      <div class="amodal-body">
        <table class="info-table block">
          <tbody>
            <tr>
              <td>{{ t('client.online') }}</td>
              <td>
                <span v-if="c.status === 'active' && online" class="atag green">{{ t('client.online') }}</span>
                <span v-else class="atag">{{ t('client.offline') }}</span>
                <span class="hint">{{ t('client.lastOnline') }}: {{ lastOnline ? dateTime(lastOnline, store.locale) : '-' }}</span>
              </td>
            </tr>
            <tr>
              <td>{{ t('client.statusLabel') }}</td>
              <td><span class="atag" :class="c.status === 'active' ? 'green' : ''">{{ c.status === 'disabled' ? t('status.disabled') : c.status === 'active' ? t('status.enabled') : t(`status.${c.status}`) }}</span></td>
            </tr>
            <tr>
              <td>{{ t('client.emailLabel') }}</td>
              <td><span class="atag green">{{ c.name }}</span></td>
            </tr>
            <tr>
              <td>{{ t('client.subId') }}</td>
              <td>
                <span class="atag info-large-tag ltr">{{ sub?.token || '-' }}</span>
                <button v-if="sub?.token" class="abtn text sm" :aria-label="t('action.copy')" @click="copy(sub.token)"><AntIcon name="CopyOutlined" /></button>
              </td>
            </tr>
            <tr>
              <td>{{ t('client.traffic') }}</td>
              <td>
                <span class="atag ltr">↑ {{ bytes(c.upBytes || 0, store.locale) }} / ↓ {{ bytes(c.downBytes || 0, store.locale) }}</span>
                <span class="hint ltr">{{ bytes(used, store.locale) }} / {{ total > 0 ? bytes(total, store.locale) : '∞' }}</span>
              </td>
            </tr>
            <tr>
              <td>{{ t('client.remaining') }}</td>
              <td>
                <span v-if="remaining < 0" class="atag purple">∞</span>
                <span v-else class="atag ltr" :class="remaining > 0 ? '' : 'red'">{{ bytes(remaining, store.locale) }}</span>
              </td>
            </tr>
            <tr>
              <td>{{ t('client.menu.duration') }}</td>
              <td>
                <span v-if="!c.expiresAt && !expiryText" class="atag purple">∞</span>
                <span v-else class="atag ltr" :class="!c.expiresAt ? 'blue' : ''">{{ expiryText }}</span>
                <span v-if="c.expiresAt" class="hint">{{ relative(c.expiresAt, store.locale) }}</span>
              </td>
            </tr>
            <tr>
              <td>{{ t('client.ipLimit') }}</td>
              <td><span class="atag">{{ c.deviceLimit || '∞' }}</span></td>
            </tr>
            <tr>
              <td>{{ t('client.ipLog') }}</td>
              <td><button class="abtn small" @click="devicesOpen = true"><AntIcon name="EyeOutlined" /><span v-if="(c.accounts || []).length">{{ (c.accounts || []).length }}</span></button></td>
            </tr>
            <tr>
              <td>{{ t('iface.col.createdAt') }}</td>
              <td><span class="atag ltr">{{ dateTime(c.createdAt, store.locale) }}</span></td>
            </tr>
            <tr>
              <td>{{ t('iface.col.updatedAt') }}</td>
              <td><span class="atag ltr">{{ dateTime(c.updatedAt, store.locale) }}</span></td>
            </tr>
            <tr v-if="c.telegramId">
              <td>{{ t('client.telegramId') }}</td>
              <td><span class="atag info-large-tag ltr">{{ c.telegramId }}</span></td>
            </tr>
            <tr v-if="(c.groups || []).length">
              <td>{{ t('client.groups') }}</td>
              <td><span v-for="g in c.groups" :key="g" class="atag" :class="groupTone(c)" :title="panelTitle(c)">{{ g }}</span></td>
            </tr>
            <tr v-if="c.note">
              <td>{{ t('client.comment') }}</td>
              <td><span class="atag info-large-tag">{{ c.note }}</span></td>
            </tr>
            <tr>
              <td>{{ t('client.attachedInbounds') }}</td>
              <td>
                <span v-if="!inboundIds.length" class="hint">—</span>
                <div v-else class="chips">
                  <span v-for="id in inboundIds.slice(0, INBOUND_CHIP_LIMIT)" :key="id" class="atag" :class="ifaceColor(id)" :title="ifaceLabel(id)">{{ ifaceLabel(id) }}</span>
                  <template v-if="inboundIds.length > INBOUND_CHIP_LIMIT">
                    <span class="atag default chip-more" @click="overflowMore = !overflowMore">+{{ inboundIds.length - INBOUND_CHIP_LIMIT }} {{ t('action.more') }}</span>
                    <div v-if="overflowMore" class="chips chips-stack">
                      <span v-for="id in inboundIds.slice(INBOUND_CHIP_LIMIT)" :key="id" class="atag" :class="ifaceColor(id)">{{ ifaceLabel(id) }}</span>
                    </div>
                  </template>
                </div>
              </td>
            </tr>
          </tbody>
        </table>

        <template v-if="sub?.link">
          <div class="adivider"><span class="adivider-text">{{ t('client.subscriptionTitle') }}</span></div>
          <div class="link-row" :class="{ 'sub-menu': users.length > 1, open: subOpen }" @click="users.length > 1 && (subOpen = !subOpen)">
            <button v-if="users.length > 1" class="sub-caret" type="button" :aria-expanded="subOpen" :aria-label="t('client.userLinks')"><AntIcon name="RightOutlined" /></button>
            <span class="atag green link-row-tag">SUB</span>
            <a :href="sub.link" target="_blank" rel="noopener noreferrer" class="link-row-title link-row-title-anchor ltr" :title="sub.link" @click.stop>{{ sub.token }}</a>
            <span v-if="users.length > 1" class="cfg-count">{{ t('client.nUsers', { n: users.length }) }}</span>
            <div class="link-row-actions" @click.stop>
              <button class="abtn small icon" :title="t('action.copy')" :aria-label="t('action.copy')" @click="copy(sub.link)"><AntIcon name="CopyOutlined" /></button>
              <button class="abtn small icon" :title="t('action.download')" :aria-label="t('action.download')" @click="downloadSub"><AntIcon name="DownloadOutlined" /></button>
              <button class="abtn small icon" :title="t('client.qrCode')" :aria-label="t('client.qrCode')" @click="toggleQr('sub', sub.link, `${c.name} — ${t('client.subscriptionTitle')}`)"><AntIcon name="QrcodeOutlined" /></button>
            </div>
          </div>
        </template>

        <!-- A plan for several: each user's own link under the customer's,
             carrying that user's files and nobody else's. One row a user:
             who, where they are, what they used, and their link. -->
        <template v-if="sub?.link && users.length > 1 && subOpen">
          <p class="user-links-hint">{{ t('client.userLinksHint') }}</p>
          <div class="user-links">
            <div v-for="u in users" :key="u.user" class="link-row user-link">
              <span class="atag blue link-row-tag">{{ t('client.userN', { n: u.user }) }}</span>
              <div class="user-link-main">
                <a :href="u.link" target="_blank" rel="noopener noreferrer" class="link-row-title link-row-title-anchor ltr" :title="u.link">{{ u.token }}</a>
                <span class="user-link-meta">
                  <span v-if="u.tunnels.length">{{ u.tunnels.join(' · ') }}</span>
                  <span class="ltr">↑ {{ bytes(u.upBytes, store.locale) }} / ↓ {{ bytes(u.downBytes, store.locale) }}</span>
                  <span :class="{ 'user-online': isOnline(u.lastOnline) }">{{ isOnline(u.lastOnline) ? t('client.online') : u.lastOnline ? relative(u.lastOnline, store.locale) : t('client.offline') }}</span>
                </span>
              </div>
              <div class="link-row-actions">
                <button class="abtn small icon" :title="t('action.copy')" :aria-label="t('action.copy')" @click="copy(u.link)"><AntIcon name="CopyOutlined" /></button>
                <button class="abtn small icon" :title="t('client.qrCode')" :aria-label="t('client.qrCode')" @click="toggleQr(`user-${u.user}`, u.link, `${c.name} — ${t('client.userN', { n: u.user })}`)"><AntIcon name="QrcodeOutlined" /></button>
                <button class="abtn small icon" :title="t('client.rotateUserLink')" :aria-label="t('client.rotateUserLink')" :disabled="rotating === u.user" @click="rotateUser(u)"><AntIcon name="ReloadOutlined" /></button>
              </div>
            </div>
          </div>
        </template>

        <template v-if="groups.length">
          <div class="adivider"><span class="adivider-text">{{ t('client.config') }}</span></div>
          <!-- A tunnel is a menu: the row names the protocol and the tunnel,
               and opens on one line per user, each with copy, download
               and QR of their own file and the file itself under it. -->
          <div v-for="g in groups" :key="g.key" class="acollapse config-block" :class="{ open: openCfg.has(g.key) }">
            <div class="acollapse-item" :class="{ open: openCfg.has(g.key) }">
              <div class="acollapse-header" role="button" tabindex="0" :aria-expanded="openCfg.has(g.key)" @click="toggleCfg(g.key)" @keydown.enter="toggleCfg(g.key)">
                <span class="acollapse-expand"><AntIcon name="RightOutlined" /></span>
                <span class="acollapse-label"><span class="atag" :class="tagOf(g.protocol).cls" style="margin: 0; font-weight: 600; letter-spacing: 0.3px">{{ t(tagOf(g.protocol).key) }}</span><span v-if="g.tunnel" class="cfg-meta">{{ g.tunnel }}</span></span>
                <span class="cfg-count">{{ g.items.length > 1 ? t('client.nUsers', { n: g.items.length }) : t('client.oneUser') }}</span>
              </div>
              <div v-if="openCfg.has(g.key)" class="acollapse-content cfg-users">
                <div v-for="cf in g.items" :key="cf.key" class="cfg-user" :class="{ open: openCfg.has(cf.key) }">
                  <div class="cfg-user-head">
                    <span class="cfg-user-name">{{ cf.who }}<span v-if="cf.hostName" class="cfg-meta">{{ cf.hostName }}</span><code v-if="withLogin(cf)" class="cfg-user-login ltr">{{ cf.device.username }}</code></span>
                    <div class="config-block-actions">
                      <button class="abtn small icon" :title="t('action.copy')" :aria-label="t('action.copy')" @click="copy(cf.body)"><AntIcon name="CopyOutlined" /></button>
                      <button class="abtn small icon" :title="t('action.download')" :aria-label="t('action.download')" @click="downloadText(cf.body, cf.filename)"><AntIcon name="DownloadOutlined" /></button>
                      <button v-if="cf.protocol === 'wireguard' || scannable(cf.body)" class="abtn small icon" :title="t('client.qrCode')" :aria-label="t('client.qrCode')" @click="toggleQr(`cfg-${cf.key}`, cf.body, `${c.name} — ${cf.device.deviceName}${cf.hostName ? ' — ' + cf.hostName : ''}`)"><AntIcon name="QrcodeOutlined" /></button>
                      <button class="abtn small icon cfg-show" :title="t('client.show')" :aria-label="t('client.show')" :aria-expanded="openCfg.has(cf.key)" @click="toggleCfg(cf.key)"><AntIcon name="RightOutlined" /></button>
                    </div>
                  </div>
                  <div v-if="openCfg.has(cf.key)" class="cfg-user-body">
                    <!-- An OpenVPN or L2TP user's login, read off here for passing on. -->
                    <div v-if="withLogin(cf)" class="cfg-login">
                      <span class="hint">{{ (cf.protocol === 'l2tp' || cf.protocol === 'pptp' || cf.protocol === 'ikev2' || cf.protocol === 'openconnect') ? t('client.loginUsername') : t('client.openvpnUsername') }}</span><code class="ltr">{{ cf.device.username }}</code><button class="abtn small icon" :title="t('action.copy')" :aria-label="t('action.copy')" @click="copy(cf.device.username)"><AntIcon name="CopyOutlined" /></button>
                      <span class="hint">{{ (cf.protocol === 'l2tp' || cf.protocol === 'pptp' || cf.protocol === 'ikev2' || cf.protocol === 'openconnect') ? t('client.loginPassword') : t('client.openvpnPassword') }}</span><code class="ltr">{{ cf.device.password }}</code><button class="abtn small icon" :title="t('action.copy')" :aria-label="t('action.copy')" @click="copy(cf.device.password)"><AntIcon name="CopyOutlined" /></button>
                    </div>
                    <code class="config-block-text">{{ cf.body }}</code>
                  </div>
                </div>
              </div>
            </div>
          </div>
          <!-- One device at a time: the customer's phone, computer or router,
               then which of their files to put on it. -->
          <template v-if="setupFiles.length">
            <div class="adivider"><span class="adivider-text">{{ t('setup.title') }}</span></div>
            <DeviceSetup :files="setupFiles" />
          </template>
        </template>
      </div>
    </div>

    <!-- The QR, centred over a dimmed backdrop. Clicking the backdrop (but not
         the card) closes it; so does the QR button that opened it. -->
    <Teleport to="body">
      <div v-if="qrFor" class="qr-overlay" @click.self="qrFor = null">
        <div class="qr-overlay-card" @click.stop>
          <QrPanel :value="qrFor.value" :remark="qrFor.remark" :size="280" />
        </div>
      </div>
    </Teleport>

    <!-- Their IP log: our devices, with where each was last seen from. -->
    <div v-if="devicesOpen" class="amodal-backdrop" @click.self="devicesOpen = false">
      <div class="amodal w440" role="dialog" aria-modal="true">
        <div class="amodal-head">
          <h2 class="amodal-title">{{ t('client.ipLog') }} — {{ c.name }}</h2>
          <button class="amodal-close" :aria-label="t('common.close')" @click="devicesOpen = false"><AntIcon name="CloseOutlined" /></button>
        </div>
        <div class="amodal-body">
          <div v-if="!(c.accounts || []).length" class="aempty">{{ t('common.nothingYet') }}</div>
          <div v-for="d in c.accounts || []" :key="d.id" class="ip-row">
            <span class="ip-name">{{ d.deviceName }}</span>
            <span class="atag ltr" style="margin: 0">{{ d.ip }}</span>
            <span class="atag ltr" :class="isOnline(d.lastHandshake) ? 'green' : ''" style="margin: 0">{{ d.lastEndpoint || '—' }}</span>
            <span class="hint ltr">{{ d.lastHandshake ? dateTime(d.lastHandshake, store.locale) : '-' }}</span>
          </div>
        </div>
        <div class="amodal-foot">
          <button class="abtn" :disabled="loading" @click="load"><AntIcon name="ReloadOutlined" /><span>{{ t('common.refresh') }}</span></button>
        </div>
      </div>
    </div>
  </div>
</template>

<style>
.info-table { width: 100%; min-width: 0; border-collapse: collapse; table-layout: fixed; }
.info-table td { overflow-wrap: anywhere; min-width: 0; }
@media (max-width: 480px) { .info-table td:first-child { width: 104px; white-space: normal; } }
.info-table.block { margin-bottom: 10px; }
.info-table td { padding: 4px 8px; vertical-align: top; }
.info-table td:first-child { width: 140px; font-size: 13px; opacity: 0.75; white-space: nowrap; }
.info-large-tag { display: inline-block; max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; vertical-align: middle; }
.info-table .hint { margin-left: 6px; font-size: 12px; opacity: 0.55; }
.chips { display: flex; flex-wrap: wrap; gap: 4px; align-items: center; }
.chips .atag { margin: 0; }
.chips-stack { flex-direction: column; align-items: flex-start; max-width: 280px; max-height: 280px; overflow-y: auto; }
.chip-more { cursor: pointer; user-select: none; }
.chip-more:hover { opacity: 0.85; }
.link-row { display: flex; align-items: center; gap: 8px; margin-bottom: 8px; padding: 8px 12px; border: 1px solid var(--line); border-radius: 8px; }
.link-row-tag { margin: 0; flex-shrink: 0; font-weight: 600; letter-spacing: 0.3px; }
.link-row-title { flex: 1; min-width: 0; font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.link-row-actions { display: flex; gap: 4px; flex-shrink: 0; }
.link-row-title-anchor { color: var(--accent-text); text-decoration: underline; text-decoration-color: color-mix(in srgb, var(--accent) 35%, transparent); transition: text-decoration-color 120ms ease; }
.link-row-title-anchor:hover { text-decoration-color: var(--accent); }
.sub-menu { cursor: pointer; user-select: none; }
.sub-caret { display: inline-flex; align-items: center; padding: 0; border: 0; background: none; color: inherit; cursor: pointer; font-size: 12px; }
.sub-caret .anticon { transition: transform 0.3s; }
.sub-menu.open .sub-caret .anticon { transform: rotate(90deg); }
.sub-menu .cfg-count { margin-inline-start: 0; }
.user-links-hint { margin: 0 0 8px; padding-inline-start: 16px; font-size: 12px; color: var(--muted); }
/* Indented under the plan's link they belong to. */
.user-links { max-height: 360px; overflow-y: auto; padding-inline-start: 16px; }
.user-link-main { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 2px; }
.user-link-main .link-row-title { flex: none; }
.user-link-meta { display: flex; flex-wrap: wrap; gap: 4px 10px; font-size: 12px; color: var(--muted); }
.user-online { color: var(--ok); }
.config-block { margin-bottom: 8px; }
.config-block-actions { display: flex; gap: 4px; }
.config-block-text { display: block; font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace; font-size: 11px; white-space: pre-wrap; word-break: break-all; direction: ltr; text-align: left; }
/* The QR backdrop: teleported to body, so it sits above the info dialog it
   opens from (.amodal-backdrop at z 1150) and the phone drawer's scrim
   (1200); the toast (1400) still clears it. Full screen and centred, so the
   code is whole in the middle of the screen rather than clipped at an edge. */
.qr-overlay {
  position: fixed;
  inset: 0;
  z-index: 1250;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px 16px;
  background: rgba(0, 0, 0, 0.45);
}
.qr-overlay-card {
  width: max-content;
  max-width: min(92vw, 360px);
  padding: 12px;
  border-radius: 10px;
  background: var(--surface-elev);
  box-shadow:
    0 6px 16px 0 rgba(0, 0, 0, 0.08),
    0 3px 6px -4px rgba(0, 0, 0, 0.12),
    0 9px 28px 8px rgba(0, 0, 0, 0.05);
}
/* The card wraps QrPanel, which already draws its own bordered panel; drop
   that inner panel's margin and double border so the card is one clean box. */
.qr-overlay-card .qr-panel { margin: 0; border: 0; padding: 0; }
.ip-row { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; padding: 6px 0; border-bottom: 1px solid var(--line-soft); font-size: 13px; }
.ip-row:last-child { border-bottom: 0; }
.ip-name { font-weight: 500; }
.ip-row .hint { font-size: 12px; opacity: 0.55; margin-inline-start: auto; }
.cfg-count { margin-inline-start: auto; font-size: 12px; color: var(--muted); white-space: nowrap; }
.cfg-users { padding: 4px 0; }
.cfg-user { border-top: 1px solid var(--line-soft); }
.cfg-user:first-child { border-top: 0; }
.cfg-user-head { display: flex; align-items: center; gap: 8px; padding: 8px 12px; }
.cfg-user-name { display: flex; align-items: center; gap: 8px; min-width: 0; font-size: 14px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.cfg-user-head .config-block-actions { margin-inline-start: auto; }
.cfg-user-login { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12px; font-weight: 400; color: var(--muted); }
.cfg-user-body { padding: 0 12px 12px; }
.cfg-show .anticon { transition: transform 0.3s; }
.cfg-user.open .cfg-show .anticon { transform: rotate(90deg); }
.cfg-meta { margin-inline-start: 6px; font-size: 12px; opacity: 0.75; }
.cfg-login { display: grid; grid-template-columns: auto 1fr auto; align-items: center; gap: 4px 8px; margin-bottom: 10px; padding-bottom: 10px; border-bottom: 1px dashed var(--line); }
.cfg-login code { min-width: 0; overflow: hidden; text-overflow: ellipsis; font-size: 13px; }
</style>
