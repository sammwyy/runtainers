package container

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"github.com/google/uuid"

	"runtainer/internal/auth"
	"runtainer/internal/config"
	"runtainer/pkg/errors"
	"runtainer/pkg/logger"
)

var (
	ErrContainerNotFound    = errors.New("CONTAINER_NOT_FOUND", "Container not found")
	ErrImageNotAllowed      = errors.New("IMAGE_NOT_ALLOWED", "Container image not allowed")
	ErrMaxContainersReached = errors.New("MAX_CONTAINERS", "Maximum number of containers reached")
	ErrInvalidZipData       = errors.New("INVALID_ZIP", "Invalid ZIP data provided")
	ErrDockerClient         = errors.New("DOCKER_CLIENT", "Docker client error")
)

// Service handles container business logic
type Service struct {
	repo         *Repository
	config       *config.Config
	dockerClient *client.Client
}

// NewService creates a new container service
func NewService(repo *Repository, cfg *config.Config) (*Service, error) {
	// Create Docker client
	dockerClient, err := client.NewClientWithOpts(
		client.WithHost(cfg.DockerHost),
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		logger.Error("Failed to create Docker client", "error", err.Error(), "host", cfg.DockerHost)
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}

	// Test Docker connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = dockerClient.Ping(ctx)
	if err != nil {
		logger.Error("Failed to ping Docker daemon", "error", err.Error())
		return nil, fmt.Errorf("failed to connect to Docker daemon: %w", err)
	}

	logger.Info("Docker client initialized successfully", "host", cfg.DockerHost)

	return &Service{
		repo:         repo,
		config:       cfg,
		dockerClient: dockerClient,
	}, nil
}

