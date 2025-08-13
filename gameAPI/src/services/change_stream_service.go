package services

import (
	"context"
	"errors"
	"fmt"
	"gameAPI/db"
	"gameAPI/models"
	"gameAPI/repository"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

type ChangeStreamService interface {
	Start(ctx context.Context) error
	Stop() error
	BroadcastOverviewUpdateToAll(ctx context.Context) error
	BroadcastOverviewUpdateToUser(ctx context.Context, userID string) error
	broadcastReferralUpdate(ctx context.Context, userID string) error
}

type changeStreamService struct {
	wsService          WebSocketService
	homeService        HomeService
	referralService    ReferralService
	leaderboardService LeaderboardService
	userRepo           repository.UserRepository
	referralRepo       repository.ReferralRepository
	leaderboardRepo    repository.LeaderboardRepository
	gameRepo           repository.GameRepository
	logger             *zap.Logger

	mu       sync.Mutex
	stopChan chan struct{}
	streams  []*mongo.ChangeStream
	running  bool
}

func NewChangeStreamService(
	wsService WebSocketService,
	homeService HomeService,
	referralService ReferralService,
	leaderboardService LeaderboardService,
	userRepo repository.UserRepository,
	referralRepo repository.ReferralRepository,
	leaderboardRepo repository.LeaderboardRepository,
	gameRepo repository.GameRepository,
	logger *zap.Logger,
) ChangeStreamService {
	return &changeStreamService{
		wsService:          wsService,
		homeService:        homeService,
		referralService:    referralService,
		leaderboardService: leaderboardService,
		userRepo:           userRepo,
		referralRepo:       referralRepo,
		leaderboardRepo:    leaderboardRepo,
		gameRepo:           gameRepo,
		logger:             logger.Named("change_stream"),
		stopChan:           make(chan struct{}),
	}
}

func (s *changeStreamService) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return errors.New("change stream service is already running")
	}

	s.logger.Info("Starting change stream service")

	// Define pipelines for different collections
	userPipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"operationType": bson.M{"$in": []string{"insert", "update", "delete"}},
		}}},
	}

	referralPipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"operationType": bson.M{"$in": []string{"insert", "update", "delete"}},
		}}},
	}

	statsPipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"operationType": bson.M{"$in": []string{"insert", "update", "delete"}},
		}}},
	}

	// Monitor multiple collections concurrently
	collections := []struct {
		name     string
		handler  func(context.Context, bson.M)
		pipeline mongo.Pipeline
	}{
		{"users", s.handleUserActivityChange, userPipeline},
		{"referral_stats", s.handleReferralChange, referralPipeline},
		{"active_user_stats", s.handleActiveUserStatsChange, statsPipeline},
		{"games_stats", s.handleUserActivityChange, userPipeline},
		{"user_task_progress", s.handleUserActivityChange, userPipeline},
	}

	for _, collection := range collections {
		go s.monitorCollection(ctx, collection.name, collection.handler, collection.pipeline)
	}

	s.running = true
	s.logger.Info("Change stream service started successfully")
	return nil
}

func (s *changeStreamService) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return nil
	}

	close(s.stopChan)

	// Close all active streams
	for _, stream := range s.streams {
		if err := stream.Close(context.Background()); err != nil {
			s.logger.Error("failed to close change stream", zap.Error(err))
		}
	}
	s.streams = nil

	return nil
}

func (s *changeStreamService) monitorCollection(
	ctx context.Context,
	collectionName string,
	handler func(context.Context, bson.M),
	pipeline mongo.Pipeline,
) {
	const maxRetries = 5
	const retryDelay = 5 * time.Second

	for attempt := 1; attempt <= maxRetries; attempt++ {
		select {
		case <-s.stopChan:
			return
		default:
			// Create change stream options to include full document
			opts := options.ChangeStream().SetFullDocument(options.UpdateLookup)

			stream, err := db.DB.Collection(collectionName).Watch(ctx, pipeline, opts)
			if err != nil {
				s.logger.Error("failed to watch collection",
					zap.String("collection", collectionName),
					zap.Int("attempt", attempt),
					zap.Error(err),
				)

				if attempt < maxRetries {
					time.Sleep(retryDelay)
					continue
				}
				return
			}

			s.mu.Lock()
			s.streams = append(s.streams, stream)
			s.mu.Unlock()

			s.logger.Info("started monitoring collection",
				zap.String("collection", collectionName),
			)

			for {
				select {
				case <-s.stopChan:
					return
				default:
					if stream.Next(ctx) {
						var changeEvent bson.M
						if err := stream.Decode(&changeEvent); err != nil {
							s.logger.Error("failed to decode change event",
								zap.String("collection", collectionName),
								zap.Error(err),
							)
							continue
						}

						handler(ctx, changeEvent)
					} else {
						if err := stream.Err(); err != nil {
							s.logger.Error("change stream error",
								zap.String("collection", collectionName),
								zap.Error(err),
							)
						}
						return
					}
				}
			}
		}
	}
}

