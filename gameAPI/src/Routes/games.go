package Routes

import (
	"gameAPI/controller"
	"gameAPI/services"

	"github.com/gin-gonic/gin"
)

func RegisterGamesRoutes(r *gin.RouterGroup, services *services.ServiceContainer) {

	gameController := controller.NewGameController(services.GameService)

	r.POST("/:game/record", gameController.RecordGameResult)
	r.GET("/:game/state/:id", gameController.GetGameStats)
	r.POST("/clear-stuck", gameController.ClearStuckGames)
}

/*func RecordGameResultHandler(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, ok := c.Get("userID")
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		userIDHex, ok := userIDStr.(string)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID in context"})
			return
		}
		userID, err := primitive.ObjectIDFromHex(userIDHex)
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

        // Validation and points are now delegated to game engines

		gameResult := models.GameResult{
			UserID:     userID,
			Difficulty: result.Difficulty,
			Result:     result.Result,
			Points:     points,
			CreatedAt:  time.Now(),
		}

		// Start a session for transaction
		session, err := client.StartSession()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start session"})
			return
		}
		defer session.EndSession(context.Background())

		// Transaction to record game result and update user stats
		_, err = session.WithTransaction(context.Background(), func(ctx mongo.SessionContext) (interface{}, error) {
			// Insert game result
			_, err := client.Database("chainx").Collection("game_results").InsertOne(ctx, gameResult)
			if err != nil {
				return nil, err
			}

			// Update user stats
			update := bson.M{}
			switch result.Difficulty {
			case "easy":
				if result.Result == "win" {
					update["$inc"] = bson.M{"easy_wins": 1}
				}
			case "medium":
				if result.Result == "win" {
					update["$inc"] = bson.M{"medium_wins": 1}
				}
			case "hard":
				if result.Result == "win" {
					update["$inc"] = bson.M{"hard_wins": 1}
				}
			}

			// Always increment total games and points
			if update["$inc"] == nil {
				update["$inc"] = bson.M{}
			}
			update["$inc"].(bson.M)["total_games"] = 1
			update["$inc"].(bson.M)["total_points"] = points

			// Update games_stats
			_, err = client.Database("chainx").Collection("games_stats").UpdateOne(
				ctx,
				bson.M{"user_id": userID},
				update,
				options.Update().SetUpsert(true),
			)
			if err != nil {
				return nil, err
			}

			// Fetch the new total_points from games_stats
			var stats models.GameStats
			if err := client.Database("chainx").Collection("games_stats").FindOne(ctx, bson.M{"user_id": userID}).Decode(&stats); err != nil {
				return nil, err
			}

			// Update user's coins to match total_points
			_, err = client.Database("chainx").Collection("users").UpdateOne(
				ctx,
				bson.M{"_id": userID},
				bson.M{"$set": bson.M{"coins": stats.TotalPoints}},
			)
			if err != nil {
				return nil, err
			}

			return nil, nil
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record game result"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Game result recorded",
			"points":  points,
		})
	}
}

func TicTacToeStateHandler(c *gin.Context) {
	userID := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var stats models.GameStats
	err = db.DB.Collection("games_stats").FindOne(ctx, bson.M{"user_id": objID}).Decode(&stats)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user stats not found"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func ClearStuckGamesHandler(c *gin.Context) {
	userID, ok := c.Get("userID")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	client, ok := c.MustGet("mongoClient").(*mongo.Client)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database client not found"})
		return
	}
	service := services.NewGameService(client)
	err := service.ClearStuckGames(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear stuck games"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Stuck games cleared"})
}*/
