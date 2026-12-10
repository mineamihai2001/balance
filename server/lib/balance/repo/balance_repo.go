package repo

import (
	"context"
	"errors"
	"time"

	"github.com/mineamihai2001/balance/lib/balance/model"
	"github.com/mineamihai2001/balance/lib/httputil"
	mongolib "github.com/mineamihai2001/balance/lib/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type BalanceRepository struct {
	assets     *mongo.Collection
	goals      *mongo.Collection
	loans      *mongo.Collection
	insurances *mongo.Collection
}

func NewBalanceRepository(client *mongo.Client) *BalanceRepository {
	db := mongolib.Database(client)
	return &BalanceRepository{
		assets:     db.Collection("assets"),
		goals:      db.Collection("goals"),
		loans:      db.Collection("loans"),
		insurances: db.Collection("insurances"),
	}
}

func (r *BalanceRepository) ListAssets(ctx context.Context, householdID bson.ObjectID) ([]model.Asset, error) {
	cursor, err := r.assets.Find(ctx, bson.M{"household_id": householdID}, options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]model.Asset, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *BalanceRepository) CreateAsset(ctx context.Context, item *model.Asset) error {
	item.UpdatedAt = time.Now().UTC()
	res, err := r.assets.InsertOne(ctx, item)
	if err != nil {
		return err
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		item.ID = id
	}
	return nil
}

func (r *BalanceRepository) UpdateAsset(ctx context.Context, item *model.Asset) error {
	item.UpdatedAt = time.Now().UTC()
	res, err := r.assets.ReplaceOne(ctx, bson.M{"_id": item.ID, "household_id": item.HouseholdID}, item)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BalanceRepository) DeleteAsset(ctx context.Context, householdID, id bson.ObjectID) error {
	res, err := r.assets.DeleteOne(ctx, bson.M{"_id": id, "household_id": householdID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BalanceRepository) ListGoals(ctx context.Context, householdID bson.ObjectID) ([]model.Goal, error) {
	cursor, err := r.goals.Find(ctx, bson.M{"household_id": householdID}, options.Find().SetSort(bson.D{{Key: "is_emergency_fund", Value: -1}, {Key: "updated_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]model.Goal, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *BalanceRepository) GetGoalByID(ctx context.Context, householdID, id bson.ObjectID) (*model.Goal, error) {
	var item model.Goal
	if err := r.goals.FindOne(ctx, bson.M{"_id": id, "household_id": householdID}).Decode(&item); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, httputil.ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *BalanceRepository) CreateGoal(ctx context.Context, item *model.Goal) error {
	item.UpdatedAt = time.Now().UTC()
	res, err := r.goals.InsertOne(ctx, item)
	if err != nil {
		return err
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		item.ID = id
	}
	return nil
}

func (r *BalanceRepository) UpdateGoal(ctx context.Context, item *model.Goal) error {
	item.UpdatedAt = time.Now().UTC()
	res, err := r.goals.ReplaceOne(ctx, bson.M{"_id": item.ID, "household_id": item.HouseholdID}, item)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BalanceRepository) DeleteGoal(ctx context.Context, householdID, id bson.ObjectID) error {
	res, err := r.goals.DeleteOne(ctx, bson.M{"_id": id, "household_id": householdID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BalanceRepository) ListLoans(ctx context.Context, householdID bson.ObjectID) ([]model.Loan, error) {
	cursor, err := r.loans.Find(ctx, bson.M{"household_id": householdID}, options.Find().SetSort(bson.D{{Key: "remaining_balance", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]model.Loan, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *BalanceRepository) GetLoanByID(ctx context.Context, householdID, id bson.ObjectID) (*model.Loan, error) {
	var item model.Loan
	if err := r.loans.FindOne(ctx, bson.M{"_id": id, "household_id": householdID}).Decode(&item); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, httputil.ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *BalanceRepository) CreateLoan(ctx context.Context, item *model.Loan) error {
	item.UpdatedAt = time.Now().UTC()
	res, err := r.loans.InsertOne(ctx, item)
	if err != nil {
		return err
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		item.ID = id
	}
	return nil
}

func (r *BalanceRepository) UpdateLoan(ctx context.Context, item *model.Loan) error {
	item.UpdatedAt = time.Now().UTC()
	res, err := r.loans.ReplaceOne(ctx, bson.M{"_id": item.ID, "household_id": item.HouseholdID}, item)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BalanceRepository) DeleteLoan(ctx context.Context, householdID, id bson.ObjectID) error {
	res, err := r.loans.DeleteOne(ctx, bson.M{"_id": id, "household_id": householdID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BalanceRepository) ListInsurances(ctx context.Context, householdID bson.ObjectID) ([]model.Insurance, error) {
	cursor, err := r.insurances.Find(ctx, bson.M{"household_id": householdID}, options.Find().SetSort(bson.D{{Key: "renewal_date", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	items := make([]model.Insurance, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *BalanceRepository) CreateInsurance(ctx context.Context, item *model.Insurance) error {
	item.UpdatedAt = time.Now().UTC()
	res, err := r.insurances.InsertOne(ctx, item)
	if err != nil {
		return err
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		item.ID = id
	}
	return nil
}

func (r *BalanceRepository) UpdateInsurance(ctx context.Context, item *model.Insurance) error {
	item.UpdatedAt = time.Now().UTC()
	res, err := r.insurances.ReplaceOne(ctx, bson.M{"_id": item.ID, "household_id": item.HouseholdID}, item)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BalanceRepository) DeleteInsurance(ctx context.Context, householdID, id bson.ObjectID) error {
	res, err := r.insurances.DeleteOne(ctx, bson.M{"_id": id, "household_id": householdID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}
