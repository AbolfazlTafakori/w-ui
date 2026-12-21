<script setup>
import ProblemsBanner from './components/ProblemsBanner.vue'
import { computed, onBeforeUnmount, onErrorCaptured, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter, RouterLink, RouterView } from 'vue-router'
import { store, t, notify, signOut, setLocale } from './lib/store.js'
import { localeName, localeFlag } from './lib/locales.js'
import Icon from './components/Icon.vue'
import AntIcon from './components/AntIcon.vue'
import { themeMode, cycleTheme } from './lib/theme.js'

const router = useRouter()
const route = useRoute()

const signedIn = computed(() => !!store.admin)

// The interface language, switchable from the rail and the mobile drawer. The
// list is the catalog's, so a locale added to the build appears on its own; a
// one-entry list hides the control, since there is nothing to switch to. The
// choice is written to the operator's account (setLocale), so it is kept
// rather than snapping back at the next sign-in.
const localeList = computed(() => store.meta?.locales || ['en'])
const langOpen = ref(false)
// The menu is drawn on the body, not under its button: the rail's header clips
// its overflow, and a dropdown left inside it was cut off to a sliver. So it is
// teleported out and placed against the button's own screen position.
const langPos = ref({ top: 0, right: 0 })
async function pickLocale(l) {
  langOpen.value = false
  await setLocale(l)
}
function toggleLang(e) {
  if (langOpen.value) {
    langOpen.value = false
    return
  }
  const r = e.currentTarget.getBoundingClientRect()
  langPos.value = { top: Math.round(r.bottom + 6), right: Math.round(window.innerWidth - r.right) }
  langOpen.value = true
}
// A click anywhere but the menu or a trigger closes it, the way a real dropdown
// does. The menu lives on the body now, so it is matched by class too.
function closeLangOnOutside(e) {
  if (!e.target.closest?.('.lang-trigger, .lang-float')) langOpen.value = false
}
watch(langOpen, (open) => {
  if (open) document.addEventListener('click', closeLangOnOutside, true)
  else document.removeEventListener('click', closeLangOnOutside, true)
})

