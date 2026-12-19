package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	cost "github.com/Wei-Shaw/sub2api/internal/pkg/upstreamcost"
	"github.com/shopspring/decimal"
)

// UpstreamCostIdentity excludes platform/proxy so copies of the same upstream
// credential share one bill. It never exposes the credential itself.
func UpstreamCostIdentity(a *Account) (fingerprint, base string) {
	if a == nil || a.Type != AccountTypeAPIKey {
		return "", ""
	}
	base = strings.TrimSpace(a.GetCredential("base_url"))
	if a.RoutesProtocolByInbound() && a.IsAdaptiveAPIProtocol() {
		base = a.GetCNProtocolBaseURL(APIProtocolChatCompletions)
	}
	if base == "" {
		key := a.GetCredential("api_key")
		sum := sha256.Sum256([]byte(fmt.Sprintf("unconfigured:%d:%s", a.ID, key)))
		return hex.EncodeToString(sum[:]), ""
	}
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return "", ""
	}
	u.Host = strings.ToLower(u.Host)
	u.RawQuery = ""
	u.Fragment = ""
	u.Path = strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/v1")
	u.RawPath = ""
	base = strings.TrimRight(u.String(), "/")
	key := a.GetCredential("api_key")
	if key == "" {
		return "", ""
	}
	h := http.Header{}
	h.Set("Authorization", "Bearer "+key)
	a.ApplyHeaderOverrides(context.Background(), h)
	identity := base + "\x00" + h.Get("Authorization") + "\x00" + h.Get("x-api-key")
	sum := sha256.Sum256([]byte(identity))
	return hex.EncodeToString(sum[:]), base
}
func UpstreamCostFingerprint(a *Account) *string {
	fp, _ := UpstreamCostIdentity(a)
	if fp == "" {
		return nil
	}
	return &fp
}

type upstreamCostFailure struct {
	Code       string
	Status     int
	RetryAfter time.Duration
}

func (e *upstreamCostFailure) Error() string { return e.Code }

// fetchCostJSON uses exactly the configured account transport, without redirects
// or a direct-network fallback when an assigned proxy is unavailable.
func (s *UpstreamCostService) fetchCostJSON(ctx context.Context, a *Account, base, path string) ([]byte, error) {
	if s.transport == nil || s.transport.httpUpstream == nil {
		return nil, &upstreamCostFailure{Code: "transport_unavailable"}
	}
	base, err := s.transport.validateUpstreamBaseURL(base)
	if err != nil {
		return nil, &upstreamCostFailure{Code: "invalid_base_url"}
	}
	proxy := ""
	if a.ProxyID != nil {
		if a.Proxy == nil || a.Proxy.ID != *a.ProxyID {
			return nil, &upstreamCostFailure{Code: "proxy_unavailable"}
		}
		proxy = a.Proxy.URL()
	}
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		return nil, &upstreamCostFailure{Code: "invalid_endpoint"}
	}
	profile := HTTPUpstreamProfileDefault
	if a.Platform == PlatformOpenAI {
		profile = HTTPUpstreamProfileOpenAI
	}
	req = req.WithContext(WithHTTPUpstreamRedirectsDisabled(WithHTTPUpstreamProfile(req.Context(), profile)))
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.GetCredential("api_key"))
	a.ApplyHeaderOverrides(req.Context(), req.Header)
	var resp *http.Response
	if s.transport.tlsFPProfileService != nil {
		resp, err = s.transport.httpUpstream.DoWithTLS(req, proxy, a.ID, a.Concurrency, s.transport.tlsFPProfileService.ResolveTLSProfile(a))
	} else {
		resp, err = s.transport.httpUpstream.DoWithTLS(req, proxy, a.ID, a.Concurrency, nil)
	}
	if err != nil {
		return nil, &upstreamCostFailure{Code: "request_failed"}
	}
	if resp == nil || resp.Body == nil {
		return nil, &upstreamCostFailure{Code: "empty_response"}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &upstreamCostFailure{Code: fmt.Sprintf("http_%d", resp.StatusCode), Status: resp.StatusCode, RetryAfter: retryAfter(resp.Header, time.Now())}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024+1))
	if err != nil {
		return nil, &upstreamCostFailure{Code: "response_read_failed"}
	}
	if len(body) > 4*1024*1024 {
		return nil, &upstreamCostFailure{Code: "response_too_large"}
	}
	return body, nil
}

