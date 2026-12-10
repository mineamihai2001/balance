package balance

import (
	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/balance/lib/balance/repo"
	"github.com/mineamihai2001/balance/lib/balance/route"
	txrepo "github.com/mineamihai2001/balance/lib/transaction/repo"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func RegisterRoutes(protected gin.IRouter, client *mongo.Client) {
	bRepo := repo.NewBalanceRepository(client)
	tRepo := txrepo.NewTransactionRepository(client)
	group := protected.Group("/balance")
	route.RegisterBalanceRoutes(group, bRepo, tRepo)
}
