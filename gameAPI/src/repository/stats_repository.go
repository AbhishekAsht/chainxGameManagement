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

type StatsRepository interface {
	Get(ctx context.Context, userID primitive.ObjectID) (*models.ReferralStats, error)
	Upsert(ctx context.Context, stats *models.ReferralStats) error
	IncrementDirect(ctx context.Context, userID primitive.ObjectID) error
	IncrementIndirect(ctx context.Context, userIDs []primitive.ObjectID) error
	IncrementCompleted(ctx context.Context, userID primitive.ObjectID) error
	IncrementIndirectCompleted(ctx context.Context, userIDs []primitive.ObjectID) error
	Delete(ctx context.Context, userID primitive.ObjectID) error
}

type statsRepository struct {
	collection *mongo.Collection
}

func NewStatsRepository(db *mongo.Database) StatsRepository {
	return &statsRepository{
		collection: db.Collection("referral_stats"),
	}
}

func (r *statsRepository) Get(ctx context.Context, userID primitive.ObjectID) (*models.ReferralStats, error) {
	var stats models.ReferralStats
	err := r.collection.FindOne(ctx, bson.M{"userId": userID}).Decode(&stats)
	if err == mongo.ErrNoDocuments {
		return &models.ReferralStats{
			UserID:         userID,
			DirectCount:    0,
			IndirectCount:  0,
			PendingCount:   0,
			CompletedCount: 0,
			LastUpdated:    time.Now(),
		}, nil
	}
	return &stats, err
}

func (r *statsRepository) Upsert(ctx context.Context, stats *models.ReferralStats) error {
	opts := options.Update().SetUpsert(true)
	_, err := r.collection.UpdateOne(
		ctx,
		bson.M{"userId": stats.UserID},
		bson.M{
			"$set": bson.M{
				"directCount":    stats.DirectCount,
				"indirectCount":  stats.IndirectCount,
				"pendingCount":   stats.PendingCount,
				"completedCount": stats.CompletedCount,
				"lastUpdated":    time.Now(),
			},
		},
		opts,
	)
	return err
}

func (r *statsRepository) IncrementDirect(ctx context.Context, userID primitive.ObjectID) error {
	// Use findOneAndUpdate with upsert to ensure atomic operation
	var result models.ReferralStats
	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"userId": userID},
		bson.M{
			"$inc": bson.M{"directCount": 1},
			"$setOnInsert": bson.M{
				"indirectCount":  0,
				"pendingCount":   0,
				"completedCount": 0,
			},
			"$set": bson.M{"lastUpdated": time.Now()},
		},
		options.FindOneAndUpdate().
			SetUpsert(true).
			SetReturnDocument(options.After),
	).Decode(&result)

	if err != nil && err != mongo.ErrNoDocuments {
		return err
	}

	return nil
}

func (r *statsRepository) IncrementIndirect(ctx context.Context, userIDs []primitive.ObjectID) error {
	if len(userIDs) == 0 {
		return nil
	}

	// Use bulk write with upsert for better performance and atomicity
	operations := make([]mongo.WriteModel, len(userIDs))
	for i, userID := range userIDs {
		operations[i] = mongo.NewUpdateOneModel().
			SetFilter(bson.M{"userId": userID}).
			SetUpdate(bson.M{
				"$inc": bson.M{"indirectCount": 1},
				"$setOnInsert": bson.M{
					"directCount":    0,
					"pendingCount":   0,
					"completedCount": 0,
				},
				"$set": bson.M{"lastUpdated": time.Now()},
			}).
			SetUpsert(true)
	}

	_, err := r.collection.BulkWrite(ctx, operations)
	return err
}

func (r *statsRepository) IncrementCompleted(ctx context.Context, userID primitive.ObjectID) error {
	// Use findOneAndUpdate with upsert to ensure atomic operation
	var result models.ReferralStats
	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"userId": userID},
		bson.M{
			"$inc": bson.M{"completedCount": 1},
			"$setOnInsert": bson.M{
				"directCount":   0,
				"indirectCount": 0,
				"pendingCount":  0,
			},
			"$set": bson.M{"lastUpdated": time.Now()},
		},
		options.FindOneAndUpdate().
			SetUpsert(true).
			SetReturnDocument(options.After),
	).Decode(&result)

	if err != nil && err != mongo.ErrNoDocuments {
		return err
	}

	return nil
}

func (r *statsRepository) IncrementIndirectCompleted(ctx context.Context, userIDs []primitive.ObjectID) error {
	if len(userIDs) == 0 {
		return nil
	}

	// Use bulk write with upsert for better performance and atomicity
	operations := make([]mongo.WriteModel, len(userIDs))
	for i, userID := range userIDs {
		operations[i] = mongo.NewUpdateOneModel().
			SetFilter(bson.M{"userId": userID}).
			SetUpdate(bson.M{
				"$inc": bson.M{"indirectCount": 1, "completedCount": 1},
				"$setOnInsert": bson.M{
					"directCount":  0,
					"pendingCount": 0,
				},
				"$set": bson.M{"lastUpdated": time.Now()},
			}).
			SetUpsert(true)
	}

	_, err := r.collection.BulkWrite(ctx, operations)
	return err
}

func (r *statsRepository) Delete(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"userId": userID})
	return err
}
