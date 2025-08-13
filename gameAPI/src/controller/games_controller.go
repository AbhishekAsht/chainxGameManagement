package controller

import (
	"gameAPI/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GameController struct {
	gameService services.GameService
}

func NewGameController(gameService services.GameService) *GameController {
	return &GameController{gameService: gameService}
}

func (gc *GameController) RecordGameResult(c *gin.Context) {
	game := c.Param("game")
	// Normalize incoming game path segment in case client sends ":tictactoe" or has spaces
	game = strings.TrimSpace(strings.TrimPrefix(game, ":"))
	userIDStr, ok := c.Get("userID")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userID, err := primitive.ObjectIDFromHex(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format"})
		return
	}

	var result struct {
		Difficulty string `json:"difficulty" binding:"required"`
		Result     string `json:"result" binding:"required"`
	}

	if err := c.ShouldBindJSON(&result); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Normalize payload values to match engine expectations
	result.Difficulty = strings.ToLower(strings.TrimSpace(result.Difficulty))
	result.Result = strings.ToLower(strings.TrimSpace(result.Result))

	points, err := gc.gameService.RecordGameResult(userID, game, result.Difficulty, result.Result)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Game result recorded",
		"points":  points,
	})
}

func (gc *GameController) GetGameStats(c *gin.Context) {
	game := c.Param("game")
	userID := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	stats, err := gc.gameService.GetGameStats(objID, game)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user stats not found"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (gc *GameController) ClearStuckGames(c *gin.Context) {
	userID, ok := c.Get("userID")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	err := gc.gameService.ClearStuckGames(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear stuck games"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stuck games cleared"})
}
