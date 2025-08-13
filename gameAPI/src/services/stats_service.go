package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"gameAPI/models"
	"gameAPI/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Constants for configuration
const (
	defaultCacheTTL          = 5 * time.Minute
	defaultMaxReferralDepth  = 10
	defaultTreeMaxDepth      = 5
	maxConcurrentTreeQueries = 10
)

type StatsService interface {
	GetReferralStats(ctx context.Context, userID primitive.ObjectID) (*models.ReferralStats, error)
	UpdateDirectCount(ctx context.Context, userID primitive.ObjectID) error
	UpdateIndirectCounts(ctx context.Context, uplineUserIDs []primitive.ObjectID) error
	GetDirectReferrals(ctx context.Context, userID primitive.ObjectID) ([]*models.ReferralTree, error)
	GetIndirectReferrals(ctx context.Context, userID primitive.ObjectID, depth int) ([]*models.ReferralTree, error)
	GetReferralTree(ctx context.Context, userID primitive.ObjectID, depth int) (*models.ReferralTree, error)
	CompleteOldReferrals(ctx context.Context) error
	ForceRefreshStats(ctx context.Context, userID primitive.ObjectID) error
}

type statsService struct {
	statsRepo    repository.StatsRepository
	referralRepo repository.ReferralRepository
	userRepo     repository.UserRepository
	cacheTTL     time.Duration
	maxTreeDepth int
	//updateMutex  sync.Mutex
}

func NewStatsService(
	statsRepo repository.StatsRepository,
	referralRepo repository.ReferralRepository,
	userRepo repository.UserRepository,
	opts ...StatsServiceOption,
) StatsService {
	service := &statsService{
		statsRepo:    statsRepo,
		referralRepo: referralRepo,
		userRepo:     userRepo,
		cacheTTL:     defaultCacheTTL,
		maxTreeDepth: defaultTreeMaxDepth,
	}

	for _, opt := range opts {
		opt(service)
	}

	return service
}

type StatsServiceOption func(*statsService)

func WithCacheTTL(ttl time.Duration) StatsServiceOption {
	return func(s *statsService) {
		s.cacheTTL = ttl
	}
}

func WithMaxTreeDepth(depth int) StatsServiceOption {
	return func(s *statsService) {
		s.maxTreeDepth = depth
	}
}

func (s *statsService) GetReferralStats(ctx context.Context, userID primitive.ObjectID) (*models.ReferralStats, error) {
	// Try to get existing stats first
	stats, err := s.statsRepo.Get(ctx, userID)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, err
	}

	// Calculate current counts
	var wg sync.WaitGroup
	var currentDirectCount, currentIndirectCount, pendingCount, completedCount int
	var directErr, indirectErr, pendingErr, completedErr error

	wg.Add(4)

	go func() {
		defer wg.Done()
		// Count all direct referrals (both pending and completed)
		currentDirectCount, directErr = s.referralRepo.CountByReferrerAndStatus(ctx, userID, "")
	}()

	go func() {
		defer wg.Done()
		currentIndirectCount, indirectErr = s.calculateIndirectCount(ctx, userID)
	}()

	go func() {
		defer wg.Done()
		pendingCount, pendingErr = s.referralRepo.CountByReferrerAndStatus(ctx, userID, models.StatusPending)
	}()

	go func() {
		defer wg.Done()
		completedCount, completedErr = s.referralRepo.CountByReferrerAndStatus(ctx, userID, models.StatusCompleted)
	}()

	wg.Wait()

	// Check for errors
	for _, err := range []error{directErr, indirectErr, pendingErr, completedErr} {
		if err != nil {
			return nil, err
		}
	}

	// If no existing stats, create new ones
	if stats == nil {
		stats = &models.ReferralStats{
			UserID:         userID,
			DirectCount:    currentDirectCount,
			IndirectCount:  currentIndirectCount,
			PendingCount:   pendingCount,
			CompletedCount: completedCount,
			LastUpdated:    time.Now(),
		}
	} else {
		// Update existing stats only if counts have increased
		if currentDirectCount > stats.DirectCount {
			stats.DirectCount = currentDirectCount
		}
		if currentIndirectCount > stats.IndirectCount {
			stats.IndirectCount = currentIndirectCount
		}
		stats.PendingCount = pendingCount
		stats.CompletedCount = completedCount
		stats.LastUpdated = time.Now()
	}

	// Save updated stats
	if err := s.statsRepo.Upsert(ctx, stats); err != nil {
		return nil, err
	}

	return stats, nil
}