func decimalField(raw json.RawMessage) (*decimal.Decimal, error) {
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}
	var d decimal.Decimal
	if err := json.Unmarshal(raw, &d); err != nil || d.IsNegative() || d.Exponent() < -18 || d.Exponent() > 18 || d.GreaterThanOrEqual(decimal.New(1, 18)) {
		return nil, errors.New("invalid_amount")
	}
	return &d, nil
}
func parseCostUsage(body []byte, now time.Time, cfg cost.Config) (*cost.Observation, error) {
	var raw struct {
		Unit     string `json:"unit"`
		Timezone string `json:"timezone"`
		Usage    struct {
			Today struct {
				Actual   json.RawMessage `json:"actual_cost"`
				Requests *int64          `json:"requests"`
			} `json:"today"`
			Total struct {
				Actual json.RawMessage `json:"actual_cost"`
			} `json:"total"`
		} `json:"usage"`
		Daily []struct {
			Date   string          `json:"date"`
			Actual json.RawMessage `json:"actual_cost"`
		} `json:"daily_usage"`
	}
	if json.Unmarshal(body, &raw) != nil {
		return nil, errors.New("invalid_usage_json")
	}
	if raw.Unit != "" && !strings.EqualFold(raw.Unit, "USD") {
		return nil, errors.New("unknown_currency")
	}
	today, err := decimalField(raw.Usage.Today.Actual)
	if err != nil {
		return nil, err
	}
	total, err := decimalField(raw.Usage.Total.Actual)
	if err != nil {
		return nil, err
	}
	if today == nil {
		return nil, errors.New("missing_actual_cost")
	}
	zone, basis := cfg.Timezone, "configured"
	if raw.Timezone != "" {
		if _, err := time.LoadLocation(raw.Timezone); err != nil {
			return nil, errors.New("invalid_timezone")
		}
		zone = raw.Timezone
		basis = "upstream"
	}
	obs := &cost.Observation{At: now, Adapter: "sub2api_usage", DailySupported: raw.Daily != nil, Timezone: zone, TimezoneBasis: basis, Today: today, Total: total, Daily: map[string]decimal.Decimal{}, UnitBasis: "usage_usd", Requests: raw.Usage.Today.Requests}
	for _, day := range raw.Daily {
		if _, err := time.Parse("2006-01-02", day.Date); err != nil {
			return nil, errors.New("invalid_daily_date")
		}
		d, err := decimalField(day.Actual)
		if err != nil || d == nil {
			return nil, errors.New("invalid_daily_cost")
		}
		if _, exists := obs.Daily[day.Date]; exists {
			return nil, errors.New("duplicate_daily_date")
		}
		obs.Daily[day.Date] = *d
	}
	if d, ok := obs.Daily[cost.Day(now, zone).Format("2006-01-02")]; ok && !d.Equal(*today) {
		return nil, errors.New("daily_summary_mismatch")
	}
	return obs, nil
}
func parseNewAPICost(body, status []byte, now time.Time, cfg cost.Config) (*cost.Observation, error) {
	var raw struct {
		Code    *bool `json:"code"`
		Success *bool `json:"success"`
		Data    struct {
			Object string          `json:"object"`
			Used   json.RawMessage `json:"total_used"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &raw) != nil || raw.Data.Object != "token_usage" || (raw.Code != nil && !*raw.Code) || (raw.Success != nil && !*raw.Success) {
		return nil, errors.New("invalid_newapi_usage")
	}
	used, err := decimalField(raw.Data.Used)
	if err != nil || used == nil {
		return nil, errors.New("missing_newapi_used")
	}
	unit, basis := cfg.QuotaPerUnit, "configured"
	if unit == nil {
		var public struct {
			Success bool `json:"success"`
			Data    struct {
				Unit json.RawMessage `json:"quota_per_unit"`
			} `json:"data"`
		}
		if json.Unmarshal(status, &public) != nil || !public.Success {
			return nil, errors.New("quota_unit_unknown")
		}
		unit, err = decimalField(public.Data.Unit)
		if err != nil {
			return nil, err
		}
		basis = "status_quota_per_unit"
	}
	if unit == nil || !unit.IsPositive() {
		return nil, errors.New("quota_unit_unknown")
	}
	total := used.DivRound(*unit, 12)
	return &cost.Observation{At: now, Adapter: "newapi_counter", Timezone: cfg.Timezone, TimezoneBasis: "configured", Total: &total, RawQuota: used, QuotaPerUnit: unit, UnitBasis: basis}, nil
}
func (s *UpstreamCostService) observe(ctx context.Context, a *Account, src *cost.Source) (*cost.Observation, error) {
	if src.Origin == "" || upstreamBillingProbeTargetIsOfficialAPI(src.Origin) {
		return nil, &upstreamCostFailure{Code: "unsupported"}
	}
	days := 7
	if src.Previous != nil {
		days = int(time.Since(src.Previous.At).Hours()/24) + 8
		if days > 90 {
			days = 90
		}
	}
	requestedAt := time.Now()
	body, err := s.fetchCostJSON(ctx, a, src.Origin, fmt.Sprintf("/v1/usage?days=%d&timezone=%s", days, url.QueryEscape(src.Config.Timezone)))
	if err == nil {
		observation, parseErr := parseCostUsage(body, time.Now().UTC(), src.Config)
		if parseErr == nil {
			if !cost.Day(requestedAt, observation.Timezone).Equal(cost.Day(observation.At, observation.Timezone)) {
				return nil, &upstreamCostFailure{Code: "day_boundary_retry"}
			}
			return observation, nil
		}
		// An unrelated JSON 200 endpoint is not evidence of Sub2API support.
		err = &upstreamCostFailure{Code: parseErr.Error()}
	}
	var first *upstreamCostFailure
	if errors.As(err, &first) && (first.Status == 401 || first.Status == 403 || first.Status == 429 || first.Status >= 500) {
		return nil, err
	}
	newBody, newErr := s.fetchCostJSON(ctx, a, src.Origin, "/api/usage/token/")
	if newErr != nil {
		var e *upstreamCostFailure
		if errors.As(newErr, &e) && (e.Status == 404 || e.Status == 405) && first != nil && (first.Status == 404 || first.Status == 405) {
			return nil, &upstreamCostFailure{Code: "unsupported"}
		}
		return nil, newErr
	}
	var status []byte
	if src.Config.QuotaPerUnit == nil {
		status, newErr = s.fetchCostJSON(ctx, a, src.Origin, "/api/status")
		if newErr != nil {
			return nil, newErr
		}
	}
	observation, parseErr := parseNewAPICost(newBody, status, time.Now().UTC(), src.Config)
	if parseErr != nil {
		return nil, &upstreamCostFailure{Code: parseErr.Error()}
	}
	return observation, nil
}
