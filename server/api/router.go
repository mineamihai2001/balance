package api

import (
	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/balance/api/middleware"
	"github.com/mineamihai2001/balance/lib/auth"
	"github.com/mineamihai2001/balance/lib/balance"
	"github.com/mineamihai2001/balance/lib/budget"
	"github.com/mineamihai2001/balance/lib/env"
	"github.com/mineamihai2001/balance/lib/health"
	"github.com/mineamihai2001/balance/lib/household"
	"github.com/mineamihai2001/balance/lib/transaction"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// CreateRouter wires middleware, health checks, and all domain routes.
func CreateRouter(client *mongo.Client) *gin.Engine {
	if env.Config.GinMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.LogRequest)

	health.RegisterRoutes(r, client)

	v1 := r.Group("/api/v1")
	protected := r.Group("/api/v1")
	protected.Use(middleware.RequireAuth())

	auth.RegisterRoutes(v1, protected, client)
	household.RegisterRoutes(protected, client)
	budget.RegisterRoutes(protected, client)
	balance.RegisterRoutes(protected, client)
	transaction.RegisterRoutes(protected, client)

	return r
}
