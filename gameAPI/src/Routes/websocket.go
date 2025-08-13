package Routes

import (
	"gameAPI/controller"
	"gameAPI/services"

	"github.com/gin-gonic/gin"
)

func RegisterWebSocketRoutes(r *gin.RouterGroup, services *services.ServiceContainer) {
	websocketController := controller.NewWebSocketController(services.WebSocketService)

	r.GET("/overview", websocketController.HandleWebSocket)
}
