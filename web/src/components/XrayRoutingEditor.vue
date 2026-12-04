<script setup>
// The per-inbound routing editor, shown when a native xray inbound is set to
// "This inbound's own" routing. It edits one model.XrayRouting: a domain
// strategy, an ordered list of rules (the first that matches a flow decides,
// the rest go direct), the operator's own outbounds a rule can name beyond the
// built-in "direct" and "block", and an optional DNS block.
//
// It writes a finished XrayRouting back through v-model, never an invalid one:
// a list field becomes an array only of its non-empty entries, and an
// outbound's raw settings are parsed to an object before they are kept, so a
// half-typed JSON buffer shows an inline error here rather than reaching the
// server. The inbound sets its own tag, so there is no user or inbound-tag
// selector to get wrong; those belong to the panel-wide policy.
import { reactive, ref, watch } from 'vue'
import { t } from '../lib/store.js'
import AntIcon from './AntIcon.vue'

const props = defineProps({
  modelValue: { type: Object, default: () => ({}) },
})
const emit = defineEmits(['update:modelValue'])

const DOMAIN_STRATEGIES = ['AsIs', 'IPIfNonMatch', 'IPOnDemand']
const QUERY_STRATEGIES = ['', 'UseIP', 'UseIPv4', 'UseIPv6']
const NETWORKS = ['', 'tcp', 'udp', 'tcp,udp']
const PROTOCOLS = ['http', 'tls', 'quic', 'bittorrent']
// The outbound protocols the panel lets an operator add, mirroring the set the
// server validates against. "direct" and "block" are built in and are not here.
const OUTBOUND_PROTOS = ['freedom', 'blackhole', 'dns', 'vless', 'vmess', 'trojan', 'shadowsocks', 'socks', 'http', 'wireguard', 'loopback']

// A comma- or newline-separated field as a trimmed list.
const toList = (s) => (s || '').split(/[\n,]+/).map((x) => x.trim()).filter(Boolean)
const fromList = (a) => (a || []).join(', ')
const prettyJson = (v) => (v && Object.keys(v).length ? JSON.stringify(v, null, 2) : '')

// The editor's own shape, read once from the stored routing. Rules and
// outbounds keep their selectors as text the operator types; the JSON of an
// outbound is a text buffer with its own parse error beside it.
const r = props.modelValue || {}
const state = reactive({
  domainStrategy: r.domainStrategy || 'AsIs',
  rules: (r.rules || []).map(ruleForm),
  outbounds: (r.outbounds || []).map(outboundForm),
  dns: {
    servers: fromList(r.dns?.servers),
    queryStrategy: r.dns?.queryStrategy || '',
    hosts: hostsText(r.dns?.hosts),
  },
})
const showOutbounds = ref(state.outbounds.length > 0)
const showDns = ref(!!(r.dns && (r.dns.servers?.length || r.dns.queryStrategy || r.dns.hosts)))

function ruleForm(rule) {
  return {
    outboundTag: rule.outboundTag || 'direct',
    network: rule.network || '',
    domain: fromList(rule.domain),
    ip: fromList(rule.ip),
    source: fromList(rule.source),
    port: rule.port || '',
    sourcePort: rule.sourcePort || '',
    protocol: [...(rule.protocol || [])],
  }
}

function outboundForm(ob) {
  return {
    tag: ob.tag || '',
    protocol: ob.protocol || 'freedom',
    settings: prettyJson(ob.settings),
    stream: prettyJson(ob.streamSettings || ob.stream),
    settingsErr: false,
    streamErr: false,
  }
}

// "name address" lines <-> a hosts map.
function hostsText(hosts) {
  if (!hosts) return ''
  return Object.entries(hosts).map(([k, v]) => `${k} ${v}`).join('\n')
}
function parseHosts(text) {
  const out = {}
  for (const line of (text || '').split('\n')) {
    const [name, ...rest] = line.trim().split(/\s+/)
    if (name && rest.length) out[name] = rest.join(' ')
  }
  return out
}

