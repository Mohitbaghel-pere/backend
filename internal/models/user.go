package models

import (
	"database/sql"
	"time"
)

type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	APIKey       *string   `json:"api_key,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(email, passwordHash, role string) (*User, error) {
	query := `INSERT INTO users (email, password_hash, role) VALUES (?, ?, ?) RETURNING id, created_at, updated_at`
	user := &User{
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
	}
	err := r.db.QueryRow(query, email, passwordHash, role).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	return user, err
}

func (r *UserRepository) FindByEmail(email string) (*User, error) {
	user := &User{}
	query := `SELECT id, email, password_hash, role, api_key, created_at, updated_at FROM users WHERE email = ?`
	err := r.db.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.APIKey,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (r *UserRepository) UpdateAPIKey(userID int, apiKey string) error {
	query := `UPDATE users SET api_key = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := r.db.Exec(query, apiKey, userID)
	return err
}

func (r *UserRepository) FindByAPIKey(apiKey string) (*User, error) {
	user := &User{}
	query := `SELECT id, email, password_hash, role, api_key, created_at, updated_at FROM users WHERE api_key = ?`
	err := r.db.QueryRow(query, apiKey).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.APIKey,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}


