package tasks

import (
	"github.com/gin-gonic/gin"

	"qtera-taskflow/be/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtSecret string) {
	tasks := router.Group("/tasks")
	tasks.Use(middleware.Auth(jwtSecret))
	tasks.GET("", handler.List)
	tasks.POST("", handler.Create)
	tasks.GET("/summary", handler.Summary)
	tasks.GET("/:id", handler.Get)
	tasks.PUT("/:id", handler.Update)
	tasks.DELETE("/:id", handler.Delete)
}
