package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/balance/lib/auth/repo"
	"github.com/mineamihai2001/balance/lib/auth/route"
	hhrepo "github.com/mineamihai2001/balance/lib/household/repo"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func RegisterRoutes(public gin.IRouter, protected gin.IRouter, client *mongo.Client) {
	userRepo := repo.NewUserRepository(client)
	hhRepo := hhrepo.NewHouseholdRepository(client)

	publicGroup := public.Group("/auth")
	route.RegisterPublicAuthRoutes(publicGroup, client, userRepo, hhRepo)

	protectedGroup := protected.Group("/auth")
	route.RegisterProtectedAuthRoutes(protectedGroup, client, userRepo, hhRepo)
}
