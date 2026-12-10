package app

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mineamihai2001/balance/api/middleware"
	"github.com/mineamihai2001/balance/lib/env"
)

const tokenTTL = 30 * 24 * time.Hour

// IssueToken creates a signed JWT containing userID and householdID.
func IssueToken(userID, householdID string) (string, error) {
	claims := middleware.Claims{
		UserID:      userID,
		HouseholdID: householdID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(env.Config.JWTSecret))
}
