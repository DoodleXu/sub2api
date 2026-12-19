import { mount, flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi, beforeEach } from 'vitest'
import UpstreamCostSummary from '../UpstreamCostSummary.vue'
import type { UpstreamAccounting } from '@/types/upstreamCost'
const api = vi.hoisted(() => ({ detail: vi.fn(), settings: vi.fn(), configure: vi.fn(), saveSettings: vi.fn(), refresh: vi.fn() }))
vi.mock('@/api/admin/upstreamCost', () => ({ upstreamCostAPI: api }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
const report = (patch: Partial<UpstreamAccounting> = {}): UpstreamAccounting => ({
  start: '2026-10-25T00:00:00Z', end: '2026-10-25T01:00:00Z', tracking_started_at: '2026-10-25T00:00:00Z', as_of: '2026-10-25T01:00:00Z',
  status: 'partial', income: '1', cost: '0.21409132', profit: '0.78590868', profit_rate: '0.78590868', observed_cost: '0.21409132', estimated_cost: '2.5910415', pending_income: '50', covered_sources: 1, total_sources: 2, shared: false, external_shared: false, revision: 2, reasons: [], ...patch
})
const render = (data?: UpstreamAccounting) => mount(UpstreamCostSummary, { props: { report: data, accountId: 1472 }, global: { stubs: { BaseDialog: { props: ['show'], template: '<section v-if="show"><slot /></section>' } } } })
beforeEach(() => { vi.resetAllMocks(); api.detail.mockResolvedValue({ source: null, periods: [] }); api.refresh.mockResolvedValue({ source: null }) })
describe('UpstreamCostSummary', () => {
  it('keeps missing amounts unknown instead of displaying zero', () => {
    const wrapper = render()
    expect(wrapper.text()).toContain('—')
    expect(wrapper.text()).not.toContain('$0.000000')
    expect(wrapper.text()).toContain('upstreamCost.status.uninitialized')
  })
  it('shows reconciled profit independently of pending revenue and local estimates', async () => {
    const wrapper = render(report())
    expect(wrapper.text()).toContain('$0.214091')
    expect(wrapper.text()).not.toContain('$50.785909')
    expect(wrapper.text()).toContain('78.59%')
    expect(wrapper.text()).toContain('$50.000000')
    expect(wrapper.text()).toContain('1/2')
    expect(wrapper.text()).toContain('upstreamCost.status.partial')
    await wrapper.get('button').trigger('click'); await flushPromises()
    expect(wrapper.text()).toContain('$0.785909')
  })
  it('does not hide a loss or invent a profit rate for zero revenue', async () => {
    const wrapper = render(report({ profit: '-0.2', profit_rate: null, income: '0', shared: true }))
    await wrapper.get('button').trigger('click'); await flushPromises()
    expect(wrapper.text()).toContain('$-0.200000')
    expect(wrapper.text()).toContain('/ —')
    expect(wrapper.text()).toContain('upstreamCost.shared')
  })
  it('refreshes both details and the parent report without reloading the account list', async () => {
    const wrapper = render(report())
    await wrapper.get('button').trigger('click'); await flushPromises()
    const refresh = wrapper.findAll('button').find(b => b.text() === 'upstreamCost.refresh')!
    await refresh.trigger('click'); await flushPromises()
    expect(api.refresh).toHaveBeenCalledWith(1472)
    expect(api.detail).toHaveBeenCalledTimes(2)
    expect(wrapper.emitted('refreshed')).toHaveLength(1)
  })
})
