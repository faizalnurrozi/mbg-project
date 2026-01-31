package user

import (
	"context"

	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// Repository defines the interface for user data access
type Repository interface {
	repository.BaseRepository

	// Create creates a new user
	Create(ctx context.Context, user *User) error

	// Update updates an existing user
	Update(ctx context.Context, user *User) error

	// Delete deletes a user by ID
	Delete(ctx context.Context, id string) error

	// FindByID finds a user by ID
	FindByID(ctx context.Context, id string) (*User, error)

	// FindByEmail finds a user by email
	FindByEmail(ctx context.Context, email string) (*User, error)

	// FindByUsername finds a user by username
	FindByUsername(ctx context.Context, username string) (*User, error)

	// List returns a paginated list of users with optional filters
	List(ctx context.Context, filter UserFilter, params repository.PaginationParams) ([]*User, int64, error)

	// ExistsByEmail checks if a user with the given email exists
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// ExistsByUsername checks if a user with the given username exists
	ExistsByUsername(ctx context.Context, username string) (bool, error)

	// UpdatePassword updates a user's password
	UpdatePassword(ctx context.Context, userID string, passwordHash string) error

	// CreateRefreshToken stores a refresh token
	CreateRefreshToken(ctx context.Context, token *RefreshToken) error

	// FindRefreshToken finds a refresh token by token hash
	FindRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error)

	// DeleteRefreshToken deletes a refresh token
	DeleteRefreshToken(ctx context.Context, id string) error

	// DeleteExpiredRefreshTokens deletes all expired refresh tokens
	DeleteExpiredRefreshTokens(ctx context.Context) error

	// DeleteUserRefreshTokens deletes all refresh tokens for a user
	DeleteUserRefreshTokens(ctx context.Context, userID string) error
}
