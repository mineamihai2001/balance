package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/balance/api/middleware"
	balancerepo "github.com/mineamihai2001/balance/lib/balance/repo"
	"github.com/mineamihai2001/balance/lib/budget/app"
	"github.com/mineamihai2001/balance/lib/budget/model"
	"github.com/mineamihai2001/balance/lib/budget/repo"
	hhrepo "github.com/mineamihai2001/balance/lib/household/repo"
	"github.com/mineamihai2001/balance/lib/httputil"
	txrepo "github.com/mineamihai2001/balance/lib/transaction/repo"
)

func RegisterBudgetRoutes(
	r gin.IRoutes,
	bRepo *repo.BudgetRepository,
	hhRepo *hhrepo.HouseholdRepository,
	balRepo *balancerepo.BalanceRepository,
	tRepo *txrepo.TransactionRepository,
) {
	r.GET("/dashboard", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		dash, err := app.GetDashboard(c.Request.Context(), bRepo, hhRepo, hhID, c.Query("month"))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, dash)
	})

	r.GET("/stats", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		stats, err := app.GetStats(c.Request.Context(), bRepo, hhRepo, balRepo, hhID, c.Query("month"))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, stats)
	})

	r.POST("/rollover", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var req model.RolloverRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		copied, err := app.RolloverMonth(c.Request.Context(), bRepo, hhID, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"copiedCount": copied})
	})

	r.POST("/incomes", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var req model.UpsertIncomeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item, err := app.CreateIncome(c.Request.Context(), bRepo, hhID, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusCreated, item)
	})

	r.PUT("/incomes/:id", func(c *gin.Context) {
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
		var req model.UpsertIncomeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item, err := app.UpdateIncome(c.Request.Context(), bRepo, hhID, id, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, item)
	})

	r.DELETE("/incomes/:id", func(c *gin.Context) {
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
		if err := app.DeleteIncome(c.Request.Context(), bRepo, hhID, id); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})

	r.POST("/expenses", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var req model.CreateExpenseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item, err := app.CreateExpense(c.Request.Context(), bRepo, hhID, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusCreated, item)
	})

	r.PUT("/expenses/:id", func(c *gin.Context) {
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
		var req model.UpdateExpenseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item, err := app.UpdateExpense(c.Request.Context(), bRepo, hhID, id, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, item)
	})

	r.POST("/expenses/:id/pay", func(c *gin.Context) {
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
		var req model.PayExpenseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item, err := app.PayExpense(c.Request.Context(), bRepo, tRepo, balRepo, hhID, id, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, item)
	})

	r.DELETE("/expenses/:id", func(c *gin.Context) {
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
		if err := app.DeleteExpense(c.Request.Context(), bRepo, hhID, id); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})
}
