package repository

import (
	"gameAPI/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type GameRepository interface {
	RecordGameResult(ctx context.Context, gameResult *models.GameResult) error
	UpdateGameStats(ctx context.Context, userID primitive.ObjectID, game string, update bson.M) error
	GetGameStats(ctx context.Context, userID primitive.ObjectID, game string) (*models.GameStats, error)
	GetGameStatsByID(ctx context.Context, id primitive.ObjectID) (*models.GameStats, error)
	UpdateUserCoins(ctx context.Context, userID primitive.ObjectID, points int) error
	ClearStuckGames(ctx context.Context, userID primitive.ObjectID) error
}

type gameRepository struct {
	db *mongo.Database
}

func NewGameRepository(db *mongo.Database) GameRepository {
	return &gameRepository{db: db}
}

func (r *gameRepository) RecordGameResult(ctx context.Context, gameResult *models.GameResult) error {
	_, err := r.db.Collection("game_results").InsertOne(ctx, gameResult)
	return err
}

func (r *gameRepository) UpdateGameStats(ctx context.Context, userID primitive.ObjectID, game string, update bson.M) error {
	filter := bson.M{"user_id": userID, "game": game}

	// Ensure $setOnInsert has identifying fields
	newUpdate := bson.M{}
	for k, v := range update {
		newUpdate[k] = v
	}
	setOnInsert := bson.M{"user_id": userID, "game": game}
	if existing, ok := newUpdate["$setOnInsert"].(bson.M); ok {
		for k, v := range setOnInsert {
			existing[k] = v
		}
		newUpdate["$setOnInsert"] = existing
	} else {
		newUpdate["$setOnInsert"] = setOnInsert
	}

	_, err := r.db.Collection("games_stats").UpdateOne(
		ctx,
		filter,
		newUpdate,
		options.Update().SetUpsert(true),
	)
	return err
}

func (r *gameRepository) GetGameStats(ctx context.Context, userID primitive.ObjectID, game string) (*models.GameStats, error) {
	var stats models.GameStats
	err := r.db.Collection("games_stats").FindOne(ctx, bson.M{"user_id": userID, "game": game}).Decode(&stats)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *gameRepository) GetGameStatsByID(ctx context.Context, id primitive.ObjectID) (*models.GameStats, error) {
	var stats models.GameStats
	err := r.db.Collection("games_stats").FindOne(ctx, bson.M{"_id": id}).Decode(&stats)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *gameRepository) UpdateUserCoins(ctx context.Context, userID primitive.ObjectID, points int) error {
	_, err := r.db.Collection("users").UpdateOne(
		ctx,
		bson.M{"_id": userID},
		bson.M{"$inc": bson.M{"coins": points}},
	)
	return err
}

func (r *gameRepository) ClearStuckGames(ctx context.Context, userID primitive.ObjectID) error {
	// Start a session for transaction
	session, err := r.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sc mongo.SessionContext) (interface{}, error) {
		// Find any incomplete games older than 30 minutes
		thirtyMinutesAgo := time.Now().Add(-30 * time.Minute)

		// Update incomplete games to "loss" status
		updateResult, err := r.db.Collection("game_results").UpdateMany(
			sc,
			bson.M{
				"user_id":    userID,
				"result":     "",
				"created_at": bson.M{"$lt": thirtyMinutesAgo},
			},
			bson.M{
				"$set": bson.M{
					"result": "loss",
					"points": 0,
				},
			},
		)
		if err != nil {
			return nil, err
		}

		// If no games were updated, return early
		if updateResult.ModifiedCount == 0 {
			return nil, nil
		}

		// Update game stats to reflect the cleared games
		_, err = r.db.Collection("games_stats").UpdateOne(
			sc,
			bson.M{"user_id": userID},
			bson.M{
				"$inc": bson.M{
					"total_games": updateResult.ModifiedCount,
				},
			},
			options.Update().SetUpsert(true),
		)

		return nil, err
	})

	return err
}
