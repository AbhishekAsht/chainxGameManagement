package services

import (
	"context"
	"encoding/json"
	"fmt"
	"gameAPI/config"
	"gameAPI/models"
	"gameAPI/utils"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

type WebSocketService interface {
	HandleWebSocket(c *gin.Context)
	BroadcastOverviewUpdate(userID string, payload *models.OverviewUpdatePayload)
	BroadcastReferralUpdate(userID string, payload *models.ReferralUpdatePayload)
	SendToUser(userID string, messageType string, payload interface{})
	BroadcastToAll(messageType string, payload interface{})
	GetClientCount() int
	BroadcastOverviewUpdateToUser(ctx context.Context, userID string) error
}

type WebSocketServiceImpl struct {
	hub         *models.WebSocketHub
	mu          sync.RWMutex
	jwtUtil     *utils.JWTUtil
	homeService HomeService
}

func NewWebSocketService(homeService HomeService) WebSocketService {
	hub := &models.WebSocketHub{
		Clients:    make(map[*models.WebSocketClient]bool),
		Broadcast:  make(chan []byte, 100),
		Register:   make(chan *models.WebSocketClient, 10),
		Unregister: make(chan *models.WebSocketClient, 10),
	}

	service := &WebSocketServiceImpl{
		hub:         hub,
		jwtUtil:     utils.NewJWTUtil(config.AppConfig.JWTSecret),
		homeService: homeService,
	}

	go service.runHub()
	return service
}

func (s *WebSocketServiceImpl) runHub() {
	for {
		select {
		case client := <-s.hub.Register:
			s.handleRegister(client)
		case client := <-s.hub.Unregister:
			s.handleUnregister(client)
		case message := <-s.hub.Broadcast:
			s.handleBroadcast(message)
		}
	}
}

func (s *WebSocketServiceImpl) handleRegister(client *models.WebSocketClient) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.hub.Clients[client] = true
	log.Printf("Client registered - ID: %s, User: %s, Total: %d",
		client.ID, client.UserID, len(s.hub.Clients))

	// Log all connected users for debugging
	userIDs := make([]string, 0, len(s.hub.Clients))
	for c := range s.hub.Clients {
		userIDs = append(userIDs, c.UserID)
	}
	log.Printf("Currently connected users: %v", userIDs)

	// Send initial user points
	go func() {
		ctx := context.Background()
		if err := s.BroadcastOverviewUpdateToUser(ctx, client.UserID); err != nil {
			log.Printf("Failed to send initial user points: %v", err)
		}
	}()
}

func (s *WebSocketServiceImpl) handleUnregister(client *models.WebSocketClient) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.hub.Clients[client]; ok {
		delete(s.hub.Clients, client)
		close(client.Send)
		log.Printf("Client unregistered - ID: %s, User: %s, Total: %d",
			client.ID, client.UserID, len(s.hub.Clients))

		// Log remaining connected users
		userIDs := make([]string, 0, len(s.hub.Clients))
		for c := range s.hub.Clients {
			userIDs = append(userIDs, c.UserID)
		}
		log.Printf("Remaining connected users: %v", userIDs)
	}
}

func (s *WebSocketServiceImpl) handleBroadcast(message []byte) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for client := range s.hub.Clients {
		select {
		case client.Send <- message:
		default:
			close(client.Send)
			delete(s.hub.Clients, client)
		}
	}
}

func (s *WebSocketServiceImpl) HandleWebSocket(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}

	if token == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return
	}

	userID, err := s.jwtUtil.ValidateToken(token)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := &models.WebSocketClient{
		ID:     primitive.NewObjectID().Hex(),
		UserID: userID,
		Send:   make(chan []byte, 256),
		Hub:    s.hub,
	}

	client.Hub.Register <- client

	go s.writePump(client, conn)
	go s.readPump(client, conn)
}

func (s *WebSocketServiceImpl) writePump(client *models.WebSocketClient, conn *websocket.Conn) {
	ticker := time.NewTicker(30 * time.Second) // Reduced from 50s for more frequent pings
	defer func() {
		ticker.Stop()
		conn.Close()
		client.Hub.Unregister <- client
	}()

	for {
		select {
		case message, ok := <-client.Send:
			if !ok {
				conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			conn.SetWriteDeadline(time.Now().Add(20 * time.Second)) // Increased from 10s
			if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			conn.SetWriteDeadline(time.Now().Add(20 * time.Second)) // Increased from 10s
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (s *WebSocketServiceImpl) readPump(client *models.WebSocketClient, conn *websocket.Conn) {
	defer func() {
		conn.Close()
		client.Hub.Unregister <- client
	}()

	conn.SetReadLimit(1024)                                // Increased from 512 for larger messages
	conn.SetReadDeadline(time.Now().Add(90 * time.Second)) // Increased from 60s
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(90 * time.Second)) // Increased from 60s
		return nil
	})

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		s.handleClientMessage(client, message)
	}
}

