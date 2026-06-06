package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/logaggr/services"
)

type DashboardHandler struct {
	logSvc   *services.LogService
	alertSvc *services.AlertService
}

func NewDashboardHandler(logSvc *services.LogService, alertSvc *services.AlertService) *DashboardHandler {
	return &DashboardHandler{logSvc: logSvc, alertSvc: alertSvc}
}

func (h *DashboardHandler) Index(c *gin.Context) {
	stats, err := h.logSvc.Stats()
	if err != nil {
		stats = map[string]interface{}{
			"total_logs": 0,
			"today_logs": 0,
			"level_stats": map[string]int64{},
		}
	}

	levelDist, _ := h.logSvc.GetLevelDistribution()
	hourlyTrend, _ := h.logSvc.GetHourlyTrend(24)
	sourceDist, _ := h.logSvc.GetSourceDistribution()

	rules, _ := h.alertSvc.ListRules()
	recentEvents, _ := h.alertSvc.ListEvents(0, 1, 5)

	var activeRules int
	for _, r := range rules {
		if r.Status == "active" {
			activeRules++
		}
	}

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title":        "仪表盘 - 日志聚合平台",
		"stats":        stats,
		"levelDist":    levelDist,
		"hourlyTrend":  hourlyTrend,
		"sourceDist":   sourceDist,
		"activeRules":  activeRules,
		"totalRules":   len(rules),
		"recentEvents": recentEvents,
	})
}

func (h *DashboardHandler) HomePage(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "首页 - 日志聚合平台",
	})
}