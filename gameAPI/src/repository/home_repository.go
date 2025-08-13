package repository

import (
	"gameAPI/models"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type HomeRepository interface {
	GetLatestActiveUserStats(ctx context.Context) (*models.ActiveUserStats, error)
	GetUserTotalPoints(ctx context.Context, userID primitive.ObjectID) (int, error)
	GetUserRank(ctx context.Context, userID primitive.ObjectID) (int, error)
}

type homeRepository struct {
	db *mongo.Database
}

func NewHomeRepository(db *mongo.Database) HomeRepository {
	return &homeRepository{db: db}
}

func (r *homeRepository) GetLatestActiveUserStats(ctx context.Context) (*models.ActiveUserStats, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "date", Value: -1}})
	var stat models.ActiveUserStats
	err := r.db.Collection("active_user_stats").FindOne(ctx, bson.M{}, opts).Decode(&stat)
	if err != nil {
		return nil, err
	}
	return &stat, nil
}

func (r *homeRepository) GetUserTotalPoints(ctx context.Context, userID primitive.ObjectID) (int, error) {
	var result struct {
		Coins int `bson:"coins"`
	}
	err := r.db.Collection("users").FindOne(
		ctx,
		bson.M{"_id": userID},
		options.FindOne().SetProjection(bson.M{"coins": 1}),
	).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// User hasn't played any games yet, return 0 points
			return 0, nil
		}
		return 0, err
	}
	return result.Coins, nil
}

func (r *homeRepository) GetUserRank(ctx context.Context, userID primitive.ObjectID) (int, error) {
	// First get user's total points
	points, err := r.GetUserTotalPoints(ctx, userID)
	if err != nil {
		return 0, err
	}

	// Count users with higher points
	count, err := r.db.Collection("users").CountDocuments(
		ctx,
		bson.M{"coins": bson.M{"$gt": points}},
	)
	if err != nil {
		return 0, err
	}

	return int(count) + 1, nil
}
