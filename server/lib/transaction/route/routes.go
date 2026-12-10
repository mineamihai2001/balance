package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/balance/api/middleware"
	budgetrepo "github.com/mineamihai2001/balance/lib/budget/repo"
	"github.com/mineamihai2001/balance/lib/httputil"
	"github.com/mineamihai2001/balance/lib/transaction/app"
	"github.com/mineamihai2001/balance/lib/transaction/model"
	"github.com/mineamihai2001/balance/lib/transaction/repo"
)

func RegisterTransactionRoutes(r gin.IRoutes, tRepo *repo.TransactionRepository, bRepo *budgetrepo.BudgetRepository) {
	r.GET("", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		items, err := tRepo.List(c.Request.Context(), hhID, c.Query("month"))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, items)
	})

	r.POST("", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var req model.CreateTransactionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		tx, err := app.CreateTransaction(c.Request.Context(), tRepo, bRepo, hhID, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusCreated, tx)
	})

	r.DELETE("/:id", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		id, err := httputil.ParseObjectID(c.Param("id"))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		if err := tRepo.Delete(c.Request.Context(), hhID, id); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})

	r.POST("/import-csv", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var req model.ImportCSVRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		items, err := app.ImportCSV(c.Request.Context(), tRepo, hhID, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusCreated, items)
	})

	r.POST("/bank-sync", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var req model.SyncBankMockRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		items, err := app.SyncBankMock(c.Request.Context(), tRepo, hhID, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusCreated, items)
	})
}
