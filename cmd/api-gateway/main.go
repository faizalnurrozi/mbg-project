package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"github.com/faizalnurrozi/mbg-project/internal/config"
	"github.com/faizalnurrozi/mbg-project/internal/domain/user"
	"github.com/faizalnurrozi/mbg-project/internal/domain/branch"
	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/domain/source"
	"github.com/faizalnurrozi/mbg-project/internal/domain/distribution"
	"github.com/faizalnurrozi/mbg-project/internal/domain/employee"
	"github.com/faizalnurrozi/mbg-project/internal/domain/schedule"
	"github.com/faizalnurrozi/mbg-project/internal/domain/accounting"
	"github.com/faizalnurrozi/mbg-project/pkg/cache"
	"github.com/faizalnurrozi/mbg-project/pkg/database"
	"github.com/faizalnurrozi/mbg-project/pkg/grpcserver"
	"github.com/faizalnurrozi/mbg-project/pkg/jwt"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
	inventoryproto "github.com/faizalnurrozi/mbg-project/proto/inventory"
	sourceproto "github.com/faizalnurrozi/mbg-project/proto/source"
	userproto "github.com/faizalnurrozi/mbg-project/proto/user"
	accountingproto "github.com/faizalnurrozi/mbg-project/proto/accounting"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	appLogger := logger.NewDefaultLogger()
	ctx := context.Background()

	appLogger.Info(ctx, "Starting MBG gRPC Gateway", "env", cfg.App.Env)

	// Connect to database
	db, err := database.New(&cfg.Database)
	if err != nil {
		appLogger.Fatal(ctx, "Failed to connect to database", "error", err)
	}
	defer db.Close()

	// Connect to Redis
	redisCache, err := cache.New(&cfg.Redis)
	if err != nil {
		appLogger.Fatal(ctx, "Failed to connect to Redis", "error", err)
	}
	defer redisCache.Close()

	// Initialize JWT manager
	jwtManager := jwt.NewManager(&cfg.JWT)

	// Initialize repositories
	userRepo := user.NewRepository(db.DB)
	branchRepo := branch.NewRepository(db.DB)
	inventoryRepo := inventory.NewRepository(db.DB)
	sourceRepo := source.NewRepository(db.DB)
	distributionRepo := distribution.NewRepository(db.DB)
	employeeRepo := employee.NewRepository(db.DB)
	scheduleRepo := schedule.NewRepository(db.DB)
	accountingRepo := accounting.NewRepository(db.DB)

	// Initialize services
	accountingSvc := accounting.NewService(accountingRepo, redisCache, appLogger)
	userSvc := user.NewService(userRepo, jwtManager, redisCache, appLogger)
	branchSvc := branch.NewService(branchRepo, redisCache, appLogger)
	inventorySvc := inventory.NewService(inventoryRepo, redisCache, appLogger)
	sourceSvc := source.NewService(sourceRepo, inventorySvc, accountingSvc, redisCache, appLogger)
	distributionSvc := distribution.NewService(distributionRepo, inventorySvc, redisCache, appLogger)
	employeeSvc := employee.NewService(employeeRepo, redisCache, appLogger)
	scheduleSvc := schedule.NewService(scheduleRepo, redisCache, appLogger)

	// Suppress unused services warning (for now)
	_ = branchSvc
	_ = distributionSvc
	_ = employeeSvc
	_ = scheduleSvc

	// Initialize gRPC handlers
	inventoryGRPCHandler := inventory.NewGRPCHandler(inventorySvc)
	sourceGRPCHandler := source.NewGRPCHandler(sourceSvc)
	userGRPCHandler := user.NewGRPCHandler(userSvc)
	accountingGRPCHandler := accounting.NewGRPCHandler(accountingSvc)

	// Initialize gRPC server
	unaryInterceptors := []grpc.UnaryServerInterceptor{
		grpcserver.LoggingInterceptor(appLogger),
		grpcserver.RateLimitInterceptor(),
	}
	gRPCServer := grpcserver.New(&cfg.GRPC, appLogger, unaryInterceptors, nil)
	inventoryproto.RegisterInventoryServiceServer(gRPCServer.GetServer(), inventoryGRPCHandler)
	sourceproto.RegisterSourceServiceServer(gRPCServer.GetServer(), sourceGRPCHandler)
	userproto.RegisterUserServiceServer(gRPCServer.GetServer(), userGRPCHandler)
	accountingproto.RegisterAccountingServiceServer(gRPCServer.GetServer(), accountingGRPCHandler)

	// Start gRPC server
	go func() {
		if err := gRPCServer.Start(); err != nil {
			appLogger.Fatal(ctx, "Failed to start gRPC server", "error", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan

	appLogger.Info(ctx, "Shutting down gracefully...")

	gRPCServer.Stop(10 * time.Second)

	appLogger.Info(ctx, "Server stopped")
}
