<script setup>
// The classic panel's ClientQrModal was a Collapse with one panel per file,
// which is fine for a customer with one or two and a wall for a plan of
// seventeen. Ours has two levels instead: a segmented row across the top,
// one segment per tunnel (and the subscription link first), and inside a
// tunnel the user to show -- as segments while there are few, as a select
// once there are many -- over one QrPanel. Whatever the count, the dialog
// is one screen tall and the code is always in view.
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api } from '../lib/api.js'
import { userNumbers } from '../lib/users.js'
import { t, notify } from '../lib/store.js'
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

const loading = ref(true)
// One per tunnel: { key, name, protocol, entries: [{ key, label, value, remark, downloadName, showQr, username, password }] }
const tunnels = ref([])
const subEntry = ref(null)
const tab = ref('')
const picked = ref({}) // tunnel key -> entry key

// Past four users the segments outgrow the dialog's width; a select takes
// any number in the same space.
const segmentsUpTo = 4

const current = computed(() => tunnels.value.find((x) => x.key === tab.value) || null)
const entry = computed(() => {
  if (tab.value === 'sub') return subEntry.value
  const tn = current.value
  if (!tn) return null
  return tn.entries.find((e) => e.key === picked.value[tn.key]) || tn.entries[0] || null
})

onMounted(async () => {
  // Asked all at once: the customer, their link, the tunnels, and every
  // device's configurations in one answer. Before, each device's files were
  // asked for one after another, and a customer with many users kept the
  // dialog blank for as many round trips. The dialog opens on the link as
  // soon as it is here; each tunnel fills in when the files arrive.
  // Its failure held until it is read, so one the dialog never reaches --
  // the customer could not be read first -- is not an unhandled rejection.
  const profilesP = api.get(`/api/clients/${props.client.id}/profiles`, { background: true })
    .then((list) => ({ list }), (error) => ({ error }))
  let fresh
  try {
    // The link answer says whether the service is on; the settings route
    // is the owner's alone, so a reseller cannot ask it.
    const [got, link, ifaces] = await Promise.all([
      api.client(props.client.id),
      api.get(`/api/clients/${props.client.id}/subscription`, { background: true }).catch(() => null),
      props.interfaces.length ? Promise.resolve(props.interfaces) : api.interfaces({ background: true }).catch(() => []),
    ])
    fresh = got
    const byId = Object.fromEntries((ifaces || []).map((i) => [i.id, i]))
    if (link?.enabled && link.link) {
      subEntry.value = { key: 'sub', value: link.link, remark: `${fresh.name} — ${t('client.subscriptionTitle')}`, showQr: true }
    }
    // Files by tunnel, in the order they were issued, each numbered as its
    // user is on the subscription page and their own link.
    const accounts = [...(fresh.accounts || [])].sort((a, b) => a.id - b.id)
    const groups = new Map()
    for (const d of accounts) {
      const iface = byId[d.interfaceId] || {}
      const key = `if-${d.interfaceId}`
      if (!groups.has(key)) groups.set(key, { key, name: iface.name || `#${d.interfaceId}`, protocol: iface.protocol || fresh.protocol || 'wireguard', accounts: [], entries: [], pending: true })
      groups.get(key).accounts.push(d)
    }
    tunnels.value = [...groups.values()]
    tab.value = subEntry.value ? 'sub' : tunnels.value[0]?.key || ''
  } catch (e) {
    notify(e.message, 'error')
    loading.value = false
    return
  }
  loading.value = false

  let byDevice = {}
  try {
    const got = await profilesP
    if (got.error) throw got.error
    for (const d of got.list || []) byDevice[d.deviceId] = d.profiles || []
  } catch (e) {
    notify(e.message, 'error')
  }
  const numbers = userNumbers([...(fresh.accounts || [])].sort((a, b) => a.id - b.id))
  tunnels.value = tunnels.value.map((g) => {
    const wg = g.protocol === 'wireguard'
    const several = g.accounts.length > 1
    const entries = []
    for (const d of g.accounts) {
      const who = several ? t('client.userN', { n: numbers[d.id] }) : fresh.name
      // One file per host on the tunnel, as the subscription hands them
      // out; one when it has no hosts.
      for (const p of byDevice[d.id] || []) {
        entries.push({
          key: `dev-${d.id}-${p.hostId || 0}`,
          label: p.hostName ? `${who} · ${p.hostName}` : who,
          value: p.body,
          remark: `${fresh.name} — ${d.deviceName}${p.hostName ? ' — ' + p.hostName : ''}`,
          downloadName: p.filename,
          // A camera imports a WireGuard file or a proxy link; an OpenVPN
          // profile is installed from the file, with the login inside it.
          showQr: wg || scannable(p.body),
          username: wg ? '' : d.username || '',
          password: wg ? '' : d.password || '',
          guides: p.guides || null,
          // An AmneziaWG file as the AmneziaVPN app imports it.
          amneziaKey: p.amneziaKey || '',
        })
      }
    }
    return { ...g, entries, pending: false }
  })
  // The tunnel open now shows its first user once its files are here.
  const tn = tunnels.value.find((x) => x.key === tab.value)
  if (tn && !picked.value[tn.key] && tn.entries[0]) picked.value = { ...picked.value, [tn.key]: tn.entries[0].key }
})

