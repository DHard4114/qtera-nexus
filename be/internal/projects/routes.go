package projects

import (
	"github.com/gin-gonic/gin"

	"qtera-taskflow/be/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtSecret string) {
	projects := router.Group("/projects")
	projects.Use(middleware.Auth(jwtSecret))
	projects.GET("", handler.List)
	projects.POST("", handler.Create)
	projects.GET("/:id", handler.Get)
	projects.PUT("/:id", handler.Update)
	projects.DELETE("/:id", handler.Delete)
}
