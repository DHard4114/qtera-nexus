package analytics

import (
	"github.com/gin-gonic/gin"

	"qtera-taskflow/be/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtSecret string) {
	analytics := router.Group("/analytics")
	analytics.Use(middleware.Auth(jwtSecret))
	analytics.GET("/stats", handler.Stats)
}
