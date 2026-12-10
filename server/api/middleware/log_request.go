package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// LogRequest logs HTTP method, path, status code, and latency.
func LogRequest(c *gin.Context) {
	start := time.Now()
	c.Next()

	log.Info().
		Str("method", c.Request.Method).
		Str("path", c.Request.URL.Path).
		Int("status", c.Writer.Status()).
		Dur("latency_ms", time.Since(start)).
		Msg("request")
}
