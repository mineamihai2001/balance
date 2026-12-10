package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mineamihai2001/balance/lib/auth/model"
	"github.com/mineamihai2001/balance/lib/auth/repo"
	hhapp "github.com/mineamihai2001/balance/lib/household/app"
	hhmodel "github.com/mineamihai2001/balance/lib/household/model"
	hhrepo "github.com/mineamihai2001/balance/lib/household/repo"
	"github.com/mineamihai2001/balance/lib/httputil"
	"github.com/mineamihai2001/balance/lib/seed"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

func Register(ctx context.Context, client *mongo.Client, userRepo *repo.UserRepository, hhRepo *hhrepo.HouseholdRepository, req model.RegisterRequest) (*model.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || len(req.Password) < 6 {
		return nil, httputil.ErrValidation
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	lang := req.Language
	if lang != "en" {
		lang = "ro"
	}
	mode := req.Mode
	if mode != hhmodel.ModeSingle && mode != hhmodel.ModeCouple {
		mode = hhmodel.ModeCouple
	}

	userID := bson.NewObjectID()
	partners := []hhmodel.Partner{
		{
			ID:          userID.Hex(),
			UserID:      userID.Hex(),
			Name:        strings.TrimSpace(req.Name),
			AvatarColor: "#5B9BD5",
			IsPrimary:   true,
		},
	}
	if mode == hhmodel.ModeCouple {
		partnerName := strings.TrimSpace(req.PartnerName)
		if partnerName == "" {
			partnerName = "Andreea"
		}
		partners = append(partners, hhmodel.Partner{
			ID:          "partner-2",
			Name:        partnerName,
			AvatarColor: "#E06C9F",
			IsPrimary:   false,
		})
	}

	hh := &hhmodel.Household{
		Name:       strings.TrimSpace(req.Name) + " Household",
		Mode:       mode,
		Currency:   "lei",
		InviteCode: hhapp.GenerateInviteCode(),
		Partners:   partners,
	}
	if err := hhRepo.Create(ctx, hh); err != nil {
		return nil, err
	}

	user := &model.User{
		ID:           userID,
		Email:        email,
		PasswordHash: string(hash),
		Name:         strings.TrimSpace(req.Name),
		AvatarColor:  "#5B9BD5",
		Language:     lang,
		HouseholdID:  hh.ID,
	}
	if err := userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	if req.SeedDemo {
		_ = seed.SeedDemoHousehold(ctx, client, hh)
	}

	token, err := IssueToken(user.ID.Hex(), hh.ID.Hex())
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token:     token,
		User:      user,
		Household: hh,
	}, nil
}

func Login(ctx context.Context, userRepo *repo.UserRepository, hhRepo *hhrepo.HouseholdRepository, req model.LoginRequest) (*model.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, httputil.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, httputil.ErrUnauthorized
	}

	hh, err := hhRepo.GetByID(ctx, user.HouseholdID)
	if err != nil {
		return nil, err
	}

	token, err := IssueToken(user.ID.Hex(), hh.ID.Hex())
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token:     token,
		User:      user,
		Household: hh,
	}, nil
}

func CreateDemoSession(ctx context.Context, client *mongo.Client, userRepo *repo.UserRepository, hhRepo *hhrepo.HouseholdRepository) (*model.AuthResponse, error) {
	email := fmt.Sprintf("demo+%d@doibani.local", time.Now().UnixNano())
	return Register(ctx, client, userRepo, hhRepo, model.RegisterRequest{
		Email:       email,
		Password:    "demo1234",
		Name:        "Alex",
		Mode:        hhmodel.ModeCouple,
		PartnerName: "Andreea",
		Language:    "ro",
		SeedDemo:    true,
	})
}

func GetMe(ctx context.Context, userRepo *repo.UserRepository, hhRepo *hhrepo.HouseholdRepository, userID bson.ObjectID) (*model.AuthResponse, error) {
	user, err := userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	hh, err := hhRepo.GetByID(ctx, user.HouseholdID)
	if err != nil {
		return nil, err
	}
	return &model.AuthResponse{
		User:      user,
		Household: hh,
	}, nil
}

func UpdateProfile(ctx context.Context, userRepo *repo.UserRepository, hhRepo *hhrepo.HouseholdRepository, userID bson.ObjectID, req model.UpdateProfileRequest) (*model.AuthResponse, error) {
	user, err := userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Name) != "" {
		user.Name = strings.TrimSpace(req.Name)
	}
	if strings.TrimSpace(req.AvatarColor) != "" {
		user.AvatarColor = strings.TrimSpace(req.AvatarColor)
	}
	if req.Language == "ro" || req.Language == "en" {
		user.Language = req.Language
	}
	if err := userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	hh, err := hhRepo.GetByID(ctx, user.HouseholdID)
	if err != nil {
		return nil, err
	}
	// Sync partner display name/color in household.
	changed := false
	for i := range hh.Partners {
		if hh.Partners[i].UserID == user.ID.Hex() {
			hh.Partners[i].Name = user.Name
			hh.Partners[i].AvatarColor = user.AvatarColor
			changed = true
		}
	}
	if changed {
		_ = hhRepo.Update(ctx, hh)
	}

	return &model.AuthResponse{
		User:      user,
		Household: hh,
	}, nil
}

func JoinHousehold(ctx context.Context, userRepo *repo.UserRepository, hhRepo *hhrepo.HouseholdRepository, userID bson.ObjectID, inviteCode string) (*model.AuthResponse, error) {
	user, err := userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	hh, err := hhapp.JoinHouseholdByCode(ctx, hhRepo, inviteCode, user.ID.Hex(), user.Name, user.AvatarColor)
	if err != nil {
		return nil, err
	}

	user.HouseholdID = hh.ID
	if err := userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	token, err := IssueToken(user.ID.Hex(), hh.ID.Hex())
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token:     token,
		User:      user,
		Household: hh,
	}, nil
}
