//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"fmt"
	cost "github.com/Wei-Shaw/sub2api/internal/pkg/upstreamcost"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func newCostAccount(t *testing.T, r *upstreamCostRepository, host, key string) *service.Account {
	t.Helper()
	a := mustCreateAccount(t, integrationEntClient, &service.Account{Name: "cost-" + key, Type: service.AccountTypeAPIKey, Credentials: map[string]any{"base_url": host, "api_key": key}})
	fp, base := service.UpstreamCostIdentity(a)
	require.NoError(t, r.Bind(context.Background(), []service.CostBinding{{AccountID: a.ID, Fingerprint: fp, Origin: base, Credentials: a.Credentials}}))
	return a
}
func claimCost(t *testing.T, r *upstreamCostRepository, a *service.Account) *cost.Source {
	t.Helper()
	s, err := r.Claim(context.Background(), a.ID, time.Now())
	require.NoError(t, err)
	require.NotNil(t, s)
	s.ExpectedCredentials, _ = json.Marshal(a.Credentials)
	return s
}
func costObservation(at time.Time, today, total string) *cost.Observation {
	return &cost.Observation{At: at, Timezone: "Asia/Shanghai", TimezoneBasis: "configured", Adapter: "sub2api_usage", Today: cost.Money(decimal.RequireFromString(today)), Total: cost.Money(decimal.RequireFromString(total))}
}
func TestUpstreamCostAccountingIntegration(t *testing.T) {
	ctx := context.Background()
	r := &upstreamCostRepository{db: integrationDB}
	a := newCostAccount(t, r, "https://cost-accounting.example.com", "cost-key")
	b := newCostAccount(t, r, "https://cost-accounting.example.com/v1", "cost-key")
	src := claimCost(t, r, a)
	start := cost.Day(time.Now(), "Asia/Shanghai").Add(-12 * time.Hour)
	_, err := integrationDB.ExecContext(ctx, `UPDATE upstream_cost_sources SET created_at=$2 WHERE id=$1`, src.ID, start)
	require.NoError(t, err)
	first := costObservation(start, "2", "100")
	require.NoError(t, r.Save(ctx, src, first, nil, 5*time.Minute))
	report, err := r.Summary(ctx, []int64{a.ID}, time.Time{}, time.Now())
	require.NoError(t, err)
	require.Nil(t, report.Cost)
	require.Contains(t, []string{"collecting", "stale"}, report.Status)
	user := mustCreateUser(t, integrationEntClient, &service.User{})
	key := mustCreateApiKey(t, integrationEntClient, &service.APIKey{UserID: user.ID, Name: "cost-test-key"})
	fp, _ := service.UpstreamCostIdentity(a)
	usage := &service.UsageLog{UserID: user.ID, APIKeyID: key.ID, AccountID: a.ID, RequestID: "cost-income-first", Model: "model", ActualCost: 1, TotalCost: 3, CreatedAt: start.Add(time.Minute), CostSourceFingerprint: &fp}
	usageRepo := &usageLogRepository{sql: integrationDB}
	_, err = usageRepo.Create(ctx, usage)
	require.NoError(t, err)
	src = claimCost(t, r, a)
	second := costObservation(start.Add(5*time.Minute), "2.21409132", "100.21409132")
	require.NoError(t, r.Save(ctx, src, second, cost.Reconcile(src.Previous, second), 5*time.Minute))
	report, err = r.Summary(ctx, []int64{a.ID, b.ID}, time.Time{}, time.Now())
	require.NoError(t, err)
	require.Equal(t, 1, report.TotalSources)
	require.True(t, report.Shared)
	require.Equal(t, "0.21409132", report.Cost.String())
	require.Equal(t, "0.78590868", report.Profit.String())
	reports, err := r.Summaries(ctx, []int64{a.ID, b.ID}, time.Time{}, time.Now())
	require.NoError(t, err)
	require.Equal(t, reports[0].Cost.String(), reports[a.ID].Cost.String())
	require.Equal(t, reports[a.ID].Cost.String(), reports[b.ID].Cost.String())
	// Duplicate writes and a repeated save cannot double-book revenue or cost.
	_, err = usageRepo.Create(ctx, usage)
	require.NoError(t, err)
	require.Error(t, r.Save(ctx, src, second, cost.Reconcile(src.Previous, second), 5*time.Minute))
	// A late financial correction is reconciled in the same bounded interval.
	_, err = integrationDB.ExecContext(ctx, `UPDATE usage_logs SET actual_cost=1.5 WHERE id=$1`, usage.ID)
	require.NoError(t, err)
	require.NoError(t, r.ReconcileIncome(ctx))
	report, err = r.Summary(ctx, []int64{a.ID}, time.Time{}, time.Now())
	require.NoError(t, err)
	require.Equal(t, "1.28590868", report.Profit.String())
	// Retention is not a refund. The independent financial projection survives.
	_, err = integrationDB.ExecContext(ctx, `DELETE FROM usage_logs WHERE id=$1`, usage.ID)
	require.NoError(t, err)
	require.NoError(t, r.ReconcileIncome(ctx))
	report, err = r.Summary(ctx, []int64{a.ID}, time.Time{}, time.Now())
	require.NoError(t, err)
	require.Equal(t, "1.5", report.Income.String())
	cfg := cost.DefaultConfig()
	cfg.ExternalShared = true
	require.NoError(t, r.Configure(ctx, a.ID, cfg))
	report, err = r.Summary(ctx, []int64{a.ID}, time.Time{}, time.Now())
	require.NoError(t, err)
	require.Nil(t, report.Profit)
	require.Nil(t, report.Cost)
	require.Equal(t, "0.21409132", report.ObservedCost.String())
}
func TestUpstreamCostLeaseAndIdentityIntegration(t *testing.T) {
	ctx := context.Background()
	r := &upstreamCostRepository{db: integrationDB}
	var sources []*cost.Source
	var accounts []*service.Account
	for i := 0; i < 5; i++ {
		a := newCostAccount(t, r, fmt.Sprintf("https://lease-%d.example.com", i), fmt.Sprintf("lease-%d", i))
		accounts = append(accounts, a)
		src, err := r.Claim(ctx, a.ID, time.Now())
		require.NoError(t, err)
		if i < 4 {
			require.NotNil(t, src)
			sources = append(sources, src)
		} else {
			require.Nil(t, src)
		}
	}
	for _, src := range sources {
		require.NoError(t, r.Fail(ctx, src, "http_429", time.Hour, time.Hour))
	}
	blocked, err := r.Claim(ctx, accounts[0].ID, time.Now())
	require.NoError(t, err)
	require.Nil(t, blocked, "manual calls must respect Retry-After")
	a := accounts[4]
	src := claimCost(t, r, a)
	_, err = integrationDB.ExecContext(ctx, `UPDATE accounts SET credentials=jsonb_set(credentials,'{api_key}','"rotated"') WHERE id=$1`, a.ID)
	require.NoError(t, err)
	require.Error(t, r.Save(ctx, src, costObservation(time.Now(), "1", "1"), nil, 5*time.Minute))
	require.NoError(t, r.Fail(ctx, src, "identity_changed", time.Minute, 0))
}
func TestUpstreamCostSettingsAndEmptyUnknownIntegration(t *testing.T) {
	ctx := context.Background()
	r := &upstreamCostRepository{db: integrationDB}
	cfg := cost.DefaultSettings()
	cfg.Shadow = true
	require.NoError(t, r.SetSettings(ctx, cfg))
	got, err := r.Settings(ctx)
	require.NoError(t, err)
	require.Equal(t, cfg, got)
	require.NoError(t, r.SetSettings(ctx, cost.DefaultSettings()))
	report, err := r.Summary(ctx, []int64{-123}, time.Time{}, time.Now())
	require.NoError(t, err)
	require.Nil(t, report.Cost)
	require.Nil(t, report.Profit)
}