// The order traffic actually flows in: what comes in, who it belongs to, then
// where it goes out and by which route. Settings and the config templates sit
// below as collapsible groups, and the docs last.
//
// It is also, item for item, the order the classic panel uses, which is worth keeping on
// purpose: an operator moving between panels should not have to hunt for the
// page they already know the position of. What we have and it does not goes in
// beside the thing it is about, rather than appended where it would read as
// something else — Sharing reports on customers, so it sits with Customers,
// not between Routing and Settings where it looked like an admin page.
// Which of these an operator is shown depends on who they are. A reseller
// gets the two pages that are theirs and nothing else -- not a menu of
// things that would refuse them -- and a panel administrator gets everything
// about customers without the machine underneath. The server decides the
// same thing again on every request; this is so the panel reads as one built
// for them rather than one with most of it locked.
//
// `sells` marks a page a reseller has. Everything unmarked is the owner's,
// and `everyone` marks what an administrator gets on top.
const nav = [
  // The owner's alone: an admin has no use for the server dashboard, and
  // its figures come from a route only the owner may read (#13).
  { to: '/', key: 'nav.overview', icon: 'DashboardOutlined', exact: true },
  { to: '/interfaces', key: 'nav.interfaces', icon: 'ImportOutlined' },
  { to: '/clients', key: 'nav.clients', icon: 'TeamOutlined', sells: true, menu: 'clients' },
  // An admin's or a reseller's when the owner ticked it for them, over their
  // own customers and by network; the owner's in full.
  // Operators' API tokens are the owner's on settings/security, beside the
  // panel's own tokens; admins and resellers reach them from operatorNav.
  { to: '/sharing', key: 'nav.sharing', icon: 'EyeOutlined', menu: 'sharing', grant: 'sharing' },
  { to: '/groups', key: 'nav.groups', icon: 'TagsOutlined', sells: true, menu: 'groups' },
  // Two tiers, two pages. Admins is the owner's alone -- no menu grant and no
  // sells flag, so only the owner sees it. Resellers is the owner's and an
  // admin's (the backend narrows it to their own), gated by the resellers
  // page grant for an admin.
  { to: '/admins', key: 'nav.admins', icon: 'SafetyOutlined' },
  { to: '/resellers', key: 'nav.resellers', icon: 'ShopOutlined', menu: 'resellers' },
  // What those operators changed, beside them: the owner's in full. Admins
  // and resellers granted the page reach their own from operatorNav.
  { to: '/activity', key: 'nav.activity', icon: 'ProfileOutlined' },
  { to: '/nodes', key: 'nav.nodes', icon: 'ClusterOutlined' },
  { to: '/hosts', key: 'nav.hosts', icon: 'GlobalOutlined' },
  { to: '/outbounds', key: 'nav.outbounds', icon: 'ExportOutlined' },
  { to: '/routing', key: 'nav.routing', icon: 'SwapOutlined' },
  {
    key: 'nav.settings',
    icon: 'SettingOutlined',
    children: [
      // Exactly the classic panel's five, in its order. An operator who has run one panel
      // should find these where they left them, and a menu that grows an entry
      // every time something is added stops being a place anyone can find
      // anything. The language is chosen on the General page, as it is there,
      // rather than being a line in the menu as well.
      { to: '/settings/general', key: 'settings.tab.general', icon: 'SettingOutlined' },
      { to: '/settings/security', key: 'settings.tab.security', icon: 'SafetyOutlined' },
      { to: '/settings/telegram', key: 'settings.tab.notify', icon: 'MessageOutlined' },
      { to: '/settings/bale', key: 'settings.tab.bale', icon: 'SendOutlined' },
      { to: '/settings/email', key: 'settings.tab.email', icon: 'MailOutlined' },
      { to: '/settings/subscription', key: 'settings.tab.subscription', icon: 'CloudServerOutlined' },
    ],
  },
  {
    // the classic panel's Xray group, for the engine this panel runs instead: the
    // basics, the balancers, DNS and the raw template, then our own
    // generated-config and log pages.
    key: 'nav.engine',
    icon: 'ToolOutlined',
    children: [
      { to: '/engine/basic', key: 'eng.basicTemplate', icon: 'SettingOutlined' },
      { to: '/engine/balancer', key: 'eng.balancers', icon: 'ClusterOutlined' },
      { to: '/engine/dns', key: 'eng.dnsMenu', icon: 'DatabaseOutlined' },
      { to: '/engine/advanced', key: 'eng.advancedTemplate', icon: 'CodeOutlined' },
      { to: '/configs/templates', key: 'nav.configs.templates', icon: 'FileTextOutlined' },
      { to: '/configs/logs', key: 'nav.configs.logs', icon: 'InfoCircleOutlined' },
    ],
  },
  { to: '/api-docs', key: 'nav.api', icon: 'ApiOutlined' },
]

// An admin's and a reseller's menu, in the order that was agreed for them:
// their customers first -- the list, what they have left to sell with -- then what they run, then what the owner granted them. A line
// shows only when it is theirs: a page the owner did not grant, a section
// they have nothing in (tokens with none given or issued), is not there at
// all. The backend refuses the same pages regardless.
const operatorNav = [
  { to: '/clients', key: 'nav.clients', icon: 'TeamOutlined', show: (me, g) => !me.managesResellers || g('clients') },
  { to: '/capacity', key: 'nav.capacity', icon: 'PieChartOutlined', show: (me) => hasCapacity(me) },
  { divider: true },
  { to: '/resellers', key: 'nav.resellers', icon: 'ShopOutlined', show: (me, g) => me.managesResellers && g('resellers') },
  { to: '/groups', key: 'nav.groups', icon: 'TagsOutlined', show: (me, g) => !me.managesResellers || g('groups') },
  { to: '/tokens', key: 'nav.tokens', icon: 'KeyOutlined', show: (me) => hasTokens(me) },
  { divider: true },
  { to: '/sharing', key: 'nav.sharing', icon: 'EyeOutlined', show: (me, g) => g('sharing') },
  { to: '/activity', key: 'nav.activity', icon: 'ProfileOutlined', show: (me, g) => g('activity') },
]

// Whether they have any capacity to show: users given, or tokens.
function hasCapacity(me) {
  return !!(me.userCapacity || hasTokens(me))
}

// The tokens section is theirs when they were given tokens to issue (an
// admin) or hold one (a reseller their admin issued one to).
function hasTokens(me) {
  const tk = me.tokenCapacity
  return !!(tk && (Number(tk.granted) > 0 || Number(tk.held) > 0))
}

