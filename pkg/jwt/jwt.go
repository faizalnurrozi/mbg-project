package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/faizalnurrozi/mbg-project/internal/config"
)

var (
	// ErrInvalidToken is returned when token validation fails
	ErrInvalidToken = errors.New("invalid token")
	// ErrExpiredToken is returned when token has expired
	ErrExpiredToken = errors.New("token has expired")
	// ErrInvalidTokenClaims is returned when token claims are invalid
	ErrInvalidTokenClaims = errors.New("invalid token claims")
)

// TokenType represents the type of JWT token
type TokenType string

const (
	// AccessToken represents an access token
	AccessToken TokenType = "access"
	// RefreshToken represents a refresh token
	RefreshToken TokenType = "refresh"
)

// Claims represents the JWT claims
type Claims struct {
	UserID   string    `json:"user_id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	BranchID string    `json:"branch_id,omitempty"`
	Type     TokenType `json:"type"`
	jwt.RegisteredClaims
}

// Manager handles JWT token operations
type Manager struct {
	secret              []byte
	accessTokenExpiry   time.Duration
	refreshTokenExpiry  time.Duration
}

// NewManager creates a new JWT manager
func NewManager(cfg *config.JWTConfig) *Manager {
	return &Manager{
		secret:             []byte(cfg.Secret),
		accessTokenExpiry:  cfg.AccessTokenExpiry,
		refreshTokenExpiry: cfg.RefreshTokenExpiry,
	}
}

// GenerateAccessToken generates a new access token
func (m *Manager) GenerateAccessToken(userID, username, email, role, branchID string) (string, error) {
	return m.generateToken(userID, username, email, role, branchID, AccessToken, m.accessTokenExpiry)
}

// GenerateRefreshToken generates a new refresh token
func (m *Manager) GenerateRefreshToken(userID, username, email, role, branchID string) (string, error) {
	return m.generateToken(userID, username, email, role, branchID, RefreshToken, m.refreshTokenExpiry)
}

// generateToken generates a JWT token
func (m *Manager) generateToken(userID, username, email, role, branchID string, tokenType TokenType, expiry time.Duration) (string, error) {
	now := time.Now()
	tokenID := uuid.New().String()

	claims := Claims{
		UserID:   userID,
		Username: username,
		Email:    email,
		Role:     role,
		BranchID: branchID,
		Type:     tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken validates and parses a JWT token
func (m *Manager) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidTokenClaims
	}

	return claims, nil
}

// ExtractClaims extracts claims from a token without validation
// Useful for expired tokens in refresh token flow
func (m *Manager) ExtractClaims(tokenString string) (*Claims, error) {
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, &Claims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, ErrInvalidTokenClaims
	}

	return claims, nil
}

// GetTokenExpiry returns the token expiration time
func (m *Manager) GetTokenExpiry(tokenType TokenType) time.Duration {
	if tokenType == AccessToken {
		return m.accessTokenExpiry
	}
	return m.refreshTokenExpiry
}

// GenerateTokenPair generates both access and refresh tokens
func (m *Manager) GenerateTokenPair(userID, username, email, role, branchID string) (accessToken, refreshToken string, err error) {
	accessToken, err = m.GenerateAccessToken(userID, username, email, role, branchID)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = m.GenerateRefreshToken(userID, username, email, role, branchID)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}
