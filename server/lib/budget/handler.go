package budget

import (
	"github.com/gin-gonic/gin"
	balancerepo "github.com/mineamihai2001/balance/lib/balance/repo"
	"github.com/mineamihai2001/balance/lib/budget/repo"
	"github.com/mineamihai2001/balance/lib/budget/route"
	hhrepo "github.com/mineamihai2001/balance/lib/household/repo"
	txrepo "github.com/mineamihai2001/balance/lib/transaction/repo"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func RegisterRoutes(protected gin.IRouter, client *mongo.Client) {
	bRepo := repo.NewBudgetRepository(client)
	hhRepo := hhrepo.NewHouseholdRepository(client)
	balRepo := balancerepo.NewBalanceRepository(client)
	tRepo := txrepo.NewTransactionRepository(client)

	group := protected.Group("/budget")
	route.RegisterBudgetRoutes(group, bRepo, hhRepo, balRepo, tRepo)
}
