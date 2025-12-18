package handler

import (
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/soham/user-api/internal/logger"
	"github.com/soham/user-api/internal/models"
	"github.com/soham/user-api/internal/service"
)

// Why Handlers?
// - Handle HTTP requests/responses
// - Parse request data
// - Call service layer for business logic
// - Return appropriate HTTP status codes

// UserHandler handles all user-related HTTP endpoints
type UserHandler struct {
	service   service.UserService
	validator *validator.Validate
}

// NewUserHandler creates a new user handler
func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{
		service:   service,
		validator: validator.New(),
	}
}

// CreateUser handles POST /users
// Status 201 = Created
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest

	// Parse JSON body into struct
	if err := c.BodyParser(&req); err != nil {
		logger.Error("Failed to parse request body", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid request body",
		})
	}

	// Validate the request using struct tags
	if err := h.validator.Struct(req); err != nil {
		logger.Error("Validation failed", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "Validation failed",
			Details: h.formatValidationErrors(err),
		})
	}

	// Call service to create user
	user, err := h.service.CreateUser(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Return 201 Created with the new user
	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetUserByID handles GET /users/:id
// Status 200 = OK
// Status 404 = Not Found
func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	// Get ID from URL parameter
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid user ID",
		})
	}

	// Call service to get user
	user, err := h.service.GetUserByID(c.Context(), int32(id))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
				Error: "User not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Return 200 OK with user data (including calculated age!)
	return c.Status(fiber.StatusOK).JSON(user)
}

// ListUsers handles GET /users
// Query params: ?page=1&page_size=10
// Status 200 = OK
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	// Parse query parameters with defaults
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 10)

	// Call service to get paginated users
	response, err := h.service.ListUsers(c.Context(), page, pageSize)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Return 200 OK with list of users (all with calculated ages!)
	return c.Status(fiber.StatusOK).JSON(response)
}

// UpdateUser handles PUT /users/:id
// Status 200 = OK
// Status 404 = Not Found
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	// Get ID from URL
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid user ID",
		})
	}

	var req models.UpdateUserRequest

	// Parse JSON body
	if err := c.BodyParser(&req); err != nil {
		logger.Error("Failed to parse request body", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid request body",
		})
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		logger.Error("Validation failed", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "Validation failed",
			Details: h.formatValidationErrors(err),
		})
	}

	// Call service to update user
	user, err := h.service.UpdateUser(c.Context(), int32(id), req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
				Error: "User not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Return 200 OK with updated user
	return c.Status(fiber.StatusOK).JSON(user)
}

// DeleteUser handles DELETE /users/:id
// Status 204 = No Content (success, no body returned)
// Status 404 = Not Found
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	// Get ID from URL
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid user ID",
		})
	}

	// Call service to delete user
	err = h.service.DeleteUser(c.Context(), int32(id))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
				Error: "User not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	// Return 204 No Content (as per requirements!)
	return c.SendStatus(fiber.StatusNoContent)
}

// formatValidationErrors converts validator errors to a readable format
// Example: "name is required", "dob must be in format YYYY-MM-DD"
func (h *UserHandler) formatValidationErrors(err error) map[string]interface{} {
	errors := make(map[string]interface{})
	
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			field := strings.ToLower(e.Field())
			switch e.Tag() {
			case "required":
				errors[field] = "This field is required"
			case "min":
				errors[field] = "This field is too short"
			case "max":
				errors[field] = "This field is too long"
			case "datetime":
				errors[field] = "Must be in format YYYY-MM-DD"
			default:
				errors[field] = "Invalid value"
			}
		}
	}
	
	return errors
}