func (s *statsService) UpdateDirectCount(ctx context.Context, userID primitive.ObjectID) error {
	// Use a single atomic operation to update the direct count
	err := s.statsRepo.IncrementDirect(ctx, userID)
	if err != nil {
		// If the document doesn't exist, create it with initial count
		if errors.Is(err, mongo.ErrNoDocuments) {
			stats := &models.ReferralStats{
				UserID:         userID,
				DirectCount:    1,
				IndirectCount:  0,
				PendingCount:   0,
				CompletedCount: 0,
				LastUpdated:    time.Now(),
			}
			return s.statsRepo.Upsert(ctx, stats)
		}
		return err
	}
	return nil
}

func (s *statsService) UpdateIndirectCounts(ctx context.Context, uplineUserIDs []primitive.ObjectID) error {
	if len(uplineUserIDs) == 0 {
		return nil
	}

	// Use a single atomic operation to update all indirect counts
	return s.statsRepo.IncrementIndirect(ctx, uplineUserIDs)
}

func (s *statsService) calculateIndirectCount(ctx context.Context, userID primitive.ObjectID) (int, error) {
	indirectRefs, err := s.GetIndirectReferrals(ctx, userID, defaultMaxReferralDepth)
	if err != nil {
		return 0, err
	}
	return len(indirectRefs), nil
}

func (s *statsService) GetDirectReferrals(ctx context.Context, userID primitive.ObjectID) ([]*models.ReferralTree, error) {
	nodes, err := s.referralRepo.FindDirectReferralNodes(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.convertNodesToTree(nodes), nil
}

func (s *statsService) GetIndirectReferrals(ctx context.Context, userID primitive.ObjectID, maxDepth int) ([]*models.ReferralTree, error) {
	if maxDepth <= 0 {
		maxDepth = defaultMaxReferralDepth
	}

	nodes, err := s.referralRepo.FindIndirectReferralNodes(ctx, userID, maxDepth)
	if err != nil {
		return nil, err
	}

	return s.convertNodesToTree(nodes), nil
}

func (s *statsService) convertNodesToTree(nodes []*models.ReferralNode) []*models.ReferralTree {
	trees := make([]*models.ReferralTree, 0, len(nodes))
	for _, node := range nodes {
		trees = append(trees, &models.ReferralTree{
			UserID:      node.UserID,
			Name:        node.Name,
			Email:       node.Email,
			DirectCount: 0, // Will be populated when building the tree
			Children:    make([]*models.ReferralTree, 0),
			Status:      node.Status,
			ReferredAt:  node.ReferredAt,
		})
	}
	return trees
}

func (s *statsService) GetReferralTree(ctx context.Context, userID primitive.ObjectID, depth int) (*models.ReferralTree, error) {
	if depth <= 0 {
		depth = s.maxTreeDepth
	}

	// Get user info
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Create root node
	tree := &models.ReferralTree{
		UserID:      userID,
		Name:        user.FirstName + " " + user.LastName,
		Email:       user.Email,
		DirectCount: 0,
		Children:    make([]*models.ReferralTree, 0),
		Level:       0,
	}

	// Use a worker pool to build the tree in parallel
	type treeJob struct {
		node  *models.ReferralTree
		depth int
	}

	jobs := make(chan treeJob, 100)
	results := make(chan error, 100)
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < maxConcurrentTreeQueries; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if job.depth >= depth {
					results <- nil
					continue
				}

				nodes, err := s.GetDirectReferrals(ctx, job.node.UserID)
				if err != nil {
					results <- err
					continue
				}

				job.node.DirectCount = len(nodes)
				job.node.Children = nodes

				// Queue children for processing
				for _, child := range nodes {
					jobs <- treeJob{
						node:  child,
						depth: job.depth + 1,
					}
				}

				results <- nil
			}
		}()
	}

	// Start with the root node
	jobs <- treeJob{
		node:  tree,
		depth: 0,
	}
	close(jobs)

	// Wait for all workers to finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// Check for errors
	for err := range results {
		if err != nil {
			return nil, err
		}
	}

	return tree, nil
}

