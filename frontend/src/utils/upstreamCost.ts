import type { UpstreamAccounting } from '@/types/upstreamCost'
const day = (value: string | Date) => new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Shanghai', year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date(value))
// A failed refresh may retain a dated financial observation, but yesterday's
// amounts must never be relabelled as today's costs.
export function staleAccounting(report?: UpstreamAccounting | null, todayOnly = true): UpstreamAccounting | undefined {
  if (!report) return undefined
  if (todayOnly && day(report.end) !== day(new Date())) return { ...report, cost: null, income: null, profit: null, profit_rate: null, observed_cost: null, as_of: null, covered_sources: 0, status: 'failed', reasons: ['accounting_unavailable'] }
  return { ...report, status: 'stale', reasons: [...new Set([...report.reasons, 'accounting_unavailable'])] }
}