// The page's name, from the menu entry it belongs to -- the longest `to`
// the current path starts with, so /clients/12 is Clients and
// /settings/security is Security rather than Settings.
const pageTitle = computed(() => {
  let best = null
  const visit = (items) => {
    for (const item of items) {
      if (item.children) visit(item.children)
      else if (item.to && (route.path === item.to || (item.to !== '/' && route.path.startsWith(item.to + '/')))) {
        if (!best || item.to.length > best.to.length) best = item
      }
    }
  }
  visit(nav)
  visit(operatorNav.filter((item) => item.to && !item.to.includes('?')))
  return best ? t(best.key) : ''
})
// Every tab and every history entry said "W-UI", so ten open tabs were ten
// guesses. The page comes first, where a narrow tab still shows it.
watch(pageTitle, (name) => {
  document.title = name ? `${name} · W-UI` : 'W-UI'
}, { immediate: true })

// What this operator is shown, from what the server said they may reach.
const visibleNav = computed(() => {
  const me = store.admin
  if (!me || me.managesPanel) return nav
  const grants = me.menuIds || []
  const g = (m) => grants.includes(m)
  const items = operatorNav.filter((item) => item.divider || item.show(me, g))
  // A line only between two groups that both have something in them.
  return items.filter((item, i) => !item.divider || (i > 0 && !items[i - 1].divider && i < items.length - 1))
})

// Which collapsible groups are open. openGroups is the whole truth: what is in
// it is drawn open, and nothing else forces a group open behind its back.
//
// A group containing the current page is added to it when the page is arrived
// at (a deep link, a reload, a click elsewhere), so the menu never points
// somewhere else. But the operator may fold it again by hand -- holding it open
// was the bug, the dropdown stayed put after a pick. That fold is remembered in
// `folded`, so the route watcher does not reopen what was just closed; the
// memory is dropped once the page leaves the group, so coming back opens it.
const openGroups = ref(new Set())
const folded = new Set()

function groupHasActive(item) {
  return !!item.children?.some((c) => route.path.startsWith(c.to))
}
function isGroupOpen(item) {
  return openGroups.value.has(item.key)
}
function toggleGroup(item) {
  const next = new Set(openGroups.value)
  if (next.has(item.key)) {
    next.delete(item.key)
    folded.add(item.key)
  } else {
    next.add(item.key)
    folded.delete(item.key)
  }
  openGroups.value = next
}
watch(
  () => route.path,
  () => {
    let next = null
    for (const item of nav) {
      if (!item.children) continue
      if (!groupHasActive(item)) {
        folded.delete(item.key)
      } else if (!folded.has(item.key) && !openGroups.value.has(item.key)) {
        next = next || new Set(openGroups.value)
        next.add(item.key)
      }
    }
    if (next) openGroups.value = next
  },
  { immediate: true },
)

const REPO_URL = 'https://github.com/AbolfazlTafakori/w-ui'
const PINNED_KEY = 'wui.sidebar.pinned'

// The rail is narrow until pointed at. Pinning is a deliberate choice to give
// up the space permanently, so it has to survive a reload — an operator who
// pinned it does not want to pin it again on every visit.
const pinned = ref(false)
const hovered = ref(false)
const drawerOpen = ref(false)

// The progress bar tracks work, not navigation.
//
// Tying it to the router looked right and was wrong: these routes resolve in a
// few milliseconds, so the bar either never appeared or flashed as a glitch.
// What an operator actually waits on is the request the page makes once it is
// mounted. api.js counts those and says when any has been outstanding long
// enough to be worth admitting to.
const working = ref(false)
function onBusy(e) {
  working.value = !!e.detail
}

onMounted(() => {
  window.addEventListener('wui:busy', onBusy)
  try {
    pinned.value = localStorage.getItem(PINNED_KEY) === 'true'
  } catch {
    // Private windows and blocked site data both throw here. A rail that
    // forgets its state is a much smaller problem than a panel that will not
    // render, so this is deliberately swallowed.
  }
  document.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  window.removeEventListener('wui:busy', onBusy)
  document.removeEventListener('click', closeLangOnOutside, true)
})

function togglePinned() {
  pinned.value = !pinned.value
  try {
    localStorage.setItem(PINNED_KEY, String(pinned.value))
  } catch {
    /* see above */
  }
}

const expanded = computed(() => pinned.value || hovered.value)

