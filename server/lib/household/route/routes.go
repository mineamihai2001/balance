package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/balance/api/middleware"
	"github.com/mineamihai2001/balance/lib/household/app"
	"github.com/mineamihai2001/balance/lib/household/model"
	"github.com/mineamihai2001/balance/lib/household/repo"
	"github.com/mineamihai2001/balance/lib/httputil"
)

func RegisterHouseholdRoutes(r gin.IRoutes, hhRepo *repo.HouseholdRepository) {
	r.GET("", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		hh, err := app.GetHousehold(c.Request.Context(), hhRepo, hhID)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, hh)
	})

	r.PUT("", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var req model.UpdateHouseholdRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		hh, err := app.UpdateHousehold(c.Request.Context(), hhRepo, hhID, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, hh)
	})

	r.POST("/regenerate-code", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		hh, err := app.RegenerateInviteCode(c.Request.Context(), hhRepo, hhID)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, hh)
	})
}