// CreateContainer creates a new container with CCW
func (s *Service) CreateContainer(req *CreateContainerRequest) (*CreateContainerResponse, error) {
	logger.Info("Creating new container", "image", req.Image)

	// Validate image
	if !s.isImageAllowed(req.Image) {
		logger.Warn("Attempt to create container with disallowed image", "image", req.Image)
		return nil, ErrImageNotAllowed
	}

	// Check container limit
	if s.repo.Count() >= s.config.MaxContainers {
		logger.Warn("Maximum number of containers reached", "max", s.config.MaxContainers)
		return nil, ErrMaxContainersReached
	}

	// Generate container ID
	containerID := uuid.New().String()

	// Assign CCW port
	ccwPort, err := s.getAvailablePort()
	if err != nil {
		logger.Error("Failed to assign CCW port", "error", err.Error())
		return nil, fmt.Errorf("failed to assign port: %w", err)
	}

	// Generate instance token
	scopes := []string{"start", "stop", "fs", "net", "shell"} // Full access for now
	instanceToken, err := auth.GenerateInstanceToken(containerID, scopes)
	if err != nil {
		logger.Error("Failed to generate instance token", "error", err.Error())
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Create container struct
	containerObj := &Container{
		ID:            containerID,
		Image:         req.Image,
		Status:        StatusCreated,
		CCWPort:       ccwPort,
		Config:        req.Config,
		InstanceToken: instanceToken,
	}

	// Handle ZIP initialization if provided
	var initData []byte
	if req.InitZipBase64 != "" {
		initData, err = s.validateAndDecodeZipData(req.InitZipBase64)
		if err != nil {
			logger.Error("Invalid ZIP data provided", "error", err.Error())
			return nil, ErrInvalidZipData
		}
		logger.Info("ZIP initialization data provided", "container_id", containerID, "size", len(initData))
	}

	// Create Docker container
	dockerID, err := s.createDockerContainer(containerObj, initData)
	if err != nil {
		logger.Error("Failed to create Docker container", "error", err.Error())
		return nil, fmt.Errorf("failed to create Docker container: %w", err)
	}

	containerObj.DockerID = dockerID
	containerObj.Status = StatusRunning

	// Store container
	if err := s.repo.Create(containerObj); err != nil {
		// If storing fails, clean up the Docker container
		if removeErr := s.removeDockerContainer(dockerID); removeErr != nil {
			logger.Error("Failed to cleanup Docker container after store failure", "docker_id", dockerID, "error", removeErr.Error())
		}
		logger.Error("Failed to store container", "error", err.Error())
		return nil, fmt.Errorf("failed to store container: %w", err)
	}

	logger.Info("Container created successfully", "id", containerID, "docker_id", dockerID)

	return &CreateContainerResponse{
		ContainerID:   containerID,
		InstanceToken: instanceToken,
		Status:        containerObj.Status,
		CCWPort:       ccwPort,
	}, nil
}

// GetContainer retrieves a container by ID
func (s *Service) GetContainer(id string) (*Container, error) {
	logger.Debug("Retrieving container", "id", id)
	return s.repo.GetByID(id)
}

// ListContainers returns all containers
func (s *Service) ListContainers() ([]*Container, error) {
	logger.Debug("Listing all containers")
	return s.repo.List()
}

// StartContainer starts a stopped container
func (s *Service) StartContainer(id string) error {
	logger.Info("Starting container", "id", id)

	containerObj, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if containerObj.Status == StatusRunning {
		logger.Warn("Container already running", "id", id)
		return nil // Already running
	}

	// Start Docker container
	if err := s.startDockerContainer(containerObj.DockerID); err != nil {
		logger.Error("Failed to start Docker container", "id", id, "error", err.Error())
		return fmt.Errorf("failed to start container: %w", err)
	}

	containerObj.Status = StatusRunning
	if err := s.repo.Update(containerObj); err != nil {
		logger.Error("Failed to update container status", "id", id, "error", err.Error())
		return err
	}

	logger.Info("Container started successfully", "id", id)
	return nil
}

// StopContainer stops a running container
func (s *Service) StopContainer(id string) error {
	logger.Info("Stopping container", "id", id)

	containerObj, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if containerObj.Status == StatusStopped {
		logger.Warn("Container already stopped", "id", id)
		return nil // Already stopped
	}

	// Stop Docker container
	if err := s.stopDockerContainer(containerObj.DockerID); err != nil {
		logger.Error("Failed to stop Docker container", "id", id, "error", err.Error())
		return fmt.Errorf("failed to stop container: %w", err)
	}

	containerObj.Status = StatusStopped
	if err := s.repo.Update(containerObj); err != nil {
		logger.Error("Failed to update container status", "id", id, "error", err.Error())
		return err
	}

	logger.Info("Container stopped successfully", "id", id)
	return nil
}

// DeleteContainer removes a container completely
func (s *Service) DeleteContainer(id string) error {
	logger.Info("Deleting container", "id", id)

	containerObj, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	// Stop container if running
	if containerObj.Status == StatusRunning {
		if err := s.stopDockerContainer(containerObj.DockerID); err != nil {
			logger.Error("Failed to stop container before deletion", "id", id, "error", err.Error())
		}
	}

	// Remove Docker container
	if err := s.removeDockerContainer(containerObj.DockerID); err != nil {
		logger.Error("Failed to remove Docker container", "id", id, "error", err.Error())
		return fmt.Errorf("failed to remove container: %w", err)
	}

	// Remove from repository
	if err := s.repo.Delete(id); err != nil {
		logger.Error("Failed to remove container from repository", "id", id, "error", err.Error())
		return err
	}

	logger.Info("Container deleted successfully", "id", id)
	return nil
}

// Cleanup stops and removes all containers (for graceful shutdown)
func (s *Service) Cleanup(ctx context.Context) {
	logger.Info("Starting container cleanup")

	containers, err := s.repo.List()
	if err != nil {
		logger.Error("Failed to list containers for cleanup", "error", err.Error())
		return
	}

	for _, containerObj := range containers {
		select {
		case <-ctx.Done():
			logger.Warn("Cleanup interrupted by context cancellation")
			return
		default:
		}

		if containerObj.Status == StatusRunning {
			if err := s.StopContainer(containerObj.ID); err != nil {
				logger.Error("Failed to stop container during cleanup", "id", containerObj.ID, "error", err.Error())
			}
		}
	}

	// Close Docker client
	if err := s.dockerClient.Close(); err != nil {
		logger.Error("Failed to close Docker client", "error", err.Error())
	}

	logger.Info("Container cleanup completed")
}

// Helper methods

func (s *Service) isImageAllowed(image string) bool {
	for _, allowed := range s.config.AllowedImages {
		if strings.TrimSpace(allowed) == image {
			return true
		}
	}
	return false
}

func (s *Service) getAvailablePort() (int, error) {
	// Simple port assignment - in production use proper port management
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()

	addr := listener.Addr().(*net.TCPAddr)
	return addr.Port, nil
}

func (s *Service) validateAndDecodeZipData(zipBase64 string) ([]byte, error) {
	// Decode base64
	zipData, err := base64.StdEncoding.DecodeString(zipBase64)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 encoding: %w", err)
	}

	// Validate ZIP format by trying to read it
	zipReader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("invalid ZIP format: %w", err)
	}

	// Basic validation - check if ZIP has files
	if len(zipReader.File) == 0 {
		return nil, fmt.Errorf("ZIP archive is empty")
	}

	logger.Debug("ZIP validation successful", "files_count", len(zipReader.File))
	return zipData, nil
}

// Docker client methods

