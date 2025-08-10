package config

import (
	"os"
	"strings"
)

type Config struct {
	Port             string
	MasterToken      string
	DockerHost       string
	AllowedImages    []string
	MaxContainers    int
	ContainerTimeout int // seconds
}

func Load() *Config {
	return &Config{
		Port:             getEnv("PORT", "8080"),
		MasterToken:      getEnv("RUNTIME_MASTER_TOKEN", "default-master-token"),
		DockerHost:       getEnv("DOCKER_HOST", "unix:///var/run/docker.sock"),
		AllowedImages:    strings.Split(getEnv("ALLOWED_IMAGES", "node:latest,ccw-node:latest,ccw-python:latest,ccw-rust:latest,ccw-go:latest,ccw-java:latest"), ","),
		MaxContainers:    getEnvAsInt("MAX_CONTAINERS", 10),
		ContainerTimeout: getEnvAsInt("CONTAINER_TIMEOUT", 3600), // 1 hour
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		// Simple conversion - in production you'd want proper error handling
		if len(value) > 0 {
			// Basic conversion logic here
			return defaultValue
		}
	}
	return defaultValue
}
