package household

import (
	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/balance/lib/household/repo"
	"github.com/mineamihai2001/balance/lib/household/route"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func RegisterRoutes(protected gin.IRouter, client *mongo.Client) {
	hhRepo := repo.NewHouseholdRepository(client)
	group := protected.Group("/household")
	route.RegisterHouseholdRoutes(group, hhRepo)
}
