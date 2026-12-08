<template>
  <AppLayout>
    <div class="space-y-6" :aria-busy="loading">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 class="text-xl font-semibold text-gray-900 dark:text-white">{{ t('enterprise.usagePage') }}</h1>
          <p v-if="usage" class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ usage.name }}</p>
        </div>
        <RouterLink :to="{ name: 'Enterprise' }" class="btn btn-secondary">{{ t('enterprise.title') }}</RouterLink>
      </div>

      <section class="card flex flex-wrap items-center gap-4 p-4" :aria-label="t('enterprise.usageFilters')">
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-sm font-medium">{{ t('admin.dashboard.timeRange') }}</span>
          <DateRangePicker v-model:start-date="startDate" v-model:end-date="endDate" @change="reloadFromFirstPage" />
        </div>
        <details v-if="usage" ref="memberPicker" class="relative">
          <summary class="btn btn-secondary cursor-pointer list-none" @click="prepareMemberSelection">
            <span>{{ selectedIds.length ? t('enterprise.selectedMembers', { count: selectedIds.length }) : t('enterprise.allMembers') }}</span>
            <Icon name="chevronDown" size="sm" />
          </summary>
          <form class="card absolute left-0 z-20 mt-2 w-72 max-w-[80vw] space-y-3 p-3 shadow-lg" @submit.prevent="applyMemberFilter">
            <input v-model="memberSearch" type="search" class="input" :placeholder="t('enterprise.memberSearch')" :aria-label="t('enterprise.memberSearch')" />
            <fieldset class="max-h-64 space-y-1 overflow-y-auto">
              <legend class="sr-only">{{ t('enterprise.member') }}</legend>
              <label v-for="member in visibleMembers" :key="member.user_id" class="flex cursor-pointer items-start gap-2 rounded-md p-2 text-sm hover:bg-gray-50 dark:hover:bg-dark-800">
                <input v-model="draftIds" type="checkbox" :value="member.user_id" class="mt-0.5 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600 dark:bg-dark-800" />
                <span class="min-w-0 break-all">
                  {{ member.email }}
                  <span v-if="member.status !== 'active'" class="block text-xs text-gray-500">{{ t(`enterprise.status.${member.status}`) }}</span>
                </span>
              </label>
              <p v-if="!visibleMembers.length" class="p-2 text-sm text-gray-500">{{ t('enterprise.noMatchingMembers') }}</p>
            </fieldset>
            <div class="flex justify-between gap-2 border-t border-gray-200 pt-3 dark:border-dark-700">
              <button type="button" class="btn btn-secondary" @click="draftIds = []">{{ t('common.clear') }}</button>
              <button type="submit" class="btn btn-primary">{{ t('common.apply') }}</button>
            </div>
          </form>
        </details>
        <button type="button" class="btn btn-secondary ml-auto" :disabled="loading" @click="load">{{ t('common.refresh') }}</button>
      </section>

      <p v-if="error" role="alert" class="card p-4 text-sm text-red-600 dark:text-red-400">{{ error }}</p>
      <p v-else-if="!usage" role="status" class="card p-4 text-sm text-gray-500">{{ t('common.loading') }}</p>
      <template v-else>
        <section class="grid gap-4 sm:grid-cols-3" :aria-label="t('enterprise.actualUsage')">
          <div v-for="metric in metrics" :key="metric.label" class="card flex items-center gap-3 p-4">
            <div class="rounded-lg p-2" :class="metric.iconClass"><Icon :name="metric.icon" size="md" /></div>
            <div class="min-w-0">
              <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ metric.label }}</p>
              <p class="break-words text-xl font-bold tabular-nums">{{ metric.value }}</p>
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ metric.hint }}</p>
            </div>
          </div>
        </section>

        <p v-if="usage.demo.requests" class="card border-amber-200 p-4 text-sm text-amber-800 dark:border-amber-900 dark:text-amber-300">
          <strong>{{ t('enterprise.demoUsage') }}</strong>
          <span class="ml-2 tabular-nums">
            {{ t('enterprise.demoSummary', {
              requests: number(usage.demo.requests), tokens: number(usage.demo.tokens), cost: usd(usage.demo.cost_usd),
            }) }}
          </span>
        </p>

        <section class="space-y-4" aria-labelledby="enterprise-usage-charts">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 id="enterprise-usage-charts" class="text-base font-semibold">{{ t('enterprise.usageCharts') }}</h2>
            <div v-if="usage.demo.requests" class="flex gap-2">
              <button type="button" class="btn" :class="showDemoCharts ? 'btn-secondary' : 'btn-primary'"
                :aria-pressed="!showDemoCharts" @click="chartMode = 'actual'">{{ t('enterprise.actualCharts') }}</button>
              <button type="button" class="btn" :class="showDemoCharts ? 'btn-primary' : 'btn-secondary'"
                :aria-pressed="showDemoCharts" @click="chartMode = 'demo'">{{ t('enterprise.demoUsage') }}</button>
            </div>
          </div>
          <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
            <ModelDistributionChart v-model:metric="modelMetric" :model-stats="modelStats"
              :loading="loading" show-metric-toggle :enable-breakdown="false" :show-account-cost="false" :show-standard-cost="false" />
            <GroupDistributionChart v-model:metric="groupMetric" :group-stats="groupStats"
              :loading="loading" show-metric-toggle :enable-breakdown="false" :show-account-cost="false" :show-standard-cost="false" />
            <EndpointDistributionChart v-model:metric="endpointMetric" :endpoint-stats="endpointStats"
              :loading="loading" show-metric-toggle :enable-breakdown="false" :show-account-cost="false" :show-standard-cost="false" />
            <TokenUsageTrend :trend-data="trendData" :loading="loading" total-only />
          </div>
        </section>

        <section class="space-y-3">
          <h2 class="text-base font-semibold">{{ t('enterprise.memberTotals') }}</h2>
          <DataTable :columns="totalColumns" :data="usage.totals" :loading="loading" :row-key="totalRowKey">
            <template #cell-user_id="{ row }">
              <span class="break-all">{{ memberName(row.user_id) }}</span>
              <span v-if="row.demo" class="ml-1 text-xs text-amber-700 dark:text-amber-400">{{ t('enterprise.demoUsage') }}</span>
            </template>
            <template #cell-tokens="{ row }">
              <span v-if="row.unknown_token_requests === row.requests">—</span>
              <span v-else :title="row.unknown_token_requests ? unknownTokens(row.unknown_token_requests) : undefined">{{ number(row.tokens) }}</span>
            </template>
            <template #empty><p class="text-sm text-gray-500">{{ t('enterprise.noUsage') }}</p></template>
          </DataTable>
        </section>

        <section class="space-y-3">
          <h2 class="text-base font-semibold">{{ t('enterprise.usage') }}</h2>
          <DataTable :columns="chargeColumns" :data="usage.charges" :loading="loading" row-key="id">
            <template #cell-user_id="{ value }"><span class="break-all">{{ memberName(value) }}</span></template>
            <template #cell-model="{ row }">
              <span class="break-all">{{ row.model }}</span>
              <span v-if="row.demo" class="ml-1 text-xs text-amber-700 dark:text-amber-400">{{ t('enterprise.demoUsage') }}</span>
            </template>
            <template #empty><p class="text-sm text-gray-500">{{ t('enterprise.noUsage') }}</p></template>
          </DataTable>
          <Pagination v-if="usage.total" :page="page" :total="usage.total" :page-size="pageSize"
            @update:page="changePage" @update:pageSize="changePageSize" />
        </section>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { enterpriseAPI, type EnterpriseUsagePage } from '@/api/enterprise'
