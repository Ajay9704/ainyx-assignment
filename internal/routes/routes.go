package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ainyx/user-api/internal/handler"
)

// SetupRoutes registers all API routes
func SetupRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	// API group
	api := app.Group("/api")

	// Users group
	users := api.Group("/users")

	// User routes
	users.Post("/", userHandler.CreateUser)
	users.Get("/:id", userHandler.GetUserByID)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)
}
