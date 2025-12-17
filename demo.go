package main

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"

	"github.com/ainyx/user-api/internal/handler"
	"github.com/ainyx/user-api/internal/logger"
	"github.com/ainyx/user-api/internal/middleware"
	"github.com/ainyx/user-api/internal/models"
	"github.com/ainyx/user-api/internal/service"
)

// In-memory storage for demonstration
var users = make(map[int]*models.User)
var nextID = 1

// Mock repository for demonstration
type mockUserRepository struct{}

func (r *mockUserRepository) CreateUser(name string, dob time.Time) (*models.User, error) {
	user := &models.User{
		ID:   nextID,
		Name: name,
		DOB:  dob,
	}
	users[nextID] = user
	nextID++
	return user, nil
}

func (r *mockUserRepository) GetUserByID(id int) (*models.User, error) {
	user, exists := users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}

func (r *mockUserRepository) UpdateUser(id int, name string, dob time.Time) (*models.User, error) {
	user, exists := users[id]
	if !exists {
		return nil, nil
	}
	user.Name = name
	user.DOB = dob
	return user, nil
}

func (r *mockUserRepository) DeleteUser(id int) error {
	_, exists := users[id]
	if !exists {
		return nil // In real implementation, this would return an error
	}
	delete(users, id)
	return nil
}

func (r *mockUserRepository) ListUsers(limit, offset int) ([]*models.User, error) {
	// Simple implementation for demonstration
	result := make([]*models.User, 0)
	count := 0
	for _, user := range users {
		if count >= offset && len(result) < limit {
			result = append(result, user)
		}
		count++
	}
	return result, nil
}

func main() {
	// Initialize logger
	logger.InitLogger()
	defer logger.SyncLogger()

	logger.Logger.Info("starting user API server in demo mode")

	// Initialize mock repository
	mockRepo := &mockUserRepository{}

	// Initialize service
	userService := service.NewUserService(mockRepo)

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

	// Serve the dashboard
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendFile("./dashboard.html")
	})

	// Setup API routes
	api := app.Group("/api")
	usersGroup := api.Group("/users")

	// User routes
	usersGroup.Post("/", userHandler.CreateUser)
	usersGroup.Get("/:id", userHandler.GetUserByID)
	usersGroup.Put("/:id", userHandler.UpdateUser)
	usersGroup.Delete("/:id", userHandler.DeleteUser)

	// Add a simple health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "OK", "message": "User API server is running"})
	})

	// Start server
	port := ":8080"
	logger.Logger.Info("demo server starting", zap.String("port", port))
	if err := app.Listen(port); err != nil {
		logger.Logger.Fatal("failed to start server", zap.Error(err))
	}
}
