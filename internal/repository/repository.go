package repository

import (
	"database/sql"
	"time"

	"github.com/ainyx/user-api/internal/models"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	CreateUser(name string, dob time.Time) (*models.User, error)
	GetUserByID(id int) (*models.User, error)
	UpdateUser(id int, name string, dob time.Time) (*models.User, error)
	DeleteUser(id int) error
	ListUsers(limit, offset int) ([]*models.User, error)
}

// userRepository implements UserRepository interface
type userRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new instance of UserRepository
func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

// CreateUser inserts a new user into the database
func (r *userRepository) CreateUser(name string, dob time.Time) (*models.User, error) {
	user := &models.User{}
	query := `INSERT INTO users (name, dob) VALUES ($1, $2) RETURNING id, name, dob`
	err := r.db.QueryRow(query, name, dob).Scan(&user.ID, &user.Name, &user.DOB)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// GetUserByID retrieves a user by their ID
func (r *userRepository) GetUserByID(id int) (*models.User, error) {
	user := &models.User{}
	query := `SELECT id, name, dob FROM users WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.DOB)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User not found
		}
		return nil, err
	}
	return user, nil
}

// UpdateUser updates an existing user
func (r *userRepository) UpdateUser(id int, name string, dob time.Time) (*models.User, error) {
	user := &models.User{}
	query := `UPDATE users SET name = $2, dob = $3 WHERE id = $1 RETURNING id, name, dob`
	err := r.db.QueryRow(query, id, name, dob).Scan(&user.ID, &user.Name, &user.DOB)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User not found
		}
		return nil, err
	}
	return user, nil
}

// DeleteUser removes a user from the database
func (r *userRepository) DeleteUser(id int) error {
	query := `DELETE FROM users WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows // User not found
	}

	return nil
}

// ListUsers retrieves a list of users with pagination
func (r *userRepository) ListUsers(limit, offset int) ([]*models.User, error) {
	query := `SELECT id, name, dob FROM users ORDER BY id LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []*models.User{}
	for rows.Next() {
		user := &models.User{}
		err := rows.Scan(&user.ID, &user.Name, &user.DOB)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}