// On the rail a group opens beside it, as Ant's collapsed submenu popup
// does, rather than in place. Held here so hovering the title and then the
// popup is one visit.
const popup = ref(null) // { item, top }
let popupTimer = null
function showPopup(item, e) {
  if (expanded.value) return
  clearTimeout(popupTimer)
  const r = e.currentTarget.getBoundingClientRect()
  popup.value = { item, top: r.top, left: r.right + 4 }
}
function hidePopup() {
  clearTimeout(popupTimer)
  popupTimer = setTimeout(() => (popup.value = null), 100)
}
function keepPopup() {
  clearTimeout(popupTimer)
}
watch(expanded, (v) => {
  if (v) popup.value = null
})

// The inline submenu opens and closes with Ant's height motion: measured,
// then driven from 0 to that height and back.
function collapseEnter(el) {
  el.style.height = '0px'
  requestAnimationFrame(() => {
    el.style.height = el.scrollHeight + 'px'
  })
}
function collapseAfter(el) {
  el.style.height = ''
}
function collapseLeave(el) {
  el.style.height = el.scrollHeight + 'px'
  requestAnimationFrame(() => {
    el.style.height = '0px'
  })
}

// The docs, in the language the panel is being read in.
const REPO_DOCS = computed(() => 'https://abolfazltafakori.github.io/w-ui/' + (store.locale === 'fa' ? 'fa/' : ''))

function onKeydown(event) {
  if (event.key === 'Escape' && drawerOpen.value) drawerOpen.value = false
}

// The drawer covers the page on a phone, so it must not survive a navigation.
watch(() => router.currentRoute.value.path, () => {
  drawerOpen.value = false
})

// A drawer that scrolls the page behind it reads as a broken overlay.
watch(drawerOpen, (open) => {
  document.body.style.overflow = open ? 'hidden' : ''
})

function isActive(item) {
  const path = router.currentRoute.value.path
  return item.exact ? path === item.to : path.startsWith(item.to)
}

function handleSignOut() {
  signOut()
  router.replace({ name: 'login' })
}

const version = computed(() => store.meta?.version || 'dev')

// A render error anywhere below here would otherwise leave a blank page: Vue
// unmounts the tree it could not render, and the operator is left with nothing
// at all - no message, no navigation, no way to tell a broken panel from a
// broken connection.
const crash = ref(null)

onErrorCaptured((err, _instance, info) => {
  // An error from the API is not a broken page: it is a request that failed,
  // and some handler let it escape. Showing "this page could not be displayed"
  // for "that port is out of range" is worse than the bug it is reporting, so
  // it is surfaced as what it is and the page is left standing.
  if (err?.name === 'ApiError') {
    notify(err.message, 'error')
    console.warn('an API error reached the error boundary; a handler did not catch it', err)
    return false
  }

  crash.value = { message: err?.message || String(err), where: info }
  // Kept in the console too: the message on screen is for the operator, the
  // stack is for whoever they send it to.
  console.error('W-UI render error', err, info)
  return false
})

// Navigating away is the most likely thing to fix a broken view, so a route
// change clears the error rather than trapping the operator on it.
watch(
  () => router.currentRoute.value.fullPath,
  () => {
    crash.value = null
  },
)

function reload() {
  window.location.reload()
}
</script>

