import { afterEach, describe, expect, it, vi } from 'vitest'
import { staleAccounting } from '../upstreamCost'
import type { UpstreamAccounting } from '@/types/upstreamCost'
const snapshot = { end: '2026-10-25T15:59:00Z', cost: '9', income: '10', profit: '1', profit_rate: '0.1', observed_cost: '9', as_of: '2026-10-25T15:59:00Z', covered_sources: 1, reasons: [] } as unknown as UpstreamAccounting
afterEach(() => vi.useRealTimers())
describe('cost refresh failure', () => {
  it('retains same-day amounts as explicitly stale', () => {
    vi.useFakeTimers(); vi.setSystemTime(new Date('2026-10-25T15:59:30Z'))
    expect(staleAccounting(snapshot)).toMatchObject({ cost: '9', status: 'stale' })
    expect(snapshot).not.toHaveProperty('status')
  })
  it('never relabels yesterday amounts as today, while preserving the lifetime balance', () => {
    vi.useFakeTimers(); vi.setSystemTime(new Date('2026-10-25T16:01:00Z'))
    expect(staleAccounting(snapshot)).toMatchObject({ cost: null, profit: null, as_of: null, status: 'failed' })
    expect(staleAccounting(snapshot, false)).toMatchObject({ cost: '9', status: 'stale' })
  })
})