// The tags a rule may send traffic to: the two built-ins, plus every operator
// outbound that has a tag.
function outboundTags() {
  const tags = ['direct', 'block']
  for (const ob of state.outbounds) {
    const tag = (ob.tag || '').trim()
    if (tag && !tags.includes(tag)) tags.push(tag)
  }
  return tags
}
function tagLabel(tag) {
  if (tag === 'direct') return t('xrayRoute.builtinDirect')
  if (tag === 'block') return t('xrayRoute.builtinBlock')
  return tag
}

function addRule() {
  state.rules.push(ruleForm({}))
}
function removeRule(i) {
  state.rules.splice(i, 1)
}
function moveRule(i, delta) {
  const j = i + delta
  if (j < 0 || j >= state.rules.length) return
  const next = [...state.rules]
  ;[next[i], next[j]] = [next[j], next[i]]
  state.rules = next
}
function toggleProtocol(rule, p) {
  const at = rule.protocol.indexOf(p)
  if (at === -1) rule.protocol.push(p)
  else rule.protocol.splice(at, 1)
}

function addOutbound() {
  state.outbounds.push(outboundForm({}))
}
function removeOutbound(i) {
  state.outbounds.splice(i, 1)
}

// A JSON buffer parsed to an object, or null; the empty buffer is a clean null
// (no settings), a bad one keeps the error flag so it is not silently dropped.
function parseObject(text, onErr) {
  const s = (text || '').trim()
  if (!s) {
    onErr(false)
    return null
  }
  try {
    const v = JSON.parse(s)
    if (v && typeof v === 'object' && !Array.isArray(v)) {
      onErr(false)
      return v
    }
  } catch {
    // fall through
  }
  onErr(true)
  return null
}

// Build the stored XrayRouting from the editor's shape, dropping every empty
// field so an inbound that sets little stores little.
function build() {
  const out = {}
  if (state.domainStrategy && state.domainStrategy !== 'AsIs') out.domainStrategy = state.domainStrategy

  const outbounds = []
  for (const ob of state.outbounds) {
    const tag = (ob.tag || '').trim()
    if (!tag) continue
    const entry = { tag, protocol: ob.protocol || 'freedom' }
    const settings = parseObject(ob.settings, (e) => (ob.settingsErr = e))
    if (settings) entry.settings = settings
    const stream = parseObject(ob.stream, (e) => (ob.streamErr = e))
    if (stream) entry.streamSettings = stream
    outbounds.push(entry)
  }
  if (outbounds.length) out.outbounds = outbounds

  const rules = []
  for (const rule of state.rules) {
    if (!rule.outboundTag) continue
    const entry = { outboundTag: rule.outboundTag }
    const domain = toList(rule.domain)
    if (domain.length) entry.domain = domain
    const ip = toList(rule.ip)
    if (ip.length) entry.ip = ip
    const source = toList(rule.source)
    if (source.length) entry.source = source
    if (rule.port.trim()) entry.port = rule.port.trim()
    if (rule.sourcePort.trim()) entry.sourcePort = rule.sourcePort.trim()
    if (rule.network) entry.network = rule.network
    if (rule.protocol.length) entry.protocol = [...rule.protocol]
    rules.push(entry)
  }
  if (rules.length) out.rules = rules

  const dns = {}
  const servers = toList(state.dns.servers)
  if (servers.length) dns.servers = servers
  if (state.dns.queryStrategy) dns.queryStrategy = state.dns.queryStrategy
  const hosts = parseHosts(state.dns.hosts)
  if (Object.keys(hosts).length) dns.hosts = hosts
  if (Object.keys(dns).length) out.dns = dns

  return out
}

watch(state, () => emit('update:modelValue', build()), { deep: true })
</script>