func (s *WebSocketServiceImpl) handleClientMessage(client *models.WebSocketClient, message []byte) {
	var msg struct {
		Type string `json:"type"`
	}

	if err := json.Unmarshal(message, &msg); err != nil {
		s.sendError(client, "Invalid message format", 400)
		return
	}

	switch msg.Type {
	case "ping":
		s.sendPong(client)
	case "auth":
		s.sendAuthResponse(client)
	default:
		s.sendError(client, "Unsupported message type", 400)
	}
}

func (s *WebSocketServiceImpl) sendPong(client *models.WebSocketClient) {
	response := models.WebSocketMessage{
		Type:      "pong",
		Timestamp: time.Now(),
	}
	s.sendToClient(client, response)
}

func (s *WebSocketServiceImpl) sendAuthResponse(client *models.WebSocketClient) {
	response := models.WebSocketMessage{
		Type:      "auth",
		Payload:   gin.H{"status": "authenticated"},
		Timestamp: time.Now(),
	}
	s.sendToClient(client, response)
}

func (s *WebSocketServiceImpl) sendError(client *models.WebSocketClient, message string, code int) {
	response := models.WebSocketMessage{
		Type: "error",
		Payload: models.ErrorPayload{
			Message: message,
			Code:    code,
		},
		Timestamp: time.Now(),
	}
	s.sendToClient(client, response)
}

func (s *WebSocketServiceImpl) sendToClient(client *models.WebSocketClient, message models.WebSocketMessage) {
	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	select {
	case client.Send <- messageBytes:
	default:
		close(client.Send)
		delete(s.hub.Clients, client)
	}
}

func (s *WebSocketServiceImpl) SendToUser(userID string, messageType string, payload interface{}) {
	log.Printf("SendToUser called - userID: %s, messageType: %s", userID, messageType)

	message := models.WebSocketMessage{
		Type:      messageType,
		Payload:   payload,
		Timestamp: time.Now(),
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	clientCount := 0
	sentCount := 0
	connectedUserIDs := make([]string, 0)

	for client := range s.hub.Clients {
		clientCount++
		connectedUserIDs = append(connectedUserIDs, client.UserID)
		if client.UserID == userID {
			log.Printf("Found client for user %s, sending message", userID)
			select {
			case client.Send <- messageBytes:
				sentCount++
				log.Printf("Message sent successfully to user %s", userID)
			default:
				log.Printf("Failed to send message to user %s - channel full or closed", userID)
				close(client.Send)
				delete(s.hub.Clients, client)
			}
		}
	}

	log.Printf("SendToUser completed - Total clients: %d, Connected users: %v, Sent to user %s: %d",
		clientCount, connectedUserIDs, userID, sentCount)
}

func (s *WebSocketServiceImpl) BroadcastToAll(messageType string, payload interface{}) {
	message := models.WebSocketMessage{
		Type:      messageType,
		Payload:   payload,
		Timestamp: time.Now(),
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	for client := range s.hub.Clients {
		select {
		case client.Send <- messageBytes:
		default:
			close(client.Send)
			delete(s.hub.Clients, client)
		}
	}
}

func (s *WebSocketServiceImpl) GetClientCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.hub.Clients)
}

func (s *WebSocketServiceImpl) BroadcastOverviewUpdate(userID string, payload *models.OverviewUpdatePayload) {
	s.SendToUser(userID, models.MessageTypeOverviewUpdate, payload)
}

func (s *WebSocketServiceImpl) BroadcastReferralUpdate(userID string, payload *models.ReferralUpdatePayload) {
	s.SendToUser(userID, models.MessageTypeReferralUpdate, payload)
}

// BroadcastOverviewUpdateToUser sends overview update with user-specific points to a specific user
func (s *WebSocketServiceImpl) BroadcastOverviewUpdateToUser(ctx context.Context, userID string) error {
	log.Printf("Sending user-specific overview update for user %s", userID)

	activeStats, err := s.homeService.GetActiveUserStats()
	if err != nil {
		return fmt.Errorf("failed to get active user stats: %w", err)
	}

	// Get user-specific points
	var userPoints *models.UserPointsResponse
	points, err := s.homeService.GetUserPoints(userID)
	if err == nil {
		userPoints = points
		log.Printf("Retrieved user points - userID: %s, totalPoints: %d, rank: %d",
			userID, userPoints.TotalPoints, userPoints.Rank)
	} else {
		log.Printf("Failed to get user points, using fallback - userID: %s, error: %v, errorType: %T",
			userID, err, err)

		// Fallback: create a default user points response with 0 points
		userPoints = &models.UserPointsResponse{
			TotalPoints: 0,
			Rank:        0, // Will be calculated based on other users
		}
	}

	payload := &models.OverviewUpdatePayload{
		Stats:      activeStats,
		UserPoints: userPoints,
	}

	log.Printf("Sending user-specific overview update via WebSocket - userID: %s, hasUserPoints: %v",
		userID, userPoints != nil)

	s.SendToUser(userID, models.MessageTypeOverviewUpdate, payload)
	return nil
}
