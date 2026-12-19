export type CostAmount = string | number | null
export interface UpstreamAccounting {
  start: string
  end: string
  tracking_started_at: string | null
  as_of: string | null
  status: string
  income: CostAmount
  cost: CostAmount
  profit: CostAmount
  profit_rate: CostAmount
  observed_cost: CostAmount
  estimated_cost: CostAmount
  pending_income: CostAmount
  covered_sources: number
  total_sources: number
  shared: boolean
  external_shared: boolean
  revision: number
  reasons: string[]
}
export interface UpstreamCostSummary {
  today: UpstreamAccounting
  total: UpstreamAccounting
  shadow: boolean
}
export interface UpstreamCostSettings { enabled: boolean; interval_minutes: number; shadow: boolean }
export interface UpstreamCostConfig { enabled: boolean; external_shared: boolean; timezone: string; quota_per_unit: CostAmount }
export interface UpstreamCostSource {
  id: number; origin: string; account_ids: number[]; config: UpstreamCostConfig
  observation: { at: string; today: CostAmount; total: CostAmount; adapter: string; timezone_basis: string; unit_basis: string } | null
  status: string; last_error?: string; next_at: string; tracking_started_at: string | null
}
export interface UpstreamCostPeriod { start: string; end: string; cost: CostAmount; income: CostAmount; status: string; basis: string; revision: number }
export interface UpstreamCostDetail { source: UpstreamCostSource | null; periods: UpstreamCostPeriod[] | null }
