package api

import (
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"

	"runtainer/internal/auth"
	"runtainer/internal/config"
	"runtainer/internal/container"
	runtainerws "runtainer/internal/websocket"
	"runtainer/pkg/logger"
)

// SetupRoutes configures all API routes
func SetupRoutes(app *fiber.App, containerService *container.Service, cfg *config.Config) {
	logger.Info("Setting up API routes")

	// Health check (no auth required)
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "healthy",
			"service": "runtainer",
			"version": "1.0.0",
		})
	})

	// Initialize handlers
	containerHandler := container.NewHandler(containerService)
	wsHub := runtainerws.NewHub(containerService, cfg)

	// API routes with authentication
	api := app.Group("/", auth.AuthMiddleware(cfg))

	// Container management routes
	containers := api.Group("/containers")
	{
		containers.Post("/", containerHandler.CreateContainer)
		containers.Get("/", containerHandler.ListContainers)
		containers.Get("/:id", containerHandler.GetContainer)
		containers.Post("/:id/start", auth.RequireScope("start"), containerHandler.StartContainer)
		containers.Post("/:id/stop", auth.RequireScope("stop"), containerHandler.StopContainer)
		containers.Delete("/:id", containerHandler.DeleteContainer) // Master only (handled in handler)

		// CCW Integration routes
		fs := containers.Group("/:id/fs")
		{
			fs.Get("/listdir", auth.RequireScope("fs"), containerHandler.ListDirectory)
			fs.Post("/write", auth.RequireScope("fs"), containerHandler.WriteFile)
		}

		net := containers.Group("/:id/net")
		{
			net.Post("/download", auth.RequireScope("net"), containerHandler.DownloadFile)
		}

		shell := containers.Group("/:id/shell")
		{
			shell.Post("/exec", auth.RequireScope("shell"), containerHandler.ExecuteCommand)
		}
	}

	// WebSocket routes
	app.Use("/ws", wsHub.AuthMiddleware())
	app.Get("/ws/containers/:id", websocket.New(wsHub.HandleContainerConnection))

	logger.Info("API routes setup completed")
}
