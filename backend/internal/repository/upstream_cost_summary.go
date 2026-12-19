package repository

import (
	"context"
	"database/sql"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	cost "github.com/Wei-Shaw/sub2api/internal/pkg/upstreamcost"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
	"time"
)

func (r *upstreamCostRepository) ReconcileIncome(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, `SELECT fingerprint,day FROM upstream_cost_dirty_days ORDER BY day,fingerprint FOR UPDATE SKIP LOCKED LIMIT 128`)
	if err != nil {
		return err
	}
	type dirty struct {
		fp  string
		day time.Time
	}
	var days []dirty
	for rows.Next() {
		var d dirty
		if err = rows.Scan(&d.fp, &d.day); err != nil {
			_ = rows.Close()
			return err
		}
		days = append(days, d)
	}
	if err = rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for _, d := range days {
		// Match collection's source-before-period locking order.
		if _, err = tx.ExecContext(ctx, `SELECT id FROM upstream_cost_sources WHERE fingerprint=$1 FOR UPDATE`, d.fp); err != nil {
			return err
		}
		start := time.Date(d.day.Year(), d.day.Month(), d.day.Day(), 0, 0, 0, 0, time.UTC)
		end := start.AddDate(0, 0, 1)
		_, err = tx.ExecContext(ctx, `INSERT INTO upstream_cost_income_daily(fingerprint,day,income,estimate) SELECT $1,$2::date,COALESCE(SUM(income),0),COALESCE(SUM(estimate),0) FROM upstream_cost_income WHERE fingerprint=$1 AND created_at>=$3 AND created_at<$4 ON CONFLICT(fingerprint,day) DO UPDATE SET income=EXCLUDED.income,estimate=EXCLUDED.estimate`, d.fp, d.day.Format("2006-01-02"), start, end)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO upstream_cost_period_revisions(period_id,previous_cost,previous_income,previous_status,reason) SELECT p.id,p.cost,p.income,p.status,'income_reconciliation' FROM upstream_cost_periods p JOIN upstream_cost_sources s ON s.id=p.source_id WHERE s.fingerprint=$1 AND p.start_at<$3 AND p.end_at>$2 AND p.status<>'superseded' AND p.income<>(SELECT COALESCE(SUM(i.income),0) FROM upstream_cost_income i WHERE i.fingerprint=$1 AND i.created_at>=p.start_at AND i.created_at<p.end_at)`, d.fp, start, end)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE upstream_cost_periods p SET income=(SELECT COALESCE(SUM(i.income),0) FROM upstream_cost_income i WHERE i.fingerprint=$1 AND i.created_at>=p.start_at AND i.created_at<p.end_at),revision=p.revision+1,updated_at=now() FROM upstream_cost_sources s WHERE s.id=p.source_id AND s.fingerprint=$1 AND p.start_at<$3 AND p.end_at>$2 AND p.status<>'superseded'`, d.fp, start, end)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE upstream_cost_sources SET revision=revision+1 WHERE fingerprint=$1`, d.fp)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM upstream_cost_dirty_days WHERE fingerprint=$1 AND day=$2::date`, d.fp, d.day.Format("2006-01-02"))
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Both account and dashboard handlers use this contract. Complete UTC days
// read financial rollups; only boundary days read the indexed income ledger.
func (r *upstreamCostRepository) Summary(ctx context.Context, ids []int64, start, end time.Time) (*cost.Accounting, error) {
	reports, err := r.Summaries(ctx, ids, start, end)
	if err != nil {
		return nil, err
	}
	return reports[0], nil
}
func (r *upstreamCostRepository) Summaries(ctx context.Context, ids []int64, start, end time.Time) (map[int64]*cost.Accounting, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	return r.summaries(ctx, tx, ids, start, end)
}
func (r *upstreamCostRepository) DashboardSummary(ctx context.Context, now time.Time) (*cost.Summary, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	today, err := r.summaries(ctx, tx, nil, timezone.StartOfDay(now), now)
	if err != nil {
		return nil, err
	}
	total, err := r.summaries(ctx, tx, nil, time.Time{}, now)
	if err != nil {
		return nil, err
	}
	cfg, err := r.Settings(ctx)
	if err != nil {
		return nil, err
	}
	return &cost.Summary{Today: today[0], Total: total[0], Shadow: cfg.Shadow, Enabled: cfg.Enabled}, nil
}
func (r *upstreamCostRepository) summaries(ctx context.Context, q costQueryReader, ids []int64, start, end time.Time) (map[int64]*cost.Accounting, error) {
	sources, err := r.sources(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	reports := map[int64]*cost.Accounting{0: cost.Merge(nil, start, end)}
	for _, id := range ids {
		reports[id] = cost.Merge(nil, start, end)
	}
	if len(sources) == 0 {
		return reports, nil
	}
	sourceIDs := make([]int64, 0, len(sources))
	byID := map[int64]*cost.Source{}
	for i := range sources {
		sourceIDs = append(sourceIDs, sources[i].ID)
		byID[sources[i].ID] = &sources[i]
	}
	rows, err := q.QueryContext(ctx, `
 WITH ranges AS (
  SELECT s.id,s.fingerprint,GREATEST(s.created_at,$2::timestamptz) AS lo,$3::timestamptz AS hi FROM upstream_cost_sources s WHERE s.id=ANY($1)
 ), bounds AS (
  SELECT *,date_trunc('day',lo AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'+interval '1 day' AS full_lo,date_trunc('day',hi AT TIME ZONE 'UTC') AT TIME ZONE 'UTC' AS full_hi FROM ranges
 )
 SELECT b.id,COALESCE(p.amount,0),COALESCE(p.income,0),COALESCE(p.samples,0),COALESCE(p.pending,0),p.as_of,
  COALESCE(d.income,0)+COALESCE(t.income,0),COALESCE(d.estimate,0)+COALESCE(t.estimate,0)
 FROM bounds b
 LEFT JOIN LATERAL (
  SELECT SUM(cost) FILTER(WHERE status='confirmed' AND start_at>=b.lo AND end_at<=b.hi) AS amount,
   SUM(income) FILTER(WHERE status='confirmed' AND start_at>=b.lo AND end_at<=b.hi) AS income,
   COUNT(*) FILTER(WHERE status='confirmed' AND start_at>=b.lo AND end_at<=b.hi) AS samples,
   COUNT(*) FILTER(WHERE status<>'confirmed' OR start_at<b.lo OR end_at>b.hi) AS pending,
   MAX(end_at) FILTER(WHERE status='confirmed' AND start_at>=b.lo AND end_at<=b.hi) AS as_of
  FROM upstream_cost_periods WHERE source_id=b.id AND status<>'superseded' AND start_at<b.hi AND end_at>b.lo
 ) p ON true
 LEFT JOIN LATERAL (
  SELECT SUM(income) income,SUM(estimate) estimate FROM upstream_cost_income_daily WHERE fingerprint=b.fingerprint AND day>=(b.full_lo AT TIME ZONE 'UTC')::date AND day<(b.full_hi AT TIME ZONE 'UTC')::date
 ) d ON true
 LEFT JOIN LATERAL (
  SELECT SUM(income) income,SUM(estimate) estimate FROM upstream_cost_income WHERE fingerprint=b.fingerprint AND created_at>=b.lo AND created_at<b.hi AND (created_at<b.full_lo OR created_at>=b.full_hi)
 ) t ON true`, pq.Array(sourceIDs), start, end)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	parts := map[int64][]*cost.Accounting{}
	for rows.Next() {
		var id, samples, pending int64
		var amount, income, totalIncome, estimate decimal.Decimal
		var asOf *time.Time
		if err = rows.Scan(&id, &amount, &income, &samples, &pending, &asOf, &totalIncome, &estimate); err != nil {
			return nil, err
		}
		src := byID[id]
		if !src.HasActiveBindings && samples == 0 && pending == 0 && totalIncome.IsZero() && estimate.IsZero() {
			continue
		}
		a := &cost.Accounting{Start: start, End: end, TrackingStartedAt: src.TrackingStartedAt, AsOf: asOf, Status: src.Status, TotalSources: 1, EstimatedCost: estimate, PendingIncome: totalIncome, Revision: src.Revision, Shared: len(src.AccountIDs) > 1, ExternalShared: src.Config.ExternalShared, Reasons: []string{}}
		if samples > 0 {
			a.ObservedCost = cost.Money(amount)
			if !src.Config.ExternalShared {
				a.Cost = cost.Money(amount)
				a.Income = cost.Money(income)
				a.CoveredSources = 1
				a.PendingIncome = totalIncome.Sub(income)
				a.Status = "confirmed"
			}
		}
		if samples == 0 && src.TrackingStartedAt != nil && (a.Status == "confirmed" || a.Status == "partial") {
			a.Status = "collecting"
		}
		if pending > 0 {
			a.Status = "partial"
			a.Reasons = append(a.Reasons, "interval_gap")
		}
		if !a.PendingIncome.IsZero() {
			a.Status = "partial"
			a.Reasons = append(a.Reasons, "unreconciled_income")
		}
		if src.Config.ExternalShared {
			a.Status = "partial"
			a.Reasons = append(a.Reasons, "external_shared")
		}
		if src.HasActiveBindings && !src.Config.Enabled {
			a.Status = "partial"
			a.Reasons = append(a.Reasons, "disabled")
		}
		if src.Status == "partial" && src.LastError != "" && src.Previous != nil && !end.Before(src.Previous.At) {
			a.Status = "partial"
			a.Reasons = append(a.Reasons, src.LastError)
		}
		if src.HasActiveBindings && (src.Status == "failed" || src.Status == "unsupported") {
			a.Status = src.Status
			a.Reasons = append(a.Reasons, src.LastError)
		}
		if src.HasActiveBindings && src.FreshUntil != nil && time.Now().After(*src.FreshUntil) {
			a.Status = "stale"
			a.Reasons = append(a.Reasons, "stale")
		}
		parts[0] = append(parts[0], a)
		for _, accountID := range src.AccountIDs {
			parts[accountID] = append(parts[accountID], a)
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	for id, p := range parts {
		reports[id] = cost.Merge(p, start, end)
	}
	return reports, nil
}
