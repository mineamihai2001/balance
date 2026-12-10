package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// RegisterRoutes attaches liveness and readiness health-check endpoints.
func RegisterRoutes(r *gin.Engine, client *mongo.Client) {
	r.GET("/health", func(c *gin.Context) {
		status := gin.H{"status": "ok"}
		if client != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()
			if err := client.Ping(ctx, readpref.Primary()); err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "error": err.Error()})
				return
			}
			status["db"] = "connected"
		}
		c.JSON(http.StatusOK, status)
	})
}
