package Routes

import (
	"gameAPI/controller"
	"gameAPI/services"

	"github.com/gin-gonic/gin"
)

func RegisterHomeRoutes(r *gin.RouterGroup, services *services.ServiceContainer) {

	homeController := controller.NewHomeController(services.HomeService, services.LeaderboardService)

	//r.GET("/active-users", homeController.GetActiveUserStats)
	//r.GET("/user-points", homeController.GetUserPoints)
	r.GET("/overview", homeController.GetHomeOverview)
}

// ActiveUsersStatsHandler returns the latest DAU/MAU stats
/*func ActiveUsersStatsHandler(c *gin.Context) {
	client, ok := c.MustGet("mongoClient").(*mongo.Client)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database client not found"})
		return
	}
	db := client.Database("chainx")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var stat services.ActiveUserStats
	opts := options.FindOne().SetSort(bson.D{{Key: "date", Value: -1}})
	err := db.Collection("active_user_stats").FindOne(ctx, bson.M{}, opts).Decode(&stat)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No active user stats found"})
		return
	}
	c.JSON(http.StatusOK, stat)
}*/
