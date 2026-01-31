package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
	"github.com/faizalnurrozi/mbg-project/pkg/cache"
	"github.com/faizalnurrozi/mbg-project/pkg/jwt"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
	"github.com/faizalnurrozi/mbg-project/pkg/password"
)

// Service defines the user service interface
type Service interface {
	// Register registers a new user
	Register(ctx context.Context, input RegisterInput) (*User, error)

	// Login authenticates a user and returns tokens
	Login(ctx context.Context, input LoginInput) (*TokenPair, *User, error)

	// RefreshToken generates new tokens using a refresh token
	RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error)

	// Logout invalidates a user's refresh tokens
	Logout(ctx context.Context, userID string) error

	// GetUserByID retrieves a user by ID
	GetUserByID(ctx context.Context, id string) (*User, error)

	// GetUserByEmail retrieves a user by email
	GetUserByEmail(ctx context.Context, email string) (*User, error)

	// GetUserByUsername retrieves a user by username
	GetUserByUsername(ctx context.Context, username string) (*User, error)

	// CreateUser creates a new user (admin function)
	CreateUser(ctx context.Context, input CreateUserInput) (*User, error)

	// UpdateUser updates a user's information
	UpdateUser(ctx context.Context, id string, input UpdateUserInput) (*User, error)

	// DeleteUser deletes a user
	DeleteUser(ctx context.Context, id string) error

	// ListUsers returns a paginated list of users
	ListUsers(ctx context.Context, filter UserFilter, page, pageSize int) ([]*User, int64, error)

	// ChangePassword changes a user's password
	ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error
}

// serviceImpl implements the Service interface
type serviceImpl struct {
	repo       Repository
	jwtManager *jwt.Manager
	cache      *cache.Cache
	logger     logger.Logger
}

// NewService creates a new user service
func NewService(repo Repository, jwtManager *jwt.Manager, cache *cache.Cache, logger logger.Logger) Service {
	return &serviceImpl{
		repo:       repo,
		jwtManager: jwtManager,
		cache:      cache,
		logger:     logger,
	}
}

// Register registers a new user
func (s *serviceImpl) Register(ctx context.Context, input RegisterInput) (*User, error) {
	// Validate input
	if !password.IsValidPassword(input.Password) {
		return nil, common.ValidationError("password must be at least 8 characters", "password")
	}

	// Check if username already exists
	exists, err := s.repo.ExistsByUsername(ctx, input.Username)
	if err != nil {
		return nil, common.InternalError("failed to check username", err)
	}
	if exists {
		return nil, common.ConflictError("username already exists")
	}

	// Check if email already exists
	exists, err = s.repo.ExistsByEmail(ctx, input.Email)
	if err != nil {
		return nil, common.InternalError("failed to check email", err)
	}
	if exists {
		return nil, common.ConflictError("email already exists")
	}

	// Hash password
	passwordHash, err := password.Hash(input.Password)
	if err != nil {
		return nil, common.InternalError("failed to hash password", err)
	}

	// Create user
	user := &User{
		ID:           uuid.New().String(),
		Username:     input.Username,
		Email:        input.Email,
		PasswordHash: passwordHash,
		Role:         string(RoleUser), // Default role
		BranchID:     input.BranchID,
		IsActive:     true,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, common.InternalError("failed to create user", err)
	}

	s.logger.Info(ctx, "user registered successfully", "user_id", user.ID, "username", user.Username)
	return user, nil
}

// Login authenticates a user and returns tokens
func (s *serviceImpl) Login(ctx context.Context, input LoginInput) (*TokenPair, *User, error) {
	// Find user by username
	user, err := s.repo.FindByUsername(ctx, input.Username)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, nil, common.UnauthorizedError("invalid credentials")
		}
		return nil, nil, common.InternalError("failed to find user", err)
	}

	// Check if user is active
	if !user.IsActive {
		return nil, nil, common.ForbiddenError("user account is inactive")
	}

	// Verify password
	if err := password.Verify(input.Password, user.PasswordHash); err != nil {
		return nil, nil, common.UnauthorizedError("invalid credentials")
	}

	// Generate tokens
	branchID := ""
	if user.BranchID != nil {
		branchID = *user.BranchID
	}

	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(
		user.ID,
		user.Username,
		user.Email,
		user.Role,
		branchID,
	)
	if err != nil {
		return nil, nil, common.InternalError("failed to generate tokens", err)
	}

	// Store refresh token in database
	refreshTokenHash := hashToken(refreshToken)
	refreshTokenRecord := &RefreshToken{
		ID:        uuid.New().String(),
		UserID:    user.ID,
		TokenHash: refreshTokenHash,
		ExpiresAt: time.Now().Add(s.jwtManager.GetTokenExpiry(jwt.RefreshToken)),
	}

	if err := s.repo.CreateRefreshToken(ctx, refreshTokenRecord); err != nil {
		s.logger.Error(ctx, "failed to store refresh token", "error", err)
		// Don't fail the login, token generation succeeded
	}

	// Clean up expired tokens in background
	go func() {
		_ = s.repo.DeleteExpiredRefreshTokens(context.Background())
	}()

	s.logger.Info(ctx, "user logged in successfully", "user_id", user.ID, "username", user.Username)

	tokenPair := &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.jwtManager.GetTokenExpiry(jwt.AccessToken).Seconds()),
	}

	return tokenPair, user, nil
}

