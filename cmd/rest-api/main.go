package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fiberlogger "github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/faizalnurrozi/mbg-project/internal/config"
	"github.com/faizalnurrozi/mbg-project/internal/domain/user"
	"github.com/faizalnurrozi/mbg-project/internal/domain/branch"
	"github.com/faizalnurrozi/mbg-project/internal/domain/inventory"
	"github.com/faizalnurrozi/mbg-project/internal/domain/source"
	"github.com/faizalnurrozi/mbg-project/internal/domain/distribution"
	"github.com/faizalnurrozi/mbg-project/internal/domain/employee"
	"github.com/faizalnurrozi/mbg-project/internal/domain/schedule"
	"github.com/faizalnurrozi/mbg-project/internal/domain/accounting"
	httphandler "github.com/faizalnurrozi/mbg-project/internal/http/handler"
	"github.com/faizalnurrozi/mbg-project/internal/middleware/fiberauth"
	"github.com/faizalnurrozi/mbg-project/pkg/cache"
	"github.com/faizalnurrozi/mbg-project/pkg/database"
	"github.com/faizalnurrozi/mbg-project/pkg/jwt"
	"github.com/faizalnurrozi/mbg-project/pkg/logger"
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

	appLogger.Info(ctx, "Starting MBG Inventory System (REST API)", "env", cfg.App.Env)

	// Connect to database
	db, err := database.New(&cfg.Database)
	if err != nil {
		appLogger.Fatal(ctx, "Failed to connect to database", "error", err)
	}
	defer db.Close()

	appLogger.Info(ctx, "Database connected", "driver", cfg.Database.Driver)

	// Auto-migrate models
	// Note: AutoMigrate is disabled in favor of manual migrations using cmd/migrate
	// causing conflicts with existing unique indexes (GORM tries to drop them as FKs)
	// if err := db.DB.AutoMigrate(
	// 	&user.User{}, 
	// 	&user.RefreshToken{}, 
	// 	&branch.Branch{},
	// 	&inventory.Category{},
	// 	&inventory.Item{},
	// 	&inventory.Stock{},
	// 	&inventory.StockMovement{},
	// 	&source.Supplier{},
	// 	&source.ProcurementOrder{},
	// 	&source.ProcurementOrderItem{},
	// 	&distribution.School{},
	// 	&distribution.DistributionOrder{},
	// 	&distribution.DistributionOrderItem{},
	// 	&employee.Employee{},
	// 	&schedule.Shift{},
	// 	&schedule.DistributionSchedule{},
	// 	&accounting.Account{},
	// 	&accounting.JournalEntry{},
	// 	&accounting.JournalItem{},
	// ); err != nil {
	// 	appLogger.Fatal(ctx, "Failed to migrate database", "error", err)
	// }

	// Connect to Redis
	redisCache, err := cache.New(&cfg.Redis)
	if err != nil {
		appLogger.Fatal(ctx, "Failed to connect to Redis", "error", err)
	}
	defer redisCache.Close()

	appLogger.Info(ctx, "Redis connected")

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

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		ErrorHandler: customErrorHandler,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(fiberlogger.New(fiberlogger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "healthy",
			"service": "MBG Inventory API",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// API version info
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service": "MBG Inventory Management System",
			"version": "1.0.0",
			"api":     "/api/v1",
			"docs":    "/api/v1/docs",
		})
	})

	// Initialize middleware
	authMiddleware := fiberauth.NewMiddleware(jwtManager)

	// Initialize handlers
	userHandler := httphandler.NewUserHandler(userSvc)
	branchHandler := httphandler.NewBranchHandler(branchSvc)
	inventoryHandler := httphandler.NewInventoryHandler(inventorySvc)
	sourceHandler := httphandler.NewSourceHandler(sourceSvc)
	distributionHandler := httphandler.NewDistributionHandler(distributionSvc)
	employeeHandler := httphandler.NewEmployeeHandler(employeeSvc)
	scheduleHandler := httphandler.NewScheduleHandler(scheduleSvc)
	accountingHandler := httphandler.NewAccountingHandler(accountingSvc)

	// Register routes
	userHandler.RegisterRoutes(app, authMiddleware)
	branchHandler.RegisterRoutes(app, authMiddleware)
	inventoryHandler.RegisterRoutes(app, authMiddleware)
	sourceHandler.RegisterRoutes(app, authMiddleware)
	distributionHandler.RegisterRoutes(app, authMiddleware)
	employeeHandler.RegisterRoutes(app, authMiddleware)
	scheduleHandler.RegisterRoutes(app, authMiddleware)
	accountingHandler.RegisterRoutes(app, authMiddleware)

	appLogger.Info(ctx, "Routes registered")

	// Start REST API server in goroutine
	go func() {
		addr := fmt.Sprintf(":%s", cfg.App.Port)
		appLogger.Info(ctx, "REST API server starting", "port", cfg.App.Port)
		if err := app.Listen(addr); err != nil {
			appLogger.Fatal(ctx, "Failed to start REST server", "error", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan

	appLogger.Info(ctx, "Shutting down gracefully...")

	// Graceful shutdown with timeout
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		appLogger.Error(ctx, "REST server forced to shutdown", "error", err)
	}

	appLogger.Info(ctx, "Server stopped")
}

// customErrorHandler handles Fiber errors
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    fmt.Sprintf("HTTP_%d", code),
			"message": err.Error(),
		},
		"timestamp": time.Now().Format(time.RFC3339),
	})
}
