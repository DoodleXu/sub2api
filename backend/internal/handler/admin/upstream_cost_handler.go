package admin

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	cost "github.com/Wei-Shaw/sub2api/internal/pkg/upstreamcost"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
)

func (h *AccountHandler) SetUpstreamCostService(s *service.UpstreamCostService)   { h.upstreamCost = s }
func (h *DashboardHandler) SetUpstreamCostService(s *service.UpstreamCostService) { h.upstreamCost = s }
func costAccountID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return 0, false
	}
	return id, true
}
func (h *AccountHandler) GetUpstreamCostSettings(c *gin.Context) {
	if h.upstreamCost == nil {
		response.Error(c, 503, "Cost collection unavailable")
		return
	}
	cfg, err := h.upstreamCost.Settings(c.Request.Context())
	if err != nil {
		response.Error(c, 503, "Cost settings unavailable")
		return
	}
	response.Success(c, cfg)
}
func (h *AccountHandler) UpdateUpstreamCostSettings(c *gin.Context) {
	if h.upstreamCost == nil {
		response.Error(c, 503, "Cost collection unavailable")
		return
	}
	var cfg cost.Settings
	if c.ShouldBindJSON(&cfg) != nil {
		response.BadRequest(c, "Invalid settings")
		return
	}
	if err := h.upstreamCost.SetSettings(c.Request.Context(), cfg); err != nil {
		response.BadRequest(c, "Invalid or unavailable cost settings")
		return
	}
	response.Success(c, cfg)
}
func (h *AccountHandler) GetUpstreamCost(c *gin.Context) {
	id, ok := costAccountID(c)
	if !ok {
		return
	}
	if h.upstreamCost == nil {
		response.Error(c, 503, "Cost collection unavailable")
		return
	}
	src, periods, err := h.upstreamCost.Detail(c.Request.Context(), id)
	if err != nil {
		response.Error(c, 503, "Cost details unavailable")
		return
	}
	response.Success(c, gin.H{"source": src, "periods": periods})
}
func (h *AccountHandler) ConfigureUpstreamCost(c *gin.Context) {
	id, ok := costAccountID(c)
	if !ok {
		return
	}
	if h.upstreamCost == nil {
		response.Error(c, 503, "Cost collection unavailable")
		return
	}
	cfg := cost.DefaultConfig()
	if c.ShouldBindJSON(&cfg) != nil {
		response.BadRequest(c, "Invalid cost settings")
		return
	}
	if err := h.upstreamCost.Configure(c.Request.Context(), id, cfg); err != nil {
		response.BadRequest(c, "Invalid or unavailable cost settings")
		return
	}
	response.Success(c, cfg)
}
func (h *AccountHandler) RefreshUpstreamCost(c *gin.Context) {
	id, ok := costAccountID(c)
	if !ok {
		return
	}
	if h.upstreamCost == nil {
		response.Error(c, 503, "Cost collection unavailable")
		return
	}
	src, err := h.upstreamCost.Refresh(c.Request.Context(), id)
	if err != nil {
		response.Error(c, 503, "Cost refresh unavailable")
		return
	}
	response.Success(c, gin.H{"source": src})
}
func (h *DashboardHandler) GetUpstreamCost(c *gin.Context) {
	if h.upstreamCost == nil {
		response.Error(c, 503, "Cost collection unavailable")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	summary, err := h.upstreamCost.Dashboard(ctx)
	if err != nil {
		response.Error(c, 503, "Cost summary unavailable")
		return
	}
	response.Success(c, summary)
}
func cachedTodayStatsBatch(payload any) (map[int64]*service.WindowStats, bool) {
	h, ok := payload.(gin.H)
	if !ok {
		return nil, false
	}
	stats, ok := h["stats"].(map[int64]*service.WindowStats)
	return stats, ok
}

// respondTodayStatsWithAccounting 复制旧统计后附加实时核算，避免改写缓存中的共享指针。
func (h *AccountHandler) respondTodayStatsWithAccounting(c *gin.Context, ids []int64, legacy map[int64]*service.WindowStats) {
	stats := make(map[int64]*service.WindowStats, len(legacy))
	for id, stat := range legacy {
		if stat == nil {
			stats[id] = nil
			continue
		}
		copied := *stat
		stats[id] = &copied
	}
	h.attachCostStats(c.Request.Context(), ids, stats)
	c.Header("Cache-Control", "no-store")
	response.Success(c, gin.H{"stats": stats})
}

func (h *AccountHandler) attachCostStats(ctx context.Context, ids []int64, stats map[int64]*service.WindowStats) {
	if h.upstreamCost == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	reports, err := h.upstreamCost.TodayBatch(ctx, ids)
	settings, settingsErr := h.upstreamCost.Settings(ctx)
	for id, stat := range stats {
		if stat == nil {
			continue
		}
		if err != nil {
			stat.Accounting = &cost.Accounting{Status: "failed", Reasons: []string{"accounting_unavailable"}}
		} else {
			stat.Accounting = reports[id]
			stat.AccountingShadow = settingsErr == nil && settings.Shadow
		}
	}
}
