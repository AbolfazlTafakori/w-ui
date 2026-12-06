<script setup>
// The server-side TLS face a sing-box inbound presents, shared by the protocols
// that carry one (Hysteria2, TUIC, AnyTLS). The panel draws a self-signed pair
// on create in the self mode, so the operator sets only the server name unless
// they bring their own certificate on files or inline. The bound object is
// mutated in place, the way the xray inbound's nested fields are.
import { t } from '../lib/store.js'
import HelpTip from './HelpTip.vue'

// The tls sub-object: { serverName, certMode, certPath, keyPath, cert, key }.
// A writable model, so the fields two-way bind without mutating a prop.
const tls = defineModel({ type: Object, required: true })
defineProps({
  // A stable prefix for the field ids, so two TLS blocks never share one.
  idPrefix: { type: String, default: 'sb-tls' },
})
const CERT_MODES = ['self', 'file', 'inline']
</script>

<template>
  <div class="section-head"><span>{{ t('interface.singboxTlsSection') }}</span><span class="section-rule"></span></div>
  <div class="arow16">
    <div class="acol12">
      <div class="aform-item">
        <label class="aform-label" :for="`${idPrefix}-sni`">{{ t('interface.singboxServerName') }} <HelpTip :text="t('interface.singboxServerNameHint')" /></label>
        <label class="ainput block"><input :id="`${idPrefix}-sni`" v-model="tls.serverName" class="ltr" autocomplete="off" spellcheck="false" placeholder="example.com" /></label>
        <p class="field-hint">{{ t('interface.singboxServerNameSub') }}</p>
      </div>
    </div>
    <div class="acol12">
      <div class="aform-item">
        <label class="aform-label" :for="`${idPrefix}-certmode`">{{ t('interface.singboxCertMode') }} <HelpTip :text="t('interface.singboxCertModeHint')" /></label>
        <div class="aselect">
          <select :id="`${idPrefix}-certmode`" v-model="tls.certMode">
            <option v-for="m in CERT_MODES" :key="m" :value="m">{{ t(`interface.singboxCertModeOpt.${m}`) }}</option>
          </select>
        </div>
        <p class="field-hint">{{ t('interface.singboxCertModeSub') }}</p>
      </div>
    </div>
  </div>
  <div v-if="tls.certMode === 'file'" class="arow16">
    <div class="acol12">
      <div class="aform-item">
        <label class="aform-label required" :for="`${idPrefix}-certpath`">{{ t('interface.singboxCertPath') }}</label>
        <label class="ainput block"><input :id="`${idPrefix}-certpath`" v-model="tls.certPath" class="ltr" autocomplete="off" spellcheck="false" placeholder="/etc/ssl/fullchain.pem" /></label>
      </div>
    </div>
    <div class="acol12">
      <div class="aform-item">
        <label class="aform-label required" :for="`${idPrefix}-keypath`">{{ t('interface.singboxKeyPath') }}</label>
        <label class="ainput block"><input :id="`${idPrefix}-keypath`" v-model="tls.keyPath" class="ltr" autocomplete="off" spellcheck="false" placeholder="/etc/ssl/key.pem" /></label>
      </div>
    </div>
  </div>
  <template v-if="tls.certMode === 'inline'">
    <div class="aform-item">
      <label class="aform-label required" :for="`${idPrefix}-cert`">{{ t('interface.singboxCert') }}</label>
      <label class="ainput block area"><textarea :id="`${idPrefix}-cert`" v-model="tls.cert" class="ltr" rows="3" autocomplete="off" spellcheck="false" placeholder="-----BEGIN CERTIFICATE-----"></textarea></label>
    </div>
    <div class="aform-item">
      <label class="aform-label required" :for="`${idPrefix}-key`">{{ t('interface.singboxKey') }}</label>
      <label class="ainput block area"><textarea :id="`${idPrefix}-key`" v-model="tls.key" class="ltr" rows="3" autocomplete="off" spellcheck="false" placeholder="-----BEGIN PRIVATE KEY-----"></textarea></label>
    </div>
  </template>
</template>

<style scoped>
/* This sub-form borrows the interface form's layout classes, which are scoped
   to that component and so do not reach here. It carries its own copy, matching
   the parent, so its rows sit two-up and its heads and hints read the same. */
.arow16 { display: grid; grid-template-columns: repeat(24, minmax(0, 1fr)); margin-inline: -8px; }
.arow16 > [class^='acol'] { padding-inline: 8px; min-width: 0; }
.acol12 { grid-column: span 12; }
@media (max-width: 768px) {
  .acol12 { grid-column: 1 / -1; }
}

.section-head {
  display: flex; align-items: center; gap: 12px;
  margin: 4px 0 14px;
  font-size: 11px; font-weight: 600; letter-spacing: 0.06em; text-transform: uppercase;
  color: var(--faint);
}
.section-head:not(:first-child) { margin-top: 20px; }
.section-rule { height: 1px; flex: 1; background: var(--line); }

.field-hint { margin: 5px 0 0; font-size: 11px; line-height: 15px; color: var(--faint); }
html[lang='fa'] .field-hint { unicode-bidi: plaintext; }
</style>
