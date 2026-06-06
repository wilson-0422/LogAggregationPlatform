package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/logaggr/models"
	"github.com/logaggr/services"
)

type RetentionHandler struct {
	svc *services.RetentionService
}

func NewRetentionHandler(svc *services.RetentionService) *RetentionHandler {
	return &RetentionHandler{svc: svc}
}

func (h *RetentionHandler) ListPage(c *gin.Context) {
	policies, err := h.svc.List()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "retention/list.html", gin.H{
			"title": "保留策略",
			"error": err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "retention/list.html", gin.H{
		"title":    "保留策略",
		"policies": policies,
	})
}

func (h *RetentionHandler) CreatePage(c *gin.Context) {
	c.HTML(http.StatusOK, "retention/create.html", gin.H{
		"title": "创建保留策略",
	})
}

func (h *RetentionHandler) Create(c *gin.Context) {
	var req models.RetentionPolicyRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusOK, "retention/create.html", gin.H{
			"title": "创建保留策略",
			"error": "请填写必填字段",
		})
		return
	}

	policy, err := h.svc.Create(&req)
	if err != nil {
		c.HTML(http.StatusOK, "retention/create.html", gin.H{
			"title": "创建保留策略",
			"error": err.Error(),
		})
		return
	}

	c.HTML(http.StatusOK, "retention/create.html", gin.H{
		"title":   "创建保留策略",
		"success": "保留策略创建成功",
		"policy":  policy,
	})
}

func (h *RetentionHandler) EditPage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	policy, err := h.svc.GetByID(id)
	if err != nil {
		c.String(http.StatusNotFound, "保留策略不存在")
		return
	}

	c.HTML(http.StatusOK, "retention/create.html", gin.H{
		"title":  "编辑保留策略",
		"policy": policy,
		"edit":   true,
	})
}

func (h *RetentionHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	var req models.RetentionPolicyRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusOK, "retention/create.html", gin.H{
			"title": "编辑保留策略",
			"edit":  true,
			"error": "请填写必填字段",
		})
		return
	}

	_, err = h.svc.Update(id, &req)
	if err != nil {
		c.HTML(http.StatusOK, "retention/create.html", gin.H{
			"title": "编辑保留策略",
			"edit":  true,
			"error": err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/retention")
}

func (h *RetentionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	if err := h.svc.Delete(id); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Redirect(http.StatusFound, "/retention")
}

func (h *RetentionHandler) Execute(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "无效的ID")
		return
	}

	affected, err := h.svc.Execute(id)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Redirect(http.StatusFound, "/retention?executed=true&count="+strconv.FormatInt(affected, 10))
}

func (h *RetentionHandler) ExecuteAll(c *gin.Context) {
	results := h.svc.ExecuteAll()

	c.HTML(http.StatusOK, "retention/list.html", gin.H{
		"title":        "保留策略",
		"execResults":  results,
		"execAllDone":  true,
	})
}