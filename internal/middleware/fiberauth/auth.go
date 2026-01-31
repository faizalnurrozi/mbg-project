package fiberauth

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/faizalnurrozi/mbg-project/internal/common"
	"github.com/faizalnurrozi/mbg-project/pkg/jwt"
)

// Middleware creates a Fiber middleware for JWT authentication
type Middleware struct {
	jwtManager *jwt.Manager
}

// NewMiddleware creates a new Fiber auth middleware
func NewMiddleware(jwtManager *jwt.Manager) *Middleware {
	return &Middleware{
		jwtManager: jwtManager,
	}
}

// Protected returns a middleware that requires authentication
func (m *Middleware) Protected() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Extract token from Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "UNAUTHORIZED",
					"message": "Missing authorization header",
				},
			})
		}

		// Extract token
		token := extractToken(authHeader)
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "UNAUTHORIZED",
					"message": "Invalid authorization header format",
				},
			})
		}

		// Validate token
		claims, err := m.jwtManager.ValidateToken(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "UNAUTHORIZED",
					"message": "Invalid or expired token",
				},
			})
		}

		// Verify it's an access token
		if claims.Type != jwt.AccessToken {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "UNAUTHORIZED",
					"message": "Invalid token type",
				},
			})
		}

		// Store user info in context
		c.Locals("user_id", claims.UserID)
		c.Locals("username", claims.Username)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)
		c.Locals("branch_id", claims.BranchID)

		return c.Next()
	}
}

// RequireRole returns a middleware that checks for specific roles
func (m *Middleware) RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole := c.Locals("role")
		if userRole == nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "FORBIDDEN",
					"message": "No role found in context",
				},
			})
		}

		role := userRole.(string)
		for _, required := range roles {
			if role == required {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "FORBIDDEN",
				"message": "Insufficient permissions",
			},
		})
	}
}

// extractToken extracts the token from the authorization header
func extractToken(authHeader string) string {
	// Expected format: "Bearer <token>"
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return ""
	}
	return parts[1]
}

// GetUserID extracts user ID from Fiber context
func GetUserID(c *fiber.Ctx) (string, error) {
	userID := c.Locals("user_id")
	if userID == nil {
		return "", common.UnauthorizedError("User not authenticated")
	}
	return userID.(string), nil
}

// GetUsername extracts username from Fiber context
func GetUsername(c *fiber.Ctx) (string, error) {
	username := c.Locals("username")
	if username == nil {
		return "", common.UnauthorizedError("User not authenticated")
	}
	return username.(string), nil
}

// GetRole extracts role from Fiber context
func GetRole(c *fiber.Ctx) (string, error) {
	role := c.Locals("role")
	if role == nil {
		return "", common.UnauthorizedError("User not authenticated")
	}
	return role.(string), nil
}

// GetBranchID extracts branch ID from Fiber context
func GetBranchID(c *fiber.Ctx) string {
	branchID := c.Locals("branch_id")
	if branchID == nil {
		return ""
	}
	return branchID.(string)
}
