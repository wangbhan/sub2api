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
  members: [
    { id: 11, user_id: 101, email: 'alice@example.test', status: 'active' },
    { id: 12, user_id: 102, email: 'bob@example.test', status: 'removed' },
  ],
  totals: [],
  actual: zero,
  demo: zero,
  actual_charts: emptyCharts,
  demo_charts: emptyCharts,
  charges: [],
  total: 0,
}

function mountPage() {
  return mount(EnterpriseUsageView, {
    global: {
      stubs: [
        'DataTable', 'DateRangePicker', 'Pagination', 'RouterLink', 'Icon',
        'ModelDistributionChart', 'GroupDistributionChart', 'EndpointDistributionChart', 'TokenUsageTrend',
      ],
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

  it('shows actual totals and a separate demo total', async () => {
    usage.mockReset()
    usage.mockResolvedValue({
      ...response,
      actual: { ...zero, requests: 3, tokens: 1200, cost_usd: 0.125 },
      demo: { ...zero, requests: 2, tokens: 10800, cost_usd: 0.0216 },
    })
    const view = mountPage()
    await flushPromises()

    const actual = view.get('section[aria-label="enterprise.actualUsage"]')
    expect(actual.text()).toContain('1,200')
    expect(actual.text()).toContain('$0.125')
    expect(actual.text()).not.toContain('10,800')
    expect(view.text()).toContain('enterprise.demoSummary 2 10,800 $0.0216')
  })

  it('shows the four usage charts with one data source at a time', async () => {
    const demoPoint = { requests: 2, total_tokens: 10800, actual_cost: 0.0216 }
    usage.mockReset()
    usage.mockResolvedValue({
      ...response,
      demo: { ...zero, requests: 2, tokens: 10800, cost_usd: 0.0216 },
      demo_charts: {
        models: [{ ...demoPoint, label: 'gpt-fixture' }],
        groups: [{ ...demoPoint, label: 'Demo group', group_id: 1 }],
        endpoints: [{ ...demoPoint, label: '/v1/responses' }],
        trend: [{ ...demoPoint, label: '2026-12-08' }],
      },
    })
    const view = mountPage()
    await flushPromises()

    expect(view.getComponent(ModelDistributionChart).props('modelStats')).toMatchObject([{ model: 'gpt-fixture' }])
    expect(view.getComponent(GroupDistributionChart).props('groupStats')).toMatchObject([{ group_id: 1 }])
    expect(view.getComponent(EndpointDistributionChart).props('endpointStats')).toMatchObject([{ endpoint: '/v1/responses' }])
    expect(view.getComponent(TokenUsageTrend).props('trendData')).toMatchObject([{ date: '2026-12-08', total_tokens: 10800 }])

    await view.findAll('button').find(button => button.text() === 'enterprise.actualCharts')!.trigger('click')
    expect(view.getComponent(ModelDistributionChart).props('modelStats')).toEqual([])
    expect(view.getComponent(GroupDistributionChart).props('groupStats')).toEqual([])
    expect(view.getComponent(EndpointDistributionChart).props('endpointStats')).toEqual([])
    expect(view.getComponent(TokenUsageTrend).props('trendData')).toEqual([])
  })
})
