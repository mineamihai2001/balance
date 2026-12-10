package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/balance/api/middleware"
	"github.com/mineamihai2001/balance/lib/balance/app"
	"github.com/mineamihai2001/balance/lib/balance/model"
	"github.com/mineamihai2001/balance/lib/balance/repo"
	"github.com/mineamihai2001/balance/lib/httputil"
	txrepo "github.com/mineamihai2001/balance/lib/transaction/repo"
)

func RegisterBalanceRoutes(r gin.IRoutes, bRepo *repo.BalanceRepository, tRepo *txrepo.TransactionRepository) {
	r.GET("", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		sheet, err := app.GetBalanceSheet(c.Request.Context(), bRepo, hhID)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, sheet)
	})

	// Assets
	r.POST("/assets", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var item model.Asset
		if err := c.ShouldBindJSON(&item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item.HouseholdID = hhID
		if item.Icon == "" {
			item.Icon = "banknote"
		}
		if err := bRepo.CreateAsset(c.Request.Context(), &item); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusCreated, item)
	})

	r.PUT("/assets/:id", func(c *gin.Context) {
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
		var item model.Asset
		if err := c.ShouldBindJSON(&item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item.ID = id
		item.HouseholdID = hhID
		if err := bRepo.UpdateAsset(c.Request.Context(), &item); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, item)
	})

	r.DELETE("/assets/:id", func(c *gin.Context) {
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
		if err := bRepo.DeleteAsset(c.Request.Context(), hhID, id); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})

	// Goals
	r.POST("/goals", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var item model.Goal
		if err := c.ShouldBindJSON(&item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item.HouseholdID = hhID
		if item.Icon == "" {
			item.Icon = "piggybank.fill"
		}
		if err := bRepo.CreateGoal(c.Request.Context(), &item); err != nil {
			httputil.RespondError(c, err)
			return
		}
		app.EnrichGoal(&item)
		c.JSON(http.StatusCreated, item)
	})

	r.POST("/goals/:id/contribute", func(c *gin.Context) {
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
		var req model.ContributeGoalRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		goal, err := app.ContributeToGoal(c.Request.Context(), bRepo, tRepo, hhID, id, req.Amount)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, goal)
	})

	r.DELETE("/goals/:id", func(c *gin.Context) {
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
		if err := bRepo.DeleteGoal(c.Request.Context(), hhID, id); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})

	// Loans
	r.POST("/loans", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var item model.Loan
		if err := c.ShouldBindJSON(&item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item.HouseholdID = hhID
		if item.OriginalAmount <= 0 {
			item.OriginalAmount = item.RemainingBalance
		}
		if err := bRepo.CreateLoan(c.Request.Context(), &item); err != nil {
			httputil.RespondError(c, err)
			return
		}
		app.EnrichLoan(&item)
		c.JSON(http.StatusCreated, item)
	})

	r.POST("/loans/:id/pay", func(c *gin.Context) {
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
		var req model.PayLoanRequest
		_ = c.ShouldBindJSON(&req)
		loan, err := app.PayLoanInstallment(c.Request.Context(), bRepo, tRepo, hhID, id, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, loan)
	})

	r.DELETE("/loans/:id", func(c *gin.Context) {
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
		if err := bRepo.DeleteLoan(c.Request.Context(), hhID, id); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})

	// Insurances
	r.POST("/insurances", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var item model.Insurance
		if err := c.ShouldBindJSON(&item); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		item.HouseholdID = hhID
		if item.Frequency == "" {
			item.Frequency = model.InsuranceMonthly
		}
		if err := bRepo.CreateInsurance(c.Request.Context(), &item); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusCreated, item)
	})

	r.DELETE("/insurances/:id", func(c *gin.Context) {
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
		if err := bRepo.DeleteInsurance(c.Request.Context(), hhID, id); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})
}
