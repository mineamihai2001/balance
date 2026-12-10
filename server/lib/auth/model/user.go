package model

import (
	"time"

	hhmodel "github.com/mineamihai2001/balance/lib/household/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type User struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Email        string        `bson:"email" json:"email"`
	PasswordHash string        `bson:"password_hash" json:"-"`
	Name         string        `bson:"name" json:"name"`
	AvatarColor  string        `bson:"avatar_color" json:"avatarColor"`
	Language     string        `bson:"language" json:"language"`
	HouseholdID  bson.ObjectID `bson:"household_id" json:"householdId"`
	CreatedAt    time.Time     `bson:"created_at" json:"createdAt"`
	UpdatedAt    time.Time     `bson:"updated_at" json:"updatedAt"`
}

type RegisterRequest struct {
	Email       string       `json:"email" binding:"required,email"`
	Password    string       `json:"password" binding:"required,min=6"`
	Name        string       `json:"name" binding:"required"`
	Mode        hhmodel.Mode `json:"mode"`
	PartnerName string       `json:"partnerName"`
	Language    string       `json:"language"`
	SeedDemo    bool         `json:"seedDemo"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	Name        string `json:"name"`
	AvatarColor string `json:"avatarColor"`
	Language    string `json:"language"`
}

type AuthResponse struct {
	Token     string             `json:"token"`
	User      *User              `json:"user"`
	Household *hhmodel.Household `json:"household"`
}
