package models

import (
	"time"
)

// WebSocket message types
const (
	MessageTypeOverviewUpdate = "overview_update"
	MessageTypeReferralUpdate = "referral_update"
	MessageTypeAuth           = "auth"
	MessageTypeError          = "error"
	MessageTypePing           = "ping"
	MessageTypePong           = "pong"
)

// WebSocketMessage represents a generic WebSocket message
type WebSocketMessage struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// OverviewUpdatePayload represents the payload for overview updates
type OverviewUpdatePayload struct {
	Stats       *ActiveUserStats    `json:"stats"`
	Leaderboard []UserSummary       `json:"leaderboard"`
	UserPoints  *UserPointsResponse `json:"userPoints,omitempty"`
}

// ReferralUpdatePayload represents the payload for referral updates
type ReferralUpdatePayload struct {
	DirectCount   int    `json:"directCount"`
	IndirectCount int    `json:"indirectCount"`
	ReferralCode  string `json:"referralCode"`
}

// AuthPayload represents authentication payload
type AuthPayload struct {
	Token string `json:"token"`
}

// ErrorPayload represents error payload
type ErrorPayload struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// WebSocketClient represents a connected WebSocket client
type WebSocketClient struct {
	ID     string
	UserID string
	Send   chan []byte
	Hub    *WebSocketHub
}

// WebSocketHub manages all WebSocket connections
type WebSocketHub struct {
	Clients    map[*WebSocketClient]bool
	Broadcast  chan []byte
	Register   chan *WebSocketClient
	Unregister chan *WebSocketClient
}
