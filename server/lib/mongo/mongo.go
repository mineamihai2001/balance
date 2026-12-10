package mongo

import (
	"context"
	"time"

	"github.com/mineamihai2001/balance/lib/env"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

const defaultConnectTimeout = 10 * time.Second

// Connect creates a MongoDB client using environment configuration and verifies connectivity.
func Connect(ctx context.Context) (*mongo.Client, error) {
	cfg := env.Config

	clientOptions := options.Client().ApplyURI(cfg.MongoURI)
	if cfg.MongoUser != "" && cfg.MongoPassword != "" {
		clientOptions.SetAuth(options.Credential{
			Username: cfg.MongoUser,
			Password: cfg.MongoPassword,
		})
	}

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, defaultConnectTimeout)
	defer cancel()

	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}

	return client, nil
}

// Database returns the configured Mongo database handle.
func Database(client *mongo.Client) *mongo.Database {
	return client.Database(env.Config.MongoDatabase)
}

// EnsureIndexes creates required unique and query indexes across collections.
func EnsureIndexes(ctx context.Context, client *mongo.Client) error {
	db := Database(client)

	_, err := db.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}

	_, err = db.Collection("households").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "invite_code", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}

	_, err = db.Collection("incomes").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "household_id", Value: 1}, {Key: "month", Value: 1}},
	})
	if err != nil {
		return err
	}

	_, err = db.Collection("planned_expenses").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "household_id", Value: 1}, {Key: "month", Value: 1}},
	})
	if err != nil {
		return err
	}

	_, err = db.Collection("transactions").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "household_id", Value: 1}, {Key: "month", Value: 1}, {Key: "date", Value: -1}},
	})
	return err
}