func (s *Service) createDockerContainer(containerObj *Container, initData []byte) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Pull image if not exists
	if err := s.ensureImageExists(ctx, containerObj.Image); err != nil {
		return "", fmt.Errorf("failed to ensure image exists: %w", err)
	}

	// Prepare container configuration
	containerConfig := &container.Config{
		Image: containerObj.Image,
		ExposedPorts: nat.PortSet{
			nat.Port(fmt.Sprintf("%d/tcp", containerObj.CCWPort)): struct{}{},
		},
		Labels: map[string]string{
			"runtainer.id":    containerObj.ID,
			"runtainer.image": containerObj.Image,
		},
		WorkingDir: "/workspace",
		Env: []string{
			fmt.Sprintf("CCW_PORT=%d", containerObj.CCWPort),
			fmt.Sprintf("INSTANCE_TOKEN=%s", containerObj.InstanceToken),
		},
	}

	// Host configuration with port mapping
	hostConfig := &container.HostConfig{
		PortBindings: map[nat.Port][]nat.PortBinding{
			nat.Port(fmt.Sprintf("%d/tcp", containerObj.CCWPort)): {
				{HostPort: fmt.Sprintf("%d", containerObj.CCWPort)},
			},
		},
		AutoRemove: false, // We handle removal manually
		RestartPolicy: container.RestartPolicy{
			Name: "no",
		},
	}

	// Add volume mount for workspace
	if len(initData) > 0 {
		// In production, you might want to create a temporary volume
		// and extract the ZIP there before mounting
		hostConfig.Mounts = []mount.Mount{
			{
				Type:   mount.TypeTmpfs,
				Target: "/workspace",
			},
		}
	}

	// Create container
	resp, err := s.dockerClient.ContainerCreate(
		ctx,
		containerConfig,
		hostConfig,
		nil, // NetworkingConfig
		nil, // Platform
		fmt.Sprintf("runtainer-%s", containerObj.ID[:8]),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create Docker container: %w", err)
	}

	dockerID := resp.ID

	// Handle ZIP initialization if provided
	if len(initData) > 0 {
		if err := s.extractZipToContainer(ctx, dockerID, initData); err != nil {
			// Clean up container on failure
			s.dockerClient.ContainerRemove(ctx, dockerID, container.RemoveOptions{Force: true})
			return "", fmt.Errorf("failed to extract ZIP to container: %w", err)
		}
	}

	// Start the container
	if err := s.dockerClient.ContainerStart(ctx, dockerID, container.StartOptions{}); err != nil {
		// Clean up container on failure
		s.dockerClient.ContainerRemove(ctx, dockerID, container.RemoveOptions{Force: true})
		return "", fmt.Errorf("failed to start Docker container: %w", err)
	}

	logger.Debug("Docker container created and started", "docker_id", dockerID, "image", containerObj.Image)
	return dockerID, nil
}

func (s *Service) startDockerContainer(dockerID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := s.dockerClient.ContainerStart(ctx, dockerID, container.StartOptions{})
	if err != nil {
		return fmt.Errorf("docker start error: %w", err)
	}

	logger.Debug("Docker container started", "docker_id", dockerID)
	return nil
}

func (s *Service) stopDockerContainer(dockerID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	timeoutSeconds := int(s.config.ContainerTimeout)
	err := s.dockerClient.ContainerStop(ctx, dockerID, container.StopOptions{Timeout: &timeoutSeconds})
	if err != nil {
		return fmt.Errorf("docker stop error: %w", err)
	}

	logger.Debug("Docker container stopped", "docker_id", dockerID)
	return nil
}

func (s *Service) removeDockerContainer(dockerID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := s.dockerClient.ContainerRemove(ctx, dockerID, container.RemoveOptions{
		Force: true, // Force removal even if running
	})
	if err != nil {
		return fmt.Errorf("docker remove error: %w", err)
	}

	logger.Debug("Docker container removed", "docker_id", dockerID)
	return nil
}

func (s *Service) ensureImageExists(ctx context.Context, imageId string) error {
	images, err := s.dockerClient.ImageList(ctx, image.ListOptions{
		All:     false,
		Filters: filters.NewArgs(),
	})
	if err != nil {
		return fmt.Errorf("failed to list images: %w", err)
	}

	for _, img := range images {
		for _, tag := range img.RepoTags {
			if tag == imageId {
				logger.Debug("Image found locally", "image", imageId)
				return nil
			}
		}
	}

	// Image not found, try to pull it
	logger.Info("Pulling image", "image", imageId)
	reader, err := s.dockerClient.ImagePull(ctx, imageId, image.PullOptions{})
	if err != nil {
		return fmt.Errorf("failed to pull image: %w", err)
	}
	defer reader.Close()

	// Read the pull response to ensure it completes
	_, err = io.Copy(io.Discard, reader)
	if err != nil {
		return fmt.Errorf("failed to complete image pull: %w", err)
	}

	logger.Info("Image pulled successfully", "image", imageId)
	return nil
}

func (s *Service) extractZipToContainer(ctx context.Context, dockerID string, zipData []byte) error {
	// Create a tar archive from the ZIP data to copy to container
	// Docker API expects tar format for copying files

	// Read ZIP contents
	zipReader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return fmt.Errorf("failed to read ZIP: %w", err)
	}

	// For now, we'll just log that we would extract the ZIP
	// In a full implementation, you'd convert ZIP to TAR and use CopyToContainer (Please see TODO.md)
	logger.Info("ZIP extraction to container", "docker_id", dockerID, "files", len(zipReader.File))

	// TODO: Implement actual ZIP extraction using s.dockerClient.CopyToContainer()
	// This would involve converting the ZIP to a TAR archive and copying it

	return nil
}
