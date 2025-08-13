package services

import (
	"errors"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
)

// GameEngine defines per-game behavior for scoring and stats updates
type GameEngine interface {
	CalculatePoints(difficulty, result string) (int, error)
	BuildStatsUpdate(difficulty, result string) bson.M
}

var gameRegistry = map[string]GameEngine{}

// RegisterGameEngine registers a game engine by name
func RegisterGameEngine(name string, engine GameEngine) {
	gameRegistry[strings.ToLower(name)] = engine
}

// GetGameEngine fetches a registered game engine
func GetGameEngine(name string) (GameEngine, error) {
	engine, ok := gameRegistry[strings.ToLower(name)]
	if !ok {
		return nil, errors.New("unknown game")
	}
	return engine, nil
}

// --- TicTacToe implementation ---

type ticTacToeEngine struct{}

var tttPoints = map[string]map[string]int{
	"easy": {
		"win":  200,
		"loss": 0,
		"draw": 5,
	},
	"medium": {
		"win":  400,
		"loss": 0,
		"draw": 10,
	},
	"hard": {
		"win":  600,
		"loss": 0,
		"draw": 15,
	},
}

func (ticTacToeEngine) CalculatePoints(difficulty, result string) (int, error) {
	levels, ok := tttPoints[difficulty]
	if !ok {
		return 0, errors.New("invalid difficulty level")
	}
	points, ok := levels[result]
	if !ok {
		return 0, errors.New("invalid game result")
	}
	return points, nil
}

func (ticTacToeEngine) BuildStatsUpdate(difficulty, result string) bson.M {
	update := bson.M{}
	switch difficulty {
	case "easy":
		if result == "win" {
			update["$inc"] = bson.M{"easy_wins": 1}
		}
	case "medium":
		if result == "win" {
			update["$inc"] = bson.M{"medium_wins": 1}
		}
	case "hard":
		if result == "win" {
			update["$inc"] = bson.M{"hard_wins": 1}
		}
	}
	return update
}

func InitGameEngines() {
	RegisterGameEngine("tictactoe", ticTacToeEngine{})
}
