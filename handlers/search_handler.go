package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/logaggr/models"
	"github.com/logaggr/services"
)

type SearchHandler struct {
	svc         *services.SearchService
	sourceSvc   *services.SourceService
}

func NewSearchHandler(svc *services.SearchService, sourceSvc *services.SourceService) *SearchHandler {
	return &SearchHandler{svc: svc, sourceSvc: sourceSvc}
}

func (h *SearchHandler) Page(c *gin.Context) {
	var req models.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		req = models.SearchRequest{}
	}
	req.Defaults()

	sources, _ := h.sourceSvc.List()

	userID, _ := c.Get("user_id")
	uid, _ := userID.(int64)

	recentSearches, _ := h.svc.GetRecentSearches(uid, 10)

	data := gin.H{
		"title":          "全文搜索",
		"req":            req,
		"sources":        sources,
		"recentSearches": recentSearches,
	}

	if req.Keyword != "" {
		result, err := h.svc.Search(&req, uid)
		if err != nil {
			data["error"] = err.Error()
		} else {
			data["result"] = result
		}
	}

	c.HTML(http.StatusOK, "search.html", data)
}

func (h *SearchHandler) API(c *gin.Context) {
	var req models.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.Defaults()

	userID, _ := c.Get("user_id")
	uid, _ := userID.(int64)

	result, err := h.svc.Search(&req, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}