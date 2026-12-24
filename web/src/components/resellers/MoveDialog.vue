<script setup>
// Moving a reseller, customers and all, under another admin or back to
// being directly the owner's. What it would do is asked of the server as a
// dry run, so what is said before the button is what pressing it does, and
// a move the server would refuse cannot be pressed.
import { computed, ref, watch } from 'vue'
import { api } from '../../lib/api.js'
import { store, t, tn, notify } from '../../lib/store.js'
import { bytes } from '../../lib/format.js'
import { moveChoices } from '../../lib/resellers/rows.js'
import AntIcon from '../AntIcon.vue'
import HelpTip from '../HelpTip.vue'
import SearchSelect from '../SearchSelect.vue'
import Toggle from '../Toggle.vue'

const props = defineProps({
  reseller: { type: Object, required: true },
  operators: { type: Array, required: true },
})
const emit = defineEmits(['close', 'done'])

const options = computed(() => moveChoices(props.reseller, props.operators))
const to = ref(null)
const carry = ref(false)
const busy = ref(false)

const preview = ref(null)
const refusal = ref('')
let seq = 0
async function ask() {
  const n = ++seq
  preview.value = null
  refusal.value = ''
  if (to.value === null) return
  try {
    const res = await api.moveAdmin(props.reseller.id, { to: to.value, carryUsage: carry.value, dryRun: true })
    if (n === seq) preview.value = res
  } catch (err) {
    if (n === seq) refusal.value = err.message
  }
}
watch([to, carry], ask)
// Nothing is counted to the owner, who has no ceiling.
watch(to, (v) => { if (v === 0) carry.value = false })

const nameOf = (id) => props.operators.find((a) => a.id === id)?.username || `#${id}`

async function submit() {
  if (!preview.value) return
  busy.value = true
  try {
    await api.moveAdmin(props.reseller.id, { to: to.value, carryUsage: carry.value })
    notify(t('admins.move.done', { name: props.reseller.username }), 'success')
    emit('done')
  } catch (err) {
    notify(err.message, 'error')
    ask()
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="amodal-backdrop centered" @click.self="emit('close')">
    <div class="amodal" role="dialog" aria-modal="true" aria-labelledby="mv-title">
      <div class="amodal-head">
        <h2 id="mv-title" class="amodal-title">{{ t('admins.move.title') }}</h2>
        <button class="amodal-close" :aria-label="t('action.cancel')" @click="emit('close')"><AntIcon name="CloseOutlined" /></button>
      </div>
      <div class="amodal-body mv-body">
        <p class="mv-target">
          {{ t('admins.reseller') }}: <b class="ltr">{{ reseller.username }}</b>
          · {{ reseller.parentAdminId ? t('admins.under', { name: nameOf(reseller.parentAdminId) }) : t('admins.move.direct') }}
        </p>

        <div class="aform-item">
          <label class="aform-label" for="mv-to">{{ t('admins.move.to') }} <HelpTip :text="t('admins.move.hint')" /></label>
          <SearchSelect id="mv-to" v-model="to" :options="options" :placeholder="t('admins.move.choose')" :search-placeholder="t('owner.search')" />
        </div>

        <label v-if="to" class="perm-item">
          <div class="perm-meta">
            <div class="perm-title">{{ t('owner.carry') }}</div>
            <div class="perm-desc">{{ t('owner.carryHint') }}</div>
          </div>
          <Toggle v-model="carry" :label="t('owner.carry')" />
        </label>

        <div v-if="refusal" class="aalert with-desc warning" role="alert">
          <div class="aalert-body"><span class="aalert-desc">{{ refusal }}</span></div>
        </div>
        <div v-else class="aalert with-desc info" role="status">
          <div class="aalert-body">
            <span v-if="!preview" class="aalert-desc">{{ t('admins.move.keeps') }}</span>
            <ul v-else class="aalert-desc mv-list" dir="auto">
              <li>{{ tn('owner.willMove', preview.customers) }}. {{ t('admins.move.keeps') }}</li>
              <li v-if="preview.unitsTaken">{{ tn('owner.takes', preview.unitsTaken).replace('{who}', nameOf(to)) }}</li>
              <li v-if="preview.unitsReturned">{{ tn('admins.move.returns', preview.unitsReturned).replace('{who}', nameOf(reseller.parentAdminId)) }}</li>
              <li v-if="preview.carriedBytes">{{ t('owner.carries', { b: bytes(preview.carriedBytes, store.locale) }) }}</li>
              <li v-if="preview.userMode">{{ t('cap.modeLabel') }}: {{ preview.userMode === 'consumable' ? t('cap.mode.consumable') : t('cap.mode.open') }}</li>
              <li v-if="preview.serversOutside">{{ tn('admins.move.servers', preview.serversOutside).replace('{who}', nameOf(to)) }}</li>
            </ul>
          </div>
        </div>
      </div>
      <div class="amodal-foot">
        <button class="abtn" type="button" @click="emit('close')">{{ t('action.cancel') }}</button>
        <button class="abtn primary" type="button" :disabled="busy || !preview" @click="submit">
          <AntIcon v-if="busy" name="LoadingOutlined" class="spin" />
          <span>{{ t('owner.move') }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.mv-body { display: flex; flex-direction: column; gap: 12px; }
.mv-body .aform-item { margin-bottom: 0; }
.mv-target { margin: 0; font-size: 13px; color: var(--muted); }
.mv-list { margin: 0; padding-inline-start: 16px; }
.mv-list li + li { margin-top: 4px; }
.perm-item {
  display: flex; align-items: center; gap: 16px;
  padding: 12px 14px;
  border: 1px solid var(--line-soft); border-radius: 8px;
  background: var(--surface-2, transparent);
  cursor: pointer;
}
.perm-meta { flex: 1 1 auto; min-width: 0; }
.perm-title { font-size: 14px; font-weight: 500; color: var(--ink); }
.perm-desc { margin-top: 2px; font-size: 12px; color: var(--faint); line-height: 1.5; }
.anticon.spin { animation: aspin 1s linear infinite; }
@keyframes aspin { to { transform: rotate(360deg); } }
</style>