// RefreshToken generates new tokens using a refresh token
func (s *serviceImpl) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
	// Hash the token
	tokenHash := hashToken(refreshToken)

	// Find refresh token in database
	tokenRecord, err := s.repo.FindRefreshToken(ctx, tokenHash)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.UnauthorizedError("invalid refresh token")
		}
		return nil, common.InternalError("failed to find refresh token", err)
	}

	// Check if token is expired
	if tokenRecord.IsExpired() {
		_ = s.repo.DeleteRefreshToken(ctx, tokenRecord.ID)
		return nil, common.UnauthorizedError("refresh token expired")
	}

	// Get user
	user, err := s.repo.FindByID(ctx, tokenRecord.UserID)
	if err != nil {
		return nil, common.InternalError("failed to find user", err)
	}

	// Check if user is active
	if !user.IsActive {
		return nil, common.ForbiddenError("user account is inactive")
	}

	// Generate new tokens
	branchID := ""
	if user.BranchID != nil {
		branchID = *user.BranchID
	}

	accessToken, newRefreshToken, err := s.jwtManager.GenerateTokenPair(
		user.ID,
		user.Username,
		user.Email,
		user.Role,
		branchID,
	)
	if err != nil {
		return nil, common.InternalError("failed to generate tokens", err)
	}

	// Delete old refresh token
	_ = s.repo.DeleteRefreshToken(ctx, tokenRecord.ID)

	// Store new refresh token
	newRefreshTokenHash := hashToken(newRefreshToken)
	newTokenRecord := &RefreshToken{
		ID:        uuid.New().String(),
		UserID:    user.ID,
		TokenHash: newRefreshTokenHash,
		ExpiresAt: time.Now().Add(s.jwtManager.GetTokenExpiry(jwt.RefreshToken)),
	}

	if err := s.repo.CreateRefreshToken(ctx, newTokenRecord); err != nil {
		s.logger.Error(ctx, "failed to store new refresh token", "error", err)
	}

	s.logger.Info(ctx, "refresh token used successfully", "user_id", user.ID)

	tokenPair := &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(s.jwtManager.GetTokenExpiry(jwt.AccessToken).Seconds()),
	}

	return tokenPair, nil
}

// Logout invalidates a user's refresh tokens
func (s *serviceImpl) Logout(ctx context.Context, userID string) error {
	if err := s.repo.DeleteUserRefreshTokens(ctx, userID); err != nil {
		return common.InternalError("failed to logout user", err)
	}

	s.logger.Info(ctx, "user logged out successfully", "user_id", userID)
	return nil
}

// GetUserByID retrieves a user by ID
func (s *serviceImpl) GetUserByID(ctx context.Context, id string) (*User, error) {
	// Try cache first
	cacheKey := fmt.Sprintf("user:%s", id)
	var user User
	if err := s.cache.Get(ctx, cacheKey, &user); err == nil {
		return &user, nil
	}

	// Fetch from database
	userPtr, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("user", id)
		}
		return nil, common.InternalError("failed to get user", err)
	}

	// Cache the result
	_ = s.cache.SetWithTTL(ctx, cacheKey, userPtr, 5*time.Minute)

	return userPtr, nil
}

// GetUserByEmail retrieves a user by email
func (s *serviceImpl) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("user", email)
		}
		return nil, common.InternalError("failed to get user", err)
	}
	return user, nil
}

// GetUserByUsername retrieves a user by username
func (s *serviceImpl) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	user, err := s.repo.FindByUsername(ctx, username)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("user", username)
		}
		return nil, common.InternalError("failed to get user", err)
	}
	return user, nil
}

