package service

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	cost "github.com/Wei-Shaw/sub2api/internal/pkg/upstreamcost"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestUpstreamCostUsageRealSamples(t *testing.T) {
	now := time.Date(2026, 10, 25, 14, 0, 0, 0, time.UTC)
	for _, value := range []string{"0.21409132", "0.022131216", "0"} {
		body := []byte(`{"unit":"USD","usage":{"today":{"actual_cost":` + value + `},"total":{"actual_cost":180.678818407}}}`)
		obs, err := parseCostUsage(body, now, cost.DefaultConfig())
		require.NoError(t, err)
		require.Equal(t, value, obs.Today.String())
		require.Equal(t, "180.678818407", obs.Total.String())
	}
	for _, body := range []string{`{}`, `<html>`, `{"usage":{"today":{"actual_cost":-1}}}`, `{"usage":{"today":{"actual_cost":null}}}`, `{"unit":"CNY","usage":{"today":{"actual_cost":1}}}`} {
		_, err := parseCostUsage([]byte(body), now, cost.DefaultConfig())
		require.Error(t, err)
	}
}
func TestUpstreamCostNewAPIRequiresConfirmedUnit(t *testing.T) {
	body := []byte(`{"code":true,"data":{"object":"token_usage","total_used":100000,"unlimited_quota":true}}`)
	status := []byte(`{"success":true,"data":{"quota_per_unit":1000000}}`)
	o, err := parseNewAPICost(body, status, time.Now(), cost.DefaultConfig())
	require.NoError(t, err)
	require.Equal(t, "0.1", o.Total.String())
	require.Equal(t, "100000", o.RawQuota.String())
	_, err = parseNewAPICost(body, nil, time.Now(), cost.DefaultConfig())
	require.Error(t, err)
	cfg := cost.DefaultConfig()
	unit := decimal.NewFromInt(500000)
	cfg.QuotaPerUnit = &unit
	o, err = parseNewAPICost(body, nil, time.Now(), cfg)
	require.NoError(t, err)
	require.Equal(t, "0.2", o.Total.String())
}
func TestUpstreamCostIdentityDeduplicatesPlatformAndProxy(t *testing.T) {
	a := &Account{Type: AccountTypeAPIKey, Platform: PlatformOpenAI, Credentials: map[string]any{"api_key": "private-key", "base_url": "https://example.com/v1/"}}
	b := &Account{Type: AccountTypeAPIKey, Platform: PlatformAnthropic, Credentials: map[string]any{"api_key": "private-key", "base_url": "https://example.com"}}
	first, origin := UpstreamCostIdentity(a)
	second, _ := UpstreamCostIdentity(b)
	require.Equal(t, first, second)
	require.Equal(t, "https://example.com", origin)
	require.NotContains(t, first, "private-key")
	b.Credentials["api_key"] = "new-key"
	second, _ = UpstreamCostIdentity(b)
	require.NotEqual(t, first, second)
}

type costRouteHTTP struct {
	HTTPUpstream
	paths    []string
	statuses map[string]int
	bodies   map[string]string
}

func (h *costRouteHTTP) DoWithTLS(req *http.Request, _ string, _ int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	path := req.URL.Path
	h.paths = append(h.paths, path)
	status := h.statuses[path]
	if status == 0 {
		status = 404
	}
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(h.bodies[path]))}, nil
}
func TestUpstreamCostObserveIndependentOfBilling(t *testing.T) {
	httpStub := &costRouteHTTP{statuses: map[string]int{"/v1/usage": 200}, bodies: map[string]string{"/v1/usage": `{"unit":"USD","usage":{"today":{"actual_cost":0.022131216},"total":{"actual_cost":0.022705416}}}`}}
	transport := newUpstreamBillingProbeTestService(nil, httpStub, nil).accountTestService
	svc := NewUpstreamCostService(nil, nil, transport)
	a := &Account{ID: 1, Type: AccountTypeAPIKey, Platform: PlatformOpenAI, Credentials: map[string]any{"api_key": "secret", "base_url": "https://zerocode.example.com"}}
	obs, err := svc.observe(context.Background(), a, &cost.Source{Origin: "https://zerocode.example.com", Config: cost.DefaultConfig()})
	require.NoError(t, err)
	require.Equal(t, "0.022131216", obs.Today.String())
	require.Equal(t, []string{"/v1/usage"}, httpStub.paths)
}
func TestUpstreamCostNewAPIFallbackAndAuthenticationFailure(t *testing.T) {
	httpStub := &costRouteHTTP{statuses: map[string]int{"/v1/usage": 404, "/api/usage/token/": 200, "/api/status": 200}, bodies: map[string]string{"/api/usage/token/": `{"code":true,"data":{"object":"token_usage","total_used":100000}}`, "/api/status": `{"success":true,"data":{"quota_per_unit":500000}}`}}
	transport := newUpstreamBillingProbeTestService(nil, httpStub, nil).accountTestService
	svc := NewUpstreamCostService(nil, nil, transport)
	a := &Account{ID: 1, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "secret", "base_url": "https://newapi.example.com"}}
	src := &cost.Source{Origin: "https://newapi.example.com", Config: cost.DefaultConfig()}
	obs, err := svc.observe(context.Background(), a, src)
	require.NoError(t, err)
	require.Equal(t, "0.2", obs.Total.String())
	require.Len(t, httpStub.paths, 3)
	httpStub.paths = nil
	httpStub.statuses["/v1/usage"] = 403
	_, err = svc.observe(context.Background(), a, src)
	require.Error(t, err)
	require.Equal(t, []string{"/v1/usage"}, httpStub.paths)
	require.NotContains(t, err.Error(), "secret")
}
func TestUpstreamCostRejectsExpiredLegacySnapshot(t *testing.T) {
	old := time.Now().Add(-24 * time.Hour)
	future := time.Now().Add(time.Hour)
	a := &Account{Type: AccountTypeAPIKey, Extra: map[string]any{UpstreamBillingProbeExtraKey: &UpstreamBillingProbeSnapshot{Status: UpstreamBillingProbeStatusOK, ReceivedAt: &old, FreshUntil: &future, Data: map[string]any{"source": upstreamBillingProbeSub2APIUsageSource, "actual_cost": 99.0}}}}
	stats := &WindowStats{Cost: 3}
	applySub2APIUpstreamActualCost(stats, a)
	require.Equal(t, 3.0, stats.Cost)
}

func TestUpstreamCostRejectsUnboundedDecimalExponents(t *testing.T) {
	for _, raw := range []string{`1e1000000`, `1e-1000000`, `1000000000000000000`} {
		_, err := decimalField([]byte(raw))
		require.Error(t, err)
	}
}

type stoppedCostRepository struct{ UpstreamCostRepository }

func (stoppedCostRepository) Settings(context.Context) (cost.Settings, error) {
	return cost.Settings{Enabled: false, IntervalMinutes: 5}, nil
}
func (stoppedCostRepository) ReconcileIncome(context.Context) error { return nil }
func TestUpstreamCostConcurrentStartStop(t *testing.T) {
	for i := 0; i < 20; i++ {
		svc := NewUpstreamCostService(stoppedCostRepository{}, nil, nil)
		done := make(chan struct{})
		go func() { svc.Start(); close(done) }()
		svc.Stop()
		<-done
		svc.Start()
		svc.Stop()
	}
}
