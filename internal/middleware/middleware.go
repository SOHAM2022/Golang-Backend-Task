package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/soham/user-api/internal/logger"
)

// Why Middleware?
// - Code that runs BEFORE/AFTER every request
// - Adds request ID for tracking
// - Logs request duration for monitoring
// - Can be chained together

// RequestID middleware adds a unique ID to each request
// Why? Helps track requests across logs (debugging, monitoring)
// The ID is added to response headers so clients can reference it
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Generate a unique UUID for this request
		requestID := uuid.New().String()

		// Store in context so other parts of the app can access it
		c.Locals("requestId", requestID)

		// Add to response headers (bonus requirement!)
		c.Set("X-Request-ID", requestID)

		// Continue to next middleware/handler
		return c.Next()
	}
}

// RequestLogger middleware logs each request with duration
// Why? Monitor API performance, debug issues
// Logs: method, path, status, duration, requestId
func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Record start time
		start := time.Now()

		// Get request ID from context
		requestID, _ := c.Locals("requestId").(string)

		// Log incoming request
		logger.Info("Incoming request",
			"requestId", requestID,
			"method", c.Method(),
			"path", c.Path(),
			"ip", c.IP(),
		)

		// Process request (call next middleware/handler)
		err := c.Next()

		// Calculate duration
		duration := time.Since(start)

		// Log request completion with duration (bonus requirement!)
		logger.Info("Request completed",
			"requestId", requestID,
			"method", c.Method(),
			"path", c.Path(),
			"status", c.Response().StatusCode(),
			"duration_ms", duration.Milliseconds(),
		)

		return err
	}
}

// CORS middleware (optional but good practice)
// Why? Allows frontend apps from different domains to call our API
func CORS() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
		c.Set("Access-Control-Expose-Headers", "X-Request-ID")

		// Handle preflight requests
		if c.Method() == "OPTIONS" {
			return c.SendStatus(fiber.StatusNoContent)
		}

		return c.Next()
	}
}

// Recovery middleware (optional but important!)
// Why? Catches panics and returns 500 instead of crashing the server
func Recovery() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				requestID, _ := c.Locals("requestId").(string)
				logger.Error("Panic recovered",
					"requestId", requestID,
					"error", r,
					"path", c.Path(),
				)
				c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Internal server error",
				})
			}
		}()
		return c.Next()
	}
}
