package middleware

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"

	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// LoggingInterceptor provides logging middleware for gRPC
type LoggingInterceptor struct {
	logger logger.Logger
}

// NewLoggingInterceptor creates a new logging interceptor
func NewLoggingInterceptor(logger logger.Logger) *LoggingInterceptor {
	return &LoggingInterceptor{
		logger: logger,
	}
}

// Unary returns a server interceptor function to log unary RPC
func (l *LoggingInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// Call the handler
		resp, err := handler(ctx, req)

		// Log the request
		duration := time.Since(start)
		statusCode := status.Code(err)

		if err != nil {
			l.logger.Error(ctx, "gRPC call failed",
				"method", info.FullMethod,
				"duration", duration,
				"status", statusCode,
				"error", err,
			)
		} else {
			l.logger.Info(ctx, "gRPC call completed",
				"method", info.FullMethod,
				"duration", duration,
				"status", statusCode,
			)
		}

		return resp, err
	}
}

// Stream returns a server interceptor function to log stream RPC
func (l *LoggingInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()

		// Call the handler
		err := handler(srv, stream)

		// Log the request
		duration := time.Since(start)
		statusCode := status.Code(err)

		if err != nil {
			l.logger.Error(stream.Context(), "gRPC stream call failed",
				"method", info.FullMethod,
				"duration", duration,
				"status", statusCode,
				"error", err,
			)
		} else {
			l.logger.Info(stream.Context(), "gRPC stream call completed",
				"method", info.FullMethod,
				"duration", duration,
				"status", statusCode,
			)
		}

		return err
	}
}