// CreateUser creates a new user (admin function)
func (s *serviceImpl) CreateUser(ctx context.Context, input CreateUserInput) (*User, error) {
	// Validate role
	if !IsValidRole(input.Role) {
		return nil, common.ValidationError("invalid role", "role")
	}

	// Validate password
	if !password.IsValidPassword(input.Password) {
		return nil, common.ValidationError("password must be at least 8 characters", "password")
	}

	// Check duplicates
	exists, err := s.repo.ExistsByUsername(ctx, input.Username)
	if err != nil {
		return nil, common.InternalError("failed to check username", err)
	}
	if exists {
		return nil, common.ConflictError("username already exists")
	}

	exists, err = s.repo.ExistsByEmail(ctx, input.Email)
	if err != nil {
		return nil, common.InternalError("failed to check email", err)
	}
	if exists {
		return nil, common.ConflictError("email already exists")
	}

	// Hash password
	passwordHash, err := password.Hash(input.Password)
	if err != nil {
		return nil, common.InternalError("failed to hash password", err)
	}

	// Create user
	user := &User{
		ID:           uuid.New().String(),
		Username:     input.Username,
		Email:        input.Email,
		PasswordHash: passwordHash,
		Role:         input.Role,
		BranchID:     input.BranchID,
		IsActive:     true,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, common.InternalError("failed to create user", err)
	}

	s.logger.Info(ctx, "user created", "user_id", user.ID, "username", user.Username, "role", user.Role)
	return user, nil
}

// UpdateUser updates a user's information
func (s *serviceImpl) UpdateUser(ctx context.Context, id string, input UpdateUserInput) (*User, error) {
	// Get existing user
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == common.ErrNotFound {
			return nil, common.NotFoundError("user", id)
		}
		return nil, common.InternalError("failed to find user", err)
	}

	// Update fields
	if input.Username != nil {
		// Check if new username is taken
		if *input.Username != user.Username {
			exists, err := s.repo.ExistsByUsername(ctx, *input.Username)
			if err != nil {
				return nil, common.InternalError("failed to check username", err)
			}
			if exists {
				return nil, common.ConflictError("username already exists")
			}
		}
		user.Username = *input.Username
	}

	if input.Email != nil {
		// Check if new email is taken
		if *input.Email != user.Email {
			exists, err := s.repo.ExistsByEmail(ctx, *input.Email)
			if err != nil {
				return nil, common.InternalError("failed to check email", err)
			}
			if exists {
				return nil, common.ConflictError("email already exists")
			}
		}
		user.Email = *input.Email
	}

	if input.Role != nil {
		if !IsValidRole(*input.Role) {
			return nil, common.ValidationError("invalid role", "role")
		}
		user.Role = *input.Role
	}

	if input.BranchID != nil {
		user.BranchID = input.BranchID
	}

	if input.IsActive != nil {
		user.IsActive = *input.IsActive
	}

	// Save changes
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, common.InternalError("failed to update user", err)
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("user:%s", id)
	_ = s.cache.Delete(ctx, cacheKey)

	s.logger.Info(ctx, "user updated", "user_id", user.ID)
	return user, nil
}

// DeleteUser deletes a user
func (s *serviceImpl) DeleteUser(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if err == common.ErrNotFound {
			return common.NotFoundError("user", id)
		}
		return common.InternalError("failed to delete user", err)
	}

	// Delete refresh tokens
	_ = s.repo.DeleteUserRefreshTokens(ctx, id)

	// Invalidate cache
	cacheKey := fmt.Sprintf("user:%s", id)
	_ = s.cache.Delete(ctx, cacheKey)

	s.logger.Info(ctx, "user deleted", "user_id", id)
	return nil
}

// ListUsers returns a paginated list of users
func (s *serviceImpl) ListUsers(ctx context.Context, filter UserFilter, page, pageSize int) ([]*User, int64, error) {
	params := repository.PaginationParams{
		Page:     page,
		PageSize: pageSize,
		OrderBy:  "created_at",
		SortDesc: true,
	}

	users, total, err := s.repo.List(ctx, filter, params)
	if err != nil {
		return nil, 0, common.InternalError("failed to list users", err)
	}

	return users, total, nil
}

// ChangePassword changes a user's password
func (s *serviceImpl) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	// Get user
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if err == common.ErrNotFound {
			return common.NotFoundError("user", userID)
		}
		return common.InternalError("failed to find user", err)
	}

	// Verify old password
	if err := password.Verify(oldPassword, user.PasswordHash); err != nil {
		return common.UnauthorizedError("current password is incorrect")
	}

	// Validate new password
	if !password.IsValidPassword(newPassword) {
		return common.ValidationError("new password must be at least 8 characters", "password")
	}

	// Hash new password
	newPasswordHash, err := password.Hash(newPassword)
	if err != nil {
		return common.InternalError("failed to hash password", err)
	}

	// Update password
	if err := s.repo.UpdatePassword(ctx, userID, newPasswordHash); err != nil {
		return common.InternalError("failed to update password", err)
	}

	// Invalidate all refresh tokens for security
	_ = s.repo.DeleteUserRefreshTokens(ctx, userID)

	s.logger.Info(ctx, "password changed", "user_id", userID)
	return nil
}

// hashToken creates a SHA-256 hash of a token for secure storage
func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
