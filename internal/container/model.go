package container

import (
	"time"
)

// Container represents a Runtainer container
type Container struct {
	ID            string          `json:"container_id"`
	DockerID      string          `json:"docker_id"`
	Image         string          `json:"image"`
	Status        string          `json:"status"`
	CCWPort       int             `json:"ccw_port"`
	CreatedAt     time.Time       `json:"created_at"`
	Config        ContainerConfig `json:"config"`
	InstanceToken string          `json:"instance_token,omitempty"`
}

// ContainerConfig holds container configuration
type ContainerConfig struct {
	Env     map[string]string `json:"env"`
	Ports   []PortMapping     `json:"ports"`
	Volumes []VolumeMapping   `json:"volumes"`
}

// PortMapping represents a port mapping
type PortMapping struct {
	Host      int `json:"host"`
	Container int `json:"container"`
}

// VolumeMapping represents a volume mapping
type VolumeMapping struct {
	HostPath      string `json:"host_path"`
	ContainerPath string `json:"container_path"`
}

// CreateContainerRequest represents the request payload for creating containers
type CreateContainerRequest struct {
	Image         string          `json:"image"`
	Config        ContainerConfig `json:"config"`
	InitZipBase64 string          `json:"initZipBase64,omitempty"`
}

// CreateContainerResponse represents the response for creating containers
type CreateContainerResponse struct {
	ContainerID   string `json:"container_id"`
	InstanceToken string `json:"instance_token"`
	Status        string `json:"status"`
	CCWPort       int    `json:"ccw_port"`
}

// FileOperation represents file system operations
type FileOperation struct {
	Path    string `json:"path"`
	Content string `json:"content,omitempty"`
}

// NetworkOperation represents network operations
type NetworkOperation struct {
	URL  string `json:"url"`
	Path string `json:"path"`
}

// ShellOperation represents shell operations
type ShellOperation struct {
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
	WorkDir string   `json:"workdir,omitempty"`
}

// ShellResult represents shell command execution result
type ShellResult struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

// Status constants
const (
	StatusCreated = "created"
	StatusRunning = "running"
	StatusStopped = "stopped"
	StatusExited  = "exited"
	StatusError   = "error"
)
