package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/logaggr/models"
	"github.com/logaggr/services"
)

type AlertHandler struct {
	svc *services.AlertService
}

func NewAlertHandler(svc *services.AlertService) *AlertHandler {
	return &AlertHandler{svc: svc}
}

func (h *AlertHandler) ListPage(c *gin.Context) {
	rules, err := h.svc.ListRules()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "alerts/list.html", gin.H{
			"title": "告警规则",
			"error": err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "alerts/list.html", gin.H{
		"title": "告警规则",
		"rules": rules,
	})
}

func (h *AlertHandler) CreatePage(c *gin.Context) {
	sourceSvc := services.NewSourceService()
	sources, _ := sourceSvc.List()

	c.HTML(http.StatusOK, "alerts/create.html", gin.H{
		"title":   "创建告警规则",
		"sources": sources,
	})
}

func (h *AlertHandler) Create(c *gin.Context) {
	var req models.AlertRuleRequest
	if err := c.ShouldBind(&req); err != nil {
		sourceSvc := services.NewSourceService()
		sources, _ := sourceSvc.List()
		c.HTML(http.StatusOK, "alerts/create.html", gin.H{
			"title":   "创建告警规则",
			"sources": sources,
			"error":   "请填写必填字段",
		})
		return
	}

	rule, err := h.svc.CreateRule(&req)
	if err != nil {
		sourceSvc := services.NewSourceService()
		sources, _ := sourceSvc.List()
		c.HTML(http.StatusOK, "alerts/create.html", gin.H{
			"title":   "创建告警规则",
			"sources": sources,
			"error":   err.Error(),
		})
		return
	}

	sourceSvc := services.NewSourceService()
	sources, _ := sourceSvc.List()
	c.HTML(http.StatusOK, "alerts/create.html", gin.H{
		"title":   "创建告警规则",
		"sources": sources,
		"success": "告警规则创建成功",
		"rule":    rule,
	})
}

func (h *AlertHandler) EditPage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	rule, err := h.svc.GetRuleByID(id)
	if err != nil {
		c.String(http.StatusNotFound, "告警规则不存在")
		return
	}

	sourceSvc := services.NewSourceService()
	sources, _ := sourceSvc.List()

	c.HTML(http.StatusOK, "alerts/create.html", gin.H{
		"title":   "编辑告警规则",
		"rule":    rule,
		"sources": sources,
		"edit":    true,
	})
}

func (h *AlertHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	var req models.AlertRuleRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusOK, "alerts/create.html", gin.H{
			"title": "编辑告警规则",
			"edit":  true,
			"error": "请填写必填字段",
		})
		return
	}

	_, err = h.svc.UpdateRule(id, &req)
	if err != nil {
		c.HTML(http.StatusOK, "alerts/create.html", gin.H{
			"title": "编辑告警规则",
			"edit":  true,
			"error": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/alerts")
}

func (h *AlertHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	if err := h.svc.DeleteRule(id); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Redirect(http.StatusFound, "/alerts")
}

func (h *AlertHandler) EventsPage(c *gin.Context) {
	ruleID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	result, err := h.svc.ListEvents(ruleID, page, pageSize)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "alerts/events.html", gin.H{
			"title": "告警事件",
			"error": err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "alerts/events.html", gin.H{
		"title":  "告警事件",
		"result": result,
	})
}

func (h *AlertHandler) CheckAPI(c *gin.Context) {
	events, err := h.svc.CheckAndTrigger()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"triggered": len(events), "events": events})
}