package main

import (
	"context"
	api "gameAPI/Routes"
	"gameAPI/config"
	"gameAPI/db"
	"gameAPI/middleware"
	"gameAPI/services"
	"gameAPI/utils"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	config.Init()

	// Create root context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Setup graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	r := gin.Default()

	// Register logger middleware first
	r.Use(middleware.LoggerMiddleware())

	// Register Game
	services.InitGameEngines()

	// Register rate limiting middleware
	//r.Use(middleware.SlidingWindowRateLimit())

	// Connect to MongoDB
	client, err := db.Connect()

	if err != nil {
		utils.Fatal("Failed to connect to MongoDB:", err)
	}

	// Ensure proper client disconnection with context
	defer func() {
		disconnectCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := client.Disconnect(disconnectCtx); err != nil {
			utils.Error("Error disconnecting from MongoDB:", err)
		}
	}()

	// Initialize service container
	database := client.Database(config.AppConfig.DBName)
	serviceContainer := services.NewServiceContainer(database)

	// Initialize change stream service with services from container
	changeStreamService := services.NewChangeStreamService(
		serviceContainer.WebSocketService,
		serviceContainer.HomeService,
		serviceContainer.ReferralService,
		serviceContainer.LeaderboardService,
		serviceContainer.UserRepo,
		serviceContainer.ReferralRepo,
		serviceContainer.LeaderboardRepo,
		serviceContainer.GameRepo,
		zap.NewExample(),
	)

	// Start change stream monitoring with root context
	if err := changeStreamService.Start(ctx); err != nil {
		utils.Error("Failed to start change stream service:", err)
	} else {
		utils.Info("Change stream service started successfully")
	}

	// Create indexes with timeout
	indexCtx, indexCancel := context.WithTimeout(ctx, 30*time.Second)
	if err := db.CreateIndexes(indexCtx); err != nil {
		utils.Fatal("Failed to create indexes:", err)
	}
	indexCancel()

	// Middleware to inject mongo client into context
	r.Use(func(c *gin.Context) {
		c.Set("mongoClient", client)
		c.Next()
	})

	apiGroup := r.Group("/api")
	protected := apiGroup.Group("v1")
	protected.Use(middleware.AuthMiddleware())
	api.RegisterHomeRoutes(protected.Group("/home"), serviceContainer)
	api.RegisterGamesRoutes(protected.Group("/games"), serviceContainer)
	api.RegisterReferralRoutes(protected.Group("/referral"), serviceContainer)

	// Register WebSocket routes and admin task routes(handles authentication internally)
	api.RegisterWebSocketRoutes(apiGroup.Group("/api/v1"), serviceContainer)

	// Create server with timeouts
	srv := &http.Server{
		Addr:         ":" + config.AppConfig.Port,
		Handler:      r,
		ReadTimeout:  30 * time.Second,  // Increased from 15s
		WriteTimeout: 30 * time.Second,  // Increased from 15s
		IdleTimeout:  120 * time.Second, // Increased from 60s
	}

	// Start server in goroutine
	go func() {
		utils.Info("Server running on port", 8080)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Fatal("Server failed:", err)
		}
	}()

	// Wait for interrupt signal
	<-quit
	utils.Info("Shutting down server...")

	// Cancel root context
	cancel()

	// Shutdown server with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		utils.Fatal("Server forced to shutdown:", err)
	}

	utils.Info("Server exited properly")
}
