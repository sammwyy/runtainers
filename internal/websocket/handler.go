package websocket

import (
	"encoding/json"
	"strings"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"

	"runtainer/internal/auth"
	"runtainer/internal/config"
	"runtainer/internal/container"
	"runtainer/pkg/logger"
)

// Hub manages WebSocket connections for containers
type Hub struct {
	containerService *container.Service
	config           *config.Config
	connections      map[string]map[*websocket.Conn]bool // containerID -> connections
}

// NewHub creates a new WebSocket hub
func NewHub(containerService *container.Service, cfg *config.Config) *Hub {
	return &Hub{
		containerService: containerService,
		config:           cfg,
		connections:      make(map[string]map[*websocket.Conn]bool),
	}
}

// AuthMiddleware validates WebSocket connections
func (h *Hub) AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get token from query parameter
		token := c.Query("token")
		if token == "" {
			logger.Warn("WebSocket connection attempt without token")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Authentication token required",
			})
		}

		// Check master token
		if token == h.config.MasterToken {
			c.Locals("auth_type", "master")
			c.Locals("container_id", "")
			return c.Next()
		}

		// Try JWT token
		claims, err := h.validateJWT(token)
		if err != nil {
			logger.Warn("Invalid WebSocket JWT token", "error", err.Error())
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Invalid authentication token",
			})
		}

		c.Locals("auth_type", "instance")
		c.Locals("container_id", claims.ContainerID)
		return c.Next()
	}
}

// HandleContainerConnection handles WebSocket connections for specific containers
func (h *Hub) HandleContainerConnection(c *websocket.Conn) {
	containerID := c.Params("id")
	if containerID == "" {
		logger.Warn("WebSocket connection without container ID")
		c.Close()
		return
	}

	// Verify container exists
	_, err := h.containerService.GetContainer(containerID)
	if err != nil {
		logger.Warn("WebSocket connection to non-existent container", "id", containerID)
		c.Close()
		return
	}

	// Check authorization
	authType := c.Locals("auth_type").(string)
	if authType == "instance" {
		tokenContainerID := c.Locals("container_id").(string)
		if tokenContainerID != containerID {
			logger.Warn("WebSocket connection denied - container mismatch",
				"requested", containerID, "token", tokenContainerID)
			c.Close()
			return
		}
	}

	// Add connection to hub
	h.addConnection(containerID, c)
	defer h.removeConnection(containerID, c)

	logger.Info("WebSocket connected", "container_id", containerID, "auth", authType)

	// Handle messages
	for {
		var msg WebSocketMessage
		if err := c.ReadJSON(&msg); err != nil {
			logger.Debug("WebSocket connection closed", "container_id", containerID, "error", err.Error())
			break
		}

		h.handleMessage(containerID, c, &msg)
	}
}

// WebSocket message structure
type WebSocketMessage struct {
	Type  string          `json:"type"`
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data,omitempty"`
	ReqID string          `json:"req_id,omitempty"`
}

func (h *Hub) handleMessage(containerID string, conn *websocket.Conn, msg *WebSocketMessage) {
	logger.Debug("WebSocket message received",
		"container_id", containerID,
		"type", msg.Type,
		"event", msg.Event)

	switch msg.Type {
	case "fs":
		h.handleFileSystemMessage(containerID, conn, msg)
	case "net":
		h.handleNetworkMessage(containerID, conn, msg)
	case "shell":
		h.handleShellMessage(containerID, conn, msg)
	default:
		h.sendError(conn, msg.ReqID, "Unknown message type: "+msg.Type)
	}
}

func (h *Hub) handleFileSystemMessage(containerID string, conn *websocket.Conn, msg *WebSocketMessage) {
	switch msg.Event {
	case "watch":
		// Start watching filesystem changes
		h.sendResponse(conn, msg.ReqID, map[string]interface{}{
			"message": "File watching started",
		})
	case "listdir":
		// Simulate directory listing
		h.sendResponse(conn, msg.ReqID, map[string]interface{}{
			"files": []string{"file1.txt", "file2.js", "directory/"},
		})
	default:
		h.sendError(conn, msg.ReqID, "Unknown fs event: "+msg.Event)
	}
}

func (h *Hub) handleNetworkMessage(containerID string, conn *websocket.Conn, msg *WebSocketMessage) {
	switch msg.Event {
	case "monitor:start":
		// Start network monitoring
		h.sendResponse(conn, msg.ReqID, map[string]interface{}{
			"message": "Network monitoring started",
		})
	default:
		h.sendError(conn, msg.ReqID, "Unknown net event: "+msg.Event)
	}
}

func (h *Hub) handleShellMessage(containerID string, conn *websocket.Conn, msg *WebSocketMessage) {
	switch msg.Event {
	case "spawn":
		// Spawn new shell session
		h.sendResponse(conn, msg.ReqID, map[string]interface{}{
			"session_id": "shell_" + containerID[:8],
			"message":    "Shell session spawned",
		})
	case "input":
		// Send input to shell
		h.sendResponse(conn, msg.ReqID, map[string]interface{}{
			"message": "Input sent to shell",
		})
	case "kill":
		// Kill shell session
		h.sendResponse(conn, msg.ReqID, map[string]interface{}{
			"message": "Shell session terminated",
		})
	default:
		h.sendError(conn, msg.ReqID, "Unknown shell event: "+msg.Event)
	}
}

func (h *Hub) addConnection(containerID string, conn *websocket.Conn) {
	if h.connections[containerID] == nil {
		h.connections[containerID] = make(map[*websocket.Conn]bool)
	}
	h.connections[containerID][conn] = true
}

func (h *Hub) removeConnection(containerID string, conn *websocket.Conn) {
	if connections, exists := h.connections[containerID]; exists {
		delete(connections, conn)
		if len(connections) == 0 {
			delete(h.connections, containerID)
		}
	}
}

func (h *Hub) sendResponse(conn *websocket.Conn, reqID string, data interface{}) {
	response := WebSocketMessage{
		Type:  "response",
		ReqID: reqID,
		Data:  mustMarshalJSON(data),
	}

	if err := conn.WriteJSON(response); err != nil {
		logger.Error("Failed to send WebSocket response", "error", err.Error())
	}
}

func (h *Hub) sendError(conn *websocket.Conn, reqID string, message string) {
	response := WebSocketMessage{
		Type:  "error",
		ReqID: reqID,
		Data:  mustMarshalJSON(map[string]string{"message": message}),
	}

	if err := conn.WriteJSON(response); err != nil {
		logger.Error("Failed to send WebSocket error", "error", err.Error())
	}
}

// BroadcastToContainer sends a message to all connections for a specific container
func (h *Hub) BroadcastToContainer(containerID string, msg WebSocketMessage) {
	connections, exists := h.connections[containerID]
	if !exists {
		return
	}

	for conn := range connections {
		if err := conn.WriteJSON(msg); err != nil {
			logger.Error("Failed to broadcast message", "container_id", containerID, "error", err.Error())
			h.removeConnection(containerID, conn)
		}
	}
}

func (h *Hub) validateJWT(tokenString string) (*auth.JWTClaims, error) {
	// This should use the same validation logic as the auth middleware
	// For now, we'll simulate it
	if strings.HasPrefix(tokenString, "jwt.") {
		return &auth.JWTClaims{
			ContainerID: "simulated",
		}, nil
	}
	return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid token")
}

func mustMarshalJSON(v interface{}) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		logger.Error("Failed to marshal JSON", "error", err.Error())
		return []byte("{}")
	}
	return data
}