func (s *statsService) CompleteOldReferrals(ctx context.Context) error {
	// Complete referrals that are older than 7 days
	minAge := 7 * 24 * time.Hour
	pendingReferrals, err := s.referralRepo.FindPendingReferralsToComplete(ctx, minAge)
	if err != nil {
		return err
	}

	log.Printf("Found %d pending referrals to complete", len(pendingReferrals))

	if len(pendingReferrals) == 0 {
		return nil // No referrals to complete
	}

	// Process referrals in batches to avoid overwhelming the database
	const batchSize = 50
	const maxWorkers = 10

	totalBatches := (len(pendingReferrals) + batchSize - 1) / batchSize
	log.Printf("Processing %d referrals in %d batches", len(pendingReferrals), totalBatches)

	for batchIndex := 0; batchIndex < totalBatches; batchIndex++ {
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		start := batchIndex * batchSize
		end := start + batchSize
		if end > len(pendingReferrals) {
			end = len(pendingReferrals)
		}

		batch := pendingReferrals[start:end]
		log.Printf("Processing batch %d/%d (%d referrals)", batchIndex+1, totalBatches, len(batch))

		if err := s.processBatch(ctx, batch, maxWorkers); err != nil {
			log.Printf("Error processing batch %d: %v", batchIndex+1, err)
			// Continue with next batch rather than failing entirely
			continue
		}

		log.Printf("Completed batch %d/%d", batchIndex+1, totalBatches)
	}

	log.Printf("Completed processing %d old referrals", len(pendingReferrals))
	return nil
}

func (s *statsService) processBatch(ctx context.Context, referrals []*models.Referral, maxWorkers int) error {
	// Track which referrers need stats updates
	referrersToUpdate := make(map[primitive.ObjectID]bool)
	uplineUsersToUpdate := make(map[primitive.ObjectID]bool)

	// First pass: Complete referrals and collect users to update
	for _, referral := range referrals {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		log.Printf("Completing referral %s (referrer: %s, referee: %s, created: %s)",
			referral.ID.Hex(), referral.ReferrerID.Hex(), referral.RefereeID.Hex(), referral.CreatedAt.Format("2006-01-02 15:04:05"))

		// Mark referral as completed
		if err := s.referralRepo.UpdateReferralToCompleted(ctx, referral.ID); err != nil {
			log.Printf("Failed to complete referral %s: %v", referral.ID.Hex(), err)
			continue
		}

		// Mark referrer for stats update
		referrersToUpdate[referral.ReferrerID] = true

		// Get upline users for this referrer
		uplineUsers, err := s.getUplineUsers(ctx, referral.ReferrerID)
		if err != nil {
			log.Printf("Failed to get upline users for %s: %v", referral.ReferrerID.Hex(), err)
			continue
		}

		// Mark upline users for stats update
		for _, uplineUserID := range uplineUsers {
			uplineUsersToUpdate[uplineUserID] = true
		}
	}

	// Combine all users that need updates
	allUsersToUpdate := make([]primitive.ObjectID, 0, len(referrersToUpdate)+len(uplineUsersToUpdate))
	for userID := range referrersToUpdate {
		allUsersToUpdate = append(allUsersToUpdate, userID)
	}
	for userID := range uplineUsersToUpdate {
		allUsersToUpdate = append(allUsersToUpdate, userID)
	}

	log.Printf("Updating stats for %d unique users", len(allUsersToUpdate))

	// Update stats using worker pool for parallel processing
	return s.updateStatsWithWorkerPool(ctx, allUsersToUpdate, maxWorkers)
}

