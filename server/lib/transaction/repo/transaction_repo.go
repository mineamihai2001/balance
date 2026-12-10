package repo

import (
	"context"
	"errors"
	"time"

	"github.com/mineamihai2001/balance/lib/httputil"
	mongolib "github.com/mineamihai2001/balance/lib/mongo"
	"github.com/mineamihai2001/balance/lib/transaction/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const transactionCollection = "transactions"

type TransactionRepository struct {
	collection *mongo.Collection
}

func NewTransactionRepository(client *mongo.Client) *TransactionRepository {
	return &TransactionRepository{
		collection: mongolib.Database(client).Collection(transactionCollection),
	}
}

func (r *TransactionRepository) Create(ctx context.Context, tx *model.Transaction) error {
	tx.CreatedAt = time.Now().UTC()
	if tx.Date.IsZero() {
		tx.Date = tx.CreatedAt
	}
	res, err := r.collection.InsertOne(ctx, tx)
	if err != nil {
		return err
	}
	if id, ok := res.InsertedID.(bson.ObjectID); ok {
		tx.ID = id
	}
	return nil
}

func (r *TransactionRepository) List(ctx context.Context, householdID bson.ObjectID, month string) ([]model.Transaction, error) {
	filter := bson.M{"household_id": householdID}
	if month != "" {
		filter["month"] = month
	}
	opts := options.Find().SetSort(bson.D{{Key: "date", Value: -1}, {Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	items := make([]model.Transaction, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *TransactionRepository) GetByID(ctx context.Context, householdID, id bson.ObjectID) (*model.Transaction, error) {
	var tx model.Transaction
	if err := r.collection.FindOne(ctx, bson.M{"_id": id, "household_id": householdID}).Decode(&tx); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, httputil.ErrNotFound
		}
		return nil, err
	}
	return &tx, nil
}

func (r *TransactionRepository) Delete(ctx context.Context, householdID, id bson.ObjectID) error {
	res, err := r.collection.DeleteOne(ctx, bson.M{"_id": id, "household_id": householdID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return httputil.ErrNotFound
	}
	return nil
}
