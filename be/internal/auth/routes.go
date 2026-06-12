package auth

import (
	"github.com/gin-gonic/gin"

	"qtera-taskflow/be/pkg/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, jwtSecret string) {
	auth := router.Group("/auth")
	auth.POST("/register", handler.Register)
	auth.POST("/login", handler.Login)

	protected := auth.Group("")
	protected.Use(middleware.Auth(jwtSecret))
	protected.GET("/me", handler.Me)
	protected.PUT("/profile", handler.UpdateProfile)
	protected.POST("/change-password", handler.ChangePassword)
}