// Which form of an AmneziaWG file is shown: the file itself, which the
// AmneziaWG app scans, or the key the AmneziaVPN app takes.
const awgView = ref('file')
const shown = computed(() => {
  const e = entry.value
  if (!e) return null
  if (e.amneziaKey && awgView.value === 'amnezia') {
    return { ...e, key: `${e.key}-avpn`, value: e.amneziaKey, downloadName: '' }
  }
  return e
})

// The first user of a tunnel is shown when it is opened for the first time.
watch(tab, (k) => {
  const tn = tunnels.value.find((x) => x.key === k)
  if (tn && !picked.value[tn.key] && tn.entries[0]) picked.value = { ...picked.value, [tn.key]: tn.entries[0].key }
})

// The tunnel row scrolls sideways when its tabs outgrow the dialog, and a hidden
// scrollbar alone left the ones past the edge out of reach on a desktop: a mouse
// wheel scrolls vertically, and nothing said there was more. So the row turns the
// wheel into sideways motion, can be dragged with the mouse (a touch swipe is
// native), shows an arrow at each end that has more behind it, and keeps the
// chosen tab in view.
const tabsEl = ref(null)
const canLeft = ref(false)
const canRight = ref(false)
let resizeObs = null

function updateOverflow() {
  const el = tabsEl.value
  if (!el) return
  // A pixel of slack: scrollLeft is fractional on a scaled screen.
  canLeft.value = el.scrollLeft > 1
  canRight.value = el.scrollLeft + el.clientWidth < el.scrollWidth - 1
}
// Arrows are for a mouse and hidden from assistive tech: the tabs themselves are
// focusable and the browser scrolls a focused one into view.
function nudge(dir) {
  const el = tabsEl.value
  if (!el) return
  el.scrollBy({ left: dir * Math.max(120, el.clientWidth * 0.6), behavior: 'smooth' })
}
function onTabsWheel(e) {
  const el = tabsEl.value
  // Only a mostly vertical wheel is borrowed, and only while there is somewhere
  // to go; a trackpad's own sideways swipe and a row that fits are left alone.
  if (!el || el.scrollWidth <= el.clientWidth || Math.abs(e.deltaY) <= Math.abs(e.deltaX)) return
  e.preventDefault()
  el.scrollLeft += e.deltaY
}
// Dragging with a mouse. Window listeners rather than pointer capture: capture
// would retarget the click to the row and the tab under the pointer would never
// get it. A drag past a few pixels swallows the click that ends it, so letting
// go over a tab does not also pick it.
let drag = null
function onTabsDown(e) {
  const el = tabsEl.value
  if (e.pointerType !== 'mouse' || e.button !== 0 || !el || el.scrollWidth <= el.clientWidth) return
  drag = { x: e.clientX, left: el.scrollLeft, moved: false }
  window.addEventListener('pointermove', onTabsMove)
  window.addEventListener('pointerup', onTabsUp)
}
function onTabsMove(e) {
  if (!drag) return
  const dx = e.clientX - drag.x
  if (!drag.moved && Math.abs(dx) < 5) return
  drag.moved = true
  tabsEl.value.scrollLeft = drag.left - dx
}
function onTabsUp() {
  window.removeEventListener('pointermove', onTabsMove)
  window.removeEventListener('pointerup', onTabsUp)
  if (drag?.moved) {
    const stop = (ev) => ev.stopPropagation()
    window.addEventListener('click', stop, { capture: true, once: true })
    // The click, if any, follows at once; do not leave the guard behind for the next one.
    setTimeout(() => window.removeEventListener('click', stop, true), 0)
  }
  drag = null
}
function revealActive() {
  const on = tabsEl.value?.querySelector('.qr-tab.active')
  // block: nearest, so the dialog or page is not nudged up and down as well.
  on?.scrollIntoView?.({ inline: 'nearest', block: 'nearest' })
}
// The row exists only once the files are in, and again whenever the tab or the
// tunnels change, so both the element and its contents are watched.
watch([tab, tabsEl, () => tunnels.value.length], async () => {
  await nextTick()
  revealActive()
  updateOverflow()
})
watch(tabsEl, (el, old) => {
  if (old) resizeObs?.disconnect()
  if (el && typeof ResizeObserver !== 'undefined') {
    resizeObs = new ResizeObserver(updateOverflow)
    resizeObs.observe(el)
  }
})
onBeforeUnmount(() => {
  resizeObs?.disconnect()
  window.removeEventListener('pointermove', onTabsMove)
  window.removeEventListener('pointerup', onTabsUp)
})

