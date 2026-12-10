package transaction

import (
	"github.com/gin-gonic/gin"
	budgetrepo "github.com/mineamihai2001/balance/lib/budget/repo"
	"github.com/mineamihai2001/balance/lib/transaction/repo"
	"github.com/mineamihai2001/balance/lib/transaction/route"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func RegisterRoutes(protected gin.IRouter, client *mongo.Client) {
	tRepo := repo.NewTransactionRepository(client)
	bRepo := budgetrepo.NewBudgetRepository(client)
	group := protected.Group("/transactions")
	route.RegisterTransactionRoutes(group, tRepo, bRepo)
}