func (s *changeStreamService) handleUserActivityChange(ctx context.Context, changeEvent bson.M) {
	operationType, ok := changeEvent["operationType"].(string)
	if !ok {
		s.logger.Warn("invalid operation type in game stats change event")
		return
	}

	s.logger.Info("User activity change detected (game/task)",
		zap.String("operation", operationType),
		zap.Any("changeEvent", changeEvent),
	)

	var docID primitive.ObjectID
	var userID primitive.ObjectID

	// Try to get user_id from different parts of the change event
	if fullDocument, ok := changeEvent["fullDocument"].(bson.M); ok {
		s.logger.Debug("Found fullDocument in change event", zap.Any("fullDocument", fullDocument))

		if id, ok := fullDocument["_id"].(primitive.ObjectID); ok {
			docID = id
		}
		if uid, ok := fullDocument["user_id"].(primitive.ObjectID); ok {
			userID = uid
			s.logger.Debug("Extracted user_id from fullDocument", zap.String("userID", userID.Hex()))
		}
	}

	// If we don't have user_id from fullDocument, try documentKey
	if userID == primitive.NilObjectID {
		if documentKey, ok := changeEvent["documentKey"].(bson.M); ok {
			s.logger.Debug("Found documentKey in change event", zap.Any("documentKey", documentKey))

			if id, ok := documentKey["_id"].(primitive.ObjectID); ok {
				docID = id
				s.logger.Debug("Extracted document ID from documentKey", zap.String("docID", docID.Hex()))

				// Fetch the document to get user_id
				if stats, err := s.gameRepo.GetGameStatsByID(ctx, id); err == nil {
					userID = stats.UserID
					s.logger.Debug("Fetched user_id from database", zap.String("userID", userID.Hex()))
				} else {
					s.logger.Warn("Failed to fetch game stats from database",
						zap.String("docID", id.Hex()),
						zap.Error(err))
				}
			}
		}
	}

	// For update operations, also check the updateDescription
	if userID == primitive.NilObjectID && operationType == "update" {
		if updateDescription, ok := changeEvent["updateDescription"].(bson.M); ok {
			s.logger.Debug("Found updateDescription", zap.Any("updateDescription", updateDescription))

			// Try to get user_id from the updated fields
			if updatedFields, ok := updateDescription["updatedFields"].(bson.M); ok {
				if uid, ok := updatedFields["user_id"].(primitive.ObjectID); ok {
					userID = uid
					s.logger.Debug("Extracted user_id from updatedFields", zap.String("userID", userID.Hex()))
				}
			}
		}
	}

	if userID != primitive.NilObjectID {
		userIDStr := userID.Hex()
		s.logger.Info("Processing user activity change", zap.String("userID", userIDStr))

		// OPTIMIZED: Invalidate home overview cache when user/game/task data changes
		s.homeService.InvalidateHomeOverviewCache()

		// Send user-specific update ONLY to the user whose data changed
		if err := s.BroadcastOverviewUpdateToUser(ctx, userIDStr); err != nil {
			s.logger.Error("failed to broadcast user-specific overview update",
				zap.String("userID", userIDStr),
				zap.Error(err),
			)
		} else {
			s.logger.Info("Successfully sent user-specific overview update", zap.String("userID", userIDStr))
		}

		// Broadcast general update to all users for leaderboard changes (without user points)
		if err := s.BroadcastOverviewUpdateToAll(ctx); err != nil {
			s.logger.Error("failed to broadcast overview update to all",
				zap.String("userID", userIDStr),
				zap.Error(err),
			)
		} else {
			s.logger.Info("Successfully sent general overview update to all users")
		}
	} else {
		s.logger.Warn("No valid user ID found in user activity change event",
			zap.String("operationType", operationType),
			zap.Any("changeEvent", changeEvent))
	}
}