async function copy(text) {
  try {
    await copyText(String(text))
    notify(t('common.copied'), 'success')
  } catch {
    notify(t('action.copyFailed'), 'error')
  }
}
</script>

<template>
  <div class="amodal-backdrop centered" @click.self="emit('close')">
    <div class="amodal qr-modal" role="dialog" aria-modal="true" aria-labelledby="qr-title">
      <div class="amodal-head">
        <h2 id="qr-title" class="amodal-title">{{ t('client.qrCode') }} — {{ client.name }}</h2>
        <button class="amodal-close" :aria-label="t('common.close')" @click="emit('close')"><AntIcon name="CloseOutlined" /></button>
      </div>
      <div class="amodal-body">
        <div v-if="loading" class="aspin-nested" style="min-height: 120px">
          <div class="aspin"><span class="aspin-dot" style="margin-top: -16px"><i></i><i></i><i></i><i></i></span></div>
        </div>
        <div v-else-if="!subEntry && !tunnels.length" class="aempty">{{ t('client.noLinks') }}</div>
        <template v-else>
          <!-- Level one: which thing. Hidden when there is only one. -->
          <div v-if="(subEntry ? 1 : 0) + tunnels.length > 1" class="qr-tabs-wrap">
            <button v-show="canLeft" type="button" class="qr-tabs-nav left" tabindex="-1" aria-hidden="true" @click="nudge(-1)"><AntIcon name="LeftOutlined" /></button>
            <div ref="tabsEl" class="qr-tabs" role="tablist" @wheel="onTabsWheel" @pointerdown="onTabsDown" @scroll.passive="updateOverflow">
              <button v-if="subEntry" type="button" class="qr-tab" role="tab" :class="{ active: tab === 'sub' }" :aria-selected="tab === 'sub'" @click="tab = 'sub'">
                <AntIcon name="LinkOutlined" /><span>{{ t('client.subscriptionTitle') }}</span>
              </button>
              <button v-for="tn in tunnels" :key="tn.key" type="button" class="qr-tab" role="tab" :class="{ active: tab === tn.key }" :aria-selected="tab === tn.key" @click="tab = tn.key">
                <i class="qr-dot" :class="{ openvpn: 'orange', l2tp: 'purple' }[tn.protocol] || 'cyan'"></i><span>{{ tn.name }}</span>
                <span v-if="tn.entries.length > 1" class="qr-tab-count">{{ tn.entries.length }}</span>
              </button>
            </div>
            <button v-show="canRight" type="button" class="qr-tabs-nav right" tabindex="-1" aria-hidden="true" @click="nudge(1)"><AntIcon name="RightOutlined" /></button>
          </div>

          <!-- Level two: which user, when the tunnel holds several. -->
          <div v-if="current && current.entries.length > 1" class="qr-pick">
            <div v-if="current.entries.length <= segmentsUpTo" class="aradio-group qr-seg" role="tablist">
              <button v-for="e in current.entries" :key="e.key" type="button" class="aradio-btn" :class="{ active: entry && entry.key === e.key }" @click="picked = { ...picked, [current.key]: e.key }">{{ e.label }}</button>
            </div>
            <div v-else class="aselect">
              <select :value="entry ? entry.key : ''" :aria-label="t('client.users')" @change="picked = { ...picked, [current.key]: $event.target.value }">
                <option v-for="e in current.entries" :key="e.key" :value="e.key">{{ e.label }}</option>
              </select>
            </div>
          </div>

          <div v-if="current && current.pending" class="aspin-nested" style="min-height: 120px">
            <div class="aspin"><span class="aspin-dot" style="margin-top: -16px"><i></i><i></i><i></i><i></i></span></div>
          </div>
          <div v-else-if="entry" class="qr-panel">
            <div v-if="entry.amneziaKey" class="aradio-group qr-seg awg-view" role="tablist">
              <button type="button" role="tab" class="aradio-btn" :class="{ active: awgView === 'file' }" :aria-selected="awgView === 'file'" @click="awgView = 'file'">{{ t('client.awgFileView') }}</button>
              <button type="button" role="tab" class="aradio-btn" :class="{ active: awgView === 'amnezia' }" :aria-selected="awgView === 'amnezia'" @click="awgView = 'amnezia'">AmneziaVPN</button>
            </div>
            <QrPanel :key="shown.key" :value="shown.value" :remark="shown.remark" :download-name="shown.downloadName || ''" :show-qr="shown.showQr" />
            <!-- An OpenVPN or L2TP user's login, read off here for passing on. -->
            <dl v-if="entry.username" class="qr-login">
              <div>
                <dt>{{ (current.protocol === 'l2tp' || current.protocol === 'pptp' || current.protocol === 'ikev2' || current.protocol === 'openconnect') ? t('client.loginUsername') : t('client.openvpnUsername') }}</dt>
                <dd><code class="ltr">{{ entry.username }}</code><button class="abtn small icon" :title="t('action.copy')" :aria-label="t('action.copy')" @click="copy(entry.username)"><AntIcon name="CopyOutlined" /></button></dd>
              </div>
              <div>
                <dt>{{ (current.protocol === 'l2tp' || current.protocol === 'pptp' || current.protocol === 'ikev2' || current.protocol === 'openconnect') ? t('client.loginPassword') : t('client.openvpnPassword') }}</dt>
                <dd><code class="ltr">{{ entry.password }}</code><button class="abtn small icon" :title="t('action.copy')" :aria-label="t('action.copy')" @click="copy(entry.password)"><AntIcon name="CopyOutlined" /></button></dd>
              </div>
            </dl>
            <!-- This file on the customer's own device: phone, computer or router. -->
            <DeviceSetup v-if="entry.guides && entry.guides.length" :key="`s-${entry.key}`" :files="[{ key: entry.key, label: entry.label, guides: entry.guides }]" />
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* The tunnel row: text tabs with a protocol mark, an underline on the
   chosen one, scrolling sideways on a phone rather than wrapping. */
