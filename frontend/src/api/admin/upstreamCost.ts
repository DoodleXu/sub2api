import { apiClient } from '../client'
import type { UpstreamCostSummary, UpstreamCostSettings, UpstreamCostConfig, UpstreamCostDetail } from '@/types/upstreamCost'
export const upstreamCostAPI = {
  summary: async () => (await apiClient.get<UpstreamCostSummary>('/admin/dashboard/upstream-cost')).data,
  settings: async () => (await apiClient.get<UpstreamCostSettings>('/admin/accounts/upstream-cost/settings')).data,
  saveSettings: async (settings: UpstreamCostSettings) => (await apiClient.put('/admin/accounts/upstream-cost/settings', settings)).data,
  detail: async (id: number) => (await apiClient.get<UpstreamCostDetail>(`/admin/accounts/${id}/upstream-cost`)).data,
  configure: async (id: number, config: UpstreamCostConfig) => (await apiClient.put(`/admin/accounts/${id}/upstream-cost`, config)).data,
  refresh: async (id: number) => (await apiClient.post(`/admin/accounts/${id}/upstream-cost/refresh`)).data
}
