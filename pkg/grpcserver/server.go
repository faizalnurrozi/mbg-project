package grpcserver

import (
	"context"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"

	"github.com/faizalnurrozi/mbg-project/internal/config"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
)

// Server wraps the gRPC server
type Server struct {
	server *grpc.Server
	logger logger.Logger
	port   string
}

// New creates a new gRPC server with interceptors
func New(
	cfg *config.GRPCConfig,
	logger logger.Logger,
	unaryInterceptors []grpc.UnaryServerInterceptor,
	streamInterceptors []grpc.StreamServerInterceptor,
) *Server {
	// Configure server options
	opts := []grpc.ServerOption{
		grpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    cfg.KeepaliveTime,
			Timeout: cfg.KeepaliveTimeout,
		}),
		grpc.MaxConcurrentStreams(uint32(cfg.MaxConnections)),
	}

	// Add interceptors
	if len(unaryInterceptors) > 0 {
		opts = append(opts, grpc.ChainUnaryInterceptor(unaryInterceptors...))
	}
	if len(streamInterceptors) > 0 {
		opts = append(opts, grpc.ChainStreamInterceptor(streamInterceptors...))
	}

	server := grpc.NewServer(opts...)

	// Register health service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)

	// Register reflection service for development
	reflection.Register(server)

	return &Server{
		server: server,
		logger: logger,
		port:   cfg.Port,
	}
}

// GetServer returns the underlying gRPC server
func (s *Server) GetServer() *grpc.Server {
	return s.server
}

// Start starts the gRPC server
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", s.port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %w", s.port, err)
	}

	s.logger.Info(context.Background(), "gRPC server starting", "port", s.port)

	if err := s.server.Serve(listener); err != nil {
		return fmt.Errorf("failed to serve gRPC: %w", err)
	}

	return nil
}

// Stop gracefully stops the gRPC server
func (s *Server) Stop(timeout time.Duration) {
	s.logger.Info(context.Background(), "gRPC server stopping")

	stopped := make(chan struct{})
	go func() {
		s.server.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
		s.logger.Info(context.Background(), "gRPC server stopped gracefully")
	case <-time.After(timeout):
		s.logger.Warn(context.Background(), "gRPC server force stopped after timeout")
		s.server.Stop()
	}
}
