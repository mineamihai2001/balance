package repo

import (
	"context"
	"errors"
	"time"

	"github.com/mineamihai2001/balance/lib/budget/model"
	"github.com/mineamihai2001/balance/lib/httputil"
	mongolib "github.com/mineamihai2001/balance/lib/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	incomeCollection  = "incomes"
	expenseCollection = "planned_expenses"
)

type BudgetRepository struct {
	incomes  *mongo.Collection
	expenses *mongo.Collection
}

func NewBudgetRepository(client *mongo.Client) *BudgetRepository {
	db := mongolib.Database(client)
	return &BudgetRepository{
		incomes:  db.Collection(incomeCollection),
		expenses: db.Collection(expenseCollection),
	}
}

func (r *BudgetRepository) ListIncomesByMonth(ctx context.Context, householdID bson.ObjectID, month string) ([]model.IncomeEntry, error) {
	filter := bson.M{"household_id": householdID}
	if month != "" {
		filter["month"] = month
	}
	opts := options.Find().SetSort(bson.D{{Key: "month", Value: -1}, {Key: "created_at", Value: 1}})
	cursor, err := r.incomes.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	items := make([]model.IncomeEntry, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *BudgetRepository) CreateIncome(ctx context.Context, item *model.IncomeEntry) error {
	now := time.Now().UTC()
	item.CreatedAt = now
	item.UpdatedAt = now
	res, err := r.incomes.InsertOne(ctx, item)
	if err != nil {
		return err
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		item.ID = id
	}
	return nil
}

func (r *BudgetRepository) GetIncomeByID(ctx context.Context, householdID, id bson.ObjectID) (*model.IncomeEntry, error) {
	var item model.IncomeEntry
	if err := r.incomes.FindOne(ctx, bson.M{"_id": id, "household_id": householdID}).Decode(&item); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, httputil.ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *BudgetRepository) UpdateIncome(ctx context.Context, item *model.IncomeEntry) error {
	item.UpdatedAt = time.Now().UTC()
	res, err := r.incomes.ReplaceOne(ctx, bson.M{"_id": item.ID, "household_id": item.HouseholdID}, item)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BudgetRepository) DeleteIncome(ctx context.Context, householdID, id bson.ObjectID) error {
	res, err := r.incomes.DeleteOne(ctx, bson.M{"_id": id, "household_id": householdID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BudgetRepository) ListExpensesByMonth(ctx context.Context, householdID bson.ObjectID, month string) ([]model.PlannedExpense, error) {
	filter := bson.M{"household_id": householdID}
	if month != "" {
		filter["month"] = month
	}
	opts := options.Find().SetSort(bson.D{{Key: "month", Value: -1}, {Key: "created_at", Value: 1}})
	cursor, err := r.expenses.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	items := make([]model.PlannedExpense, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *BudgetRepository) CreateExpense(ctx context.Context, item *model.PlannedExpense) error {
	now := time.Now().UTC()
	item.CreatedAt = now
	item.UpdatedAt = now
	res, err := r.expenses.InsertOne(ctx, item)
	if err != nil {
		return err
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		item.ID = id
	}
	return nil
}

func (r *BudgetRepository) GetExpenseByID(ctx context.Context, householdID, id bson.ObjectID) (*model.PlannedExpense, error) {
	var item model.PlannedExpense
	if err := r.expenses.FindOne(ctx, bson.M{"_id": id, "household_id": householdID}).Decode(&item); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, httputil.ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *BudgetRepository) UpdateExpense(ctx context.Context, item *model.PlannedExpense) error {
	item.UpdatedAt = time.Now().UTC()
	res, err := r.expenses.ReplaceOne(ctx, bson.M{"_id": item.ID, "household_id": item.HouseholdID}, item)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BudgetRepository) DeleteExpense(ctx context.Context, householdID, id bson.ObjectID) error {
	res, err := r.expenses.DeleteOne(ctx, bson.M{"_id": id, "household_id": householdID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}

func (r *BudgetRepository) ListDistinctMonths(ctx context.Context, householdID bson.ObjectID) ([]string, error) {
	monthsSet := map[string]struct{}{}
	for _, col := range []*mongo.Collection{r.incomes, r.expenses} {
		cursor, err := col.Find(ctx, bson.M{"household_id": householdID}, options.Find().SetProjection(bson.M{"month": 1}))
		if err != nil {
			return nil, err
		}
		var rows []struct {
			Month string `bson:"month"`
		}
		if err := cursor.All(ctx, &rows); err != nil {
			cursor.Close(ctx)
			return nil, err
		}
		cursor.Close(ctx)
		for _, row := range rows {
			if row.Month != "" {
				monthsSet[row.Month] = struct{}{}
			}
		}
	}

	months := make([]string, 0, len(monthsSet))
	for m := range monthsSet {
		months = append(months, m)
	}
	return months, nil
}
