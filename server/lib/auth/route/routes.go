package route

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mineamihai2001/balance/api/middleware"
	"github.com/mineamihai2001/balance/lib/auth/app"
	"github.com/mineamihai2001/balance/lib/auth/model"
	"github.com/mineamihai2001/balance/lib/auth/repo"
	hhmodel "github.com/mineamihai2001/balance/lib/household/model"
	hhrepo "github.com/mineamihai2001/balance/lib/household/repo"
	"github.com/mineamihai2001/balance/lib/httputil"
	"github.com/mineamihai2001/balance/lib/seed"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func RegisterPublicAuthRoutes(r gin.IRoutes, client *mongo.Client, userRepo *repo.UserRepository, hhRepo *hhrepo.HouseholdRepository) {
	r.POST("/register", func(c *gin.Context) {
		var req model.RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		res, err := app.Register(c.Request.Context(), client, userRepo, hhRepo, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusCreated, res)
	})

	r.POST("/login", func(c *gin.Context) {
		var req model.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		res, err := app.Login(c.Request.Context(), userRepo, hhRepo, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, res)
	})

	r.POST("/demo", func(c *gin.Context) {
		res, err := app.CreateDemoSession(c.Request.Context(), client, userRepo, hhRepo)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusCreated, res)
	})
}

func RegisterProtectedAuthRoutes(r gin.IRoutes, client *mongo.Client, userRepo *repo.UserRepository, hhRepo *hhrepo.HouseholdRepository) {
	r.GET("/me", func(c *gin.Context) {
		userID, err := httputil.ParseObjectID(c.GetString(middleware.ContextUserIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		res, err := app.GetMe(c.Request.Context(), userRepo, hhRepo, userID)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, res)
	})

	r.PUT("/me", func(c *gin.Context) {
		userID, err := httputil.ParseObjectID(c.GetString(middleware.ContextUserIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var req model.UpdateProfileRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		res, err := app.UpdateProfile(c.Request.Context(), userRepo, hhRepo, userID, req)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, res)
	})

	r.POST("/join-household", func(c *gin.Context) {
		userID, err := httputil.ParseObjectID(c.GetString(middleware.ContextUserIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		var req hhmodel.JoinHouseholdRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		res, err := app.JoinHousehold(c.Request.Context(), userRepo, hhRepo, userID, req.InviteCode)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, res)
	})

	r.POST("/seed-demo", func(c *gin.Context) {
		hhID, err := httputil.ParseObjectID(c.GetString(middleware.ContextHouseholdIDKey))
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		hh, err := hhRepo.GetByID(c.Request.Context(), hhID)
		if err != nil {
			httputil.RespondError(c, err)
			return
		}
		if err := seed.SeedDemoHousehold(c.Request.Context(), client, hh); err != nil {
			httputil.RespondError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "seeded"})
	})
}
