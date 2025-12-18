package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/soham/user-api/internal/handler"
	"github.com/soham/user-api/internal/middleware"
)

// Why Routes?
// - Central place to define all API endpoints
// - Maps HTTP methods + paths to handler functions
// - Applies middleware to routes

// SetupRoutes configures all application routes
func SetupRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	// Apply global middleware to all routes
	// Order matters! Recovery -> RequestID -> Logger -> CORS
	app.Use(middleware.Recovery())  // Catch panics
	app.Use(middleware.RequestID()) // Add request ID
	app.Use(middleware.RequestLogger()) // Log requests with duration
	app.Use(middleware.CORS()) // Enable CORS

	// Health check endpoint (optional but good practice)
	// GET /health - Check if server is running
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"message": "User API is running",
		})
	})

	// API version 1 routes (good practice to version APIs)
	api := app.Group("/api/v1")

	// User routes - all 5 required endpoints
	users := api.Group("/users")
	
	// POST /api/v1/users - Create new user
	users.Post("/", userHandler.CreateUser)
	
	// GET /api/v1/users - List all users (with pagination)
	users.Get("/", userHandler.ListUsers)
	
	// GET /api/v1/users/:id - Get user by ID (with calculated age!)
	users.Get("/:id", userHandler.GetUserByID)
	
	// PUT /api/v1/users/:id - Update user
	users.Put("/:id", userHandler.UpdateUser)
	
	// DELETE /api/v1/users/:id - Delete user
	users.Delete("/:id", userHandler.DeleteUser)

	// 404 handler for undefined routes
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Route not found",
			"path": c.Path(),
		})
	})
}
