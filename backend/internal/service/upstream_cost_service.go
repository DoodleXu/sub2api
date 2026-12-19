package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/shopspring/decimal"
	"log/slog"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	cost "github.com/Wei-Shaw/sub2api/internal/pkg/upstreamcost"
	"golang.org/x/sync/singleflight"
)

type CostBinding struct {
	AccountID           int64
	Fingerprint, Origin string
	Credentials         map[string]any
}

type UpstreamCostRepository interface {
	Settings(context.Context) (cost.Settings, error)
	SetSettings(context.Context, cost.Settings) error
	AccountIDs(context.Context, int64) ([]int64, error)
	Bind(context.Context, []CostBinding) error
	CloseInactive(context.Context) error
	WakeActive(context.Context, time.Duration) error
	Claim(context.Context, int64, time.Time) (*cost.Source, error)
	SourceForAccount(context.Context, int64) (*cost.Source, error)
	Sources(context.Context, []int64) ([]cost.Source, error)
	Save(context.Context, *cost.Source, *cost.Observation, []cost.Period, time.Duration) error
	Fail(context.Context, *cost.Source, string, time.Duration, time.Duration) error
	Configure(context.Context, int64, cost.Config) error
	ReconcileIncome(context.Context) error
	Summary(context.Context, []int64, time.Time, time.Time) (*cost.Accounting, error)
	Summaries(context.Context, []int64, time.Time, time.Time) (map[int64]*cost.Accounting, error)
	Periods(context.Context, int64) ([]cost.Period, error)
	DashboardSummary(context.Context, time.Time) (*cost.Summary, error)
}

type UpstreamCostService struct {
	repo        UpstreamCostRepository
	accounts    AccountRepository
	transport   *AccountTestService
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	once        sync.Once
	lifecycleMu sync.Mutex
	stopped     bool
	start       sync.Once
	flight      singleflight.Group
}

