package repository

import (
	"gameAPI/models"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type LeaderboardRepository interface {
	GetTopUsersByCoins(ctx context.Context, limit int) ([]models.UserSummary, error)
	GetTopUsersWithFullData(ctx context.Context, limit int) ([]models.UserSummary, error)
	GetUserByID(ctx context.Context, userID primitive.ObjectID) (*models.UserRankInfo, error)
	GetUserRank(ctx context.Context, userID primitive.ObjectID) (int, error)
	GetUserRankOptimized(ctx context.Context, userID primitive.ObjectID, userCoins int) (int, error)
}

type leaderboardRepository struct {
	db *mongo.Database
}

func NewLeaderboardRepository(db *mongo.Database) LeaderboardRepository {
	return &leaderboardRepository{db: db}
}

func (r *leaderboardRepository) GetTopUsersByCoins(ctx context.Context, limit int) ([]models.UserSummary, error) {
	// Find users sorted by coins in descending order
	opts := options.Find().
		SetSort(bson.D{{Key: "coins", Value: -1}}).
		SetLimit(int64(limit))

	cursor, err := r.db.Collection("users").Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []models.UserSummary
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

// GetTopUsersWithFullData - OPTIMIZED: Fetch all needed data in single query
func (r *leaderboardRepository) GetTopUsersWithFullData(ctx context.Context, limit int) ([]models.UserSummary, error) {
	// Use projection to fetch only required fields for better performance
	opts := options.Find().
		SetSort(bson.D{{Key: "coins", Value: -1}}).
		SetLimit(int64(limit)).
		SetProjection(bson.M{
			"_id":       1,
			"firstname": 1,
			"lastname":  1,
			"avatar":    1,
			"coins":     1,
		})

	cursor, err := r.db.Collection("users").Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []models.UserSummary
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	// Add ranks in a single loop
	for i := range users {
		users[i].Rank = i + 1
		// Build full name from first and last name
		if users[i].FirstName != "" || users[i].LastName != "" {
			users[i].FullName = users[i].FirstName + " " + users[i].LastName
		}
	}

	return users, nil
}

func (r *leaderboardRepository) GetUserByID(ctx context.Context, userID primitive.ObjectID) (*models.UserRankInfo, error) {
	var user models.UserRankInfo
	err := r.db.Collection("users").FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *leaderboardRepository) GetUserRank(ctx context.Context, userID primitive.ObjectID) (int, error) {
	// Get user's coins first
	var user struct {
		Coins int `bson:"coins"`
	}
	err := r.db.Collection("users").FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
	if err != nil {
		return 0, err
	}

	// Count users with higher coins
	count, err := r.db.Collection("users").CountDocuments(
		ctx,
		bson.M{"coins": bson.M{"$gt": user.Coins}},
	)
	if err != nil {
		return 0, err
	}

	return int(count) + 1, nil
}

// GetUserRankOptimized - OPTIMIZED: Use provided coins value to avoid extra query
func (r *leaderboardRepository) GetUserRankOptimized(ctx context.Context, userID primitive.ObjectID, userCoins int) (int, error) {
	// Count users with higher coins - uses the coins index
	count, err := r.db.Collection("users").CountDocuments(
		ctx,
		bson.M{"coins": bson.M{"$gt": userCoins}},
	)
	if err != nil {
		return 0, err
	}

	return int(count) + 1, nil
}