func (s *statsService) updateStatsWithWorkerPool(ctx context.Context, userIDs []primitive.ObjectID, maxWorkers int) error {
	if len(userIDs) == 0 {
		return nil
	}

	// Create channels for work distribution
	jobs := make(chan primitive.ObjectID, len(userIDs))
	results := make(chan error, len(userIDs))

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for userID := range jobs {
				select {
				case <-ctx.Done():
					results <- ctx.Err()
					return
				default:
				}

				// Update stats with retry logic
				if err := s.updateUserStatsWithRetry(ctx, userID, 3); err != nil {
					log.Printf("Worker %d failed to update stats for user %s: %v", workerID, userID.Hex(), err)
					results <- err
				} else {
					log.Printf("Worker %d successfully updated stats for user %s", workerID, userID.Hex())
					results <- nil
				}
			}
		}(i)
	}

	// Send jobs to workers
	for _, userID := range userIDs {
		jobs <- userID
	}
	close(jobs)

	// Wait for all workers to complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var errors []error
	for result := range results {
		if result != nil {
			errors = append(errors, result)
		}
	}

	if len(errors) > 0 {
		log.Printf("Encountered %d errors during stats updates", len(errors))
		// Return the first error but don't fail the entire operation
		return errors[0]
	}

	return nil
}

func (s *statsService) updateUserStatsWithRetry(ctx context.Context, userID primitive.ObjectID, maxRetries int) error {
	var err error
	startTime := time.Now()

	for attempt := 1; attempt <= maxRetries; attempt++ {
		select {
		case <-ctx.Done():
			elapsed := time.Since(startTime)
			log.Printf("Context cancelled for user %s after %v: %v", userID.Hex(), elapsed, ctx.Err())
			return ctx.Err()
		default:
		}

		// Create a timeout context for individual operations
		opCtx, cancel := context.WithTimeout(ctx, 30*time.Second)

		// Force refresh stats by getting them (this will recalculate and cache)
		_, err = s.GetReferralStats(opCtx, userID)
		cancel()

		if err == nil {
			elapsed := time.Since(startTime)
			log.Printf("Successfully updated stats for user %s in %v (attempt %d)", userID.Hex(), elapsed, attempt)
			return nil
		}

		// Log specific error types for better debugging
		if err == context.DeadlineExceeded {
			log.Printf("Timeout error for user %s on attempt %d: %v", userID.Hex(), attempt, err)
		} else if err == context.Canceled {
			log.Printf("Context cancelled for user %s on attempt %d: %v", userID.Hex(), attempt, err)
		} else {
			log.Printf("Database error for user %s on attempt %d: %v", userID.Hex(), attempt, err)
		}

		if attempt < maxRetries {
			// Wait before retrying with exponential backoff
			retryDelay := time.Duration(attempt*attempt) * 500 * time.Millisecond
			log.Printf("Retry %d/%d for user %s after %v", attempt, maxRetries, userID.Hex(), retryDelay)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(retryDelay):
			}
		}
	}

	elapsed := time.Since(startTime)
	return fmt.Errorf("failed to update stats for user %s after %d attempts in %v: %w", userID.Hex(), maxRetries, elapsed, err)
}

func (s *statsService) getUplineUsers(ctx context.Context, userID primitive.ObjectID) ([]primitive.ObjectID, error) {
	var uplineUsers []primitive.ObjectID
	currentUserID := userID
	visited := make(map[primitive.ObjectID]bool)
	maxDepth := 10

	for depth := 0; depth < maxDepth; depth++ {
		referral, err := s.referralRepo.FindByReferee(ctx, currentUserID)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				break
			}
			return nil, err
		}

		if visited[referral.ReferrerID] {
			break // Prevent circular references
		}

		uplineUsers = append(uplineUsers, referral.ReferrerID)
		visited[referral.ReferrerID] = true
		currentUserID = referral.ReferrerID
	}

	return uplineUsers, nil
}

func (s *statsService) ForceRefreshStats(ctx context.Context, userID primitive.ObjectID) error {
	// Delete cached stats to force refresh
	if err := s.statsRepo.Delete(ctx, userID); err != nil {
		log.Printf("Failed to delete cached stats for user %s: %v", userID.Hex(), err)
	}

	// Get fresh stats (this will recalculate and cache)
	_, err := s.GetReferralStats(ctx, userID)
	return err
}
