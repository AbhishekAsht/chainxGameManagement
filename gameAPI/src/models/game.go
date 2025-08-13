package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GameResult struct {
	ID         primitive.ObjectID `bson:"_id,omitempty"`
	UserID     primitive.ObjectID `bson:"user_id"`
	Game       string             `bson:"game"`
	Difficulty string             `bson:"difficulty"`
	Result     string             `bson:"result"`
	Points     int                `bson:"points"`
	CreatedAt  time.Time          `bson:"created_at"`
}

type GameStats struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	UserID      primitive.ObjectID `bson:"user_id"`
	Game        string             `bson:"game"`
	EasyWins    int                `bson:"easy_wins,omitempty"`
	MediumWins  int                `bson:"medium_wins,omitempty"`
	HardWins    int                `bson:"hard_wins,omitempty"`
	TotalGames  int                `bson:"total_games,omitempty"`
	TotalPoints int                `bson:"total_points,omitempty"`
}

type GameHistoryItem struct {
	ID         string    `json:"id"`
	Result     string    `json:"result"`
	Difficulty string    `json:"difficulty"`
	PlayedAt   time.Time `json:"played_at"`
}

type GameHistoryResponse struct {
	Games []GameHistoryItem `json:"games"`
}

// Per-game point rules are defined in dedicated game engines
