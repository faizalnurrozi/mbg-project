package middleware

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/faizalnurrozi/mbg-project/pkg/jwt"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// ContextKey is a type for context keys
type ContextKey string

const (
	// UserIDKey is the context key for user ID
	UserIDKey ContextKey = "user_id"
	// UsernameKey is the context key for username
	UsernameKey ContextKey = "username"
	// EmailKey is the context key for email
	EmailKey ContextKey = "email"
	// RoleKey is the context key for role
	RoleKey ContextKey = "role"
	// BranchIDKey is the context key for branch ID
	BranchIDKey ContextKey = "branch_id"
)

// AuthInterceptor provides authentication middleware for gRPC
type AuthInterceptor struct {
	jwtManager *jwt.Manager
	logger     logger.Logger
	// Methods that don't require authentication
	publicMethods map[string]bool
}

// NewAuthInterceptor creates a new auth interceptor
func NewAuthInterceptor(jwtManager *jwt.Manager, logger logger.Logger, publicMethods []string) *AuthInterceptor {
	publicMap := make(map[string]bool)
	for _, method := range publicMethods {
		publicMap[method] = true
	}

	return &AuthInterceptor{
		jwtManager:    jwtManager,
		logger:        logger,
		publicMethods: publicMap,
	}
}

// Unary returns a server interceptor function to authenticate unary RPC
func (a *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Check if method is public
		if a.publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		// Authenticate request
		newCtx, err := a.authenticate(ctx, info.FullMethod)
		if err != nil {
			return nil, err
		}

		return handler(newCtx, req)
	}
}

// Stream returns a server interceptor function to authenticate stream RPC
func (a *AuthInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		// Check if method is public
		if a.publicMethods[info.FullMethod] {
			return handler(srv, stream)
		}

		// Authenticate request
		newCtx, err := a.authenticate(stream.Context(), info.FullMethod)
		if err != nil {
			return err
		}

		return handler(srv, &authenticatedStream{
			ServerStream: stream,
			ctx:          newCtx,
		})
	}
}

// authenticate verifies the access token and returns a new context with user info
func (a *AuthInterceptor) authenticate(ctx context.Context, method string) (context.Context, error) {
	// Extract metadata
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	// Get authorization header
	values := md["authorization"]
	if len(values) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing authorization token")
	}

	// Extract token
	authHeader := values[0]
	token := extractToken(authHeader)
	if token == "" {
		return nil, status.Error(codes.Unauthenticated, "invalid authorization header")
	}

	// Validate token
	claims, err := a.jwtManager.ValidateToken(token)
	if err != nil {
		a.logger.Warn(ctx, "token validation failed", "error", err, "method", method)
		return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
	}

	// Verify it's an access token
	if claims.Type != jwt.AccessToken {
		return nil, status.Error(codes.Unauthenticated, "invalid token type")
	}

	// Add user info to context
	newCtx := context.WithValue(ctx, UserIDKey, claims.UserID)
	newCtx = context.WithValue(newCtx, UsernameKey, claims.Username)
	newCtx = context.WithValue(newCtx, EmailKey, claims.Email)
	newCtx = context.WithValue(newCtx, RoleKey, claims.Role)
	if claims.BranchID != "" {
		newCtx = context.WithValue(newCtx, BranchIDKey, claims.BranchID)
	}

	return newCtx, nil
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

// authenticatedStream wraps a ServerStream with an authenticated context
type authenticatedStream struct {
	grpc.ServerStream
	ctx context.Context
}

// Context returns the authenticated context
func (s *authenticatedStream) Context() context.Context {
	return s.ctx
}

// GetUserIDFromContext extracts user ID from context
func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDKey).(string)
	return userID, ok
}

// GetUsernameFromContext extracts username from context
func GetUsernameFromContext(ctx context.Context) (string, bool) {
	username, ok := ctx.Value(UsernameKey).(string)
	return username, ok
}

// GetRoleFromContext extracts role from context
func GetRoleFromContext(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(RoleKey).(string)
	return role, ok
}

// GetBranchIDFromContext extracts branch ID from context
func GetBranchIDFromContext(ctx context.Context) (string, bool) {
	branchID, ok := ctx.Value(BranchIDKey).(string)
	return branchID, ok
}

// RequireRole checks if the user has the required role
func RequireRole(ctx context.Context, requiredRoles ...string) error {
	role, ok := GetRoleFromContext(ctx)
	if !ok {
		return status.Error(codes.PermissionDenied, "no role found in context")
	}

	for _, required := range requiredRoles {
		if role == required {
			return nil
		}
	}

	return status.Errorf(codes.PermissionDenied, "insufficient permissions")
}
