package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	cost "github.com/Wei-Shaw/sub2api/internal/pkg/upstreamcost"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

type upstreamCostRepository struct{ db *sql.DB }

func NewUpstreamCostRepository(db *sql.DB) service.UpstreamCostRepository {
	return &upstreamCostRepository{db: db}
}
func (r *upstreamCostRepository) Settings(ctx context.Context) (cost.Settings, error) {
	cfg := cost.DefaultSettings()
	var raw []byte
	err := r.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key='upstream_cost_settings'").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal(raw, &cfg)
	return cfg, err
}
func (r *upstreamCostRepository) SetSettings(ctx context.Context, cfg cost.Settings) error {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `INSERT INTO settings(key,value,updated_at) VALUES('upstream_cost_settings',$1,now()) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_at=now()`, string(raw))
	return err
}
func (r *upstreamCostRepository) AccountIDs(ctx context.Context, after int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id FROM accounts WHERE id>$1 AND type='apikey' AND deleted_at IS NULL AND archived_at IS NULL ORDER BY id LIMIT 100`, after)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
func (r *upstreamCostRepository) Bind(ctx context.Context, bindings []service.CostBinding) error {
	if len(bindings) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, b := range bindings {
		// Per-account lock prevents discovery and manual refresh racing a key change.
		var id int64
		expected, marshalErr := json.Marshal(b.Credentials)
		if marshalErr != nil {
			return marshalErr
		}
		if err = tx.QueryRowContext(ctx, `SELECT id FROM accounts WHERE id=$1 AND deleted_at IS NULL AND archived_at IS NULL AND credentials=$2::jsonb FOR UPDATE`, b.AccountID, expected).Scan(&id); errors.Is(err, sql.ErrNoRows) {
			continue
		} else if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO upstream_cost_sources(fingerprint,origin,created_at) VALUES($1,$2,LEAST(now(),COALESCE((SELECT MIN(created_at) FROM upstream_cost_income WHERE fingerprint=$1),now()))) ON CONFLICT(fingerprint) DO NOTHING`, b.Fingerprint, b.Origin)
		if err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, `SELECT id FROM upstream_cost_sources WHERE fingerprint=$1`, b.Fingerprint).Scan(&id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE upstream_cost_bindings SET valid_until=now() WHERE account_id=$1 AND valid_until IS NULL AND source_id<>$2`, b.AccountID, id)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO upstream_cost_bindings(source_id,account_id,enabled) VALUES($1,$2,COALESCE((SELECT enabled FROM upstream_cost_bindings WHERE account_id=$2 ORDER BY valid_from DESC,id DESC LIMIT 1),true)) ON CONFLICT(account_id) WHERE valid_until IS NULL DO NOTHING`, id, b.AccountID)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (r *upstreamCostRepository) CloseInactive(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `UPDATE upstream_cost_bindings b SET valid_until=now() WHERE b.valid_until IS NULL AND NOT EXISTS(SELECT 1 FROM accounts a WHERE a.id=b.account_id AND a.type='apikey' AND a.deleted_at IS NULL AND a.archived_at IS NULL)`)
	return err
}

const costSourceColumns = `s.id,s.fingerprint,s.origin,s.config,s.baseline,s.observation,s.tracking_started_at,s.status,s.last_error,s.next_at,s.retry_not_before,s.fresh_until,s.failure_count,COALESCE(s.lease_token,''),s.revision`

