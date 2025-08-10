package container

import (
	"github.com/gofiber/fiber/v2"

	"runtainer/pkg/logger"
)

// Handler handles HTTP requests for container operations
type Handler struct {
	service *Service
}

// NewHandler creates a new container handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// CreateContainer handles POST /containers
func (h *Handler) CreateContainer(c *fiber.Ctx) error {
	var req CreateContainerRequest
	if err := c.BodyParser(&req); err != nil {
		logger.Warn("Invalid request body for container creation", "error", err.Error())
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	// Validate required fields
	if req.Image == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Image is required",
		})
	}

	response, err := h.service.CreateContainer(&req)
	if err != nil {
		return handleServiceError(c, err)
	}

	logger.Info("Container created via HTTP", "id", response.ContainerID)
	return c.Status(fiber.StatusCreated).JSON(response)
}

// ListContainers handles GET /containers
func (h *Handler) ListContainers(c *fiber.Ctx) error {
	containers, err := h.service.ListContainers()
	if err != nil {
		return handleServiceError(c, err)
	}

	// Convert to response format (hide sensitive data)
	response := make([]fiber.Map, len(containers))
	for i, container := range containers {
		response[i] = fiber.Map{
			"container_id": container.ID,
			"image":        container.Image,
			"status":       container.Status,
			"ccw_port":     container.CCWPort,
			"created_at":   container.CreatedAt,
		}
	}

	return c.JSON(response)
}

// GetContainer handles GET /containers/:id
func (h *Handler) GetContainer(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Container ID is required",
		})
	}

	container, err := h.service.GetContainer(id)
	if err != nil {
		return handleServiceError(c, err)
	}

	// Check authorization - users can only see their own containers (unless master)
	authType := c.Locals("auth_type").(string)
	if authType == "instance" {
		containerID := c.Locals("container_id").(string)
		if containerID != id {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   true,
				"message": "Access denied",
			})
		}
	}

	response := fiber.Map{
		"container_id": container.ID,
		"image":        container.Image,
		"status":       container.Status,
		"ccw_port":     container.CCWPort,
		"created_at":   container.CreatedAt,
		"config":       container.Config,
	}

	// Include instance token only for master requests
	if authType == "master" {
		response["instance_token"] = container.InstanceToken
	}

	return c.JSON(response)
}

// StartContainer handles POST /containers/:id/start
func (h *Handler) StartContainer(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Container ID is required",
		})
	}

	// Check authorization for specific container
	if !h.checkContainerAccess(c, id) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": "Access denied",
		})
	}

	if err := h.service.StartContainer(id); err != nil {
		return handleServiceError(c, err)
	}

	logger.Info("Container started via HTTP", "id", id)
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Container started successfully",
	})
}

// StopContainer handles POST /containers/:id/stop
func (h *Handler) StopContainer(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Container ID is required",
		})
	}

	// Check authorization for specific container
	if !h.checkContainerAccess(c, id) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": "Access denied",
		})
	}

	if err := h.service.StopContainer(id); err != nil {
		return handleServiceError(c, err)
	}

	logger.Info("Container stopped via HTTP", "id", id)
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Container stopped successfully",
	})
}

// DeleteContainer handles DELETE /containers/:id
func (h *Handler) DeleteContainer(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Container ID is required",
		})
	}

	// Only master can delete containers
	authType := c.Locals("auth_type").(string)
	if authType != "master" {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": "Only master token can delete containers",
		})
	}

	if err := h.service.DeleteContainer(id); err != nil {
		return handleServiceError(c, err)
	}

	logger.Info("Container deleted via HTTP", "id", id)
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Container deleted successfully",
	})
}

// CCW Integration Handlers

// ListDirectory handles GET /containers/:id/fs/listdir
func (h *Handler) ListDirectory(c *fiber.Ctx) error {
	id := c.Params("id")
	path := c.Query("path", "/app")

	if !h.checkContainerAccess(c, id) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": "Access denied",
		})
	}

	// In real implementation, forward to CCW (Please see TODO.md)
	logger.Debug("Simulated FS listdir operation", "container_id", id, "path", path)

	return c.JSON(fiber.Map{
		"files": []string{"file1.txt", "file2.js", "directory/"},
	})
}

// WriteFile handles POST /containers/:id/fs/write
func (h *Handler) WriteFile(c *fiber.Ctx) error {
	id := c.Params("id")

	if !h.checkContainerAccess(c, id) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": "Access denied",
		})
	}

	var req FileOperation
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	// In real implementation, forward to CCW (Please see TODO.md)
	logger.Debug("Simulated FS write operation", "container_id", id, "path", req.Path)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "File written successfully",
	})
}

// DownloadFile handles POST /containers/:id/net/download
func (h *Handler) DownloadFile(c *fiber.Ctx) error {
	id := c.Params("id")

	if !h.checkContainerAccess(c, id) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": "Access denied",
		})
	}

	var req NetworkOperation
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	// In real implementation, forward to CCW (Please see TODO.md)
	logger.Debug("Simulated network download operation", "container_id", id, "url", req.URL)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "File downloaded successfully",
	})
}

// ExecuteCommand handles POST /containers/:id/shell/exec
func (h *Handler) ExecuteCommand(c *fiber.Ctx) error {
	id := c.Params("id")

	if !h.checkContainerAccess(c, id) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": "Access denied",
		})
	}

	var req ShellOperation
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	// In real implementation, forward to CCW (Please see TODO.md)
	logger.Debug("Simulated shell exec operation", "container_id", id, "command", req.Command)

	return c.JSON(ShellResult{
		ExitCode: 0,
		Stdout:   "Command executed successfully",
		Stderr:   "",
	})
}

// Helper methods

func (h *Handler) checkContainerAccess(c *fiber.Ctx, containerID string) bool {
	authType := c.Locals("auth_type").(string)
	if authType == "master" {
		return true
	}

	// For instance tokens, check if it matches the container
	if authType == "instance" {
		tokenContainerID := c.Locals("container_id").(string)
		return tokenContainerID == containerID
	}

	return false
}

func handleServiceError(c *fiber.Ctx, err error) error {
	switch {
	case err == ErrContainerNotFound:
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Container not found",
		})
	case err == ErrImageNotAllowed:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Container image not allowed",
		})
	case err == ErrMaxContainersReached:
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
			"error":   true,
			"message": "Maximum number of containers reached",
		})
	case err == ErrInvalidZipData:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid ZIP data provided",
		})
	default:
		logger.Error("Unhandled service error", "error", err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Internal server error",
		})
	}
}
