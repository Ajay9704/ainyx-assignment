package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"

	"github.com/ainyx/user-api/config"
	"github.com/ainyx/user-api/db"
	"github.com/ainyx/user-api/internal/handler"
	"github.com/ainyx/user-api/internal/logger"
	"github.com/ainyx/user-api/internal/middleware"
	"github.com/ainyx/user-api/internal/repository"
	"github.com/ainyx/user-api/internal/routes"
	"github.com/ainyx/user-api/internal/service"
)

func main() {
	// Initialize logger
	logger.InitLogger()
	defer logger.SyncLogger()

	logger.Logger.Info("starting user API server")

	// Load configuration
	cfg := config.LoadConfig()

	// Connect to database
	database, err := db.ConnectDB(cfg)
	if err != nil {
		logger.Logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer database.Close()

	logger.Logger.Info("connected to database successfully")

	// Initialize repository
	userRepo := repository.NewUserRepository(database)

	// Initialize service
	userService := service.NewUserService(userRepo)

	// Initialize handler
	userHandler := handler.NewUserHandler(userService)

	// Create Fiber app
	app := fiber.New()

	// Middleware
	app.Use(recover.New()) // Fiber's built-in recovery middleware
	app.Use(cors.New())    // Enable CORS for all routes
	app.Use(middleware.RequestIDMiddleware)
	app.Use(middleware.LoggingMiddleware)
	app.Use(middleware.RecoveryMiddleware)

	// Setup routes
	routes.SetupRoutes(app, userHandler)

	// Graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		_ = <-c
		logger.Logger.Info("shutting down server gracefully")
		_ = app.Shutdown()
	}()

	// Start server
	port := ":8080"
	logger.Logger.Info("server starting", zap.String("port", port))
	if err := app.Listen(port); err != nil {
		logger.Logger.Fatal("failed to start server", zap.Error(err))
	}
}