func scanCostSource(row interface{ Scan(...any) error }) (*cost.Source, error) {
	src := &cost.Source{}
	var cfg, baseline, observation []byte
	err := row.Scan(&src.ID, &src.Fingerprint, &src.Origin, &cfg, &baseline, &observation, &src.TrackingStartedAt, &src.Status, &src.LastError, &src.NextAt, &src.RetryNotBefore, &src.FreshUntil, &src.FailureCount, &src.Lease, &src.Revision)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(cfg, &src.Config); err != nil {
		return nil, err
	}
	if len(baseline) > 0 {
		if err = json.Unmarshal(baseline, &src.Baseline); err != nil {
			return nil, err
		}
	}
	if len(observation) > 0 {
		if err = json.Unmarshal(observation, &src.Previous); err != nil {
			return nil, err
		}
	}
	return src, nil
}
func (r *upstreamCostRepository) SourceForAccount(ctx context.Context, id int64) (*cost.Source, error) {
	sources, err := r.Sources(ctx, []int64{id})
	if err != nil || len(sources) == 0 {
		return nil, err
	}
	for i := len(sources) - 1; i >= 0; i-- {
		src := sources[i]
		var active bool
		if err = r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM upstream_cost_bindings WHERE account_id=$1 AND source_id=$2 AND valid_until IS NULL)`, id, src.ID).Scan(&active); err != nil {
			return nil, err
		}
		if active {
			if err = r.db.QueryRowContext(ctx, `SELECT enabled FROM upstream_cost_bindings WHERE source_id=$1 AND account_id=$2 AND valid_until IS NULL`, src.ID, id).Scan(&src.Config.Enabled); err != nil {
				return nil, err
			}
			return &src, nil
		}
	}
	return nil, nil
}

type costQueryReader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (r *upstreamCostRepository) Sources(ctx context.Context, ids []int64) ([]cost.Source, error) {
	return r.sources(ctx, r.db, ids)
}
func (r *upstreamCostRepository) sources(ctx context.Context, q costQueryReader, ids []int64) ([]cost.Source, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+costSourceColumns+` FROM upstream_cost_sources s WHERE ($1::bigint[] IS NULL OR EXISTS(SELECT 1 FROM upstream_cost_bindings b WHERE b.source_id=s.id AND b.account_id=ANY($1))) ORDER BY s.id`, nullableCostIDs(ids))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	sources := []cost.Source{}
	for rows.Next() {
		src, e := scanCostSource(rows)
		if e != nil {
			return nil, e
		}
		sources = append(sources, *src)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	bindings, e := q.QueryContext(ctx, `SELECT source_id,array_agg(DISTINCT account_id ORDER BY account_id),bool_or(enabled AND valid_until IS NULL),bool_or(valid_until IS NULL) FROM upstream_cost_bindings GROUP BY source_id`)
	if e != nil {
		return nil, e
	}
	defer func() { _ = bindings.Close() }()
	m := map[int64][]int64{}
	enabled := map[int64]bool{}
	bound := map[int64]bool{}
	for bindings.Next() {
		var id int64
		var accountIDs pq.Int64Array
		var active, attached bool
		if e = bindings.Scan(&id, &accountIDs, &active, &attached); e != nil {
			return nil, e
		}
		m[id] = accountIDs
		enabled[id] = active
		bound[id] = attached
	}
	for i := range sources {
		sources[i].AccountIDs = m[sources[i].ID]
		sources[i].Config.Enabled = sources[i].Config.Enabled && enabled[sources[i].ID]
		sources[i].HasActiveBindings = bound[sources[i].ID]
	}
	return sources, bindings.Err()
}
func nullableCostIDs(ids []int64) any {
	if ids == nil {
		return nil
	}
	return pq.Array(ids)
}
func (r *upstreamCostRepository) Claim(ctx context.Context, accountID int64, now time.Time) (*cost.Source, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var acquired bool
	if err = tx.QueryRowContext(ctx, `SELECT pg_try_advisory_xact_lock(250251)`).Scan(&acquired); err != nil || !acquired {
		return nil, err
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM upstream_cost_sources WHERE lease_until>$1`, now).Scan(&count); err != nil {
		return nil, err
	}
	if count >= 4 {
		return nil, nil
	}
	row := tx.QueryRowContext(ctx, `SELECT `+costSourceColumns+` FROM upstream_cost_sources s WHERE COALESCE((s.config->>'enabled')::boolean,true) AND (s.lease_until IS NULL OR s.lease_until<=$2) AND (s.retry_not_before IS NULL OR s.retry_not_before<=$2) AND ((s.next_at<=$2) OR $1>0) AND EXISTS(SELECT 1 FROM upstream_cost_bindings b JOIN accounts a ON a.id=b.account_id WHERE b.source_id=s.id AND b.valid_until IS NULL AND b.enabled AND a.deleted_at IS NULL AND a.archived_at IS NULL AND ($1=0 OR a.id=$1)) AND NOT EXISTS(SELECT 1 FROM upstream_cost_sources busy WHERE split_part(busy.origin,'/',3)=split_part(s.origin,'/',3) AND busy.lease_until>$2) ORDER BY s.next_at,s.id FOR UPDATE SKIP LOCKED LIMIT 1`, accountID, now)
	src, err := scanCostSource(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	err = tx.QueryRowContext(ctx, `SELECT b.account_id FROM upstream_cost_bindings b JOIN accounts a ON a.id=b.account_id WHERE b.source_id=$1 AND b.valid_until IS NULL AND b.enabled AND a.deleted_at IS NULL AND a.archived_at IS NULL ORDER BY a.last_used_at DESC NULLS LAST,b.account_id LIMIT 1`, src.ID).Scan(&src.AccountID)
	if err != nil {
		return nil, err
	}
	src.Lease = uuid.NewString()
	_, err = tx.ExecContext(ctx, `UPDATE upstream_cost_sources SET lease_token=$2,lease_until=$3 WHERE id=$1`, src.ID, src.Lease, now.Add(45*time.Second))
	if err != nil {
		return nil, err
	}
	return src, tx.Commit()
}
func (r *upstreamCostRepository) Save(ctx context.Context, src *cost.Source, obs *cost.Observation, periods []cost.Period, interval time.Duration) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var token string
	expectedConfig, err := json.Marshal(src.Config)
	if err != nil {
		return err
	}
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE(lease_token,'') FROM upstream_cost_sources WHERE id=$1 AND config=$2::jsonb FOR UPDATE`, src.ID, expectedConfig).Scan(&token); err != nil {
		return err
	}
	if token != src.Lease {
		return errors.New("cost collection lease changed")
	}
	// Do not publish a result after the representative account changed identity or
	// lifecycle while the request was in flight. Discovery closes stale bindings.
	var valid bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM upstream_cost_bindings b JOIN accounts a ON a.id=b.account_id WHERE b.source_id=$1 AND b.account_id=$2 AND b.valid_until IS NULL AND a.deleted_at IS NULL AND a.archived_at IS NULL AND a.credentials=$3::jsonb FOR SHARE OF a,b)`, src.ID, src.AccountID, src.ExpectedCredentials).Scan(&valid); err != nil {
		return err
	}
	if !valid {
		return errors.New("cost source binding changed")
	}
	raw, err := json.Marshal(obs)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO upstream_cost_snapshots(source_id,observed_at,data,status) VALUES($1,$2,$3,'ok') ON CONFLICT DO NOTHING`, src.ID, obs.At, raw)
	if err != nil {
		return err
	}
	for _, p := range periods {
		if !p.End.After(p.Start) {
			continue
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO upstream_cost_periods(source_id,start_at,end_at,cost,income,status,basis) SELECT $1,$2,$3,$4,COALESCE(SUM(income),0),$5,$6 FROM upstream_cost_income WHERE fingerprint=$7 AND created_at>=$2 AND created_at<$3 ON CONFLICT(source_id,start_at,end_at) DO NOTHING`, src.ID, p.Start, p.End, p.Cost, p.Status, p.Basis, src.Fingerprint)
		if err != nil {
			return err
		}
	}
	// Revisit closed days only when the upstream supplies an authoritative daily
	// statement. Replace sampling intervals as a whole, never proportionally.
	if src.Baseline != nil && src.Baseline.Timezone == obs.Timezone {
		for day, amount := range obs.Daily {
			loc, e := time.LoadLocation(obs.Timezone)
			if e != nil {
				return e
			}
			begin, e := time.ParseInLocation("2006-01-02", day, loc)
			if e != nil {
				continue
			}
			end := begin.AddDate(0, 0, 1)
			if !end.After(src.Baseline.At) || end.After(cost.Day(obs.At, obs.Timezone)) {
				continue
			}
			if begin.Before(src.Baseline.At) {
				begin = src.Baseline.At
				if src.Baseline.Today == nil {
					continue
				}
				amount = amount.Sub(*src.Baseline.Today)
			}
			if amount.IsNegative() {
				continue
			}
			var already bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM upstream_cost_periods WHERE source_id=$1 AND start_at=$2 AND end_at=$3 AND status='confirmed' AND basis='daily_statement' AND cost=$4)`, src.ID, begin, end, amount).Scan(&already); err != nil {
				return err
			}
			if already {
				continue
			}
			// Counter intervals spanning a missing day cannot be split safely here.
			var crossing bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM upstream_cost_periods WHERE source_id=$1 AND start_at<$3 AND end_at>$2 AND (start_at<$2 OR end_at>$3))`, src.ID, begin, end).Scan(&crossing); err != nil {
				return err
			}
			if crossing {
				continue
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO upstream_cost_period_revisions(period_id,previous_cost,previous_income,previous_status,reason) SELECT id,cost,income,status,'daily_statement_reconciliation' FROM upstream_cost_periods WHERE source_id=$1 AND start_at>=$2 AND end_at<=$3 AND status<>'superseded'`, src.ID, begin, end)
			if err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, `UPDATE upstream_cost_periods SET status='superseded',revision=revision+1,updated_at=now() WHERE source_id=$1 AND start_at>=$2 AND end_at<=$3 AND status<>'superseded'`, src.ID, begin, end)
			if err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO upstream_cost_periods(source_id,start_at,end_at,cost,income,status,basis) SELECT $1,$2,$3,$4,COALESCE(SUM(income),0),'confirmed','daily_statement' FROM upstream_cost_income WHERE fingerprint=$5 AND created_at>=$2 AND created_at<$3 ON CONFLICT(source_id,start_at,end_at) DO UPDATE SET cost=EXCLUDED.cost,income=EXCLUDED.income,status='confirmed',basis='daily_statement',revision=upstream_cost_periods.revision+1,updated_at=now()`, src.ID, begin, end, amount, src.Fingerprint)
			if err != nil {
				return err
			}
		}
	}
	rebase := false
	status := "confirmed"
	for _, p := range periods {
		if p.Basis == "measurement_changed" || p.Basis == "counter_decreased" || p.Basis == "daily_counter_decreased" {
			rebase = true
		}
		if p.Status != "confirmed" {
			status = "partial"
		}
	}
	if src.Previous == nil {
		status = "collecting"
	}
	warning := ""
	if src.Previous != nil && src.Previous.Requests != nil && obs.Requests != nil && cost.Day(src.Previous.At, obs.Timezone).Equal(cost.Day(obs.At, obs.Timezone)) {
		var localRequests int64
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM upstream_cost_income WHERE fingerprint=$1 AND created_at>=$2 AND created_at<$3`, src.Fingerprint, src.Previous.At, obs.At).Scan(&localRequests); err != nil {
			return err
		}
		if *obs.Requests-*src.Previous.Requests != localRequests {
			warning = "request_count_mismatch"
			status = "partial"
		}
	}

	_, err = tx.ExecContext(ctx, `UPDATE upstream_cost_sources SET baseline=CASE WHEN $7 THEN $2 ELSE COALESCE(baseline,$2) END,observation=$2,tracking_started_at=COALESCE(tracking_started_at,$3),status=$4,last_error=$8,failure_count=0,retry_not_before=NULL,next_at=$5,fresh_until=$6,lease_until=NULL,lease_token=NULL,revision=revision+1 WHERE id=$1`, src.ID, raw, obs.At, status, obs.At.Add(interval), obs.At.Add(2*interval), rebase, warning)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (r *upstreamCostRepository) Fail(ctx context.Context, src *cost.Source, code string, delay, hardDelay time.Duration) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	status := "failed"
	if code == "unsupported" {
		status = "unsupported"
	}
	res, err := tx.ExecContext(ctx, `UPDATE upstream_cost_sources SET status=$3,last_error=$4,failure_count=failure_count+1,next_at=now()+$5::interval,retry_not_before=CASE WHEN $6::double precision>0 THEN now()+($6::double precision*interval '1 second') ELSE NULL END,lease_until=NULL,lease_token=NULL,revision=revision+1 WHERE id=$1 AND lease_token=$2`, src.ID, src.Lease, status, code, fmt.Sprintf("%f seconds", delay.Seconds()), hardDelay.Seconds())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 0 {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO upstream_cost_snapshots(source_id,observed_at,status,error_code) VALUES($1,now(),$2,$3)`, src.ID, status, code)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (r *upstreamCostRepository) Configure(ctx context.Context, accountID int64, cfg cost.Config) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	enabled := cfg.Enabled
	cfg.Enabled = true
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE upstream_cost_sources s SET config=$2,next_at=GREATEST(now(),COALESCE(retry_not_before,now())),revision=revision+1 WHERE EXISTS(SELECT 1 FROM upstream_cost_bindings b WHERE b.source_id=s.id AND b.account_id=$1 AND b.valid_until IS NULL)`, accountID, raw)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE upstream_cost_bindings SET enabled=$2 WHERE account_id=$1 AND valid_until IS NULL`, accountID, enabled)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (r *upstreamCostRepository) Periods(ctx context.Context, id int64) ([]cost.Period, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT start_at,end_at,cost,income,status,basis,revision FROM upstream_cost_periods WHERE source_id=$1 AND status<>'superseded' ORDER BY start_at DESC LIMIT 200`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := []cost.Period{}
	for rows.Next() {
		var p cost.Period
		var amount decimal.NullDecimal
		if err = rows.Scan(&p.Start, &p.End, &amount, &p.Income, &p.Status, &p.Basis, &p.Revision); err != nil {
			return nil, err
		}
		if amount.Valid {
			p.Cost = &amount.Decimal
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

// WakeActive promotes a previously idle source without waiting for its old
// 30-minute deadline. Neither an active lease nor failure/Retry-After is reset.
func (r *upstreamCostRepository) WakeActive(ctx context.Context, interval time.Duration) error {
	_, err := r.db.ExecContext(ctx, `UPDATE upstream_cost_sources s SET next_at=now()
 WHERE s.failure_count=0 AND (s.retry_not_before IS NULL OR s.retry_not_before<=now()) AND s.next_at>now() AND (s.lease_until IS NULL OR s.lease_until<=now())
 AND COALESCE((s.config->>'enabled')::boolean,true)
 AND (s.observation->>'at')::timestamptz <= now()-$1::interval
 AND EXISTS(SELECT 1 FROM upstream_cost_bindings b JOIN accounts a ON a.id=b.account_id
 WHERE b.source_id=s.id AND b.valid_until IS NULL AND b.enabled AND a.deleted_at IS NULL AND a.archived_at IS NULL AND a.last_used_at>=now()-interval '30 minutes')`, fmt.Sprintf("%f seconds", interval.Seconds()))
	return err
}
