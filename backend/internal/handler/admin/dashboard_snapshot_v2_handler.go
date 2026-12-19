package admin

import (
	"context"
	"encoding/json"
	"errors"
	cost "github.com/Wei-Shaw/sub2api/internal/pkg/upstreamcost"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

var dashboardSnapshotV2Cache = newSnapshotCache(30 * time.Second)

type dashboardSnapshotV2Stats struct {
	usagestats.DashboardStats
	Uptime int64 `json:"uptime"`
}

type dashboardSnapshotV2Response struct {
	Accounting  *cost.Summary `json:"accounting,omitempty"`
	GeneratedAt string        `json:"generated_at"`

	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	Granularity string `json:"granularity"`

	Stats      *dashboardSnapshotV2Stats        `json:"stats,omitempty"`
	Trend      []usagestats.TrendDataPoint      `json:"trend,omitempty"`
	Models     []usagestats.ModelStat           `json:"models,omitempty"`
	Groups     []usagestats.GroupStat           `json:"groups,omitempty"`
	UsersTrend []usagestats.UserUsageTrendPoint `json:"users_trend,omitempty"`

	Ranking                []usagestats.UserSpendingRankingItem `json:"ranking,omitempty"`
	RankingTotalActualCost float64                              `json:"ranking_total_actual_cost,omitempty"`
	RankingTotalRequests   int64                                `json:"ranking_total_requests,omitempty"`
	RankingTotalTokens     int64                                `json:"ranking_total_tokens,omitempty"`
	PartialErrors          map[string]string                    `json:"partial_errors,omitempty"`
	SectionDurationsMS     map[string]int64                     `json:"section_durations_ms,omitempty"`
}

type dashboardSnapshotV2Filters struct {
	UserID                int64
	APIKeyID              int64
	AccountID             int64
	GroupID               int64
	Model                 string
	RequestType           *int16
	Stream                *bool
	NativeCompactionV2    *bool
	BillingType           *int8
	UpstreamModelMismatch *bool
}

type dashboardSnapshotV2CacheKey struct {
	StartTime             string `json:"start_time"`
	EndTime               string `json:"end_time"`
	Granularity           string `json:"granularity"`
	UserID                int64  `json:"user_id"`
	APIKeyID              int64  `json:"api_key_id"`
	AccountID             int64  `json:"account_id"`
	GroupID               int64  `json:"group_id"`
	Model                 string `json:"model"`
	RequestType           *int16 `json:"request_type"`
	Stream                *bool  `json:"stream"`
	NativeCompactionV2    *bool  `json:"native_compaction_v2"`
	BillingType           *int8  `json:"billing_type"`
	UpstreamModelMismatch *bool  `json:"upstream_model_mismatch"`
	IncludeStats          bool   `json:"include_stats"`
	IncludeTrend          bool   `json:"include_trend"`
	IncludeModels         bool   `json:"include_models"`
	IncludeGroups         bool   `json:"include_groups"`
	IncludeUsersTrend     bool   `json:"include_users_trend"`
	IncludeRanking        bool   `json:"include_ranking"`
	UsersTrendLimit       int    `json:"users_trend_limit"`
	RankingLimit          int    `json:"ranking_limit"`
}

func (h *DashboardHandler) GetSnapshotV2(c *gin.Context) {
	startTime, endTime, ok := dashboardTimeRange(c)
	if !ok {
		return
	}
	granularity := strings.TrimSpace(c.DefaultQuery("granularity", "day"))
	if granularity != "hour" {
		granularity = "day"
	}

	includeStats := parseBoolQueryWithDefault(c.Query("include_stats"), true)
	includeTrend := parseBoolQueryWithDefault(c.Query("include_trend"), true)
	includeModels := parseBoolQueryWithDefault(c.Query("include_model_stats"), true)
	includeGroups := parseBoolQueryWithDefault(c.Query("include_group_stats"), false)
	includeUsersTrend := parseBoolQueryWithDefault(c.Query("include_users_trend"), false)
	includeRanking := parseBoolQueryWithDefault(c.Query("include_user_ranking"), false)
	usersTrendLimit := 12
	if raw := strings.TrimSpace(c.Query("users_trend_limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 50 {
			usersTrendLimit = parsed
		}
	}
	rankingLimit := 12
	if raw := strings.TrimSpace(c.Query("user_ranking_limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 50 {
			rankingLimit = parsed
		}
	}

	filters, err := parseDashboardSnapshotV2Filters(c)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if (includeTrend || includeModels || includeGroups || includeUsersTrend || includeRanking) && !validateDashboardDetailRange(c, startTime, endTime) {
		return
	}

	keyRaw, _ := json.Marshal(dashboardSnapshotV2CacheKey{
		StartTime:             startTime.UTC().Format(time.RFC3339),
		EndTime:               endTime.UTC().Format(time.RFC3339),
		Granularity:           granularity,
		UserID:                filters.UserID,
		APIKeyID:              filters.APIKeyID,
		AccountID:             filters.AccountID,
		GroupID:               filters.GroupID,
		Model:                 filters.Model,
		RequestType:           filters.RequestType,
		Stream:                filters.Stream,
		NativeCompactionV2:    filters.NativeCompactionV2,
		BillingType:           filters.BillingType,
		UpstreamModelMismatch: filters.UpstreamModelMismatch,
		IncludeStats:          includeStats,
		IncludeTrend:          includeTrend,
		IncludeModels:         includeModels,
		IncludeGroups:         includeGroups,
		IncludeUsersTrend:     includeUsersTrend,
		IncludeRanking:        includeRanking,
		UsersTrendLimit:       usersTrendLimit,
		RankingLimit:          rankingLimit,
	})
	cacheKey := string(keyRaw)

	cached, hit, err := dashboardSnapshotV2Cache.GetOrLoad(cacheKey, func() (any, error) {
		return h.buildSnapshotV2Response(
			c.Request.Context(),
			startTime,
			endTime,
			granularity,
			filters,
			includeStats,
			includeTrend,
			includeModels,
			includeGroups,
			includeUsersTrend,
			includeRanking,
			usersTrendLimit,
			rankingLimit,
		)
	})
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	if includeStats && h.upstreamCost != nil {
		if payload, ok := cached.Payload.(*dashboardSnapshotV2Response); ok {
			// Never mutate the shared legacy cache entry or return its ETag for fresh finances.
			current := *payload
			costCtx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
			current.Accounting, _ = h.upstreamCost.Dashboard(costCtx)
			cancel()
			c.Header("Cache-Control", "no-store")
			response.Success(c, &current)
			return
		}
	}
	if cached.ETag != "" {
		c.Header("ETag", cached.ETag)
		c.Header("Vary", "If-None-Match")
		if ifNoneMatchMatched(c.GetHeader("If-None-Match"), cached.ETag) {
			c.Status(http.StatusNotModified)
			return
		}
	}
	c.Header("X-Snapshot-Cache", cacheStatusValue(hit))
	response.Success(c, cached.Payload)
}

func (h *DashboardHandler) buildSnapshotV2Response(
	ctx context.Context,
	startTime, endTime time.Time,
	granularity string,
	filters *dashboardSnapshotV2Filters,
	includeStats, includeTrend, includeModels, includeGroups, includeUsersTrend, includeRanking bool,
	usersTrendLimit, rankingLimit int,
) (*dashboardSnapshotV2Response, error) {
	resp := &dashboardSnapshotV2Response{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		StartDate:   startTime.Format("2006-01-02"),
		EndDate:     endTime.AddDate(0, 0, -1).Format("2006-01-02"),
		Granularity: granularity,
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	criticalErrCh := make(chan error, 1)
	partialErrors := make(map[string]string)
	sectionDurations := make(map[string]int64)
	run := func(section string, timeout time.Duration, critical bool, load func(context.Context) error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			startedAt := time.Now()
			sectionCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			err := load(sectionCtx)
			mu.Lock()
			sectionDurations[section] = time.Since(startedAt).Milliseconds()
			if err != nil && !critical {
				partialErrors[section] = err.Error()
			}
			mu.Unlock()
			if err != nil && critical {
				select {
				case criticalErrCh <- err:
				default:
				}
			}
		}()
	}

	if includeStats {
		run("stats", time.Second, true, func(sectionCtx context.Context) error {
			stats, err := h.dashboardService.GetDashboardStats(sectionCtx)
			if err != nil {
				return errors.New("failed to get dashboard statistics")
			}
			mu.Lock()
			resp.Stats = &dashboardSnapshotV2Stats{
				DashboardStats: *stats,
				Uptime:         int64(time.Since(h.startTime).Seconds()),
			}
			mu.Unlock()
			return nil
		})
	}

	if includeTrend {
		run("trend", 3*time.Second, false, func(sectionCtx context.Context) error {
			trend, _, err := h.getUsageTrendCached(
				sectionCtx,
				startTime,
				endTime,
				granularity,
				filters.UserID,
				filters.APIKeyID,
				filters.AccountID,
				filters.GroupID,
				filters.Model,
				filters.RequestType,
				filters.Stream,
				filters.NativeCompactionV2,
				filters.BillingType,
				filters.UpstreamModelMismatch,
			)
			if err != nil {
				return errors.New("failed to get usage trend")
			}
			mu.Lock()
			resp.Trend = trend
			mu.Unlock()
			return nil
		})
	}

	if includeModels {
		run("models", 3*time.Second, false, func(sectionCtx context.Context) error {
			models, _, err := h.getModelStatsCached(
				sectionCtx,
				startTime,
				endTime,
				filters.UserID,
				filters.APIKeyID,
				filters.AccountID,
				filters.GroupID,
				usagestats.ModelSourceRequested,
				filters.RequestType,
				filters.Stream,
				filters.NativeCompactionV2,
				filters.BillingType,
				filters.UpstreamModelMismatch,
			)
			if err != nil {
				return errors.New("failed to get model statistics")
			}
			mu.Lock()
			resp.Models = models
			mu.Unlock()
			return nil
		})
	}

	if includeGroups {
		run("groups", 3*time.Second, false, func(sectionCtx context.Context) error {
			groups, _, err := h.getGroupStatsCached(
				sectionCtx,
				startTime,
				endTime,
				filters.UserID,
				filters.APIKeyID,
				filters.AccountID,
				filters.GroupID,
				filters.RequestType,
				filters.Stream,
				filters.NativeCompactionV2,
				filters.BillingType,
				filters.UpstreamModelMismatch,
			)
			if err != nil {
				return errors.New("failed to get group statistics")
			}
			mu.Lock()
			resp.Groups = groups
			mu.Unlock()
			return nil
		})
	}

	if includeUsersTrend {
		run("users_trend", 3*time.Second, false, func(sectionCtx context.Context) error {
			usersTrend, _, err := h.getUserUsageTrendCached(sectionCtx, startTime, endTime, granularity, usersTrendLimit, "tokens")
			if err != nil {
				return errors.New("failed to get user usage trend")
			}
			mu.Lock()
			resp.UsersTrend = usersTrend
			mu.Unlock()
			return nil
		})
	}

	if includeRanking {
		run("ranking", 3*time.Second, false, func(sectionCtx context.Context) error {
			ranking, err := h.dashboardService.GetUserSpendingRanking(sectionCtx, startTime, endTime, rankingLimit)
			if err != nil {
				return errors.New("failed to get user spending ranking")
			}
			mu.Lock()
			resp.Ranking = ranking.Ranking
			resp.RankingTotalActualCost = ranking.TotalActualCost
			resp.RankingTotalRequests = ranking.TotalRequests
			resp.RankingTotalTokens = ranking.TotalTokens
			mu.Unlock()
			return nil
		})
	}

	wg.Wait()
	close(criticalErrCh)
	if err := <-criticalErrCh; err != nil {
		return nil, err
	}
	if len(partialErrors) > 0 {
		resp.PartialErrors = partialErrors
	}
	resp.SectionDurationsMS = sectionDurations

	return resp, nil
}

func parseDashboardSnapshotV2Filters(c *gin.Context) (*dashboardSnapshotV2Filters, error) {
	filters := &dashboardSnapshotV2Filters{
		Model: strings.TrimSpace(c.Query("model")),
	}

	if userIDStr := strings.TrimSpace(c.Query("user_id")); userIDStr != "" {
		id, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			return nil, err
		}
		filters.UserID = id
	}
	if apiKeyIDStr := strings.TrimSpace(c.Query("api_key_id")); apiKeyIDStr != "" {
		id, err := strconv.ParseInt(apiKeyIDStr, 10, 64)
		if err != nil {
			return nil, err
		}
		filters.APIKeyID = id
	}
	if accountIDStr := strings.TrimSpace(c.Query("account_id")); accountIDStr != "" {
		id, err := strconv.ParseInt(accountIDStr, 10, 64)
		if err != nil {
			return nil, err
		}
		filters.AccountID = id
	}
	if groupIDStr := strings.TrimSpace(c.Query("group_id")); groupIDStr != "" {
		id, err := strconv.ParseInt(groupIDStr, 10, 64)
		if err != nil {
			return nil, err
		}
		filters.GroupID = id
	}

	if requestTypeStr := strings.TrimSpace(c.Query("request_type")); requestTypeStr != "" {
		parsed, err := service.ParseUsageRequestType(requestTypeStr)
		if err != nil {
			return nil, err
		}
		value := int16(parsed)
		filters.RequestType = &value
	} else if streamStr := strings.TrimSpace(c.Query("stream")); streamStr != "" {
		streamVal, err := strconv.ParseBool(streamStr)
		if err != nil {
			return nil, err
		}
		filters.Stream = &streamVal
	}

	if billingTypeStr := strings.TrimSpace(c.Query("billing_type")); billingTypeStr != "" {
		v, err := strconv.ParseInt(billingTypeStr, 10, 8)
		if err != nil {
			return nil, err
		}
		bt := int8(v)
		filters.BillingType = &bt
	}

	upstreamModelMismatch, err := parseOptionalBoolDashboardFilter(c, "upstream_model_mismatch")
	if err != nil {
		return nil, err
	}
	filters.UpstreamModelMismatch = upstreamModelMismatch
	nativeCompactionV2, err := parseOptionalBoolDashboardFilter(c, "native_compaction_v2")
	if err != nil {
		return nil, err
	}
	filters.NativeCompactionV2 = nativeCompactionV2

	return filters, nil
}
