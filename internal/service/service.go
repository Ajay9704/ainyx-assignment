package service

import (
	"time"

	"github.com/ainyx/user-api/internal/models"
	"github.com/ainyx/user-api/internal/repository"
)

// UserService defines the interface for user business logic
type UserService interface {
	CreateUser(req models.CreateUserRequest) (*models.User, error)
	GetUserByID(id int) (*models.UserResponse, error)
	UpdateUser(id int, req models.UpdateUserRequest) (*models.User, error)
	DeleteUser(id int) error
	CalculateAge(dob time.Time) int
}

// userService implements UserService interface
type userService struct {
	repo repository.UserRepository
}

// NewUserService creates a new instance of UserService
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

// CreateUser creates a new user
func (s *userService) CreateUser(req models.CreateUserRequest) (*models.User, error) {
	// I'm validating the request at the handler level, so I'll just pass the data to the repository
	return s.repo.CreateUser(req.Name, req.DOB)
}

// GetUserByID retrieves a user by ID and calculates their age
func (s *userService) GetUserByID(id int) (*models.UserResponse, error) {
	user, err := s.repo.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, nil // User not found
	}

	// Calculate age dynamically - this is the key requirement
	age := s.CalculateAge(user.DOB)

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB,
		Age:  age,
	}, nil
}

// UpdateUser updates an existing user
func (s *userService) UpdateUser(id int, req models.UpdateUserRequest) (*models.User, error) {
	return s.repo.UpdateUser(id, req.Name, req.DOB)
}

// DeleteUser removes a user
func (s *userService) DeleteUser(id int) error {
	return s.repo.DeleteUser(id)
}

// CalculateAge calculates a person's age based on their date of birth
// This is a critical function that handles leap years and birthday edge cases
func (s *userService) CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	// Adjust age if birthday hasn't occurred this year yet
	// This handles the edge case where someone's birthday is later in the year
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}

	return age
}
