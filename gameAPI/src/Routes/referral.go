package Routes

import (
	"gameAPI/controller"
	"gameAPI/services"

	"github.com/gin-gonic/gin"
)

func RegisterReferralRoutes(r *gin.RouterGroup, services *services.ServiceContainer) {
	referralController := controller.NewReferralController(services.ReferralService, services.StatsService, services.ReferralRepo)

	r.GET("/stats", referralController.GetReferralStats)

	// Manual trigger for completing old referrals (for testing)
	r.POST("/completeold", referralController.CompleteOldReferrals)

	// Debug endpoint to check referral status
	r.GET("/debug", referralController.DebugReferrals)

	// Force refresh stats (for debugging)
	r.POST("/refresh", referralController.ForceRefreshStats)
}
