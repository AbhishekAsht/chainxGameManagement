package services

import (
	"context"
	"gameAPI/repository"

	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

// ServiceContainer holds all service instances
type ServiceContainer struct {
	// Repositories
	UserRepo        repository.UserRepository
	ReferralRepo    repository.ReferralRepository
	LeaderboardRepo repository.LeaderboardRepository
	StatsRepo       repository.StatsRepository
	HomeRepo        repository.HomeRepository
	GameRepo        repository.GameRepository

	// Services
	StatsService        StatsService
	ReferralService     ReferralService
	HomeService         HomeService
	LeaderboardService  LeaderboardService
	WebSocketService    WebSocketService
	GameService         GameService
	BackgroundWorker    *BackgroundWorker
	ChangeStreamService ChangeStreamService
}

// NewServiceContainer creates and initializes all services
func NewServiceContainer(database *mongo.Database) *ServiceContainer {
	// Initialize repositories
	userRepo := repository.NewUserRepository(database)
	referralRepo := repository.NewReferralRepository(database)
	leaderboardRepo := repository.NewLeaderboardRepository(database)
	statsRepo := repository.NewStatsRepository(database)
	homeRepo := repository.NewHomeRepository(database)
	gameRepo := repository.NewGameRepository(database)

	// Initialize background worker first
	backgroundWorker := NewBackgroundWorker(database, referralRepo, statsRepo)

	// Initialize core services
	statsService := NewStatsService(statsRepo, referralRepo, userRepo)
	referralService := NewReferralService(statsService)
	homeService := NewHomeService(homeRepo)
	leaderboardService := NewLeaderboardService(leaderboardRepo)
	wsService := NewWebSocketService(homeService)

	// Initialize other services
	gameService := NewGameService(gameRepo, database.Client())
	// Initialize change stream service
	logger := zap.NewExample()
	changeStreamService := NewChangeStreamService(
		wsService,
		homeService,
		referralService,
		leaderboardService,
		userRepo,
		referralRepo,
		leaderboardRepo,
		gameRepo,
		logger,
	)

	// Start change stream service
	go func() {
		if err := changeStreamService.Start(context.Background()); err != nil {
			logger.Error("Failed to start change stream service", zap.Error(err))
		}
	}()

	return &ServiceContainer{
		// Repositories
		UserRepo:        userRepo,
		ReferralRepo:    referralRepo,
		LeaderboardRepo: leaderboardRepo,
		StatsRepo:       statsRepo,
		HomeRepo:        homeRepo,
		GameRepo:        gameRepo,

		// Services
		StatsService:        statsService,
		ReferralService:     referralService,
		HomeService:         homeService,
		LeaderboardService:  leaderboardService,
		WebSocketService:    wsService,
		GameService:         gameService,
		BackgroundWorker:    backgroundWorker,
		ChangeStreamService: changeStreamService,
	}
}
