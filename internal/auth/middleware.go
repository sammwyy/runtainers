package auth

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"runtainer/internal/config"
	"runtainer/pkg/logger"
)

// JWTClaims represents the claims in our JWT tokens
type JWTClaims struct {
	ContainerID string   `json:"container_id"`
	Scopes      []string `json:"scopes"`
	jwt.RegisteredClaims
}

// AuthMiddleware validates master token or instance JWT token
func AuthMiddleware(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get token from header or query param
		token := extractToken(c)
		if token == "" {
			logger.Warn("Request without authentication token", "path", c.Path())
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Authentication token required",
			})
		}

		// Check if it's the master token
		if token == cfg.MasterToken {
			c.Locals("auth_type", "master")
			c.Locals("container_id", "")
			logger.Debug("Request authenticated with master token")
			return c.Next()
		}

		// Try to parse as JWT (instance token)
		claims, err := validateJWT(token)
		if err != nil {
			logger.Warn("Invalid JWT token", "error", err.Error())
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": "Invalid authentication token",
			})
		}

		c.Locals("auth_type", "instance")
		c.Locals("container_id", claims.ContainerID)
		c.Locals("scopes", claims.Scopes)
		logger.Debug("Request authenticated with instance token", "container_id", claims.ContainerID)

		return c.Next()
	}
}

// RequireScope checks if the request has the required scope (for instance tokens)
func RequireScope(scope string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authType := c.Locals("auth_type").(string)
		if authType == "master" {
			// Master token has all scopes
			return c.Next()
		}

		scopes, ok := c.Locals("scopes").([]string)
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   true,
				"message": "Access denied",
			})
		}

		for _, s := range scopes {
			if s == scope || s == "*" {
				return c.Next()
			}
		}

		logger.Warn("Insufficient scope", "required", scope, "available", scopes)
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   true,
			"message": "Insufficient permissions",
		})
	}
}

func extractToken(c *fiber.Ctx) string {
	// Check Authorization header
	auth := c.Get("Authorization")
	if auth != "" {
		parts := strings.Split(auth, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			return parts[1]
		}
	}

	// Check query parameter (for Socket.IO)
	return c.Query("token")
}

func validateJWT(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// In production, use a proper secret
		return []byte("runtainer-jwt-secret"), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrInvalidKey
}

// GenerateInstanceToken creates a JWT token for a container
func GenerateInstanceToken(containerID string, scopes []string) (string, error) {
	claims := &JWTClaims{
		ContainerID: containerID,
		Scopes:      scopes,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   containerID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte("runtainer-jwt-secret"))
}
