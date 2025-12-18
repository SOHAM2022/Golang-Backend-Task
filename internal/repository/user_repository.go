package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/soham/user-api/db/sqlc"
)

// Why Repository Pattern?
// - Separates database logic from business logic
// - Makes testing easier (can mock this interface)
// - Single place for all database operations

// UserRepository defines the interface for user data operations
// Interface = contract that any implementation must follow
type UserRepository interface {
	CreateUser(ctx context.Context, name string, dob time.Time) (*sqlc.User, error)
	GetUserByID(ctx context.Context, id int32) (*sqlc.User, error)
	ListUsers(ctx context.Context, limit, offset int32) ([]sqlc.User, error)
	UpdateUser(ctx context.Context, id int32, name string, dob time.Time) (*sqlc.User, error)
	DeleteUser(ctx context.Context, id int32) error
	CountUsers(ctx context.Context) (int64, error)
}

// userRepository is the concrete implementation
// It wraps the SQLC queries
type userRepository struct {
	queries *sqlc.Queries
}

// NewUserRepository creates a new user repository
// db *sql.DB is the database connection
func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{
		queries: sqlc.New(db),
	}
}

// CreateUser inserts a new user into the database
// ctx context.Context allows request cancellation/timeout
func (r *userRepository) CreateUser(ctx context.Context, name string, dob time.Time) (*sqlc.User, error) {
	user, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID retrieves a user by their ID
func (r *userRepository) GetUserByID(ctx context.Context, id int32) (*sqlc.User, error) {
	user, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ListUsers retrieves a paginated list of users
// limit = how many users to return
// offset = how many to skip (for pagination)
func (r *userRepository) ListUsers(ctx context.Context, limit, offset int32) ([]sqlc.User, error) {
	return r.queries.ListUsers(ctx, sqlc.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
}

// UpdateUser updates an existing user's information
func (r *userRepository) UpdateUser(ctx context.Context, id int32, name string, dob time.Time) (*sqlc.User, error) {
	user, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// DeleteUser removes a user from the database
func (r *userRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}

// CountUsers returns the total number of users
// Used for pagination (total pages calculation)
func (r *userRepository) CountUsers(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}
