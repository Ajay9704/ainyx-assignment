package middleware

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/ainyx/user-api/internal/logger"
)

// RequestIDMiddleware injects a unique request ID into each request
func RequestIDMiddleware(c *fiber.Ctx) error {
	// Generate a unique request ID (in a real app, you might use UUID)
	requestID := fmt.Sprintf("%d", time.Now().UnixNano())
	c.Locals("requestid", requestID)
	c.Set("X-Request-ID", requestID)

	return c.Next()
}

// LoggingMiddleware logs request duration and other details
func LoggingMiddleware(c *fiber.Ctx) error {
	start := time.Now()

	// Process request
	err := c.Next()

	// Calculate duration
	duration := time.Since(start)

	// Log the request details
	logger.Logger.Info("request processed",
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.Int("status", c.Response().StatusCode()),
		zap.Duration("duration", duration),
		zap.String("request_id", c.Locals("requestid").(string)),
	)

	return err
}

// RecoveryMiddleware recovers from panics and logs them
func RecoveryMiddleware(c *fiber.Ctx) error {
	defer func() {
		if r := recover(); r != nil {
			logger.Logger.Error("panic recovered",
				zap.Any("panic", r),
				zap.String("method", c.Method()),
				zap.String("path", c.Path()),
				zap.String("request_id", c.Locals("requestid").(string)),
			)

			// Return a generic error response
			c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Internal server error occurred",
			})
		}
	}()

	return c.Next()
}
