package services

import (
	"context"
	"log"

	"gameAPI/models"
	"gameAPI/repository"

	"go.mongodb.org/mongo-driver/mongo"
)

type BackgroundWorker struct {
	db             *mongo.Database
	referralRepo   repository.ReferralRepository
	statsRepo      repository.StatsRepository
	referralEvents chan *models.Referral
}

func NewBackgroundWorker(
	db *mongo.Database,
	referralRepo repository.ReferralRepository,
	statsRepo repository.StatsRepository,
) *BackgroundWorker {
	worker := &BackgroundWorker{
		db:             db,
		referralRepo:   referralRepo,
		statsRepo:      statsRepo,
		referralEvents: make(chan *models.Referral, 100),
	}

	// Only watch for database changes, remove event processing
	go worker.watchDatabaseChanges()

	return worker
}

func (w *BackgroundWorker) ProcessReferral(referral *models.Referral) {
	// This function is kept for backward compatibility but is no longer used
	// The actual processing is now done in auth.go
}

func (w *BackgroundWorker) watchDatabaseChanges() {
	collection := w.db.Collection("referrals")
	ctx := context.Background()

	stream, err := collection.Watch(ctx, mongo.Pipeline{})
	if err != nil {
		log.Fatalf("Error creating change stream: %v", err)
	}
	defer stream.Close(ctx)

	for stream.Next(ctx) {
		var change struct {
			FullDocument  models.Referral `bson:"fullDocument"`
			OperationType string          `bson:"operationType"`
		}

		if err := stream.Decode(&change); err != nil {
			log.Printf("Error decoding change: %v", err)
			continue
		}

		// We no longer process referrals here to avoid double counting
		// The processing is now handled in auth.go
	}
}

// CalculateAndStoreActiveUsers has been moved to user_stats.go
