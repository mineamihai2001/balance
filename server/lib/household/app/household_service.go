package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"

	"github.com/mineamihai2001/balance/lib/household/model"
	"github.com/mineamihai2001/balance/lib/household/repo"
	"github.com/mineamihai2001/balance/lib/httputil"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func GenerateInviteCode() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "DOIBANI1"
	}
	return strings.ToUpper(hex.EncodeToString(b))
}

func GetHousehold(ctx context.Context, r *repo.HouseholdRepository, householdID bson.ObjectID) (*model.Household, error) {
	return r.GetByID(ctx, householdID)
}

func UpdateHousehold(ctx context.Context, r *repo.HouseholdRepository, householdID bson.ObjectID, req model.UpdateHouseholdRequest) (*model.Household, error) {
	hh, err := r.GetByID(ctx, householdID)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(req.Name) != "" {
		hh.Name = strings.TrimSpace(req.Name)
	}
	if req.Mode == model.ModeSingle || req.Mode == model.ModeCouple {
		hh.Mode = req.Mode
	}
	if strings.TrimSpace(req.Currency) != "" {
		hh.Currency = strings.TrimSpace(req.Currency)
	}
	if len(req.Partners) > 0 {
		hh.Partners = req.Partners
	}
	if hh.Mode == model.ModeCouple && len(hh.Partners) < 2 {
		hh.Partners = append(hh.Partners, model.Partner{
			ID:          "partner-2",
			Name:        "Partener",
			AvatarColor: "#E06C9F",
			IsPrimary:   false,
		})
	}
	if hh.Mode == model.ModeSingle && len(hh.Partners) > 1 {
		hh.Partners = hh.Partners[:1]
	}

	if err := r.Update(ctx, hh); err != nil {
		return nil, err
	}
	return hh, nil
}

func RegenerateInviteCode(ctx context.Context, r *repo.HouseholdRepository, householdID bson.ObjectID) (*model.Household, error) {
	hh, err := r.GetByID(ctx, householdID)
	if err != nil {
		return nil, err
	}
	hh.InviteCode = GenerateInviteCode()
	if err := r.Update(ctx, hh); err != nil {
		return nil, err
	}
	return hh, nil
}

func JoinHouseholdByCode(ctx context.Context, r *repo.HouseholdRepository, inviteCode string, userID, userName, avatarColor string) (*model.Household, error) {
	code := strings.ToUpper(strings.TrimSpace(inviteCode))
	if code == "" {
		return nil, httputil.ErrValidation
	}
	hh, err := r.GetByInviteCode(ctx, code)
	if err != nil {
		return nil, err
	}

	hh.Mode = model.ModeCouple

	// Check if user already in household.
	for i := range hh.Partners {
		if hh.Partners[i].UserID == userID {
			hh.Partners[i].Name = userName
			if avatarColor != "" {
				hh.Partners[i].AvatarColor = avatarColor
			}
			if err := r.Update(ctx, hh); err != nil {
				return nil, err
			}
			return hh, nil
		}
	}

	// Bind to existing unlinked partner slot if present.
	bound := false
	for i := range hh.Partners {
		if hh.Partners[i].UserID == "" {
			hh.Partners[i].UserID = userID
			hh.Partners[i].Name = userName
			if avatarColor != "" {
				hh.Partners[i].AvatarColor = avatarColor
			}
			bound = true
			break
		}
	}

	if !bound {
		if len(hh.Partners) >= 2 {
			return nil, httputil.ErrConflict
		}
		hh.Partners = append(hh.Partners, model.Partner{
			ID:          userID,
			UserID:      userID,
			Name:        userName,
			AvatarColor: avatarColor,
			IsPrimary:   false,
		})
	}

	if err := r.Update(ctx, hh); err != nil {
		return nil, err
	}
	return hh, nil
}
