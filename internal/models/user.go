package models

import "time"

// Why separate request/response models?
// 1. API models can differ from database models
// 2. We add validation rules (using struct tags)
// 3. Response includes calculated fields like "age"

// CreateUserRequest - Data needed to create a new user
// validate:"required" ensures the field must be provided
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"` // Format: YYYY-MM-DD
}

// UpdateUserRequest - Data needed to update an existing user
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// UserResponse - What we send back to the client
// Includes calculated age field!
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"` // Format: YYYY-MM-DD for JSON
	Age  int    `json:"age"`  // Calculated dynamically - THE KEY REQUIREMENT!
}

// ListUsersResponse - Response for getting multiple users
type ListUsersResponse struct {
	Users      []UserResponse `json:"users"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

// ErrorResponse - Standard error response format
type ErrorResponse struct {
	Error   string                 `json:"error"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// CalculateAge - Utility function to calculate age from date of birth
// Why? This is a core requirement - age must be calculated dynamically
func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	// Adjust if birthday hasn't occurred this year yet
	// Example: If born Dec 25, 1990 and today is Dec 18, 2025
	// Initial age = 2025 - 1990 = 35
	// But birthday hasn't happened yet, so subtract 1 = 34
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}

	return age
}
