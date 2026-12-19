package upstreamcost

import (
	"github.com/shopspring/decimal"
	"sort"
	"time"
)

func Merge(parts []*Accounting, start, end time.Time) *Accounting {
	out := &Accounting{Start: start, End: end, Status: "uninitialized", Reasons: []string{}}
	income, amount, observed := decimal.Zero, decimal.Zero, decimal.Zero
	hasAmount, hasObserved := false, false
	reasons := map[string]bool{}
	rank := map[string]int{"uninitialized": 0, "confirmed": 1, "collecting": 2, "partial": 3, "unsupported": 4, "failed": 5, "stale": 6}
	highest := 0
	for _, p := range parts {
		out.TotalSources += p.TotalSources
		out.CoveredSources += p.CoveredSources
		out.EstimatedCost = out.EstimatedCost.Add(p.EstimatedCost)
		out.PendingIncome = out.PendingIncome.Add(p.PendingIncome)
		out.Revision += p.Revision
		out.Shared = out.Shared || p.Shared
		out.ExternalShared = out.ExternalShared || p.ExternalShared
		if p.Cost != nil && p.Income != nil {
			hasAmount = true
			amount = amount.Add(*p.Cost)
			income = income.Add(*p.Income)
		}
		if p.ObservedCost != nil {
			hasObserved = true
			observed = observed.Add(*p.ObservedCost)
		}
		if p.TrackingStartedAt != nil && (out.TrackingStartedAt == nil || p.TrackingStartedAt.Before(*out.TrackingStartedAt)) {
			v := *p.TrackingStartedAt
			out.TrackingStartedAt = &v
		}
		if p.AsOf != nil && (out.AsOf == nil || p.AsOf.Before(*out.AsOf)) {
			v := *p.AsOf
			out.AsOf = &v
		}
		if rank[p.Status] > highest {
			highest = rank[p.Status]
			out.Status = p.Status
		}
		for _, reason := range p.Reasons {
			reasons[reason] = true
		}
	}
	if hasAmount {
		out.Cost = Money(amount)
		out.Income = Money(income)
		out.Profit = Money(income.Sub(amount))
		if income.IsPositive() {
			out.ProfitRate = Money(out.Profit.DivRound(income, 12))
		}
		if out.Status != "confirmed" && out.Status != "stale" {
			out.Status = "partial"
		}
	}
	if hasObserved {
		out.ObservedCost = Money(observed)
	}
	if out.CoveredSources < out.TotalSources && hasAmount && out.Status == "confirmed" {
		out.Status = "partial"
	}
	for reason := range reasons {
		out.Reasons = append(out.Reasons, reason)
	}
	sort.Strings(out.Reasons)
	if start.IsZero() && out.TrackingStartedAt != nil {
		out.Start = *out.TrackingStartedAt
	}
	return out
}