<template>
  <div class="xr-editor">
    <div class="aform-item">
      <label class="aform-label" for="xr-ds">{{ t('xrayRoute.domainStrategy') }}</label>
      <div class="aselect has-ic">
        <span class="in-ic ok"><AntIcon name="GlobalOutlined" /></span>
        <select id="xr-ds" v-model="state.domainStrategy">
          <option v-for="s in DOMAIN_STRATEGIES" :key="s" :value="s">{{ s }}</option>
        </select>
      </div>
      <p class="field-hint">{{ t(`xrayRoute.domainStrategyHint.${state.domainStrategy}`) }}</p>
    </div>

    <!-- Rules: order decides, the first match wins; what matches none goes
         direct. -->
    <div class="xr-section">
      <div class="xr-section-head">
        <span class="xr-section-title"><AntIcon name="ShareAltOutlined" />{{ t('xrayRoute.rules') }}</span>
        <button type="button" class="abtn sm" @click="addRule"><AntIcon name="PlusOutlined" />{{ t('xrayRoute.addRule') }}</button>
      </div>

      <p v-if="!state.rules.length" class="xr-empty">{{ t('xrayRoute.noRules') }}</p>

      <div v-for="(rule, i) in state.rules" :key="i" class="xr-rule">
        <div class="xr-rule-head">
          <span class="xr-rule-num">#{{ i + 1 }}</span>
          <div class="xr-rule-acts">
            <button type="button" class="act round" :disabled="i === 0" :aria-label="t('xrayRoute.moveUp')" :title="t('xrayRoute.moveUp')" @click="moveRule(i, -1)"><AntIcon name="UpOutlined" /></button>
            <button type="button" class="act round" :disabled="i === state.rules.length - 1" :aria-label="t('xrayRoute.moveDown')" :title="t('xrayRoute.moveDown')" @click="moveRule(i, 1)"><AntIcon name="DownOutlined" /></button>
            <button type="button" class="act round danger" :aria-label="t('action.delete')" :title="t('action.delete')" @click="removeRule(i)"><AntIcon name="DeleteOutlined" /></button>
          </div>
        </div>

        <div class="arow16">
          <div class="acol12">
            <div class="aform-item">
              <label class="aform-label">{{ t('xrayRoute.outbound') }}</label>
              <div class="aselect has-ic">
                <span class="in-ic ok"><AntIcon name="ExportOutlined" /></span>
                <select v-model="rule.outboundTag">
                  <option v-for="tag in outboundTags()" :key="tag" :value="tag">{{ tagLabel(tag) }}</option>
                </select>
              </div>
            </div>
          </div>
          <div class="acol12">
            <div class="aform-item">
              <label class="aform-label">{{ t('xrayRoute.network') }}</label>
              <div class="aselect has-ic">
                <span class="in-ic ok"><AntIcon name="ApiOutlined" /></span>
                <select v-model="rule.network">
                  <option v-for="n in NETWORKS" :key="n" :value="n">{{ n || t('xrayRoute.anyNetwork') }}</option>
                </select>
              </div>
            </div>
          </div>
        </div>

        <div class="arow16">
          <div class="acol12">
            <div class="aform-item">
              <label class="aform-label">{{ t('xrayRoute.domain') }}</label>
              <label class="ainput block"><input v-model="rule.domain" class="ltr" autocomplete="off" spellcheck="false" placeholder="geosite:ads, domain:example.com" /></label>
            </div>
          </div>
          <div class="acol12">
            <div class="aform-item">
              <label class="aform-label">{{ t('xrayRoute.ip') }}</label>
              <label class="ainput block"><input v-model="rule.ip" class="ltr" autocomplete="off" spellcheck="false" placeholder="geoip:ir, 10.0.0.0/8" /></label>
            </div>
          </div>
        </div>

        <div class="arow16">
          <div class="acol12">
            <div class="aform-item">
              <label class="aform-label">{{ t('xrayRoute.source') }}</label>
              <label class="ainput block"><input v-model="rule.source" class="ltr" autocomplete="off" spellcheck="false" placeholder="10.90.0.0/16" /></label>
            </div>
          </div>
          <div class="acol6">
            <div class="aform-item">
              <label class="aform-label">{{ t('xrayRoute.port') }}</label>
              <label class="ainput block"><input v-model="rule.port" class="ltr" autocomplete="off" spellcheck="false" placeholder="443" /></label>
            </div>
          </div>
          <div class="acol6">
            <div class="aform-item">
              <label class="aform-label">{{ t('xrayRoute.sourcePort') }}</label>
              <label class="ainput block"><input v-model="rule.sourcePort" class="ltr" autocomplete="off" spellcheck="false" placeholder="1000-2000" /></label>
            </div>
          </div>
        </div>

        <div class="aform-item">
          <label class="aform-label">{{ t('xrayRoute.protocol') }}</label>
          <div class="xr-protos">
            <button
              v-for="p in PROTOCOLS"
              :key="p"
              type="button"
              class="atag xr-proto"
              :class="{ on: rule.protocol.includes(p) }"
              @click="toggleProtocol(rule, p)"
            >{{ p }}</button>
          </div>
          <p class="field-hint">{{ t('xrayRoute.protocolHint') }}</p>
        </div>
      </div>
    </div>

    <!-- Outbounds: the operator's own places traffic can be sent, named by a
         rule above. Each carries xray-native settings JSON. -->
    <div class="xr-section">
      <div class="xr-section-head">
        <span class="xr-section-title"><AntIcon name="DeploymentUnitOutlined" />{{ t('xrayRoute.outbounds') }}</span>
        <button type="button" class="abtn sm text" @click="showOutbounds = !showOutbounds">
          {{ showOutbounds ? t('xrayRoute.hide') : t('xrayRoute.show') }}
          <AntIcon :name="showOutbounds ? 'UpOutlined' : 'DownOutlined'" />
        </button>
      </div>

      <template v-if="showOutbounds">
        <p class="field-hint xr-section-hint">{{ t('xrayRoute.outboundsHint') }}</p>
        <button type="button" class="abtn sm xr-add" @click="addOutbound"><AntIcon name="PlusOutlined" />{{ t('xrayRoute.addOutbound') }}</button>

        <div v-for="(ob, i) in state.outbounds" :key="i" class="xr-rule">
          <div class="xr-rule-head">
            <span class="xr-rule-num">#{{ i + 1 }}</span>
            <div class="xr-rule-acts">
              <button type="button" class="act round danger" :aria-label="t('action.delete')" :title="t('action.delete')" @click="removeOutbound(i)"><AntIcon name="DeleteOutlined" /></button>
            </div>
          </div>
          <div class="arow16">
            <div class="acol12">
              <div class="aform-item">
                <label class="aform-label">{{ t('xrayRoute.tag') }}</label>
                <label class="ainput block"><input v-model="ob.tag" class="ltr" autocomplete="off" spellcheck="false" placeholder="proxy" /></label>
              </div>
            </div>
            <div class="acol12">
              <div class="aform-item">
                <label class="aform-label">{{ t('xrayRoute.outboundProtocol') }}</label>
                <div class="aselect has-ic">
                  <span class="in-ic ok"><AntIcon name="ApiOutlined" /></span>
                  <select v-model="ob.protocol">
                    <option v-for="p in OUTBOUND_PROTOS" :key="p" :value="p">{{ p }}</option>
                  </select>
                </div>
              </div>
            </div>
          </div>
          <div class="aform-item">
            <label class="aform-label">{{ t('xrayRoute.settings') }}</label>
            <textarea v-model="ob.settings" class="xr-json" :class="{ invalid: ob.settingsErr }" rows="4" spellcheck="false" placeholder='{ "servers": [ ... ] }'></textarea>
            <p v-if="ob.settingsErr" class="field-error">{{ t('xrayRoute.badJson') }}</p>
          </div>
          <div class="aform-item">
            <label class="aform-label">{{ t('xrayRoute.stream') }}</label>
            <textarea v-model="ob.stream" class="xr-json" :class="{ invalid: ob.streamErr }" rows="3" spellcheck="false" placeholder='{ "network": "tcp" }'></textarea>
            <p v-if="ob.streamErr" class="field-error">{{ t('xrayRoute.badJson') }}</p>
          </div>
        </div>
      </template>
    </div>

    <!-- DNS: this inbound's own resolver. Empty leaves xray's default. -->
    <div class="xr-section">
      <div class="xr-section-head">
        <span class="xr-section-title"><AntIcon name="GlobalOutlined" />{{ t('xrayRoute.dns') }}</span>
        <button type="button" class="abtn sm text" @click="showDns = !showDns">
          {{ showDns ? t('xrayRoute.hide') : t('xrayRoute.show') }}
          <AntIcon :name="showDns ? 'UpOutlined' : 'DownOutlined'" />
        </button>
      </div>
      <template v-if="showDns">
        <div class="aform-item">
          <label class="aform-label">{{ t('xrayRoute.dnsServers') }}</label>
          <label class="ainput block"><input v-model="state.dns.servers" class="ltr" autocomplete="off" spellcheck="false" placeholder="1.1.1.1, https://dns.google/dns-query" /></label>
          <p class="field-hint">{{ t('xrayRoute.dnsServersHint') }}</p>
        </div>
        <div class="aform-item">
          <label class="aform-label">{{ t('xrayRoute.queryStrategy') }}</label>
          <div class="aselect has-ic">
            <span class="in-ic ok"><AntIcon name="ApiOutlined" /></span>
            <select v-model="state.dns.queryStrategy">
              <option v-for="q in QUERY_STRATEGIES" :key="q" :value="q">{{ q || t('xrayRoute.queryDefault') }}</option>
            </select>
          </div>
        </div>
        <div class="aform-item">
          <label class="aform-label">{{ t('xrayRoute.hosts') }}</label>
          <textarea v-model="state.dns.hosts" class="xr-json" rows="3" spellcheck="false" placeholder="dns.google 8.8.8.8"></textarea>
          <p class="field-hint">{{ t('xrayRoute.hostsHint') }}</p>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.xr-editor { margin-top: 4px; }

