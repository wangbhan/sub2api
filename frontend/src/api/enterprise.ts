import { apiClient } from './client'
import type { ApiKey, CreateApiKeyRequest } from '@/types'

export type MemberStatus = 'active' | 'disabled' | 'removed'

export interface EnterpriseDashboard {
  enterprise: {
    id: number
    owner_user_id: number
    name: string
    is_owner: boolean
    status: MemberStatus
    balance?: number
  } | null
  members: { id: number; user_id: number; email: string; status: MemberStatus }[]
  groups: { id: number; name: string; platform: string; enabled: boolean; eligible: boolean }[]
  totals: { user_id: number; requests: number; cost_usd: number }[]
  charges: { id: number; user_id: number; model: string; cost_usd: number; created_at: string }[]
}

export const enterpriseAPI = {
  async dashboard(before = 0) {
    const { data } = await apiClient.get<EnterpriseDashboard>('/enterprise', { params: { before } })
    return data
  },
  async create(name: string) {
    await apiClient.post('/enterprise', { name })
  },
  async invite(email: string) {
    const { data } = await apiClient.post<{ token: string }>('/enterprise/invites', { email })
    return data.token
  },
  async accept(token: string) {
    await apiClient.post('/enterprise/invites/accept', { token })
  },
  async setMemberStatus(id: number, status: MemberStatus) {
    await apiClient.put(`/enterprise/members/${id}`, { status })
  },
  async setGroup(id: number, enabled: boolean) {
    await apiClient.put(`/enterprise/groups/${id}`, { enabled })
  },
  async createKey(name: string, groupID: number) {
    const payload: CreateApiKeyRequest = { name, group_id: groupID, enterprise: true }
    const { data } = await apiClient.post<ApiKey>('/keys', payload)
    return data.key
  },
}