func TestUpstreamCostPerAccountSwitchAndHostLeaseIntegration(t *testing.T) {
	ctx := context.Background()
	r := &upstreamCostRepository{db: integrationDB}
	a := newCostAccount(t, r, "https://switch.example.com", "shared-switch")
	b := newCostAccount(t, r, "https://switch.example.com/v1", "shared-switch")
	other := newCostAccount(t, r, "https://switch.example.com/other", "different-switch")
	cfg := cost.DefaultConfig()
	cfg.Enabled = false
	require.NoError(t, r.Configure(ctx, a.ID, cfg))
	disabled, err := r.Claim(ctx, a.ID, time.Now())
	require.NoError(t, err)
	require.Nil(t, disabled)
	src := claimCost(t, r, b)
	busy, err := r.Claim(ctx, other.ID, time.Now())
	require.NoError(t, err)
	require.Nil(t, busy, "different URL paths must still share the origin-host concurrency budget")
	require.NoError(t, r.Fail(ctx, src, "http_429", time.Hour, time.Hour))
	cfg.Enabled = true
	require.NoError(t, r.Configure(ctx, a.ID, cfg))
	blocked, err := r.Claim(ctx, a.ID, time.Now())
	require.NoError(t, err)
	require.Nil(t, blocked, "saving settings must not bypass an upstream retry deadline")
}