func NewUpstreamCostService(repo UpstreamCostRepository, accounts AccountRepository, transport *AccountTestService) *UpstreamCostService {
	return &UpstreamCostService{repo: repo, accounts: accounts, transport: transport}
}
func ProvideUpstreamCostService(repo UpstreamCostRepository, accounts AccountRepository, transport *AccountTestService) *UpstreamCostService {
	s := NewUpstreamCostService(repo, accounts, transport)
	s.Start()
	return s
}
func (s *UpstreamCostService) Start() {
	s.start.Do(func() {
		s.lifecycleMu.Lock()
		defer s.lifecycleMu.Unlock()
		if s.stopped {
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		s.cancel = cancel
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for {
				if err := s.cycle(ctx); err != nil && ctx.Err() == nil {
					slog.Warn("upstream_cost_cycle", "error", err)
				}
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}()
	})
}
func (s *UpstreamCostService) Stop() {
	s.once.Do(func() {
		s.lifecycleMu.Lock()
		s.stopped = true
		cancel := s.cancel
		s.lifecycleMu.Unlock()
		if cancel != nil {
			cancel()
		}
		s.wg.Wait()
	})
}
func (s *UpstreamCostService) syncAccounts(ctx context.Context) error {
	var after int64
	for {
		ids, err := s.repo.AccountIDs(ctx, after)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			break
		}
		accounts, err := s.accounts.GetByIDs(ctx, ids)
		if err != nil {
			return err
		}
		bindings := make([]CostBinding, 0, len(accounts))
		for _, a := range accounts {
			if a == nil {
				continue
			}
			fp, base := UpstreamCostIdentity(a)
			if fp != "" {
				bindings = append(bindings, CostBinding{a.ID, fp, base, a.Credentials})
			}
		}
		if err = s.repo.Bind(ctx, bindings); err != nil {
			return err
		}
		after = ids[len(ids)-1]
	}
	return s.repo.CloseInactive(ctx)
}
func (s *UpstreamCostService) cycle(ctx context.Context) error {
	cfg, err := s.repo.Settings(ctx)
	if err != nil {
		return err
	}
	if err = s.repo.ReconcileIncome(ctx); err != nil {
		return err
	}
	if !cfg.Enabled {
		return nil
	}
	if err = s.syncAccounts(ctx); err != nil {
		return err
	}
	if err = s.repo.WakeActive(ctx, time.Duration(cfg.IntervalMinutes)*time.Minute); err != nil {
		return err
	}
	// Claims are taken one at a time per worker. The DB enforces both the global
	// four-lease budget and one lease per origin across processes and manual calls.
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			deadline := time.Now().Add(25 * time.Second)
			for ctx.Err() == nil && time.Now().Before(deadline) {
				src, e := s.repo.Claim(ctx, 0, time.Now())
				if e != nil {
					if ctx.Err() == nil {
						slog.Warn("upstream_cost_claim", "error", e)
					}
					return
				}
				if src == nil {
					return
				}
				s.collect(ctx, src, cfg)
			}
		}()
	}
	wg.Wait()
	return nil
}
func (s *UpstreamCostService) collect(ctx context.Context, src *cost.Source, cfg cost.Settings) {
	started := time.Now()
	probeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	account, err := s.accounts.GetByID(probeCtx, src.AccountID)
	if err == nil {
		fp, _ := UpstreamCostIdentity(account)
		if fp != src.Fingerprint || account.ArchivedAt != nil {
			err = &upstreamCostFailure{Code: "identity_changed"}
		}
	}
	var observation *cost.Observation
	if err == nil {
		src.ExpectedCredentials, err = json.Marshal(account.Credentials)
		if err == nil {
			observation, err = s.observe(probeCtx, account, src)
		}
	}
	// Persist using an independent bounded context if the HTTP budget expired.
	persistCtx, done := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer done()
	if err != nil {
		code := "account_unavailable"
		var hardDelay time.Duration
		delay := time.Duration(1<<min(src.FailureCount, 6)) * time.Minute
		var failure *upstreamCostFailure
		if errors.As(err, &failure) {
			code = failure.Code
			hardDelay = failure.RetryAfter
			if failure.Status == 429 && hardDelay < time.Minute {
				hardDelay = time.Minute
			}
			if code == "unsupported" {
				delay = 24 * time.Hour
			}
			if failure.RetryAfter > delay {
				delay = failure.RetryAfter
			}
		}
		delay += time.Duration(src.ID%17) * time.Second
		if e := s.repo.Fail(persistCtx, src, code, delay, hardDelay); e != nil {
			slog.Warn("upstream_cost_persist_failure", "source_id", src.ID, "error", e)
		}
		slog.Info("upstream_cost_collected", "source_id", src.ID, "status", code, "duration_ms", time.Since(started).Milliseconds())
		return
	}
	interval := time.Duration(cfg.IntervalMinutes) * time.Minute
	if account.LastUsedAt == nil || time.Since(*account.LastUsedAt) > 30*time.Minute {
		interval = 30 * time.Minute
	}
	periods := cost.Reconcile(src.Previous, observation)
	if e := s.repo.Save(persistCtx, src, observation, periods, interval); e != nil {
		slog.Warn("upstream_cost_persist", "source_id", src.ID, "error", e)
		return
	}
	slog.Info("upstream_cost_collected", "source_id", src.ID, "status", "ok", "duration_ms", time.Since(started).Milliseconds(), "periods", len(periods))
}
func (s *UpstreamCostService) Refresh(ctx context.Context, accountID int64) (*cost.Source, error) {
	a, err := s.accounts.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	fp, base := UpstreamCostIdentity(a)
	if fp == "" || a.ArchivedAt != nil {
		return nil, fmt.Errorf("account has no eligible upstream credential")
	}
	if err = s.repo.Bind(ctx, []CostBinding{{accountID, fp, base, a.Credentials}}); err != nil {
		return nil, err
	}
	_, err, _ = s.flight.Do(fp, func() (any, error) {
		cfg, e := s.repo.Settings(ctx)
		if e != nil {
			return nil, e
		}
		if !cfg.Enabled {
			return nil, fmt.Errorf("cost collection is disabled")
		}
		src, e := s.repo.Claim(ctx, accountID, time.Now())
		if e != nil {
			return nil, e
		}
		if src != nil {
			s.collect(ctx, src, cfg)
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return s.repo.SourceForAccount(ctx, accountID)
}
func (s *UpstreamCostService) Settings(ctx context.Context) (cost.Settings, error) {
	return s.repo.Settings(ctx)
}
func (s *UpstreamCostService) SetSettings(ctx context.Context, cfg cost.Settings) error {
	if cfg.IntervalMinutes < 1 || cfg.IntervalMinutes > 30 {
		return errors.New("interval_minutes must be between 1 and 30")
	}
	return s.repo.SetSettings(ctx, cfg)
}
func (s *UpstreamCostService) Configure(ctx context.Context, accountID int64, cfg cost.Config) error {
	if _, err := time.LoadLocation(cfg.Timezone); err != nil {
		return errors.New("invalid timezone")
	}
	if cfg.QuotaPerUnit != nil && (!cfg.QuotaPerUnit.IsPositive() || cfg.QuotaPerUnit.Exponent() < -18 || cfg.QuotaPerUnit.Exponent() > 18 || cfg.QuotaPerUnit.GreaterThanOrEqual(decimal.New(1, 18))) {
		return errors.New("quota_per_unit must be positive")
	}
	a, err := s.accounts.GetByID(ctx, accountID)
	if err != nil {
		return err
	}
	fp, base := UpstreamCostIdentity(a)
	if fp == "" {
		return errors.New("account has no upstream credential")
	}
	if err = s.repo.Bind(ctx, []CostBinding{{accountID, fp, base, a.Credentials}}); err != nil {
		return err
	}
	return s.repo.Configure(ctx, accountID, cfg)
}
func (s *UpstreamCostService) Detail(ctx context.Context, id int64) (*cost.Source, []cost.Period, error) {
	src, err := s.repo.SourceForAccount(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if src == nil {
		return nil, nil, nil
	}
	periods, err := s.repo.Periods(ctx, src.ID)
	return src, periods, err
}
func (s *UpstreamCostService) Summary(ctx context.Context, ids []int64, start, end time.Time) (*cost.Accounting, error) {
	return s.repo.Summary(ctx, ids, start, end)
}
func (s *UpstreamCostService) Dashboard(ctx context.Context) (*cost.Summary, error) {
	return s.repo.DashboardSummary(ctx, time.Now())
}

func (s *UpstreamCostService) TodayBatch(ctx context.Context, ids []int64) (map[int64]*cost.Accounting, error) {
	now := time.Now()
	return s.repo.Summaries(ctx, ids, timezone.StartOfDay(now), now)
}
