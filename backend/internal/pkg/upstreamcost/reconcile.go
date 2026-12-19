package upstreamcost

import (
	"github.com/shopspring/decimal"
	"time"
)

func Day(t time.Time, zone string) time.Time {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.UTC
	}
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

// Reconcile never invents an amount for a gap or allocates a multi-day counter
// proportionally. First observation is exclusively a baseline.
func Reconcile(previous, current *Observation) []Period {
	if previous == nil || current == nil || !current.At.After(previous.At) {
		return nil
	}
	gap := func(reason string) []Period {
		return []Period{{Start: previous.At, End: current.At, Status: "pending", Basis: reason}}
	}
	if previous.Adapter != current.Adapter || previous.Timezone != current.Timezone || !equalMoney(previous.QuotaPerUnit, current.QuotaPerUnit) {
		return gap("measurement_changed")
	}
	var delta *decimal.Decimal
	if previous.Total != nil && current.Total != nil {
		d := current.Total.Sub(*previous.Total)
		if d.IsNegative() {
			return gap("counter_decreased")
		}
		delta = &d
	}
	startDay, endDay := Day(previous.At, current.Timezone), Day(current.At, current.Timezone)
	makePeriod := func(start, end time.Time, cost decimal.Decimal, basis string) Period {
		return Period{Start: start, End: end, Cost: Money(cost), Status: "confirmed", Basis: basis}
	}
	if startDay.Equal(endDay) && previous.Today != nil && current.Today != nil {
		d := current.Today.Sub(*previous.Today)
		if d.IsNegative() {
			return gap("daily_counter_decreased")
		}
		if delta != nil && !delta.Equal(d) {
			return gap("counter_mismatch")
		}
		return []Period{makePeriod(previous.At, current.At, d, "daily_delta")}
	}
	if !startDay.Equal(endDay) && previous.Today != nil && current.Today != nil {
		var periods []Period
		complete := true
		sum := decimal.Zero
		for day := startDay; !day.After(endDay); day = day.AddDate(0, 0, 1) {
			amount, ok := current.Daily[day.Format("2006-01-02")]
			if day.Equal(endDay) {
				amount = *current.Today
				ok = true
			}
			if !ok {
				complete = false
				break
			}
			start, end := day, day.AddDate(0, 0, 1)
			if day.Equal(startDay) {
				start = previous.At
				amount = amount.Sub(*previous.Today)
			}
			if day.Equal(endDay) {
				end = current.At
			}
			if amount.IsNegative() {
				return gap("daily_revision_requires_review")
			}
			if end.After(start) {
				periods = append(periods, makePeriod(start, end, amount, "daily_statement"))
				sum = sum.Add(amount)
			}
		}
		if complete {
			if delta != nil && !delta.Equal(sum) {
				return gap("counter_mismatch")
			}
			return periods
		}
		if startDay.AddDate(0, 0, 1).Equal(endDay) && delta != nil {
			tail := delta.Sub(*current.Today)
			if tail.IsNegative() {
				return gap("counter_mismatch")
			}
			return []Period{makePeriod(previous.At, endDay, tail, "counter_midnight"), makePeriod(endDay, current.At, *current.Today, "daily_statement")}
		}
	}
	if delta != nil {
		return []Period{makePeriod(previous.At, current.At, *delta, "counter_interval")}
	}
	return gap("missing_interval_data")
}

func equalMoney(a, b *decimal.Decimal) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}
