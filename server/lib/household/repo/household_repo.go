package repo

import (
	"context"
	"errors"
	"time"

	"github.com/mineamihai2001/balance/lib/household/model"
	"github.com/mineamihai2001/balance/lib/httputil"
	mongolib "github.com/mineamihai2001/balance/lib/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const householdCollection = "households"

type HouseholdRepository struct {
	collection *mongo.Collection
}

func NewHouseholdRepository(client *mongo.Client) *HouseholdRepository {
	return &HouseholdRepository{
		collection: mongolib.Database(client).Collection(householdCollection),
	}
}

func (r *HouseholdRepository) Create(ctx context.Context, hh *model.Household) error {
	now := time.Now().UTC()
	hh.CreatedAt = now
	hh.UpdatedAt = now
	res, err := r.collection.InsertOne(ctx, hh)
	if err != nil {
		return err
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		hh.ID = id
	}
	return nil
}

func (r *HouseholdRepository) GetByID(ctx context.Context, id bson.ObjectID) (*model.Household, error) {
	var hh model.Household
	if err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&hh); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, httputil.ErrNotFound
		}
		return nil, err
	}
	return &hh, nil
}

func (r *HouseholdRepository) GetByInviteCode(ctx context.Context, code string) (*model.Household, error) {
	var hh model.Household
	if err := r.collection.FindOne(ctx, bson.M{"invite_code": code}).Decode(&hh); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, httputil.ErrNotFound
		}
		return nil, err
	}
	return &hh, nil
}

func (r *HouseholdRepository) Update(ctx context.Context, hh *model.Household) error {
	hh.UpdatedAt = time.Now().UTC()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": hh.ID}, hh)
	return err
}
