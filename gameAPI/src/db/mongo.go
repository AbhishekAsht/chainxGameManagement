package db

import (
	"context"
	"fmt"
	"gameAPI/config"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client
var DB *mongo.Database

func Connect() (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Configure connection pool with optimized settings for long-running operations
	clientOptions := options.Client().
		ApplyURI(config.AppConfig.DBUri).
		SetMaxPoolSize(1000).                        // Increased from 500
		SetMinPoolSize(200).                         // Increased from 100
		SetMaxConnecting(50).                        // Limit concurrent connections being established
		SetMaxConnIdleTime(60 * time.Second).        // Increased from 30s
		SetRetryWrites(true).                        // Enable retry for write operations
		SetRetryReads(true).                         // Enable retry for read operations
		SetTimeout(60 * time.Second).                // Increased timeout for connection establishment
		SetSocketTimeout(120 * time.Second).         // Socket timeout for operations
		SetConnectTimeout(30 * time.Second).         // Connection timeout
		SetServerSelectionTimeout(30 * time.Second). // Server selection timeout
		SetHeartbeatInterval(10 * time.Second)       // Heartbeat interval

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Ping database to verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	Client = client
	DB = client.Database(config.AppConfig.DBName)
	return Client, nil
}

func CreateIndexes(ctx context.Context) error {
	client, err := Connect()
	if err != nil {
		return err
	}

	database := client.Database(config.AppConfig.DBName)

	// Helper function to create indexes safely
	createIndexesSafely := func(collectionName string, indexes []mongo.IndexModel) error {
		collection := database.Collection(collectionName)

		// Get existing indexes
		cursor, err := collection.Indexes().List(ctx)
		if err != nil {
			return err
		}
		defer cursor.Close(ctx)

		var existingIndexes []bson.M
		if err = cursor.All(ctx, &existingIndexes); err != nil {
			return err
		}

		// Create a map of existing index keys for comparison
		existingIndexKeys := make(map[string]bool)
		for _, idx := range existingIndexes {
			if key, ok := idx["key"].(bson.M); ok {
				// Convert key to string for comparison
				keyStr := fmt.Sprintf("%v", key)
				existingIndexKeys[keyStr] = true
			}
		}

		// Filter out indexes that already exist
		var newIndexes []mongo.IndexModel
		for _, idx := range indexes {
			keyStr := fmt.Sprintf("%v", idx.Keys)
			if !existingIndexKeys[keyStr] {
				newIndexes = append(newIndexes, idx)
			}
		}

		// Create only new indexes
		if len(newIndexes) > 0 {
			_, err := collection.Indexes().CreateMany(ctx, newIndexes)
			if err != nil {
				// If it still fails, try creating them one by one
				for _, idx := range newIndexes {
					if _, err := collection.Indexes().CreateOne(ctx, idx); err != nil {
						// Log the error but continue with other indexes
						fmt.Printf("Warning: Failed to create index %v on collection %s: %v\n", idx.Keys, collectionName, err)
					}
				}
			}
		}

		return nil
	}

	// Game results indexes
	gameIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "created_at", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "created_at", Value: -1}},
		},
	}

	// User stats indexes
	statsIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "user_id", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "total_points", Value: -1}},
		},
	}

	// Create indexes for all collections safely
	if err := createIndexesSafely("game_results", gameIndexes); err != nil {
		return err
	}
	if err := createIndexesSafely("games_stats", statsIndexes); err != nil {
		return err
	}

	return nil
}
