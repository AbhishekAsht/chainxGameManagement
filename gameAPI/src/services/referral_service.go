package services

import (
	"context"
	"errors"
	"gameAPI/db"
	"gameAPI/models"
	"gameAPI/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ReferralService interface {
	GetReferralStats(ctx context.Context, userID primitive.ObjectID) (*models.ReferralResponse, error)
	GetReferralTree(ctx context.Context, userID primitive.ObjectID, depth int) (*models.ReferralTree, error)
}

type referralService struct {
	statsService StatsService
}

func NewReferralService(statsService StatsService) ReferralService {
	return &referralService{statsService: statsService}
}

func (s *referralService) GetReferralStats(ctx context.Context, userID primitive.ObjectID) (*models.ReferralResponse, error) {
	stats, err := s.statsService.GetReferralStats(ctx, userID)
	if err != nil {
		return nil, err
	}

	referralInfo, err := s.GetUserReferralCode(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &models.ReferralResponse{
		DirectCount:   stats.DirectCount,
		IndirectCount: stats.IndirectCount,
		ReferralCode:  referralInfo.ReferralCode,
	}, nil
}

func (s *referralService) GetReferralTree(ctx context.Context, userID primitive.ObjectID, depth int) (*models.ReferralTree, error) {
	return s.statsService.GetReferralTree(ctx, userID, depth)
}

func (s *referralService) GetUserReferralCode(ctx context.Context, userID primitive.ObjectID) (*models.ReferralResponse, error) {
	// Find user's referral code
	var referralInfo models.ReferralResponse
	err := db.DB.Collection("users").FindOne(ctx, bson.M{
		"_id": userID,
	}).Decode(&referralInfo)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	// If no referral code exists, generate a new one
	if referralInfo.ReferralCode == "" {
		referralInfo.ReferralCode = utils.GenerateReferralCode()

		// Update user with new referral code
		_, err = db.DB.Collection("users").UpdateOne(
			ctx,
			bson.M{"_id": userID},
			bson.M{
				"$set": bson.M{
					"referral_code": referralInfo.ReferralCode,
				},
			},
		)
		if err != nil {
			return nil, err
		}
	}

	return &referralInfo, nil
}
