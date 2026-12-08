import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { EnterpriseDashboard } from '@/api/enterprise'
import EnterpriseView from '../EnterpriseView.vue'

const { dashboard, createKey, setMemberStatus, respondToInvite, revealKey } = vi.hoisted(() => ({
  dashboard: vi.fn(),
  createKey: vi.fn(),
  setMemberStatus: vi.fn(),
  respondToInvite: vi.fn(),
  revealKey: vi.fn(),
}))

vi.mock('@/api/enterprise', () => ({ enterpriseAPI: { dashboard, createKey, setMemberStatus, respondToInvite, revealKey } }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }) }))

const company = { id: 1, owner_user_id: 2, name: 'Team', status: 'active' } as const

function makeDashboard(overrides: Partial<EnterpriseDashboard>): EnterpriseDashboard {
  return { enterprise_account: false, enterprise: null, members: [], groups: [], totals: [], charges: [], invitations: [], keys: [], ...overrides }
}

function mountPage() {
  return mount(EnterpriseView, { global: { stubs: ['Icon', 'RouterLink', 'ConfirmDialog'] } })
}

describe('EnterpriseView', () => {
  beforeEach(() => vi.resetAllMocks())

  it('lets a member reveal shared keys while keeping management actions private', async () => {
    dashboard.mockResolvedValue(makeDashboard({
      enterprise: { ...company, is_owner: false },
      keys: [{ id: 4, name: 'Shared key', group_name: 'Public Models' }],
    }))
    revealKey.mockResolvedValue('enterprise-credential')
    const view = mountPage()
    await flushPromises()
    expect(view.text()).not.toContain('enterprise.sharedBalance')
    expect(view.text()).not.toContain('enterprise.members')
    expect(view.find('#enterprise-key-name').exists()).toBe(false)
    expect(revealKey).not.toHaveBeenCalled()
    await view.findAll('button').find(button => button.text() === 'enterprise.revealKey')!.trigger('click')
    await flushPromises()
    expect(revealKey).toHaveBeenCalledWith(4)
    expect((view.get('input[readonly]').element as HTMLInputElement).value).toBe('enterprise-credential')
  })

  it('joins only after the invitee confirms the pending invitation', async () => {
    dashboard.mockResolvedValueOnce(makeDashboard({
      invitations: [{ id: 3, enterprise_name: 'Team', expires_at: '2026-12-10T00:00:00Z' }],
    })).mockResolvedValueOnce(makeDashboard({ enterprise: { ...company, is_owner: false } }))
    const view = mountPage()
    await flushPromises()
    expect(view.text()).toContain('Team')
    expect(view.find('#enterprise-name').exists()).toBe(false)
    expect(respondToInvite).not.toHaveBeenCalled()
    await view.findAll('button').find(button => button.text() === 'enterprise.join')!.trigger('click')
    await flushPromises()
    expect(respondToInvite).toHaveBeenCalledWith(3, true)
    expect(view.text()).toContain('enterprise.sharedKeys')
  })

  it('lets the owner suspend a member and reloads the dashboard', async () => {
    dashboard.mockResolvedValue(makeDashboard({
      enterprise: { ...company, is_owner: true, balance: 80 },
      members: [{ id: 5, user_id: 3, email: 'member@example.com', status: 'active' }],
    }))
    const view = mountPage()
    await flushPromises()
    expect(view.text()).toContain('$80.00')
    const suspend = view.findAll('button').find(button => button.text() === 'enterprise.disable')
    expect(suspend).toBeDefined()
    await suspend!.trigger('click')
    await flushPromises()
    expect(setMemberStatus).toHaveBeenCalledWith(5, 'disabled')
    expect(dashboard).toHaveBeenCalledTimes(2)
  })

  it('shows the member token count and charge on the owner dashboard', async () => {
    dashboard.mockResolvedValue(makeDashboard({
      enterprise: { ...company, is_owner: true },
      members: [{ id: 5, user_id: 3, email: 'member@example.com', status: 'active' }],
      totals: [{ user_id: 3, requests: 2, cost_usd: 0.0125, tokens: 3000, demo: true }],
      charges: [{ id: 1, user_id: 3, cost_usd: 0.0125, tokens: 3000, model: 'fixture', demo: true, created_at: '2026-12-08T00:00:00Z' }],
    }))
    const view = mountPage()
    await flushPromises()
    expect(view.text()).toContain('member@example.com')
    expect(view.text()).toContain('3,000')
    expect(view.text()).toContain('$0.0125')
    expect(view.text()).toContain('enterprise.demoUsage')
  })
})
