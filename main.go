package main

import (
	"html/template"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/logaggr/config"
	"github.com/logaggr/database"
	"github.com/logaggr/handlers"
	"github.com/logaggr/middleware"
	"github.com/logaggr/seed"
	"github.com/logaggr/services"
)

func main() {
	cfg := config.Load()

	if err := database.Init(cfg.DatabaseDSN); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer database.Close()

	seed.Run(cfg)

	r := gin.Default()
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORSMiddleware())
	r.SetFuncMap(template.FuncMap{
		"lower": strings.ToLower,
		"sub":   func(a, b int) int { return a - b },
		"add":   func(a, b int) int { return a + b },
		"loop":  func(n int) []int { s := make([]int, n); for i := range s { s[i] = i + 1 }; return s },
	})

	r.LoadHTMLGlob("templates/**/*")
	r.Static("/static", "./static")

	authService := services.NewAuthService(cfg)
	logService := services.NewLogService()
	sourceService := services.NewSourceService()
	alertService := services.NewAlertService()
	retentionService := services.NewRetentionService()
	searchService := services.NewSearchService()

	authHandler := handlers.NewAuthHandler(authService)
	logHandler := handlers.NewLogHandler(logService)
	sourceHandler := handlers.NewSourceHandler(sourceService)
	alertHandler := handlers.NewAlertHandler(alertService)
	retentionHandler := handlers.NewRetentionHandler(retentionService)
	searchHandler := handlers.NewSearchHandler(searchService, sourceService)
	dashboardHandler := handlers.NewDashboardHandler(logService, alertService)

	r.GET("/login", authHandler.LoginPage)
	r.POST("/login", authHandler.Login)
	r.GET("/register", authHandler.RegisterPage)
	r.POST("/register", authHandler.Register)
	r.GET("/logout", authHandler.Logout)

	r.GET("/", middleware.AuthMiddleware(cfg), dashboardHandler.HomePage)

	protected := r.Group("/", middleware.AuthMiddleware(cfg))
	{
		protected.GET("/dashboard", dashboardHandler.Index)

		protected.GET("/logs", logHandler.ListPage)
		protected.GET("/logs/:id", logHandler.DetailPage)
		protected.GET("/logs/ingest", logHandler.IngestPage)
		protected.POST("/logs/ingest", logHandler.Ingest)

		protected.GET("/sources", sourceHandler.ListPage)
		protected.GET("/sources/create", sourceHandler.CreatePage)
		protected.POST("/sources/create", sourceHandler.Create)
		protected.GET("/sources/:id/edit", sourceHandler.EditPage)
		protected.POST("/sources/:id/update", sourceHandler.Update)
		protected.GET("/sources/:id/delete", sourceHandler.Delete)

		protected.GET("/alerts", alertHandler.ListPage)
		protected.GET("/alerts/create", alertHandler.CreatePage)
		protected.POST("/alerts/create", alertHandler.Create)
		protected.GET("/alerts/:id/edit", alertHandler.EditPage)
		protected.POST("/alerts/:id/update", alertHandler.Update)
		protected.GET("/alerts/:id/delete", alertHandler.Delete)
		protected.GET("/alerts/:id/events", alertHandler.EventsPage)

		protected.GET("/retention", retentionHandler.ListPage)
		protected.GET("/retention/create", retentionHandler.CreatePage)
		protected.POST("/retention/create", retentionHandler.Create)
		protected.GET("/retention/:id/edit", retentionHandler.EditPage)
		protected.POST("/retention/:id/update", retentionHandler.Update)
		protected.GET("/retention/:id/delete", retentionHandler.Delete)
		protected.GET("/retention/:id/execute", retentionHandler.Execute)
		protected.GET("/retention/execute-all", retentionHandler.ExecuteAll)

		protected.GET("/search", searchHandler.Page)
	}

	api := r.Group("/api")
	{
		api.POST("/logs/ingest", logHandler.APIIngest)
		api.POST("/logs/batch", logHandler.APIBatchIngest)
		api.GET("/logs", logHandler.APIList)
		api.GET("/logs/stats", logHandler.APIStats)

		api.POST("/search", searchHandler.API)

		api.GET("/alerts/check", alertHandler.CheckAPI)
	}

	log.Printf("server starting on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}