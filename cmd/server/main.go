package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"runtainer/api"
	"runtainer/internal/config"
	"runtainer/internal/container"
	pkgLogger "runtainer/pkg/logger"
)

func main() {
	// Initialize logger
	pkgLogger.Init()

	// Load configuration
	cfg := config.Load()
	pkgLogger.Info("Server starting with configuration loaded")

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			pkgLogger.Error("Request failed", "error", err.Error(), "path", c.Path())
			return c.Status(code).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	// Initialize container service
	containerRepo := container.NewRepository()
	containerService, err := container.NewService(containerRepo, cfg)
	if err != nil {
		pkgLogger.Error("Failed to initialize container service", "error", err.Error())
		os.Exit(1)
	}

	// Setup routes
	api.SetupRoutes(app, containerService, cfg)

	// Graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		pkgLogger.Info("Gracefully shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Cleanup containers
		containerService.Cleanup(ctx)

		if err := app.ShutdownWithContext(ctx); err != nil {
			pkgLogger.Error("Server shutdown error", "error", err.Error())
		}
	}()

	// Start server
	port := cfg.Port
	pkgLogger.Info("Server starting", "port", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal("Server startup failed:", err)
	}
}