<template>
  <div v-if="!signedIn" class="auth-shell">
    <RouterView />
  </div>

  <div v-else class="shell" :class="{ 'rail-pinned': pinned }">
    <!-- Acknowledges the click before the new page has anything to show. -->
    <div v-if="store.navigating || working" class="navbar-progress" role="presentation"></div>

    <!-- Phone: the rail is gone and this is the only way back to the menu. -->
    <button
      class="drawer-handle"
      type="button"
      :aria-label="t('nav.menu')"
      :aria-expanded="drawerOpen"
      @click="drawerOpen = true"
    >
      <AntIcon name="MenuOutlined" />
    </button>

    <aside
      class="sidebar"
      :class="{ expanded }"
      @mouseenter="hovered = true"
      @mouseleave="hovered = false"
    >
      <!-- Their brand row: the name, and with the rail open the pin, the docs
           and the theme. The name toggles the pin too, for a screen with no
           pointer to hover with. -->
      <div class="sider-brand">
        <button class="brand-block" type="button" :aria-expanded="expanded" :title="pinned ? t('nav.unpin') : t('nav.pin')" @click="togglePinned">
          <span class="brand-text">{{ expanded ? t('app.name') : 'W' }}</span>
        </button>
        <div v-if="expanded" class="brand-actions">
          <button class="sidebar-pin" type="button" :class="{ on: pinned }" :aria-pressed="pinned" :title="pinned ? t('nav.unpin') : t('nav.pin')" @click="togglePinned">
            <AntIcon :name="pinned ? 'PushpinFilled' : 'PushpinOutlined'" />
          </button>
          <a class="sidebar-docs" :href="REPO_DOCS" target="_blank" rel="noopener noreferrer" :title="t('nav.docs')" :aria-label="t('nav.docs')"><AntIcon name="ReadOutlined" /></a>
          <button class="sidebar-theme-cycle" type="button" :title="t('nav.theme')" :aria-label="t('nav.theme')" @click="cycleTheme">
            <AntIcon :name="themeMode === 'light' ? 'SunOutlined' : themeMode === 'dark' ? 'MoonOutlined' : 'MoonFilled'" />
          </button>
          <button v-if="localeList.length > 1" class="sidebar-lang lang-trigger" type="button" :title="t('settings.language')" :aria-label="t('settings.language')" :aria-expanded="langOpen" @click.stop="toggleLang">
            <AntIcon name="TranslationOutlined" />
          </button>
        </div>
      </div>

      <!-- Their inline Menu: items, and two submenus that open in place. -->
      <ul class="amenu-inline sider-nav" role="menu">
        <template v-for="(item, i) in visibleNav" :key="item.key || item.to || 'line' + i">
          <li v-if="item.divider" class="amenu-divider" role="separator"></li>
          <li v-else-if="!item.children" role="none">
            <RouterLink :to="item.to" class="amenu-item" :class="{ selected: isActive(item) }" role="menuitem" :title="expanded ? '' : t(item.key)">
              <AntIcon :name="item.icon" />
              <span class="amenu-title">{{ t(item.key) }}</span>
            </RouterLink>
          </li>
          <li v-else class="amenu-submenu" :class="{ open: isGroupOpen(item) && expanded, active: groupHasActive(item) }" role="none" @mouseenter="showPopup(item, $event)" @mouseleave="hidePopup">
            <button type="button" class="amenu-submenu-title" :aria-expanded="isGroupOpen(item)" :title="expanded ? '' : t(item.key)" @click="toggleGroup(item)">
              <AntIcon :name="item.icon" />
              <span class="amenu-title">{{ t(item.key) }}</span>
              <i class="amenu-submenu-arrow"></i>
            </button>
            <Transition name="amenu-collapse" @enter="collapseEnter" @after-enter="collapseAfter" @leave="collapseLeave">
              <ul v-if="isGroupOpen(item) && expanded" class="amenu-sub" role="menu">
                <li v-for="child in item.children" :key="child.to" role="none">
                  <RouterLink :to="child.to" class="amenu-item" :class="{ selected: route.path.startsWith(child.to) }" role="menuitem">
                    <AntIcon :name="child.icon" />
                    <span class="amenu-title">{{ t(child.key) }}</span>
                  </RouterLink>
                </li>
              </ul>
            </Transition>
          </li>
        </template>
      </ul>

      <ul class="amenu-inline sider-utility" role="menu">
        <li role="none">
          <button class="amenu-item" type="button" role="menuitem" :title="expanded ? '' : `${t('auth.signOut')} — ${store.admin?.username}`" @click="handleSignOut">
            <AntIcon name="LogoutOutlined" />
            <span class="amenu-title">{{ t('auth.signOut') }}</span>
          </button>
        </li>
      </ul>

      <div class="sider-footer">
        <a class="sider-version" :href="REPO_URL" target="_blank" rel="noopener noreferrer" :title="`W-UI ${version}`">
          <AntIcon name="GithubOutlined" />
          <span v-if="expanded" class="sider-version-text">{{ version }}</span>
        </a>
      </div>
    </aside>

    <!-- A group's children beside the rail while it is collapsed. -->
    <Teleport to="body">
      <ul v-if="popup && !expanded" class="amenu-popup" role="menu" :style="{ top: popup.top + 'px', left: popup.left + 'px' }" @mouseenter="keepPopup" @mouseleave="hidePopup">
        <li v-for="child in popup.item.children" :key="child.to" role="none">
          <RouterLink :to="child.to" class="amenu-item" :class="{ selected: route.path.startsWith(child.to) }" role="menuitem" @click="popup = null">
            <AntIcon :name="child.icon" />
            <span class="amenu-title">{{ t(child.key) }}</span>
          </RouterLink>
        </li>
      </ul>
    </Teleport>

    <!-- Language menu, on the body so the rail's clipped header cannot cut it
         off, placed against the button that opened it. -->
    <Teleport to="body">
      <div v-if="langOpen" class="amenu lang-float" role="menu" :style="{ top: langPos.top + 'px', insetInlineEnd: langPos.right + 'px' }">
        <button v-for="l in localeList" :key="l" class="amenu-item" :class="{ selected: l === store.locale }" type="button" role="menuitem" @click="pickLocale(l)">
          <span aria-hidden="true">{{ localeFlag(l) }}</span><span>{{ localeName(l) }}</span>
        </button>
      </div>
    </Teleport>

    <!-- Phone drawer: their Drawer, with the same menu laid out at 48px rows. -->
    <Transition name="drawer">
      <div v-if="drawerOpen" class="drawer-scrim" @click="drawerOpen = false">
        <aside class="drawer" role="dialog" aria-modal="true" @click.stop>
          <div class="drawer-header">
            <span class="brand-block"><span class="brand-text">{{ t('app.name') }}</span></span>
            <div class="drawer-header-actions">
              <a class="sidebar-docs" :href="REPO_DOCS" target="_blank" rel="noopener noreferrer" :title="t('nav.docs')"><AntIcon name="ReadOutlined" /></a>
              <button class="sidebar-theme-cycle" type="button" :title="t('nav.theme')" @click="cycleTheme">
                <AntIcon :name="themeMode === 'light' ? 'SunOutlined' : themeMode === 'dark' ? 'MoonOutlined' : 'MoonFilled'" />
              </button>
              <button v-if="localeList.length > 1" class="sidebar-theme-cycle lang-trigger" type="button" :title="t('settings.language')" :aria-label="t('settings.language')" :aria-expanded="langOpen" @click.stop="toggleLang">
                <AntIcon name="TranslationOutlined" />
              </button>
              <button class="drawer-close" type="button" :aria-label="t('common.close')" @click="drawerOpen = false"><AntIcon name="CloseOutlined" /></button>
            </div>
          </div>

          <ul class="amenu-inline drawer-menu" role="menu">
            <template v-for="item in visibleNav" :key="item.key || item.to">
              <li v-if="!item.children" role="none">
                <RouterLink :to="item.to" class="amenu-item" :class="{ selected: isActive(item) }" role="menuitem">
                  <AntIcon :name="item.icon" />
                  <span class="amenu-title">{{ t(item.key) }}</span>
                </RouterLink>
              </li>
              <li v-else class="amenu-submenu" :class="{ open: isGroupOpen(item), active: groupHasActive(item) }" role="none">
                <button type="button" class="amenu-submenu-title" :aria-expanded="isGroupOpen(item)" @click="toggleGroup(item)">
                  <AntIcon :name="item.icon" />
                  <span class="amenu-title">{{ t(item.key) }}</span>
                  <i class="amenu-submenu-arrow"></i>
                </button>
                <Transition name="amenu-collapse" @enter="collapseEnter" @after-enter="collapseAfter" @leave="collapseLeave">
                  <ul v-if="isGroupOpen(item)" class="amenu-sub" role="menu">
                    <li v-for="child in item.children" :key="child.to" role="none">
                      <RouterLink :to="child.to" class="amenu-item" :class="{ selected: route.path.startsWith(child.to) }" role="menuitem">
                        <AntIcon :name="child.icon" />
                        <span class="amenu-title">{{ t(child.key) }}</span>
                      </RouterLink>
                    </li>
                  </ul>
                </Transition>
              </li>
            </template>
          </ul>

          <ul class="amenu-inline drawer-utility" role="menu">
            <li role="none">
              <button class="amenu-item" type="button" role="menuitem" @click="handleSignOut">
                <AntIcon name="LogoutOutlined" />
                <span class="amenu-title">{{ t('auth.signOut') }}</span>
              </button>
            </li>
          </ul>

          <div class="drawer-footer">
            <a class="sider-version" :href="REPO_URL" target="_blank" rel="noopener noreferrer">
              <AntIcon name="GithubOutlined" />
              <span class="sider-version-text">{{ version }}</span>
            </a>
          </div>
        </aside>
      </div>
    </Transition>

    <main class="main">
      <!-- The page's name, for a screen reader: pages here have no visible
           title -- the menu shows where you are -- and without one there is
           nothing to jump to, and nothing that says which page opened. -->
      <h1 v-if="pageTitle" class="sr-only">{{ pageTitle }}</h1>
      <div
        v-if="store.admin && store.meta && !store.meta.enforcementActive"
        class="notice warn"
        role="status"
      >
        <Icon name="alert" :size="15" />
        <span>{{ t('enforcement.unavailable') }}</span>
      </div>
      <ProblemsBanner v-if="store.admin" />

      <!-- The navigation stays up, so this is a broken page rather than a
           broken panel and there is somewhere to go from here. -->
      <section v-if="crash" class="card error-state" role="alert">
        <span class="error-mark"><Icon name="alert" :size="20" /></span>
        <h2>{{ t('error.pageBroke') }}</h2>
        <p class="error-detail">{{ crash.message }}</p>
        <p class="muted small">{{ crash.where }}</p>
        <div class="error-actions">
          <button class="btn" @click="reload">
            <Icon name="refresh" :size="15" />
            <span>{{ t('error.reload') }}</span>
          </button>
          <RouterLink to="/" class="btn ghost">{{ t('nav.overview') }}</RouterLink>
        </div>
      </section>

      <!-- One page gives way to the next rather than replacing it in a frame.
           Keyed on the path so it runs on navigation and not on a query change,
           which is what a filter or a page number is: re-animating the whole
           view every time somebody types in a search box would be motion for
           its own sake.

           The key alone does this. A <Transition mode="out-in"> was tried and
           removed: it holds the new page back until the old one has finished
           leaving, and a second navigation arriving during that wait left the
           panel showing nothing at all, permanently. An animation is not worth
           a blank screen, and the key gives the same entrance without the
           coordination that can get stuck. -->
      <RouterView v-else v-slot="{ Component }">
        <component :is="Component" :key="route.path" />
      </RouterView>
    </main>
  </div>

  <Transition name="fade">
    <div v-if="store.toast" class="toast" :class="store.toast.kind" role="status">
      {{ store.toast.message }}
    </div>
  </Transition>
