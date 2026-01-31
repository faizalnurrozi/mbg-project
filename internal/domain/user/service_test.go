package user

import (
	"context"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/internal/config"
	"github.com/faizalnurrozi/mbg-project/internal/repository"
	"github.com/faizalnurrozi/mbg-project/pkg/jwt"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// mockUserRepository is a mock implementation of user.Repository for testing
type mockUserRepository struct {
	users         map[string]*User
	tokens        map[string]*RefreshToken
	emailIndex    map[string]string
	usernameIndex map[string]string
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users:         make(map[string]*User),
		tokens:        make(map[string]*RefreshToken),
		emailIndex:    make(map[string]string),
		usernameIndex: make(map[string]string),
	}
}

func (m *mockUserRepository) Create(ctx context.Context, user *User) error {
	m.users[user.ID] = user
	m.emailIndex[user.Email] = user.ID
	m.usernameIndex[user.Username] = user.ID
	return nil
}

func (m *mockUserRepository) FindByID(ctx context.Context, id string) (*User, error) {
	user, ok := m.users[id]
	if !ok {
		return nil, common.ErrNotFound
	}
	return user, nil
}

func (m *mockUserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	id, ok := m.emailIndex[email]
	if !ok {
		return nil, common.ErrNotFound
	}
	return m.users[id], nil
}

func (m *mockUserRepository) FindByUsername(ctx context.Context, username string) (*User, error) {
	id, ok := m.usernameIndex[username]
	if !ok {
		return nil, common.ErrNotFound
	}
	return m.users[id], nil
}

func (m *mockUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	_, ok := m.emailIndex[email]
	return ok, nil
}

func (m *mockUserRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	_, ok := m.usernameIndex[username]
	return ok, nil
}

func (m *mockUserRepository) Update(ctx context.Context, user *User) error {
	if _, ok := m.users[user.ID]; !ok {
		return common.ErrNotFound
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) Delete(ctx context.Context, id string) error {
	if _, ok := m.users[id]; !ok {
		return common.ErrNotFound
	}
	delete(m.users, id)
	return nil
}

func (m *mockUserRepository) CreateRefreshToken(ctx context.Context, token *RefreshToken) error {
	m.tokens[token.TokenHash] = token
	return nil
}

func (m *mockUserRepository) FindRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error) {
	token, ok := m.tokens[tokenHash]
	if !ok {
		return nil, common.ErrNotFound
	}
	return token, nil
}

func (m *mockUserRepository) DeleteRefreshToken(ctx context.Context, id string) error {
	return nil
}

func (m *mockUserRepository) DeleteUserRefreshTokens(ctx context.Context, userID string) error {
	return nil
}

func (m *mockUserRepository) UpdatePassword(ctx context.Context, userID string, passwordHash string) error {
	user, ok := m.users[userID]
	if !ok {
		return common.ErrNotFound
	}
	user.PasswordHash = passwordHash
	return nil
}

// Implement remaining interface methods (stubs for this test)
func (m *mockUserRepository) List(ctx context.Context, filter UserFilter, params repository.PaginationParams) ([]*User, int64, error) {
	return nil, 0, nil
}

func (m *mockUserRepository) DeleteExpiredRefreshTokens(ctx context.Context) error {
	return nil
}

func (m *mockUserRepository) GetDB() *gorm.DB {
	return nil
}

func (m *mockUserRepository) WithContext(ctx context.Context) *gorm.DB {
	return nil
}

func (m *mockUserRepository) Transaction(ctx context.Context, fn func(context.Context) error) error {
	return nil
}

func TestUserService_Register(t *testing.T) {
	// Setup
	repo := newMockUserRepository()
	jwtConfig := &config.JWTConfig{
		Secret:              "test-secret",
		AccessTokenExpiry:   15 * time.Minute,
		RefreshTokenExpiry:  7 * 24 * time.Hour,
	}
	jwtManager := jwt.NewManager(jwtConfig)
	
	// Create a mock cache (you might want to implement a proper mock)
	// For now, we'll skip cache in tests
	log := logger.NewDefaultLogger()
	
	svc := &serviceImpl{
		repo:       repo,
		jwtManager: jwtManager,
		logger:     log,
	}

	ctx := context.Background()

	// Test successful registration
	t.Run("Successful registration", func(t *testing.T) {
		input := RegisterInput{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "password123",
		}

		user, err := svc.Register(ctx, input)
		if err != nil {
			t.Fatalf("Registration failed: %v", err)
		}

		if user.Username != input.Username {
			t.Errorf("Username = %s, want %s", user.Username, input.Username)
		}

		if user.Email != input.Email {
			t.Errorf("Email = %s, want %s", user.Email, input.Email)
		}

		if !user.IsActive {
			t.Error("User should be active by default")
		}
	})

	// Test duplicate username
	t.Run("Duplicate username", func(t *testing.T) {
		input := RegisterInput{
			Username: "testuser", // Same as above
			Email:    "different@example.com",
			Password: "password123",
		}

		_, err := svc.Register(ctx, input)
		if err == nil {
			t.Error("Expected error for duplicate username")
		}
	})

	// Test weak password
	t.Run("Weak password", func(t *testing.T) {
		input := RegisterInput{
			Username: "newuser",
			Email:    "new@example.com",
			Password: "weak",
		}

		_, err := svc.Register(ctx, input)
		if err == nil {
			t.Error("Expected error for weak password")
		}
	})
}
