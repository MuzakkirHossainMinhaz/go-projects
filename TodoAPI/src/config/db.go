package config

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var db *mongo.Database
var client *mongo.Client

func ConnectDB(settings Settings) error {
	clientOptions := options.Client().ApplyURI(settings.MongoURI)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// connect to the MongoDB server
	var err error
	client, err = mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		_ = client.Disconnect(context.Background())
		return fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	db = client.Database(settings.DBName)

	_, err = db.Collection("users").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "username", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	})
	if err != nil {
		_ = client.Disconnect(context.Background())
		return fmt.Errorf("failed to create MongoDB indexes: %w", err)
	}

	_, err = db.Collection("todos").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "userId", Value: 1},
			{Key: "_id", Value: 1},
		},
	})
	if err != nil {
		_ = client.Disconnect(context.Background())
		return fmt.Errorf("failed to create MongoDB todo index: %w", err)
	}

	fmt.Println("Connected to MongoDB")
	return nil
}

func GetCollection(collectionName string) *mongo.Collection {
	if db == nil {
		return nil
	}

	return db.Collection(collectionName)
}

func DisconnectDB(ctx context.Context) error {
	if client == nil {
		return nil
	}
	err := client.Disconnect(ctx)
	client = nil
	db = nil
	return err
}
