package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/logaggr/middleware"
	"github.com/logaggr/models"
	"github.com/logaggr/services"
)

type AuthHandler struct {
	svc *services.AuthService
}

func NewAuthHandler(svc *services.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "登录 - 日志聚合平台",
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusOK, "login.html", gin.H{
			"title": "登录 - 日志聚合平台",
			"error": "请输入用户名和密码",
		})
		return
	}

	token, user, err := h.svc.Login(&req)
	if err != nil {
		c.HTML(http.StatusOK, "login.html", gin.H{
			"title": "登录 - 日志聚合平台",
			"error": err.Error(),
		})
		return
	}

	middleware.SetUserContext(c, user.ID, user.Username, user.Role, token)
	c.Redirect(http.StatusFound, "/")
}

func (h *AuthHandler) RegisterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title":    "注册 - 日志聚合平台",
		"register": true,
	})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusOK, "login.html", gin.H{
			"title":    "注册 - 日志聚合平台",
			"register": true,
			"error":    "请填写所有必填字段",
		})
		return
	}

	user, err := h.svc.Register(&req)
	if err != nil {
		c.HTML(http.StatusOK, "login.html", gin.H{
			"title":    "注册 - 日志聚合平台",
			"register": true,
			"error":    err.Error(),
		})
		return
	}

	token, _, _ := h.svc.Login(&models.LoginRequest{
		Username: user.Username,
		Password: req.Password,
	})

	middleware.SetUserContext(c, user.ID, user.Username, user.Role, token)
	c.Redirect(http.StatusFound, "/")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	middleware.ClearUserContext(c)
	c.Redirect(http.StatusFound, "/login")
}