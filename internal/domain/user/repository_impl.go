package user

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
)

// repositoryImpl implements the Repository interface
type repositoryImpl struct {
	repository.BaseRepository
}

// NewRepository creates a new user repository
func NewRepository(db *gorm.DB) Repository {
	return &repositoryImpl{
		BaseRepository: repository.NewBaseRepository(db),
	}
}

// Create creates a new user
func (r *repositoryImpl) Create(ctx context.Context, user *User) error {
	if err := r.WithContext(ctx).Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

// Update updates an existing user
func (r *repositoryImpl) Update(ctx context.Context, user *User) error {
	result := r.WithContext(ctx).Save(user)
	if result.Error != nil {
		return fmt.Errorf("failed to update user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return common.ErrNotFound
	}
	return nil
}

// Delete deletes a user by ID
func (r *repositoryImpl) Delete(ctx context.Context, id string) error {
	result := r.WithContext(ctx).Delete(&User{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return common.ErrNotFound
	}
	return nil
}

// FindByID finds a user by ID
func (r *repositoryImpl) FindByID(ctx context.Context, id string) (*User, error) {
	var user User
	if err := r.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find user by ID: %w", err)
	}
	return &user, nil
}

// FindByEmail finds a user by email
func (r *repositoryImpl) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	if err := r.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}
	return &user, nil
}

// FindByUsername finds a user by username
func (r *repositoryImpl) FindByUsername(ctx context.Context, username string) (*User, error) {
	var user User
	if err := r.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find user by username: %w", err)
	}
	return &user, nil
}

// List returns a paginated list of users with optional filters
func (r *repositoryImpl) List(ctx context.Context, filter UserFilter, params repository.PaginationParams) ([]*User, int64, error) {
	var users []*User
	var total int64

	// Build query with filters
	query := r.WithContext(ctx).Model(&User{})
	query = r.applyFilters(query, filter)

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// Apply pagination
	query = repository.ApplyPagination(query, params)

	// Execute query
	if err := query.Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	return users, total, nil
}

// applyFilters applies filters to the query
func (r *repositoryImpl) applyFilters(query *gorm.DB, filter UserFilter) *gorm.DB {
	if filter.Role != nil {
		query = query.Where("role = ?", *filter.Role)
	}
	if filter.BranchID != nil {
		query = query.Where("branch_id = ?", *filter.BranchID)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + *filter.Search + "%"
		query = query.Where("username LIKE ? OR email LIKE ?", searchPattern, searchPattern)
	}
	return query
}

// ExistsByEmail checks if a user with the given email exists
func (r *repositoryImpl) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	if err := r.WithContext(ctx).Model(&User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}
	return count > 0, nil
}

// ExistsByUsername checks if a user with the given username exists
func (r *repositoryImpl) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var count int64
	if err := r.WithContext(ctx).Model(&User{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check username existence: %w", err)
	}
	return count > 0, nil
}

// UpdatePassword updates a user's password
func (r *repositoryImpl) UpdatePassword(ctx context.Context, userID string, passwordHash string) error {
	result := r.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("password_hash", passwordHash)
	if result.Error != nil {
		return fmt.Errorf("failed to update password: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return common.ErrNotFound
	}
	return nil
}

// CreateRefreshToken stores a refresh token
func (r *repositoryImpl) CreateRefreshToken(ctx context.Context, token *RefreshToken) error {
	if err := r.WithContext(ctx).Create(token).Error; err != nil {
		return fmt.Errorf("failed to create refresh token: %w", err)
	}
	return nil
}

// FindRefreshToken finds a refresh token by token hash
func (r *repositoryImpl) FindRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error) {
	var token RefreshToken
	if err := r.WithContext(ctx).Where("token_hash = ?", tokenHash).First(&token).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find refresh token: %w", err)
	}
	return &token, nil
}

// DeleteRefreshToken deletes a refresh token
func (r *repositoryImpl) DeleteRefreshToken(ctx context.Context, id string) error {
	result := r.WithContext(ctx).Delete(&RefreshToken{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete refresh token: %w", result.Error)
	}
	return nil
}

// DeleteExpiredRefreshTokens deletes all expired refresh tokens
func (r *repositoryImpl) DeleteExpiredRefreshTokens(ctx context.Context) error {
	if err := r.WithContext(ctx).Where("expires_at < ?", time.Now()).Delete(&RefreshToken{}).Error; err != nil {
		return fmt.Errorf("failed to delete expired tokens: %w", err)
	}
	return nil
}

// DeleteUserRefreshTokens deletes all refresh tokens for a user
func (r *repositoryImpl) DeleteUserRefreshTokens(ctx context.Context, userID string) error {
	if err := r.WithContext(ctx).Where("user_id = ?", userID).Delete(&RefreshToken{}).Error; err != nil {
		return fmt.Errorf("failed to delete user refresh tokens: %w", err)
	}
	return nil
}
