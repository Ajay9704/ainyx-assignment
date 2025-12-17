package handler

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/ainyx/user-api/internal/logger"
	"github.com/ainyx/user-api/internal/models"
	"github.com/ainyx/user-api/internal/service"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	userService service.UserService
	validate    *validator.Validate
}

// NewUserHandler creates a new UserHandler instance
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
		validate:    validator.New(),
	}
}

// CreateUser handles POST /users endpoint
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	logger.Logger.Info("user creation request received")

	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		logger.Logger.Error("failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate the request
	if err := h.validate.Struct(req); err != nil {
		logger.Logger.Error("validation failed for user creation", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	user, err := h.userService.CreateUser(req)
	if err != nil {
		logger.Logger.Error("failed to create user", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create user",
		})
	}

	logger.Logger.Info("user created successfully", zap.Int("user_id", user.ID))
	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUserByID handles GET /users/:id endpoint
func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		logger.Logger.Error("invalid user ID format", zap.String("id", idParam))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	logger.Logger.Info("fetching user by ID", zap.Int("user_id", id))

	user, err := h.userService.GetUserByID(id)
	if err != nil {
		logger.Logger.Error("failed to fetch user", zap.Error(err), zap.Int("user_id", id))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch user",
		})
	}

	if user == nil {
		logger.Logger.Warn("user not found", zap.Int("user_id", id))
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	logger.Logger.Info("user fetched successfully", zap.Int("user_id", user.ID))
	return c.JSON(user)
}

// UpdateUser handles PUT /users/:id endpoint
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		logger.Logger.Error("invalid user ID format", zap.String("id", idParam))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	logger.Logger.Info("updating user", zap.Int("user_id", id))

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		logger.Logger.Error("failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate the request
	if err := h.validate.Struct(req); err != nil {
		logger.Logger.Error("validation failed for user update", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	user, err := h.userService.UpdateUser(id, req)
	if err != nil {
		logger.Logger.Error("failed to update user", zap.Error(err), zap.Int("user_id", id))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update user",
		})
	}

	if user == nil {
		logger.Logger.Warn("user not found for update", zap.Int("user_id", id))
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	logger.Logger.Info("user updated successfully", zap.Int("user_id", user.ID))
	return c.JSON(user)
}

// DeleteUser handles DELETE /users/:id endpoint
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		logger.Logger.Error("invalid user ID format", zap.String("id", idParam))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	logger.Logger.Info("deleting user", zap.Int("user_id", id))

	err = h.userService.DeleteUser(id)
	if err != nil {
		logger.Logger.Error("failed to delete user", zap.Error(err), zap.Int("user_id", id))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete user",
		})
	}

	logger.Logger.Info("user deleted successfully", zap.Int("user_id", id))
	return c.JSON(fiber.Map{
		"message": "user deleted successfully",
	})
}