func TestUpstreamCostDailyRevisionAndArchiveIntegration(t *testing.T) {
	ctx := context.Background()
	r := &upstreamCostRepository{db: integrationDB}
	a := newCostAccount(t, r, "https://daily-cost.example.com", "daily-cost")
	today := cost.Day(time.Now(), "Asia/Shanghai")
	start := today.AddDate(0, 0, -1).Add(10 * time.Hour)
	src := claimCost(t, r, a)
	_, err := integrationDB.ExecContext(ctx, `UPDATE upstream_cost_sources SET created_at=$2 WHERE id=$1`, src.ID, start)
	require.NoError(t, err)
	base := costObservation(start, "2", "100")
	require.NoError(t, r.Save(ctx, src, base, nil, 5*time.Minute))
	src = claimCost(t, r, a)
	last := costObservation(start.Add(10*time.Hour), "5", "103")
	require.NoError(t, r.Save(ctx, src, last, cost.Reconcile(src.Previous, last), 5*time.Minute))
	src = claimCost(t, r, a)
	next := costObservation(today.Add(time.Minute), "1", "104")
	day := start.Format("2006-01-02")
	next.Daily = map[string]decimal.Decimal{day: decimal.RequireFromString("5")}
	require.NoError(t, r.Save(ctx, src, next, cost.Reconcile(src.Previous, next), 5*time.Minute))
	report, err := r.Summary(ctx, []int64{a.ID}, start, today)
	require.NoError(t, err)
	require.Equal(t, "3", report.Cost.String())
	src = claimCost(t, r, a)
	revision := costObservation(today.Add(2*time.Minute), "1", "103.5")
	revision.Daily = map[string]decimal.Decimal{day: decimal.RequireFromString("4.5")}
	require.NoError(t, r.Save(ctx, src, revision, cost.Reconcile(src.Previous, revision), 5*time.Minute))
	report, err = r.Summary(ctx, []int64{a.ID}, start, today)
	require.NoError(t, err)
	require.Equal(t, "2.5", report.Cost.String(), "explicit daily statement can revise a prior day's cost downward")
	var revisions int
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT count(*) FROM upstream_cost_period_revisions v JOIN upstream_cost_periods p ON p.id=v.period_id WHERE p.source_id=$1`, src.ID).Scan(&revisions))
	require.Positive(t, revisions)
	_, err = integrationDB.ExecContext(ctx, `UPDATE accounts SET archived_at=now() WHERE id=$1`, a.ID)
	require.NoError(t, err)
	require.NoError(t, r.CloseInactive(ctx))
	report, err = r.Summary(ctx, []int64{a.ID}, start, today)
	require.NoError(t, err)
	require.Equal(t, "2.5", report.Cost.String())
	require.Equal(t, "confirmed", report.Status, "archived history does not expire with the live collector")
	require.NoError(t, ApplyMigrations(ctx, integrationDB), "restarting the application re-applies no financial mutations")
}

func TestUpstreamCostWakeIdlePreservesBackoffIntegration(t *testing.T) {
	ctx := context.Background()
	r := &upstreamCostRepository{db: integrationDB}
	a := newCostAccount(t, r, "https://wake.example.com", "wake-key")
	src := claimCost(t, r, a)
	obs := costObservation(time.Now().Add(-10*time.Minute), "1", "1")
	require.NoError(t, r.Save(ctx, src, obs, nil, 30*time.Minute))
	_, err := integrationDB.ExecContext(ctx, `UPDATE accounts SET last_used_at=now() WHERE id=$1`, a.ID)
	require.NoError(t, err)
	require.NoError(t, r.WakeActive(ctx, 5*time.Minute))
	state, err := r.SourceForAccount(ctx, a.ID)
	require.NoError(t, err)
	require.False(t, state.NextAt.After(time.Now()))
	src = claimCost(t, r, a)
	require.NoError(t, r.Fail(ctx, src, "http_429", time.Hour, time.Hour))
	require.NoError(t, r.WakeActive(ctx, 5*time.Minute))
	state, err = r.SourceForAccount(ctx, a.ID)
	require.NoError(t, err)
	require.True(t, state.NextAt.After(time.Now().Add(50*time.Minute)))
}

func TestUpstreamCostConfigChangeCannotPublishInflightAmountsIntegration(t *testing.T) {
	ctx := context.Background()
	r := &upstreamCostRepository{db: integrationDB}
	a := newCostAccount(t, r, "https://config-race.example.com", "config-race")
	src := claimCost(t, r, a)
	cfg := cost.DefaultConfig()
	cfg.QuotaPerUnit = cost.Money(decimal.NewFromInt(500000))
	require.NoError(t, r.Configure(ctx, a.ID, cfg))
	concurrent, err := r.Claim(ctx, a.ID, time.Now())
	require.NoError(t, err)
	require.Nil(t, concurrent, "a settings edit must not release an in-flight network lease")
	require.Error(t, r.Save(ctx, src, costObservation(time.Now(), "1", "1"), nil, 5*time.Minute), "old measurement configuration cannot publish after an edit")
	current, err := r.SourceForAccount(ctx, a.ID)
	require.NoError(t, err)
	require.Nil(t, current.Previous)
	require.NoError(t, r.Fail(ctx, src, "configuration_changed", time.Minute, 0))
}

func TestUpstreamCostRequestCountsAreAdvisoryIntegration(t *testing.T) {
	ctx := context.Background()
	r := &upstreamCostRepository{db: integrationDB}
	a := newCostAccount(t, r, "https://counts.example.com", "counts-key")
	src := claimCost(t, r, a)
	at := time.Now().Add(-2 * time.Minute)
	zero := int64(0)
	first := costObservation(at, "1", "1")
	first.Requests = &zero
	require.NoError(t, r.Save(ctx, src, first, nil, 5*time.Minute))
	src = claimCost(t, r, a)
	next := costObservation(at.Add(time.Minute), "1", "1")
	n := int64(1)
	next.Requests = &n
	require.NoError(t, r.Save(ctx, src, next, cost.Reconcile(first, next), 5*time.Minute))
	state, err := r.SourceForAccount(ctx, a.ID)
	require.NoError(t, err)
	require.Equal(t, "request_count_mismatch", state.LastError)
	require.False(t, state.Config.ExternalShared)
}
