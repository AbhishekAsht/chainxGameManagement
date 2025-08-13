package services

import (
	"gameAPI/models"
	"gameAPI/repository"
	"context"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Cache structure for home overview data
type HomeOverviewCache struct {
	Stats       *models.ActiveUserStats `json:"stats"`
	Leaderboard []models.UserSummary    `json:"leaderboard"`
	CachedAt    time.Time               `json:"cached_at"`
	ExpiresAt   time.Time               `json:"expires_at"`
}

type HomeService interface {
	GetActiveUserStats() (*models.ActiveUserStats, error)
	GetUserPoints(userID string) (*models.UserPointsResponse, error)
	GetUserPointsOptimized(userID string, leaderboardService LeaderboardService) (*models.UserPointsResponse, error)
	GetCachedHomeOverview(leaderboardService LeaderboardService) (*HomeOverviewCache, error)
	InvalidateHomeOverviewCache()
}

type homeService struct {
	repo repository.HomeRepository
	// Simple in-memory cache
	cache    *HomeOverviewCache
	cacheMux sync.RWMutex
}

func NewHomeService(repo repository.HomeRepository) HomeService {
	return &homeService{
		repo: repo,
	}
}

func (s *homeService) GetActiveUserStats() (*models.ActiveUserStats, error) {
	return s.repo.GetLatestActiveUserStats(context.Background())
}

func (s *homeService) GetUserPoints(userID string) (*models.UserPointsResponse, error) {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, err
	}

	points, err := s.repo.GetUserTotalPoints(context.Background(), objID)
	if err != nil {
		return nil, err
	}

	rank, err := s.repo.GetUserRank(context.Background(), objID)
	if err != nil {
		return nil, err
	}

	return &models.UserPointsResponse{
		TotalPoints: points,
		Rank:        rank,
	}, nil
}

// GetUserPointsOptimized - OPTIMIZED: Use provided leaderboard service for efficient rank calculation
func (s *homeService) GetUserPointsOptimized(userID string, leaderboardService LeaderboardService) (*models.UserPointsResponse, error) {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, err
	}

	points, err := s.repo.GetUserTotalPoints(context.Background(), objID)
	if err != nil {
		return nil, err
	}

	// Use optimized rank calculation that reuses the coins value
	rank, err := leaderboardService.GetUserRankOptimized(userID, points)
	if err != nil {
		return nil, err
	}

	return &models.UserPointsResponse{
		TotalPoints: points,
		Rank:        rank,
	}, nil
}

// GetCachedHomeOverview - OPTIMIZED: Cache home overview data for 30 seconds
func (s *homeService) GetCachedHomeOverview(leaderboardService LeaderboardService) (*HomeOverviewCache, error) {
	s.cacheMux.RLock()
	// Check if cache is valid
	if s.cache != nil && time.Now().Before(s.cache.ExpiresAt) {
		s.cacheMux.RUnlock()
		return s.cache, nil
	}
	s.cacheMux.RUnlock()

	// Cache expired or doesn't exist, fetch fresh data
	s.cacheMux.Lock()
	defer s.cacheMux.Unlock()

	// Double-check pattern: another goroutine might have updated the cache
	if s.cache != nil && time.Now().Before(s.cache.ExpiresAt) {
		return s.cache, nil
	}

	// Fetch fresh data
	stats, err := s.GetActiveUserStats()
	if err != nil {
		return nil, err
	}

	leaderboard, err := leaderboardService.GetTopUsersWithFullData(50)
	if err != nil {
		return nil, err
	}

	// Create new cache entry
	now := time.Now()
	s.cache = &HomeOverviewCache{
		Stats:       stats,
		Leaderboard: leaderboard,
		CachedAt:    now,
		ExpiresAt:   now.Add(30 * time.Second), // Cache for 30 seconds
	}

	return s.cache, nil
}

// InvalidateHomeOverviewCache - Force cache invalidation
func (s *homeService) InvalidateHomeOverviewCache() {
	s.cacheMux.Lock()
	defer s.cacheMux.Unlock()
	s.cache = nil
}
