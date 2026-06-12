package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	token "qtera-taskflow/be/pkg/jwt"
	"qtera-taskflow/be/pkg/response"
)

const (
	ContextUserID = "user_id"
	ContextRole   = "role"
)

func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			response.Abort(c, http.StatusUnauthorized, "missing bearer token")
			return
		}

		claims, err := token.Parse(strings.TrimPrefix(header, "Bearer "), secret)
		if err != nil {
			response.Abort(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, claims.Role)
		c.Next()
	}
}

func UserID(c *gin.Context) string {
	value, _ := c.Get(ContextUserID)
	id, _ := value.(string)
	return id
}

func Role(c *gin.Context) string {
	value, _ := c.Get(ContextRole)
	role, _ := value.(string)
	return role
}