import EndpointDistributionChart from '@/components/charts/EndpointDistributionChart.vue'
import GroupDistributionChart from '@/components/charts/GroupDistributionChart.vue'
import ModelDistributionChart from '@/components/charts/ModelDistributionChart.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import DataTable from '@/components/common/DataTable.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import Pagination from '@/components/common/Pagination.vue'
import type { Column } from '@/components/common/types'
import Icon from '@/components/icons/Icon.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateLocalInput } from '@/utils/format'

const { t, locale } = useI18n()
const now = new Date()
const yesterday = new Date(now)
yesterday.setDate(now.getDate() - 1)
const startDate = ref(formatDateLocalInput(yesterday))
const endDate = ref(formatDateLocalInput(now))
const usage = ref<EnterpriseUsagePage>()
const loading = ref(false)
const error = ref('')
const page = ref(1)
const pageSize = ref(20)
const memberPicker = ref<HTMLDetailsElement>()
const memberSearch = ref('')
const selectedIds = ref<number[]>([])
const draftIds = ref<number[]>([])
type DistributionMetric = 'tokens' | 'actual_cost'
const modelMetric = ref<DistributionMetric>('tokens')
const groupMetric = ref<DistributionMetric>('tokens')
const endpointMetric = ref<DistributionMetric>('tokens')
const chartMode = ref<'actual' | 'demo' | null>(null)
let request: AbortController | undefined

const showDemoCharts = computed(() => Boolean(usage.value?.demo.requests) &&
  (chartMode.value === 'demo' || (chartMode.value === null && usage.value?.actual.requests === 0)))