.qr-tabs-wrap { position: relative; margin: 0 0 12px; }
/* No touch-action here: a swipe has to stay the browser's own. The grab cursor
   tells a mouse the row can be dragged. */
.qr-tabs { display: flex; gap: 4px; box-shadow: inset 0 -1px 0 var(--line); overflow-x: auto; overflow-y: hidden; scrollbar-width: none; cursor: grab; }
.qr-tabs:active { cursor: grabbing; }
.qr-tabs::-webkit-scrollbar { display: none; }
/* An arrow, over a fade, at each end that has more behind it: the sign that the
   row goes on, and a target for a mouse that cannot swipe. */
.qr-tabs-nav {
  position: absolute; top: 0; bottom: 2px; z-index: 1; width: 32px;
  display: flex; align-items: center; border: 0; padding: 0; cursor: pointer;
  color: var(--muted); font-size: 12px; transition: color 0.2s;
}
.qr-tabs-nav:hover { color: var(--ink); }
.qr-tabs-nav.left { left: 0; justify-content: flex-start; padding-left: 4px; background: linear-gradient(to right, var(--surface) 55%, transparent); }
.qr-tabs-nav.right { right: 0; justify-content: flex-end; padding-right: 4px; background: linear-gradient(to left, var(--surface) 55%, transparent); }
.qr-tab {
  display: inline-flex; align-items: center; gap: 6px; flex: 0 0 auto;
  height: 38px; padding: 0 10px;
  border: 0; border-bottom: 2px solid transparent; background: none;
  color: var(--muted); font: inherit; font-size: 14px; cursor: pointer;
  transition: color 0.2s, border-color 0.2s;
}
.qr-tab:hover { color: var(--ink); }
.qr-tab.active { color: var(--ink); border-bottom-color: var(--accent); font-weight: 500; }
.qr-tab-count { min-width: 18px; padding: 0 5px; border-radius: 9px; background: var(--surface-3); color: var(--muted); font-size: 11px; line-height: 18px; text-align: center; }
.qr-dot { width: 7px; height: 7px; border-radius: 50%; }
.qr-dot.cyan { background: var(--tag-cyan-ink, #13c2c2); }
.qr-dot.orange { background: var(--tag-orange-ink, #fa8c16); }
.qr-dot.purple { background: var(--tag-purple-ink, #722ed1); }

.qr-pick { margin-bottom: 12px; }
.awg-view { margin-bottom: 12px; }
.qr-seg { display: flex; }
.qr-seg .aradio-btn { flex: 1 1 0; padding: 0 8px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

/* The login under an OpenVPN file: label over value, side by side. */
.qr-login { display: grid; grid-template-columns: 1fr 1fr; gap: 8px 16px; margin: 12px 0 0; }
.qr-login dt { font-size: 12px; color: var(--muted); }
.qr-login dd { display: flex; align-items: center; gap: 6px; margin: 2px 0 0; min-width: 0; }
.qr-login code { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; font-size: 13px; color: var(--ink); }
@media (max-width: 480px) { .qr-login { grid-template-columns: 1fr; } }
</style>
