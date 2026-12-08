import { apiClient } from './client'
import type { ApiKey, CreateApiKeyRequest } from '@/types'

export type MemberStatus = 'active' | 'disabled' | 'removed'

export interface EnterpriseSharedKey {
  id: number
  name: string
  group_name: string
}

interface EnterpriseMember {
  id: number
  user_id: number
  email: string
  status: MemberStatus
}

interface EnterpriseCharge {
  id: number
  user_id: number
  model: string
  cost_usd: number
  tokens: number | null
  created_at: string
  demo?: boolean
}

interface EnterpriseUsageMetrics {
  requests: number
  cost_usd: number
  tokens: number
  unknown_token_requests: number
}

interface EnterpriseUsageChartPoint {
  label: string
  group_id?: number
  requests: number
  total_tokens: number
  actual_cost: number
}

interface EnterpriseUsageCharts {
  models: EnterpriseUsageChartPoint[]
  groups: EnterpriseUsageChartPoint[]
  endpoints: EnterpriseUsageChartPoint[]
  trend: EnterpriseUsageChartPoint[]
}

export interface EnterpriseUsagePage {
  name: string
  members: EnterpriseMember[]
  totals: (EnterpriseUsageMetrics & { user_id: number; demo?: boolean })[]
  actual: EnterpriseUsageMetrics
  demo: EnterpriseUsageMetrics
  actual_charts: EnterpriseUsageCharts
  demo_charts: EnterpriseUsageCharts
  charges: EnterpriseCharge[]
  total: number
}

interface EnterpriseUsageQuery {
  userIds: number[]
  startDate: string
  endDate: string
  page: number
  pageSize: number
}

export interface EnterpriseDashboard {
  enterprise_account: boolean
  enterprise: {
    id: number
    owner_user_id: number
    name: string
    is_owner: boolean
    status: MemberStatus
    balance?: number
  } | null
  members: EnterpriseMember[]
  groups: { id: number; name: string; platform: string; enabled: boolean; eligible: boolean }[]
  totals: { user_id: number; requests: number; cost_usd: number; tokens: number; demo?: boolean }[]
  charges: EnterpriseCharge[]
  invitations: { id: number; enterprise_name: string; expires_at: string }[]
  keys: EnterpriseSharedKey[]
}

export const enterpriseAPI = {
  async dashboard(before = 0) {
    const { data } = await apiClient.get<EnterpriseDashboard>('/enterprise', { params: { before } })
    return data
  },
  async usage(query: EnterpriseUsageQuery, signal?: AbortSignal) {
    const { data } = await apiClient.get<EnterpriseUsagePage>('/enterprise/usage', {
      signal,
      params: {
        user_ids: query.userIds.length ? query.userIds.join(',') : undefined,
        start_date: query.startDate,
        end_date: query.endDate,
        page: query.page,
        page_size: query.pageSize,
      },
    })
    return data
  },
  async create(name: string) {
    await apiClient.post('/enterprise', { name })
  },
  async invite(email: string) {
    await apiClient.post('/enterprise/invites', { email })
  },
  async respondToInvite(id: number, accept: boolean) {
    await apiClient.post(`/enterprise/invites/${id}/respond`, { accept })
  },
  async setMemberStatus(id: number, status: MemberStatus) {
    await apiClient.put(`/enterprise/members/${id}`, { status })
  },
  async setGroup(id: number, enabled: boolean) {
    await apiClient.put(`/enterprise/groups/${id}`, { enabled })
  },
  async createKey(name: string, groupID: number) {
    const payload: CreateApiKeyRequest = { name, group_id: groupID, enterprise: true }
    await apiClient.post<ApiKey>('/keys', payload)
  },
  async revealKey(id: number) {
    const { data } = await apiClient.get<{ key: string }>(`/enterprise/keys/${id}/secret`)
    return data.key
  },
  async receivedKeys() {
    const { data } = await apiClient.get<EnterpriseSharedKey[]>('/enterprise/keys')
    return data
  },
}
