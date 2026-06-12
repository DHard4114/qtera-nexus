package middleware

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"qtera-taskflow/be/pkg/response"
)

func RateLimit() gin.HandlerFunc {
	limiters := map[string]*rate.Limiter{}
	var mu sync.Mutex

	return func(c *gin.Context) {
		ip := c.ClientIP()
		mu.Lock()
		limiter := limiters[ip]
		if limiter == nil {
			limiter = rate.NewLimiter(100, 200)
			limiters[ip] = limiter
		}
		mu.Unlock()

		if !limiter.Allow() {
			response.Abort(c, http.StatusTooManyRequests, "too many requests")
			return
		}
		c.Next()
	}
}
