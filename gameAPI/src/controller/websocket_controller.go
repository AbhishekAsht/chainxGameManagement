package controller

import (
	"gameAPI/services"

	"github.com/gin-gonic/gin"
)

type WebSocketController struct {
	websocketService services.WebSocketService
}

func NewWebSocketController(websocketService services.WebSocketService) *WebSocketController {
	return &WebSocketController{
		websocketService: websocketService,
	}
}

func (wc *WebSocketController) HandleWebSocket(c *gin.Context) {
	wc.websocketService.(*services.WebSocketServiceImpl).HandleWebSocket(c)
}
