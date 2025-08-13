package repository

import (
	"gameAPI/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ReferralRepository interface {
	Create(ctx context.Context, referral *models.Referral) error
	FindByID(ctx context.Context, id primitive.ObjectID) (*models.Referral, error)
	FindByReferrer(ctx context.Context, referrerID primitive.ObjectID) ([]*models.Referral, error)
	FindByReferee(ctx context.Context, refereeID primitive.ObjectID) (*models.Referral, error)
	UpdateStatus(ctx context.Context, referralID primitive.ObjectID, status models.ReferralStatus) error
	CountByReferrerAndStatus(ctx context.Context, referrerID primitive.ObjectID, status models.ReferralStatus) (int, error)
	FindDirectReferralNodes(ctx context.Context, referrerID primitive.ObjectID) ([]*models.ReferralNode, error)
	FindIndirectReferralNodes(ctx context.Context, referrerID primitive.ObjectID, maxDepth int) ([]*models.ReferralNode, error)
	FindPendingReferralsToComplete(ctx context.Context, minAge time.Duration) ([]*models.Referral, error)
	UpdateReferralToCompleted(ctx context.Context, referralID primitive.ObjectID) error
}

type referralRepository struct {
	collection *mongo.Collection
}

func NewReferralRepository(db *mongo.Database) ReferralRepository {
	return &referralRepository{
		collection: db.Collection("referrals"),
	}
}

func (r *referralRepository) Create(ctx context.Context, referral *models.Referral) error {
	_, err := r.collection.InsertOne(ctx, referral)
	return err
}

func (r *referralRepository) FindByReferee(ctx context.Context, refereeID primitive.ObjectID) (*models.Referral, error) {
	var referral models.Referral
	err := r.collection.FindOne(ctx, bson.M{"refereeId": refereeID}).Decode(&referral)
	return &referral, err
}

func (r *referralRepository) UpdateStatus(ctx context.Context, referralID primitive.ObjectID, status models.ReferralStatus) error {
	update := bson.M{
		"$set": bson.M{"status": status, "updatedAt": time.Now()},
	}
	if status == models.StatusCompleted {
		now := time.Now()
		update["$set"].(bson.M)["completedAt"] = now
	}
	_, err := r.collection.UpdateByID(ctx, referralID, update)
	return err
}

func (r *referralRepository) UpdateReferralToCompleted(ctx context.Context, referralID primitive.ObjectID) error {
	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"status":      models.StatusCompleted,
			"completedAt": now,
			"updatedAt":   now,
		},
	}
	_, err := r.collection.UpdateByID(ctx, referralID, update)
	return err
}

func (r *referralRepository) FindPendingReferralsToComplete(ctx context.Context, minAge time.Duration) ([]*models.Referral, error) {
	// Find pending referrals that are older than minAge (e.g., 7 days)
	cutoffTime := time.Now().Add(-minAge)
	filter := bson.M{
		"status":    models.StatusPending,
		"createdAt": bson.M{"$lt": cutoffTime},
	}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var referrals []*models.Referral
	if err := cursor.All(ctx, &referrals); err != nil {
		return nil, err
	}

	return referrals, nil
}

func (r *referralRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Referral, error) {
	var referral models.Referral
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&referral)
	return &referral, err
}

func (r *referralRepository) CountByReferrerAndStatus(ctx context.Context, referrerID primitive.ObjectID, status models.ReferralStatus) (int, error) {
	var filter bson.M
	if status == "" {
		// Count all referrals for this referrer
		filter = bson.M{"referrerId": referrerID}
	} else {
		// Count referrals with specific status
		filter = bson.M{"referrerId": referrerID, "status": status}
	}
	count, err := r.collection.CountDocuments(ctx, filter)
	return int(count), err
}

func (r *referralRepository) FindByReferrer(ctx context.Context, referrerID primitive.ObjectID) ([]*models.Referral, error) {
	filter := bson.M{"referrerId": referrerID}
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var referrals []*models.Referral
	if err := cursor.All(ctx, &referrals); err != nil {
		return nil, err
	}

	return referrals, nil
}

func (r *referralRepository) FindDirectReferralNodes(ctx context.Context, referrerID primitive.ObjectID) ([]*models.ReferralNode, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"referrerId": referrerID}},
		{"$lookup": bson.M{
			"from":         "users",
			"localField":   "refereeId",
			"foreignField": "_id",
			"as":           "referee",
		}},
		{"$unwind": "$referee"},
		{"$project": bson.M{
			"userId":     "$referee._id",
			"name":       "$referee.name",
			"email":      "$referee.email",
			"level":      1,
			"referredAt": "$createdAt",
			"status":     "$status",
		}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var nodes []*models.ReferralNode
	if err := cursor.All(ctx, &nodes); err != nil {
		return nil, err
	}

	return nodes, nil
}

func (r *referralRepository) FindIndirectReferralNodes(ctx context.Context, referrerID primitive.ObjectID, maxDepth int) ([]*models.ReferralNode, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"referrerId": referrerID}},
		{"$graphLookup": bson.M{
			"from":             "referrals",
			"startWith":        "$refereeId",
			"connectFromField": "refereeId",
			"connectToField":   "referrerId",
			"as":               "network",
			"maxDepth":         maxDepth - 1,
			"depthField":       "level",
		}},
		{"$unwind": "$network"},
		{"$lookup": bson.M{
			"from":         "users",
			"localField":   "network.refereeId",
			"foreignField": "_id",
			"as":           "referee",
		}},
		{"$unwind": "$referee"},
		{"$project": bson.M{
			"userId":     "$referee._id",
			"name":       "$referee.name",
			"email":      "$referee.email",
			"level":      bson.M{"$add": []interface{}{"$network.level", 1}},
			"referredAt": "$network.createdAt",
			"status":     "$network.status",
		}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var nodes []*models.ReferralNode
	if err := cursor.All(ctx, &nodes); err != nil {
		return nil, err
	}

	return nodes, nil
}
