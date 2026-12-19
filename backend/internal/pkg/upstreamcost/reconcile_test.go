package upstreamcost

import (
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func amount(s string) *decimal.Decimal { return Money(decimal.RequireFromString(s)) }
func observation(at, today, total string) *Observation {
	tm, _ := time.Parse(time.RFC3339, at)
	return &Observation{At: tm, Adapter: "sub2api_usage", Timezone: "Asia/Shanghai", Today: amount(today), Total: amount(total)}
}
func TestReconcileBaselineAndExactDelta(t *testing.T) {
	a := observation("2026-10-25T10:00:00+08:00", "0.2", "180")
	require.Empty(t, Reconcile(nil, a))
	b := observation("2026-10-25T10:05:00+08:00", "0.21409132", "180.01409132")
	p := Reconcile(a, b)
	require.Len(t, p, 1)
	require.Equal(t, "0.01409132", p[0].Cost.String())
	require.Equal(t, "confirmed", p[0].Status)
	require.Empty(t, Reconcile(b, b))
}
func TestReconcileRejectsResetAndMismatch(t *testing.T) {
	a := observation("2026-10-25T10:00:00+08:00", "2", "180")
	for _, tc := range []struct{ today, total, reason string }{{"3", "170", "counter_decreased"}, {"3", "182", "counter_mismatch"}, {"1", "181", "daily_counter_decreased"}} {
		t.Run(tc.reason, func(t *testing.T) {
			b := observation("2026-10-25T10:05:00+08:00", tc.today, tc.total)
			p := Reconcile(a, b)
			require.Nil(t, p[0].Cost)
			require.Equal(t, tc.reason, p[0].Basis)
		})
	}
}
func TestReconcileMidnightAndMissingDays(t *testing.T) {
	a := observation("2026-10-25T23:58:00+08:00", "2", "180")
	b := observation("2026-10-26T00:03:00+08:00", "0.1", "180.3")
	p := Reconcile(a, b)
	require.Len(t, p, 2)
	require.Equal(t, "0.2", p[0].Cost.String())
	require.Equal(t, "0.1", p[1].Cost.String())
	require.Equal(t, p[0].End, p[1].Start)
	b = observation("2026-10-28T00:03:00+08:00", "0.1", "190")
	p = Reconcile(a, b)
	require.Len(t, p, 1)
	require.Equal(t, "counter_interval", p[0].Basis)
	require.Equal(t, "10", p[0].Cost.String())
	b.Daily = map[string]decimal.Decimal{"2026-10-25": *amount("2.2"), "2026-10-26": *amount("4"), "2026-10-27": *amount("5.7")}
	p = Reconcile(a, b)
	require.Len(t, p, 4)
	sum := decimal.Zero
	for _, v := range p {
		sum = sum.Add(*v.Cost)
	}
	require.Equal(t, "10", sum.String())
}
func TestReconcileUnitChange(t *testing.T) {
	a := observation("2026-10-25T10:00:00+08:00", "2", "180")
	b := observation("2026-10-25T10:05:00+08:00", "3", "181")
	b.QuotaPerUnit = amount("500000")
	require.Equal(t, "measurement_changed", Reconcile(a, b)[0].Basis)
}
func TestMergeNeverSubtractsPartialCostFromWholeRevenue(t *testing.T) {
	a := &Accounting{Status: "confirmed", TotalSources: 1, CoveredSources: 1, Cost: amount("0.2"), Income: amount("1"), ObservedCost: amount("0.2")}
	b := &Accounting{Status: "failed", TotalSources: 1, PendingIncome: *amount("50")}
	out := Merge([]*Accounting{a, b}, time.Time{}, time.Now())
	require.Equal(t, "0.8", out.Profit.String())
	require.Equal(t, "1", out.Income.String())
	require.Equal(t, "50", out.PendingIncome.String())
	require.Equal(t, "partial", out.Status)
	require.Equal(t, 1, out.CoveredSources)
	out = Merge([]*Accounting{{Status: "confirmed", TotalSources: 1, CoveredSources: 1, Cost: amount("1"), Income: amount("0")}}, time.Time{}, time.Now())
	require.Equal(t, "-1", out.Profit.String())
	require.Nil(t, out.ProfitRate)
	require.Nil(t, Merge(nil, time.Time{}, time.Now()).Cost)
}