func (s *changeStreamService) handleReferralChange(ctx context.Context, changeEvent bson.M) {
	operationType, ok := changeEvent["operationType"].(string)
	if !ok {
		s.logger.Warn("invalid operation type in referral change event")
		return
	}

	s.logger.Debug("referral change detected",
		zap.String("operation", operationType),
	)

	var referrerID primitive.ObjectID
	if fullDocument, ok := changeEvent["fullDocument"].(bson.M); ok {
		if id, ok := fullDocument["referrerId"].(primitive.ObjectID); ok {
			referrerID = id
		}
	} else if documentKey, ok := changeEvent["documentKey"].(bson.M); ok {
		if id, ok := documentKey["_id"].(primitive.ObjectID); ok {
			if referral, err := s.referralRepo.FindByID(ctx, id); err == nil {
				referrerID = referral.ReferrerID
			}
		}
	}

	if referrerID != primitive.NilObjectID {
		userID := referrerID.Hex()

		// Get updated referral stats
		stats, err := s.referralService.GetReferralStats(ctx, referrerID)
		if err != nil {
			s.logger.Error("failed to get referral stats",
				zap.String("referrerID", userID),
				zap.Error(err),
			)
			return
		}

		// Send referral update to the user
		payload := &models.ReferralUpdatePayload{
			DirectCount:   stats.DirectCount,
			IndirectCount: stats.IndirectCount,
			ReferralCode:  stats.ReferralCode,
		}
		s.wsService.BroadcastReferralUpdate(userID, payload)

		// Also send overview update to the user for points/rank changes
		if err := s.BroadcastOverviewUpdateToUser(ctx, userID); err != nil {
			s.logger.Error("failed to broadcast overview update",
				zap.String("referrerID", userID),
				zap.Error(err),
			)
		}
	}

	// OPTIMIZED: Invalidate home overview cache when referral data changes
	s.homeService.InvalidateHomeOverviewCache()

	// Broadcast general overview update to all users for leaderboard changes
	if err := s.BroadcastOverviewUpdateToAll(ctx); err != nil {
		s.logger.Error("failed to broadcast overview update after referral change",
			zap.Error(err),
		)
	}
}

func (s *changeStreamService) handleActiveUserStatsChange(ctx context.Context, changeEvent bson.M) {
	s.logger.Debug("active user stats change detected")

	// OPTIMIZED: Invalidate home overview cache when active user stats change
	s.homeService.InvalidateHomeOverviewCache()

	if err := s.BroadcastOverviewUpdateToAll(ctx); err != nil {
		s.logger.Error("failed to broadcast overview update after stats change",
			zap.Error(err),
		)
	}
}

func (s *changeStreamService) BroadcastOverviewUpdateToAll(ctx context.Context) error {
	activeStats, err := s.homeService.GetActiveUserStats()
	if err != nil {
		return fmt.Errorf("failed to get active user stats: %w", err)
	}

	// OPTIMIZED: Use the optimized leaderboard service method that fetches all data in one query
	enriched, err := s.leaderboardService.GetTopUsersWithFullData(50)
	if err != nil {
		return fmt.Errorf("failed to get optimized leaderboard: %w", err)
	}

	// Broadcast to all users WITHOUT user-specific points
	payload := &models.OverviewUpdatePayload{
		Stats:       activeStats,
		Leaderboard: enriched,
		// UserPoints is intentionally omitted for broadcast to all users
	}

	s.wsService.BroadcastToAll(models.MessageTypeOverviewUpdate, payload)
	return nil
}

// BroadcastOverviewUpdateToUser sends overview update with user-specific points to a specific user
func (s *changeStreamService) BroadcastOverviewUpdateToUser(ctx context.Context, userID string) error {

	activeStats, err := s.homeService.GetActiveUserStats()
	if err != nil {
		return fmt.Errorf("failed to get active user stats: %w", err)
	}

	// Get user-specific points
	var userPoints *models.UserPointsResponse
	points, err := s.homeService.GetUserPoints(userID)
	if err == nil {
		userPoints = points

	} else {

		// Fallback: create a default user points response with 0 points
		userPoints = &models.UserPointsResponse{
			TotalPoints: 0,
			Rank:        0, // Will be calculated based on other users
		}
	}

	payload := &models.OverviewUpdatePayload{
		Stats:      activeStats,
		UserPoints: userPoints,
	}

	s.wsService.SendToUser(userID, models.MessageTypeOverviewUpdate, payload)
	return nil
}

func (s *changeStreamService) broadcastReferralUpdate(ctx context.Context, userID string) error {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID: %w", err)
	}

	stats, err := s.referralService.GetReferralStats(ctx, objID)
	if err != nil {
		return fmt.Errorf("failed to get referral stats: %w", err)
	}

	payload := &models.ReferralUpdatePayload{
		DirectCount:   stats.DirectCount,
		IndirectCount: stats.IndirectCount,
		ReferralCode:  stats.ReferralCode,
	}

	// Send user-specific referral update to the specific user only
	s.wsService.SendToUser(userID, models.MessageTypeReferralUpdate, payload)
	return nil
}