.arow16 { display: grid; grid-template-columns: repeat(24, minmax(0, 1fr)); margin-inline: -8px; }
.arow16 > [class^='acol'] { padding-inline: 8px; min-width: 0; }
.acol12 { grid-column: span 12; }
.acol6 { grid-column: span 6; }
@media (max-width: 768px) {
  .acol12, .acol6 { grid-column: 1 / -1; }
}

.field-hint { margin: 5px 0 0; font-size: 11px; line-height: 15px; color: var(--faint); }
html[lang='fa'] .field-hint { unicode-bidi: plaintext; }
.field-error { margin: 4px 0 0; font-size: 12px; color: var(--bad); }

.xr-section { margin-top: 18px; }
.xr-section-head {
  display: flex; align-items: center; justify-content: space-between;
  margin-bottom: 10px;
}
.xr-section-title {
  display: inline-flex; align-items: center; gap: 8px;
  font-size: 11px; font-weight: 600; letter-spacing: 0.06em; text-transform: uppercase;
  color: var(--faint);
}
.xr-section-title .anticon { color: var(--accent-text); font-size: 14px; }
.xr-section-hint { margin: 0 0 10px; }
.xr-add { margin-bottom: 12px; }
.xr-empty { margin: 0; padding: 12px; text-align: center; font-size: 13px; color: var(--faint); border: 1px dashed var(--line); border-radius: 8px; }

.xr-rule {
  margin-bottom: 12px;
  padding: 12px 14px 2px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--surface);
}
.xr-rule-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10px; }
.xr-rule-num { font-family: var(--mono); font-size: 12px; color: var(--faint); }
.xr-rule-acts { display: inline-flex; gap: 4px; }

.xr-protos { display: flex; flex-wrap: wrap; gap: 6px; }
.xr-proto { cursor: pointer; user-select: none; border: 1px solid var(--line); background: var(--surface-2); color: var(--muted); }
.xr-proto.on { color: var(--tag-green-ink); border-color: var(--tag-green-line, color-mix(in srgb, var(--tag-green-ink) 30%, transparent)); background: var(--tag-green-bg, color-mix(in srgb, var(--tag-green-ink) 12%, transparent)); }

.xr-json {
  width: 100%;
  padding: 8px 11px;
  font-family: var(--mono);
  font-size: var(--t-xs, 12px);
  line-height: 1.6;
  white-space: pre;
  overflow-wrap: normal;
  overflow-x: auto;
  resize: vertical;
}
.xr-json.invalid, .xr-json.invalid:focus { border-color: var(--bad); }
</style>
