package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mineamihai2001/balance/lib/env"
)

const (
	ContextUserIDKey      = "userID"
	ContextHouseholdIDKey = "householdID"
)

// Claims represents the JWT token payload.
type Claims struct {
	UserID      string `json:"uid"`
	HouseholdID string `json:"hid"`
	jwt.RegisteredClaims
}

// RequireAuth verifies the Bearer JWT and injects userID and householdID into Gin context.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
			return []byte(env.Config.JWTSecret), nil
		})
		if err != nil || !token.Valid || claims.UserID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextHouseholdIDKey, claims.HouseholdID)
		c.Next()
	}
}
