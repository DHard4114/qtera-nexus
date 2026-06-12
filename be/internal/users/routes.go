package users

import (
	"github.com/gin-gonic/gin"

	"qtera-taskflow/be/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtSecret string) {
	users := router.Group("/users")
	users.Use(middleware.Auth(jwtSecret))
	users.GET("", handler.List)
	users.GET("/:id", handler.Get)
}
