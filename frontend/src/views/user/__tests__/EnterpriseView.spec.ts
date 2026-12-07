import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { EnterpriseDashboard } from '@/api/enterprise'
import EnterpriseView from '../EnterpriseView.vue'

const { dashboard, createKey, setMemberStatus } = vi.hoisted(() => ({
  dashboard: vi.fn(),
  createKey: vi.fn(),
  setMemberStatus: vi.fn(),
}))

vi.mock('@/api/enterprise', () => ({ enterpriseAPI: { dashboard, createKey, setMemberStatus } }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }) }))

const company = { id: 1, owner_user_id: 2, name: 'Team', status: 'active' } as const

function makeDashboard(overrides: Partial<EnterpriseDashboard>): EnterpriseDashboard {
  return { enterprise: null, members: [], groups: [], totals: [], charges: [], ...overrides }
}

function mountPage() {
  return mount(EnterpriseView, { global: { stubs: ['Icon', 'RouterLink', 'ConfirmDialog'] } })
}

describe('EnterpriseView', () => {
  beforeEach(() => vi.resetAllMocks())

  it('lets a member create an enterprise key without exposing the owner balance or roster', async () => {
    dashboard.mockResolvedValue(makeDashboard({
      enterprise: { ...company, is_owner: false },
      groups: [{ id: 4, name: 'Public Model', platform: 'openai', enabled: true, eligible: true }],
    }))
    createKey.mockResolvedValue('enterprise-credential')
    const view = mountPage()
    await flushPromises()
    expect(view.text()).not.toContain('enterprise.sharedBalance')
    expect(view.text()).not.toContain('enterprise.members')
    await view.get('#enterprise-key-name').setValue('Member key')
    await view.get('#enterprise-key-group').setValue('4')
    await view.get('#enterprise-key-group').element.closest('form')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await flushPromises()
    expect(createKey).toHaveBeenCalledWith('Member key', 4)
    expect(view.get('#enterprise-new-key').attributes('type')).toBe('password')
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
})
