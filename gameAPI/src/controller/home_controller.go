package controller

import (
	"gameAPI/models"
	"gameAPI/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HomeController struct {
	service            services.HomeService
	leaderboardService services.LeaderboardService
}

func NewHomeController(service services.HomeService, leaderboardService services.LeaderboardService) *HomeController {
	return &HomeController{
		service:            service,
		leaderboardService: leaderboardService,
	}
}

func (hc *HomeController) GetHomeOverview(c *gin.Context) {
	// OPTIMIZED: Use cached home overview data (30-second cache)
	// This dramatically reduces database load for frequently accessed data
	cachedOverview, err := hc.service.GetCachedHomeOverview(hc.leaderboardService)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch home overview data"})
		return
	}

	// Get user points if user is authenticated - OPTIMIZED version
	var userPoints *models.UserPointsResponse
	if userID, exists := c.Get("userID"); exists {
		points, err := hc.service.GetUserPointsOptimized(userID.(string), hc.leaderboardService)
		if err == nil {
			userPoints = points
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"stats":       cachedOverview.Stats,
		"leaderboard": cachedOverview.Leaderboard,
		"userPoints":  userPoints,
	})
}
