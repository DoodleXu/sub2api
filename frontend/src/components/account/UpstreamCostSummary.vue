<template>
  <div class="space-y-1 whitespace-normal text-xs" :class="accountId ? 'w-56' : 'min-w-0'" data-testid="upstream-cost-summary">
    <div v-if="accountId" class="text-gray-700 dark:text-gray-200"><strong>{{ money(report?.cost) }}</strong> / {{ rate(report?.profit_rate) }}</div>
    <div v-else class="text-gray-700 dark:text-gray-200">
      {{ t('upstreamCost.cost') }} <strong>{{ money(report?.cost) }}</strong>
      <span class="ml-2">{{ t('upstreamCost.profit') }} {{ money(report?.profit) }} / {{ rate(report?.profit_rate) }}</span>
    </div>
    <div :class="report?.status === 'confirmed' ? 'text-emerald-600' : 'text-amber-600'">
      {{ t(`upstreamCost.status.${knownStatus}`) }}
      <span v-if="report"> · {{ report.covered_sources }}/{{ report.total_sources }} {{ t('upstreamCost.sources') }}</span>
    </div>
    <div v-if="report?.as_of" class="text-gray-500" :title="date(report.as_of)">{{ t('upstreamCost.asOf') }} {{ accountId ? new Date(report.as_of).toLocaleTimeString() : date(report.as_of) }}</div>
    <div v-if="report?.tracking_started_at && cumulative" class="text-gray-500">{{ t('upstreamCost.since') }} {{ date(report.tracking_started_at) }}</div>
    <div v-if="report?.shared" class="text-amber-600">{{ t('upstreamCost.shared') }}</div>
    <div v-if="report?.external_shared" class="text-amber-600">{{ t('upstreamCost.externalSharedHint') }}</div>
    <div v-if="report && Number(report.pending_income) !== 0" class="text-gray-500">{{ t('upstreamCost.pendingIncome') }} {{ money(report.pending_income) }}</div>
    <button class="text-primary-600 hover:underline" @click="open">{{ t('upstreamCost.details') }}</button>
    <BaseDialog :show="show" :title="t('upstreamCost.title')" width="wide" @close="show = false">
      <div class="space-y-4 text-sm">
        <p>{{ t('upstreamCost.explanation') }}</p>
        <p v-if="error" role="alert" class="text-red-600">{{ error }}</p>
        <div v-if="report" class="grid grid-cols-2 gap-2 rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
          <span>{{ t('upstreamCost.income') }} {{ money(report.income) }}</span>
          <span>{{ t('upstreamCost.cost') }} {{ money(report.cost) }}</span>
          <span>{{ t('upstreamCost.profit') }} {{ money(report.profit) }} / {{ rate(report.profit_rate) }}</span>
          <span>{{ t('upstreamCost.estimate') }} {{ money(report.estimated_cost) }}</span>
          <span>{{ t('upstreamCost.pendingIncome') }} {{ money(report.pending_income) }}</span>
          <span v-if="report.external_shared">{{ t('upstreamCost.observedCost') }} {{ money(report.observed_cost) }}</span>
        </div>
        <p v-if="detail?.source?.observation" class="text-gray-500">
          {{ t('upstreamCost.upstreamToday') }} {{ money(detail.source.observation.today) }} ·
          {{ t('upstreamCost.upstreamTotal') }} {{ money(detail.source.observation.total) }}
        </p>
        <p v-if="detail?.source?.last_error" class="text-amber-600">{{ t('upstreamCost.lastError') }} {{ detail.source.last_error }} · {{ t('upstreamCost.nextAttempt') }} {{ date(detail.source.next_at) }}</p>
        <template v-if="accountId">
          <label class="flex items-center gap-2"><input v-model="config.enabled" type="checkbox">{{ t('upstreamCost.enabled') }}</label>
          <label class="flex items-center gap-2"><input v-model="config.external_shared" type="checkbox">{{ t('upstreamCost.externalShared') }}</label>
          <label class="block">{{ t('upstreamCost.timezone') }}<input v-model="config.timezone" class="input mt-1 w-full"></label>
          <label class="block">{{ t('upstreamCost.quotaUnit') }}<input v-model="quotaUnit" type="number" min="0.000001" step="any" class="input mt-1 w-full" :placeholder="t('upstreamCost.automatic')"></label>
          <p class="text-xs text-gray-500">{{ t('upstreamCost.configShared') }}</p>
        </template>
        <template v-else>
          <label class="flex items-center gap-2"><input v-model="settings.enabled" type="checkbox">{{ t('upstreamCost.enabled') }}</label>
          <label class="block">{{ t('upstreamCost.interval') }}<input v-model.number="settings.interval_minutes" type="number" min="1" max="30" class="input mt-1 w-full"></label>
          <label class="flex items-center gap-2"><input v-model="settings.shadow" type="checkbox">{{ t('upstreamCost.shadow') }}</label>
        </template>
        <div class="flex gap-3">
          <button class="btn btn-primary" :disabled="busy || !loaded" @click="save">{{ t('common.save') }}</button>
          <button v-if="accountId" class="btn btn-secondary" :disabled="busy" @click="refresh">{{ t('upstreamCost.refresh') }}</button>
        </div>
        <p v-if="notice" role="status" class="text-gray-500">{{ notice }}</p>
        <div v-if="detail?.periods?.length" class="max-h-64 overflow-auto">
          <table class="w-full text-left text-xs">
            <thead><tr><th>{{ t('upstreamCost.period') }}</th><th>{{ t('upstreamCost.cost') }}</th><th>{{ t('upstreamCost.income') }}</th><th>{{ t('upstreamCost.result') }}</th></tr></thead>
            <tbody><tr v-for="period in detail.periods" :key="period.start + period.end" class="border-t border-gray-200 dark:border-gray-700"><td class="py-2">{{ date(period.start) }} — {{ date(period.end) }}</td><td>{{ money(period.cost) }}</td><td>{{ money(period.income) }}</td><td>{{ period.status === 'confirmed' ? t('upstreamCost.status.confirmed') : t('upstreamCost.status.partial') }}</td></tr></tbody>
          </table>
        </div>
      </div>
    </BaseDialog>
  </div>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { upstreamCostAPI } from '@/api/admin/upstreamCost'
