package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type RuntainerClient struct {
	baseURL     string
	masterToken string
	httpClient  *http.Client
}

type CreateContainerRequest struct {
	Image         string          `json:"image"`
	Config        ContainerConfig `json:"config"`
	InitZipBase64 string          `json:"initZipBase64,omitempty"`
}

type ContainerConfig struct {
	Env     map[string]string `json:"env"`
	Ports   []PortMapping     `json:"ports"`
	Volumes []VolumeMapping   `json:"volumes"`
}

type PortMapping struct {
	Host      int `json:"host"`
	Container int `json:"container"`
}

type VolumeMapping struct {
	HostPath      string `json:"host_path"`
	ContainerPath string `json:"container_path"`
}

type CreateContainerResponse struct {
	ContainerID   string `json:"container_id"`
	InstanceToken string `json:"instance_token"`
	Status        string `json:"status"`
	CCWPort       int    `json:"ccw_port"`
}

type Container struct {
	ContainerID   string    `json:"container_id"`
	Image         string    `json:"image"`
	Status        string    `json:"status"`
	CCWPort       int       `json:"ccw_port"`
	CreatedAt     time.Time `json:"created_at"`
	InstanceToken string    `json:"instance_token,omitempty"`
}

func NewRuntainerClient(config *CLIConfig) *RuntainerClient {
	return &RuntainerClient{
		baseURL:     config.BaseURL,
		masterToken: config.MasterToken,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *RuntainerClient) CreateContainer(req CreateContainerRequest) (*CreateContainerResponse, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.makeRequest("POST", "/containers", bytes.NewReader(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateContainerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

func (c *RuntainerClient) ListContainers() ([]Container, error) {
	resp, err := c.makeRequest("GET", "/containers", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var containers []Container
	if err := json.NewDecoder(resp.Body).Decode(&containers); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return containers, nil
}

func (c *RuntainerClient) GetContainer(containerID string) (*Container, error) {
	resp, err := c.makeRequest("GET", "/containers/"+containerID, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var container Container
	if err := json.NewDecoder(resp.Body).Decode(&container); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &container, nil
}

func (c *RuntainerClient) StartContainer(containerID string) error {
	resp, err := c.makeRequest("POST", "/containers/"+containerID+"/start", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (c *RuntainerClient) StopContainer(containerID string) error {
	resp, err := c.makeRequest("POST", "/containers/"+containerID+"/stop", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (c *RuntainerClient) DeleteContainer(containerID string) error {
	resp, err := c.makeRequest("DELETE", "/containers/"+containerID, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (c *RuntainerClient) makeRequest(method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.masterToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("server error %d: %s", resp.StatusCode, string(body))
	}

	return resp, nil
}

func encodeBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}