const charts = computed(() => showDemoCharts.value ? usage.value?.demo_charts : usage.value?.actual_charts)
const modelStats = computed(() => charts.value?.models.map((point) => ({
  ...point, model: point.label || t('enterprise.unknownDimension'),
})) ?? [])
const groupStats = computed(() => charts.value?.groups.map((point) => ({
  ...point, group_id: point.group_id ?? 0,
  group_name: point.label || (point.group_id ? `#${point.group_id}` : t('enterprise.unknownDimension')),
})) ?? [])
const endpointStats = computed(() => charts.value?.endpoints.map((point) => ({
  ...point, endpoint: point.label || t('enterprise.unknownDimension'),
})) ?? [])
const trendData = computed(() => charts.value?.trend.map((point) => ({ ...point, date: point.label })) ?? [])

const memberNames = computed(() => new Map(usage.value?.members.map((member) => [member.user_id, member.email])))
const visibleMembers = computed(() => {
  const search = memberSearch.value.trim().toLowerCase()
  return usage.value?.members.filter((member) => member.email.toLowerCase().includes(search)) ?? []
})
const decimal = computed(() => new Intl.NumberFormat(locale.value))
const currency = computed(() => new Intl.NumberFormat(locale.value, {
  style: 'currency', currency: 'USD', maximumFractionDigits: 8,
}))

const metrics = computed(() => {
  const actual = usage.value?.actual
  if (!actual) return []
  return [
    { label: t('usage.totalRequests'), value: number(actual.requests), hint: t('usage.inSelectedRange'),
      icon: 'document', iconClass: 'bg-blue-100 text-blue-600 dark:bg-blue-900/30' },
    { label: t('usage.totalTokens'), value: actual.requests && actual.requests === actual.unknown_token_requests ? '—' : number(actual.tokens),
      hint: actual.unknown_token_requests ? unknownTokens(actual.unknown_token_requests) : t('usage.inSelectedRange'),
      icon: 'cube', iconClass: 'bg-amber-100 text-amber-600 dark:bg-amber-900/30' },
    { label: t('enterprise.actualCost'), value: usd(actual.cost_usd), hint: t('usage.inSelectedRange'),
      icon: 'dollar', iconClass: 'bg-green-100 text-green-600 dark:bg-green-900/30' },
  ] as const
})
const totalColumns = computed<Column[]>(() => [
  { key: 'user_id', label: t('enterprise.member') },
  { key: 'requests', label: t('usage.totalRequests'), formatter: number, class: 'tabular-nums' },
  { key: 'tokens', label: t('enterprise.tokens'), class: 'tabular-nums' },
  { key: 'cost_usd', label: t('enterprise.cost'), formatter: usd, class: 'tabular-nums' },
])
const chargeColumns = computed<Column[]>(() => [
  { key: 'created_at', label: t('enterprise.time'), formatter: (value: string) => new Date(value).toLocaleString(locale.value) },
  { key: 'user_id', label: t('enterprise.member') },
  { key: 'model', label: t('enterprise.model') },
  { key: 'tokens', label: t('enterprise.tokens'), formatter: (value: number | null) => value === null ? '—' : number(value), class: 'tabular-nums' },
  { key: 'cost_usd', label: t('enterprise.cost'), formatter: usd, class: 'tabular-nums' },
])

function number(value: number) { return decimal.value.format(value) }
function usd(value: number) { return currency.value.format(value) }
function memberName(id: number) { return memberNames.value.get(id) ?? `#${id}` }
function unknownTokens(count: number) { return t('enterprise.unknownTokens', { count }) }
function totalRowKey(row: EnterpriseUsagePage['totals'][number]) { return `${row.user_id}-${Boolean(row.demo)}` }

function prepareMemberSelection() {
  if (memberPicker.value?.open) return
  draftIds.value = [...selectedIds.value]
  memberSearch.value = ''
}

function applyMemberFilter() {
  selectedIds.value = [...draftIds.value]
  if (memberPicker.value) {
    memberPicker.value.open = false
    memberPicker.value.querySelector('summary')?.focus()
  }
  reloadFromFirstPage()
}

function reloadFromFirstPage() { changePage(1) }

function changePage(next: number) {
  page.value = next
  void load()
}

function changePageSize(size: number) {
  pageSize.value = size
  reloadFromFirstPage()
}

async function load() {
  request?.abort()
  const controller = new AbortController()
  request = controller
  error.value = ''
  loading.value = true
  try {
    const data = await enterpriseAPI.usage({
      userIds: selectedIds.value, startDate: startDate.value, endDate: endDate.value,
      page: page.value, pageSize: pageSize.value,
    }, controller.signal)
    if (!controller.signal.aborted) usage.value = data
  } catch (cause) {
    if (!controller.signal.aborted) {
      error.value = extractApiErrorMessage(cause, t('enterprise.usageError'), {
        ENTERPRISE_ACCESS_DENIED: t('enterprise.usageAccessDenied'),
      })
    }
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}

onMounted(load)
onUnmounted(() => request?.abort())
</script>
