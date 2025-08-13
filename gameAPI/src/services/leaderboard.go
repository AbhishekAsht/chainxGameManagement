package services

import (
	"gameAPI/models"
	"gameAPI/repository"
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LeaderboardService interface {
	GetTopUsersByCoins(limit int) ([]models.UserSummary, error)
	GetTopUsersWithFullData(limit int) ([]models.UserSummary, error)
	GetUserRankAndInfo(userID string) (*models.UserRankInfo, error)
	GetUserRankOptimized(userID string, userCoins int) (int, error)
}

type leaderboardService struct {
	repo repository.LeaderboardRepository
}

func NewLeaderboardService(repo repository.LeaderboardRepository) LeaderboardService {
	return &leaderboardService{repo: repo}
}

func (s *leaderboardService) GetTopUsersByCoins(limit int) ([]models.UserSummary, error) {
	users, err := s.repo.GetTopUsersByCoins(context.Background(), limit)
	if err != nil {
		return nil, err
	}

	// Add ranks and ensure username and avatar are included
	for i := range users {
		users[i].Rank = i + 1
	}

	return users, nil
}

// GetTopUsersWithFullData - OPTIMIZED: Single query to fetch all needed data
func (s *leaderboardService) GetTopUsersWithFullData(limit int) ([]models.UserSummary, error) {
	users, err := s.repo.GetTopUsersWithFullData(context.Background(), limit)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (s *leaderboardService) GetUserRankAndInfo(userID string) (*models.UserRankInfo, error) {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, err
	}

	// Get user info
	user, err := s.repo.GetUserByID(context.Background(), objID)
	if err != nil {
		return nil, err
	}

	// Get user rank
	rank, err := s.repo.GetUserRank(context.Background(), objID)
	if err != nil {
		return nil, err
	}

	user.Rank = rank
	return user, nil
}

// GetUserRankOptimized - OPTIMIZED: Use provided coins to avoid extra query
func (s *leaderboardService) GetUserRankOptimized(userID string, userCoins int) (int, error) {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return 0, err
	}

	return s.repo.GetUserRankOptimized(context.Background(), objID, userCoins)
}