import type { CostAmount, UpstreamAccounting, UpstreamCostConfig, UpstreamCostDetail, UpstreamCostSettings } from '@/types/upstreamCost'
const props = defineProps<{ report?: UpstreamAccounting | null; accountId?: number; cumulative?: boolean }>()
const emit = defineEmits<{ refreshed: [] }>()
const { t } = useI18n()
const show = ref(false), busy = ref(false), loaded = ref(false), error = ref(''), notice = ref('')
const detail = ref<UpstreamCostDetail | null>(null)
const config = ref<UpstreamCostConfig>({ enabled: true, external_shared: false, timezone: 'Asia/Shanghai', quota_per_unit: null })
const settings = ref<UpstreamCostSettings>({ enabled: true, interval_minutes: 5, shadow: false })
const quotaUnit = ref<string | number>('')
const statuses = ['uninitialized', 'collecting', 'confirmed', 'partial', 'stale', 'failed', 'unsupported']
const knownStatus = computed(() => statuses.includes(props.report?.status ?? '') ? props.report!.status : 'uninitialized')
const money = (v?: CostAmount) => v == null || !Number.isFinite(Number(v)) ? '—' : `$${Number(v).toFixed(6)}`
const rate = (v?: CostAmount) => v == null || !Number.isFinite(Number(v)) ? '—' : `${(Number(v) * 100).toFixed(2)}%`
const date = (v: string) => new Date(v).toLocaleString()
async function load() {
  if (props.accountId) {
    detail.value = await upstreamCostAPI.detail(props.accountId)
    if (detail.value.source) config.value = { ...detail.value.source.config }
    quotaUnit.value = config.value.quota_per_unit ?? ''
  } else settings.value = await upstreamCostAPI.settings()
  loaded.value = true
}
async function open() { loaded.value = false; show.value = true; error.value = ''; notice.value = ''; busy.value = true; try { await load() } catch { error.value = t('upstreamCost.failed') } finally { busy.value = false } }
async function save() {
  if (!loaded.value) return
  busy.value = true; error.value = ''; notice.value = ''
  try {
    if (props.accountId) {
      if (quotaUnit.value !== '' && (!Number.isFinite(Number(quotaUnit.value)) || Number(quotaUnit.value) <= 0)) throw new Error('invalid unit')
      await upstreamCostAPI.configure(props.accountId, { ...config.value, quota_per_unit: quotaUnit.value === '' ? null : String(quotaUnit.value) })
    } else await upstreamCostAPI.saveSettings(settings.value)
    notice.value = t('upstreamCost.saved'); emit('refreshed')
  } catch { error.value = t('upstreamCost.failed') } finally { busy.value = false }
}
async function refresh() {
  if (!props.accountId) return
  busy.value = true; error.value = ''; notice.value = ''
  try { await upstreamCostAPI.refresh(props.accountId); await load(); notice.value = t('upstreamCost.refreshNotice'); emit('refreshed') }
  catch { error.value = t('upstreamCost.failed') } finally { busy.value = false }
}
</script>
