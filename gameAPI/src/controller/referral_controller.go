package controller

import (
	"net/http"

	"gameAPI/models"
	"gameAPI/repository"
	"gameAPI/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ReferralController struct {
	referralService services.ReferralService
	statsService    services.StatsService
	referralRepo    repository.ReferralRepository
}

func NewReferralController(referralService services.ReferralService, statsService services.StatsService, referralRepo repository.ReferralRepository) *ReferralController {
	return &ReferralController{
		referralService: referralService,
		statsService:    statsService,
		referralRepo:    referralRepo,
	}
}

func (c *ReferralController) GetReferralStats(ctx *gin.Context) {
	userID, ok := ctx.Get("userID")
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	objID, err := primitive.ObjectIDFromHex(userID.(string))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	stats, err := c.referralService.GetReferralStats(ctx.Request.Context(), objID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, stats)
}

// CompleteOldReferrals manually triggers the completion of old referrals (for testing)
func (c *ReferralController) CompleteOldReferrals(ctx *gin.Context) {
	if err := c.statsService.CompleteOldReferrals(ctx.Request.Context()); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Old referrals completed successfully"})
}

// DebugReferrals shows the current status of referrals for debugging
func (c *ReferralController) DebugReferrals(ctx *gin.Context) {
	userID, ok := ctx.Get("userID")
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	objID, err := primitive.ObjectIDFromHex(userID.(string))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	// Get all referrals for this user
	referrals, err := c.referralRepo.FindByReferrer(ctx.Request.Context(), objID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Count by status
	pendingCount := 0
	completedCount := 0
	rejectedCount := 0

	for _, referral := range referrals {
		switch referral.Status {
		case models.StatusPending:
			pendingCount++
		case models.StatusCompleted:
			completedCount++
		case models.StatusRejected:
			rejectedCount++
		}
	}

	// Get current stats
	stats, err := c.referralService.GetReferralStats(ctx.Request.Context(), objID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"userId": objID.Hex(),
		"referrals": gin.H{
			"total":     len(referrals),
			"pending":   pendingCount,
			"completed": completedCount,
			"rejected":  rejectedCount,
		},
		"stats":           stats,
		"referralDetails": referrals,
	})
}

// ForceRefreshStats manually refreshes stats for the current user
func (c *ReferralController) ForceRefreshStats(ctx *gin.Context) {
	userID, ok := ctx.Get("userID")
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	objID, err := primitive.ObjectIDFromHex(userID.(string))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	if err := c.statsService.ForceRefreshStats(ctx.Request.Context(), objID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get updated stats
	stats, err := c.referralService.GetReferralStats(ctx.Request.Context(), objID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Stats refreshed successfully",
		"stats":   stats,
	})
}
