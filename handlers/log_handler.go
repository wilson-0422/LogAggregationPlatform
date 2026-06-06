package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/logaggr/models"
	"github.com/logaggr/services"
)

type LogHandler struct {
	svc *services.LogService
}

func NewLogHandler(svc *services.LogService) *LogHandler {
	return &LogHandler{svc: svc}
}

func (h *LogHandler) ListPage(c *gin.Context) {
	var filter models.LogFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		filter = models.LogFilter{}
	}
	filter.Defaults()

	result, err := h.svc.List(&filter)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "logs/list.html", gin.H{
			"title":  "日志列表",
			"error":  err.Error(),
			"filter": filter,
		})
		return
	}

	c.HTML(http.StatusOK, "logs/list.html", gin.H{
		"title":  "日志列表",
		"result": result,
		"filter": filter,
	})
}

func (h *LogHandler) DetailPage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	entry, err := h.svc.GetByID(id)
	if err != nil {
		c.String(http.StatusNotFound, "日志不存在")
		return
	}

	c.HTML(http.StatusOK, "logs/detail.html", gin.H{
		"title": "日志详情",
		"entry": entry,
	})
}

func (h *LogHandler) IngestPage(c *gin.Context) {
	sourceSvc := services.NewSourceService()
	sources, _ := sourceSvc.List()

	c.HTML(http.StatusOK, "logs/ingest.html", gin.H{
		"title":   "日志接入",
		"sources": sources,
	})
}

func (h *LogHandler) Ingest(c *gin.Context) {
	var req models.LogIngestRequest
	if err := c.ShouldBind(&req); err != nil {
		sourceSvc := services.NewSourceService()
		sources, _ := sourceSvc.List()
		c.HTML(http.StatusOK, "logs/ingest.html", gin.H{
			"title":   "日志接入",
			"sources": sources,
			"error":   "请填写必填字段",
		})
		return
	}

	entry, err := h.svc.Ingest(&req)
	if err != nil {
		sourceSvc := services.NewSourceService()
		sources, _ := sourceSvc.List()
		c.HTML(http.StatusOK, "logs/ingest.html", gin.H{
			"title":   "日志接入",
			"sources": sources,
			"error":   err.Error(),
		})
		return
	}

	sourceSvc := services.NewSourceService()
	sources, _ := sourceSvc.List()
	c.HTML(http.StatusOK, "logs/ingest.html", gin.H{
		"title":     "日志接入",
		"sources":   sources,
		"success":   "日志接入成功",
		"lastEntry": entry,
	})
}

func (h *LogHandler) APIList(c *gin.Context) {
	var filter models.LogFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		filter = models.LogFilter{}
	}
	filter.Defaults()

	result, err := h.svc.List(&filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *LogHandler) APIIngest(c *gin.Context) {
	var req models.LogIngestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	entry, err := h.svc.Ingest(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": entry, "message": "日志接入成功"})
}

func (h *LogHandler) APIBatchIngest(c *gin.Context) {
	var req models.LogBatchIngestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	count, err := h.svc.BatchIngest(req.SourceID, req.Entries)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "批量接入成功", "count": count})
}

func (h *LogHandler) APIStats(c *gin.Context) {
	stats, err := h.svc.Stats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}