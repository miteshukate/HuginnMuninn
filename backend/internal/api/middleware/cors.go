package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/huginnmuninn/dms/internal/config"
)

// CORS returns a middleware that sets Access-Control-* headers so browsers
// can call the API from a different origin (e.g. the Vite dev server).
//
// For OPTIONS preflight requests it responds with 200 immediately so Gin
// never routes them to a handler that would return 404.
func CORS(cfg config.CORSConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", cfg.AllowedOrigin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Correlation-Id, If-Match, Idempotency-Key")
		c.Header("Access-Control-Expose-Headers", "X-Correlation-Id, ETag")
		c.Header("Access-Control-Allow-Credentials", "true")

		// Preflight: answer immediately, no further processing needed.
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusOK)
			return
		}

		c.Next()
	}
}
