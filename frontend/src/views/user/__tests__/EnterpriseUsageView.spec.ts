import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { EnterpriseUsagePage } from '@/api/enterprise'
import EndpointDistributionChart from '@/components/charts/EndpointDistributionChart.vue'
import GroupDistributionChart from '@/components/charts/GroupDistributionChart.vue'
import ModelDistributionChart from '@/components/charts/ModelDistributionChart.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import EnterpriseUsageView from '../EnterpriseUsageView.vue'

const { usage } = vi.hoisted(() => ({ usage: vi.fn() }))

vi.mock('@/api/enterprise', () => ({ enterpriseAPI: { usage } }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({
    t: (key: string, params?: Record<string, string>) => params ? [key, ...Object.values(params)].join(' ') : key,
    locale: { value: 'en-US' },
  }),
}))

const zero = { requests: 0, tokens: 0, cost_usd: 0, unknown_token_requests: 0 }
const emptyCharts = { models: [], groups: [], endpoints: [], trend: [] }
const response: EnterpriseUsagePage = {
  name: 'Team',
  is_owner: true,
  members: [
    { id: 11, user_id: 101, email: 'alice@example.test', status: 'active' },
    { id: 12, user_id: 102, email: 'bob@example.test', status: 'removed' },
  ],
  totals: [],
  actual: zero,
  actual_charts: emptyCharts,
  charges: [],
  total: 0,
}

function mountPage() {
  return mount(EnterpriseUsageView, {
    global: {
      stubs: {
        DataTable: {
          props: ['columns', 'data', 'loading', 'rowKey'],
          template: `<div v-for="row in data" :key="row.id ?? row.user_id">
            <slot v-if="columns.some(column => column.key === 'user_id')" name="cell-user_id" :value="row.user_id" />
          </div>`,
        },
        DateRangePicker: true, Pagination: true, RouterLink: true, Icon: true,
        ModelDistributionChart: true, GroupDistributionChart: true, EndpointDistributionChart: true, TokenUsageTrend: true,
      },
    },
  })
}

describe('EnterpriseUsageView', () => {
  it('applies one or multiple selected members and clears back to everyone', async () => {
    usage.mockReset()
    usage.mockResolvedValue(response)
    const view = mountPage()
    await flushPromises()

    const request = () => usage.mock.lastCall?.[0]
    expect(request()).toMatchObject({ userIds: [], page: 1 })
    await view.get('summary').trigger('click')
    await view.get('input[type="search"]').setValue('alice')
    await view.get('input[type="checkbox"]').setValue(true)
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(request()).toMatchObject({ userIds: [101], page: 1 })

    await view.get('summary').trigger('click')
    await view.findAll('input[type="checkbox"]')[1].setValue(true)
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(request()).toMatchObject({ userIds: [101, 102], page: 1 })

    await view.get('summary').trigger('click')
    await view.get('form button[type="button"]').trigger('click')
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(request()).toMatchObject({ userIds: [], page: 1 })
  })

  it('filters the owner report when a member is selected from the totals', async () => {
    usage.mockReset()
    usage.mockResolvedValue({ ...response, totals: [{ user_id: 101, ...zero, requests: 1 }] })
    const view = mountPage()
    await flushPromises()

    await view.get('button.text-primary-600').trigger('click')
    await flushPromises()
    expect(usage.mock.lastCall?.[0]).toMatchObject({ userIds: [101], page: 1 })
    expect(view.get('summary').text()).toContain('alice@example.test')
    view.unmount()
  })

  it('shows member usage without a team selector or team totals', async () => {
    usage.mockReset()
    usage.mockResolvedValue({ ...response, is_owner: false, members: [], actual: { ...zero, requests: 1, cost_usd: 0.25 } })
    const view = mountPage()
    await flushPromises()

    expect(view.get('h1').text()).toBe('enterprise.myUsagePage')
    expect(view.find('summary').exists()).toBe(false)
    expect(view.text()).not.toContain('enterprise.memberTotals')
    expect(view.text()).toContain('$0.25')
    view.unmount()
  })

  it('shows actual totals and all four usage charts', async () => {
    const point = { requests: 3, total_tokens: 1200, actual_cost: 0.125 }
    usage.mockReset()
    usage.mockResolvedValue({
      ...response,
      actual: { ...zero, requests: 3, tokens: 1200, cost_usd: 0.125 },
      actual_charts: {
        models: [{ ...point, label: 'gpt-fixture' }],
        groups: [{ ...point, label: 'Fixture group', group_id: 1 }],
        endpoints: [{ ...point, label: '/v1/responses' }],
        trend: [{ ...point, label: '2026-12-08' }],
      },
    })
    const view = mountPage()
    await flushPromises()

    expect(view.getComponent(ModelDistributionChart).props('modelStats')).toMatchObject([{ model: 'gpt-fixture' }])
    expect(view.getComponent(GroupDistributionChart).props('groupStats')).toMatchObject([{ group_id: 1 }])
    expect(view.getComponent(EndpointDistributionChart).props('endpointStats')).toMatchObject([{ endpoint: '/v1/responses' }])
    expect(view.getComponent(TokenUsageTrend).props('trendData')).toMatchObject([{ date: '2026-12-08', total_tokens: 1200 }])
    const actual = view.get('section[aria-label="enterprise.actualUsage"]')
    expect(actual.text()).toContain('1,200')
    expect(actual.text()).toContain('$0.125')
  })
})
