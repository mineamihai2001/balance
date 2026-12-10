package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Mode string

const (
	ModeSingle Mode = "single"
	ModeCouple Mode = "couple"
)

type Partner struct {
	ID          string `bson:"id" json:"id"`
	UserID      string `bson:"user_id,omitempty" json:"userId,omitempty"`
	Name        string `bson:"name" json:"name"`
	AvatarColor string `bson:"avatar_color" json:"avatarColor"`
	IsPrimary   bool   `bson:"is_primary" json:"isPrimary"`
}

type Household struct {
	ID         bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name       string        `bson:"name" json:"name"`
	Mode       Mode          `bson:"mode" json:"mode"`
	Currency   string        `bson:"currency" json:"currency"`
	InviteCode string        `bson:"invite_code" json:"inviteCode"`
	Partners   []Partner     `bson:"partners" json:"partners"`
	CreatedAt  time.Time     `bson:"created_at" json:"createdAt"`
	UpdatedAt  time.Time     `bson:"updated_at" json:"updatedAt"`
}

type UpdateHouseholdRequest struct {
	Name     string    `json:"name"`
	Mode     Mode      `json:"mode"`
	Currency string    `json:"currency"`
	Partners []Partner `json:"partners"`
}

type JoinHouseholdRequest struct {
	InviteCode string `json:"inviteCode" binding:"required"`
}
