package models

import (
	"time"
)

// User represents a user entity
type User struct {
	ID   int       `json:"id"`
	Name string    `json:"name"`
	DOB  time.Time `json:"dob"`
}

// UserResponse represents the user response with calculated age
type UserResponse struct {
	ID   int       `json:"id"`
	Name string    `json:"name"`
	DOB  time.Time `json:"dob"`
	Age  int       `json:"age"`
}

// CreateUserRequest represents the request payload for creating a user
type CreateUserRequest struct {
	Name string    `json:"name" validate:"required,min=1"`
	DOB  time.Time `json:"dob" validate:"required"`
}

// UpdateUserRequest represents the request payload for updating a user
type UpdateUserRequest struct {
	Name string    `json:"name" validate:"required,min=1"`
	DOB  time.Time `json:"dob" validate:"required"`
}