</template>

<style scoped>
/* The sign-in screen paints its own full-viewport background, so the shell
   only has to stay out of its way. */
.auth-shell {
  min-height: 100%;
}

/* Language switcher. The trigger carries the same look as the theme toggle
   beside it; the menu itself is teleported to the body (.lang-float) so the
   rail's clipped header cannot cut it off. */
.sidebar-lang {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  padding: 0;
  border: none;
  border-radius: 50%;
  background: transparent;
  color: var(--muted);
  font-size: 16px;
  cursor: pointer;
  transition:
    background-color 0.2s,
    transform 0.15s,
    color 0.2s;
}
.sidebar-lang:hover,
.sidebar-lang:focus-visible {
  background-color: color-mix(in srgb, var(--accent) 12%, transparent);
  color: var(--accent-text);
  transform: scale(1.08);
  outline: none;
}
.lang-float {
  position: fixed;
  z-index: 2000;
  min-width: 150px;
  padding: 4px;
  box-shadow: var(--shadow-2, 0 6px 20px rgba(0, 0, 0, 0.18));
}
.lang-float .amenu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
}
.lang-float .amenu-item.selected {
  color: var(--accent-text);
  background: var(--accent-soft);
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.drawer-enter-active,
.drawer-leave-active {
  transition: opacity 0.2s ease;
}
.drawer-enter-active .drawer,
.drawer-leave-active .drawer {
  transition: transform 0.22s ease;
}
.drawer-enter-from,
.drawer-leave-to {
  opacity: 0;
  /* A transition only advances while the tab is visible. Open the drawer, switch
     tabs, come back, and the leave can be left half-finished — an invisible
     full-screen scrim that swallows every click on the page. Making the
     invisible states transparent to the pointer keeps that harmless. */
  pointer-events: none;
}
.drawer-enter-from .drawer,
.drawer-leave-to .drawer {
  transform: translateX(-100%);
}
[dir='rtl'] .drawer-enter-from .drawer,
[dir='rtl'] .drawer-leave-to .drawer {
  transform: translateX(100%);
}
</style>
