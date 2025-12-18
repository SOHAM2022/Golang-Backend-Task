package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/soham/user-api/db/sqlc"
	"github.com/soham/user-api/internal/logger"
	"github.com/soham/user-api/internal/models"
	"github.com/soham/user-api/internal/repository"
)

// Why Service Layer?
// - Contains business logic (age calculation!)
// - Sits between handlers (HTTP) and repository (database)
// - Converts database models to API models

// UserService defines business operations for users
type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error)
	GetUserByID(ctx context.Context, id int32) (*models.UserResponse, error)
	ListUsers(ctx context.Context, page, pageSize int) (*models.ListUsersResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService creates a new user service
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

// CreateUser creates a new user
func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error) {
	// Parse the date string into a time.Time object
	// Layout "2006-01-02" is Go's reference format for YYYY-MM-DD
	// Why 2006-01-02? It's Go's way: Mon Jan 2 15:04:05 MST 2006 (1/2 3:4:5 6 7)
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		logger.Error("Invalid date format", "dob", req.DOB, "error", err)
		return nil, fmt.Errorf("invalid date format, expected YYYY-MM-DD")
	}

	// Validate: DOB cannot be in the future
	if dob.After(time.Now()) {
		return nil, fmt.Errorf("date of birth cannot be in the future")
	}

	// Call repository to save to database
	user, err := s.repo.CreateUser(ctx, req.Name, dob)
	if err != nil {
		logger.Error("Failed to create user", "error", err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	logger.Info("User created successfully", "userId", user.ID, "name", user.Name)

	// Convert database model to API response model
	return s.toUserResponse(user), nil
}

// GetUserByID retrieves a user by ID
func (s *userService) GetUserByID(ctx context.Context, id int32) (*models.UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		logger.Error("Failed to get user", "userId", id, "error", err)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return s.toUserResponse(user), nil
}

// ListUsers retrieves a paginated list of users
func (s *userService) ListUsers(ctx context.Context, page, pageSize int) (*models.ListUsersResponse, error) {
	// Default values for pagination
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10 // Default page size
	}

	// Calculate offset for SQL query
	// Example: Page 2, PageSize 10 → offset = (2-1) * 10 = 10
	offset := (page - 1) * pageSize

	// Get users from database
	users, err := s.repo.ListUsers(ctx, int32(pageSize), int32(offset))
	if err != nil {
		logger.Error("Failed to list users", "error", err)
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	// Get total count for pagination metadata
	total, err := s.repo.CountUsers(ctx)
	if err != nil {
		logger.Error("Failed to count users", "error", err)
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	// Convert all users to response format (with age!)
	userResponses := make([]models.UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = *s.toUserResponse(&user)
	}

	// Calculate total pages
	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

	return &models.ListUsersResponse{
		Users:      userResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// UpdateUser updates an existing user
func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error) {
	// Parse date
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		logger.Error("Invalid date format", "dob", req.DOB, "error", err)
		return nil, fmt.Errorf("invalid date format, expected YYYY-MM-DD")
	}

	// Validate DOB
	if dob.After(time.Now()) {
		return nil, fmt.Errorf("date of birth cannot be in the future")
	}

	// Update in database
	user, err := s.repo.UpdateUser(ctx, id, req.Name, dob)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		logger.Error("Failed to update user", "userId", id, "error", err)
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	logger.Info("User updated successfully", "userId", user.ID)

	return s.toUserResponse(user), nil
}

// DeleteUser deletes a user
func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	err := s.repo.DeleteUser(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user not found")
		}
		logger.Error("Failed to delete user", "userId", id, "error", err)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	logger.Info("User deleted successfully", "userId", id)
	return nil
}

// toUserResponse converts a database User to an API UserResponse
// THIS IS THE KEY METHOD - It calculates age dynamically!
func (s *userService) toUserResponse(user *sqlc.User) *models.UserResponse {
	// Calculate age using Go's time package
	age := models.CalculateAge(user.Dob)

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"), // Convert time.Time to string
		Age:  age,                             // Dynamic age calculation!
	}
}
