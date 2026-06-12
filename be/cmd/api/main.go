package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"qtera-taskflow/be/internal/analytics"
	"qtera-taskflow/be/internal/auth"
	"qtera-taskflow/be/internal/projects"
	"qtera-taskflow/be/internal/tasks"
	"qtera-taskflow/be/internal/users"
	"qtera-taskflow/be/pkg/config"
	"qtera-taskflow/be/pkg/database"
	"qtera-taskflow/be/pkg/logger"
	"qtera-taskflow/be/pkg/middleware"

	_ "qtera-taskflow/be/docs"
)

// @title           Qtera Taskflow API
// @version         1.0
// @description     REST API untuk manajemen proyek dan tugas.
// @termsOfService  https://example.com/terms

// @contact.name   API Support
// @contact.url    https://t.me/yourtelegram
// @contact.email  support@qtera.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Masukkan token JWT dengan format "Bearer {token}"

func main() {
	cfg := config.Load()
	log := logger.New(cfg.Environment)

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("database connection failed", "error", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db); err != nil {
		log.Fatal("database migration failed", "error", err)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logger(log.Logger))
	router.Use(middleware.CORS(cfg.AllowedOrigins))
	router.Use(middleware.RateLimit())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true, "service": "qtera-taskflow-api"})
	})

	// Swagger UI endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, cfg.JWTSecret)
	auth.RegisterRoutes(api, auth.NewHandler(authService), cfg.JWTSecret)

	projectRepo := projects.NewRepository(db)
	projectService := projects.NewService(projectRepo)
	projects.RegisterRoutes(api, projects.NewHandler(projectService), cfg.JWTSecret)

	taskRepo := tasks.NewRepository(db)
	taskService := tasks.NewService(taskRepo)
	tasks.RegisterRoutes(api, tasks.NewHandler(taskService), cfg.JWTSecret)

	userRepo := users.NewRepository(db)
	userService := users.NewService(userRepo)
	users.RegisterRoutes(api, users.NewHandler(userService), cfg.JWTSecret)

	analyticsRepo := analytics.NewRepository(db)
	analyticsService := analytics.NewService(analyticsRepo)
	analytics.RegisterRoutes(api, analytics.NewHandler(analyticsService), cfg.JWTSecret)

	addr := ":" + cfg.Port
	log.Info("Qtera Taskflow API running", "addr", fmt.Sprintf("http://localhost%s", addr))
	if err := router.Run(addr); err != nil {
		log.Fatal("server stopped", "error", err)
	}
}
