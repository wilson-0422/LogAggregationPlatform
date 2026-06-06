package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/logaggr/models"
	"github.com/logaggr/services"
)

type SourceHandler struct {
	svc *services.SourceService
}

func NewSourceHandler(svc *services.SourceService) *SourceHandler {
	return &SourceHandler{svc: svc}
}

func (h *SourceHandler) ListPage(c *gin.Context) {
	sources, err := h.svc.List()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "sources/list.html", gin.H{
			"title": "日志源管理",
			"error": err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "sources/list.html", gin.H{
		"title":   "日志源管理",
		"sources": sources,
	})
}

func (h *SourceHandler) CreatePage(c *gin.Context) {
	c.HTML(http.StatusOK, "sources/create.html", gin.H{
		"title": "创建日志源",
	})
}

func (h *SourceHandler) Create(c *gin.Context) {
	var req models.LogSourceRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusOK, "sources/create.html", gin.H{
			"title": "创建日志源",
			"error": "请填写必填字段",
		})
		return
	}

	source, err := h.svc.Create(&req)
	if err != nil {
		c.HTML(http.StatusOK, "sources/create.html", gin.H{
			"title": "创建日志源",
			"error": err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "sources/create.html", gin.H{
		"title":   "创建日志源",
		"success": "日志源创建成功",
		"source":  source,
	})
}

func (h *SourceHandler) EditPage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	source, err := h.svc.GetByID(id)
	if err != nil {
		c.String(http.StatusNotFound, "日志源不存在")
		return
	}

	c.HTML(http.StatusOK, "sources/create.html", gin.H{
		"title":  "编辑日志源",
		"source": source,
		"edit":   true,
	})
}

func (h *SourceHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	var req models.LogSourceRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusOK, "sources/create.html", gin.H{
			"title": "编辑日志源",
			"edit":  true,
			"error": "请填写必填字段",
		})
		return
	}

	_, err = h.svc.Update(id, &req)
	if err != nil {
		c.HTML(http.StatusOK, "sources/create.html", gin.H{
			"title": "编辑日志源",
			"edit":  true,
			"error": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/sources")
}

func (h *SourceHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	if err := h.svc.Delete(id); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Redirect(http.StatusFound, "/sources")
}