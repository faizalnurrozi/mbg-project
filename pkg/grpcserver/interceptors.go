package grpcserver

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// LoggingInterceptor returns a unary interceptor for logging
func LoggingInterceptor(log logger.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// Execute handler
		resp, err := handler(ctx, req)

		duration := time.Since(start)
		code := codes.OK
		if err != nil {
			if st, ok := status.FromError(err); ok {
				code = st.Code()
			} else {
				code = codes.Internal
			}
		}

		log.Info(ctx, "gRPC request processed",
			"method", info.FullMethod,
			"duration", duration.String(),
			"code", code.String(),
			"error", err,
		)

		return resp, err
	}
}

// RateLimitInterceptor returns a unary interceptor for rate limiting
// This is a basic placeholder, in production you'd use a proper rate limiter
func RateLimitInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Placeholder for rate limiting logic
		// You could use github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/ratelimit
		
		return handler(ctx, req)
	}
}
