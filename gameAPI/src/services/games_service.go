package services

import (
	"gameAPI/models"
	"gameAPI/repository"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type GameService interface {
	RecordGameResult(userID primitive.ObjectID, game string, difficulty, result string) (int, error)
	GetGameStats(userID primitive.ObjectID, game string) (*models.GameStats, error)
	ClearStuckGames(userID string) error
}

type gameService struct {
	repo        repository.GameRepository
	mongoClient *mongo.Client
}

func NewGameService(repo repository.GameRepository, mongoClient *mongo.Client) GameService {
	return &gameService{repo: repo, mongoClient: mongoClient}
}

func (s *gameService) RecordGameResult(userID primitive.ObjectID, game string, difficulty, result string) (int, error) {
	engine, err := GetGameEngine(game)
	if err != nil {
		return 0, err
	}
	points, err := engine.CalculatePoints(difficulty, result)
	if err != nil {
		return 0, err
	}
	gameResult := &models.GameResult{
		UserID:     userID,
		Game:       game,
		Difficulty: difficulty,
		Result:     result,
		Points:     points,
		CreatedAt:  time.Now(),
	}

	// Prepare stats update
	update := bson.M{}
	update = engine.BuildStatsUpdate(difficulty, result)

	// Always increment total games and points
	if update["$inc"] == nil {
		update["$inc"] = bson.M{}
	}
	update["$inc"].(bson.M)["total_games"] = 1
	update["$inc"].(bson.M)["total_points"] = points

	// Start transaction
	session, err := s.mongoClient.StartSession()
	if err != nil {
		return 0, err
	}
	defer session.EndSession(context.Background())

	err = mongo.WithSession(context.Background(), session, func(sc mongo.SessionContext) error {
		if err := s.repo.RecordGameResult(sc, gameResult); err != nil {
			return err
		}

		if err := s.repo.UpdateGameStats(sc, userID, game, update); err != nil {
			return err
		}

		return s.repo.UpdateUserCoins(sc, userID, points)
	})

	if err != nil {
		return 0, err
	}

	return points, nil
}

func (s *gameService) GetGameStats(userID primitive.ObjectID, game string) (*models.GameStats, error) {
	return s.repo.GetGameStats(context.Background(), userID, game)
}

func (s *gameService) ClearStuckGames(userID string) error {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return err
	}
	return s.repo.ClearStuckGames(context.Background(), objID)
}
