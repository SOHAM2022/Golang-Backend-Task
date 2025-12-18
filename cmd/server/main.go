package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/soham/user-api/config"
	"github.com/soham/user-api/internal/handler"
	"github.com/soham/user-api/internal/logger"
	"github.com/soham/user-api/internal/repository"
	"github.com/soham/user-api/internal/routes"
	"github.com/soham/user-api/internal/service"
)

// Why main.go?
// - Entry point of the application
// - Wires all components together (Dependency Injection)
// - Initializes database, logger, services, handlers
// - Starts the HTTP server

func main() {
	// Load .env file (contains database credentials, port, etc.)
	// godotenv loads environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize logger first (so we can log everything else)
	if err := logger.InitLogger(); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync() // Flush logs before exit

	logger.Info("Starting User API server...")

	// Load configuration from environment variables
	cfg := config.LoadConfig()
	logger.Info("Configuration loaded",
		"db_host", cfg.DBHost,
		"db_port", cfg.DBPort,
		"db_name", cfg.DBName,
		"server_port", cfg.ServerPort,
	)

	// Connect to PostgreSQL database
	db, err := cfg.ConnectDB()
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	logger.Info("Database connected successfully")

	// === DEPENDENCY INJECTION PATTERN ===
	// Build layers from bottom to top:
	// Repository (talks to DB) → Service (business logic) → Handler (HTTP)

	// 1. Create repository (database layer)
	userRepo := repository.NewUserRepository(db)

	// 2. Create service (business logic layer)
	userService := service.NewUserService(userRepo)

	// 3. Create handler (HTTP layer)
	userHandler := handler.NewUserHandler(userService)

	// Create Fiber app (HTTP framework)
	app := fiber.New(fiber.Config{
		// Pretty print JSON responses
		JSONEncoder: nil,
		// Custom error handler
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
		// App name (shown in responses)
		AppName: "User API v1.0.0",
	})

	// Setup all routes with middleware
	routes.SetupRoutes(app, userHandler)

	// Graceful shutdown handling
	// Why? Allows server to finish processing requests before shutting down
	go func() {
		// Listen for interrupt signals (Ctrl+C)
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		logger.Info("Shutting down server...")
		if err := app.Shutdown(); err != nil {
			logger.Error("Server shutdown error", "error", err)
		}
	}()

	// Start server
	port := cfg.ServerPort
	logger.Info("Server starting", "port", port)
	fmt.Printf("\n🚀 Server running on http://localhost:%s\n", port)
	fmt.Printf("📚 Health check: http://localhost:%s/health\n", port)
	fmt.Printf("📖 API Base: http://localhost:%s/api/v1\n\n", port)

	// Start listening for HTTP requests
	if err := app.Listen(":" + port); err != nil {
		logger.Error("Failed to start server", "error", err)
		log.Fatalf("Server failed: %v", err)
	}
}
