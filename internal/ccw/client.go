package ccw

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"runtainer/pkg/logger"
)

// Client represents a CCW client for communicating with container instances
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new CCW client
func NewClient(host string, port int) *Client {
	return &Client{
		baseURL: fmt.Sprintf("http://%s:%d", host, port),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FileSystemOperations

type ListDirResponse struct {
	Files []FileInfo `json:"files"`
}

type FileInfo struct {
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
}

func (c *Client) ListDirectory(path string) (*ListDirResponse, error) {
	url := fmt.Sprintf("%s/fs/listdir?path=%s", c.baseURL, path)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		logger.Error("CCW ListDirectory request failed", "error", err.Error(), "path", path)
		return nil, fmt.Errorf("list directory request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("CCW returned status %d", resp.StatusCode)
	}

	var result ListDirResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	logger.Debug("CCW ListDirectory successful", "path", path, "files_count", len(result.Files))
	return &result, nil
}

func (c *Client) WriteFile(path, content string) error {
	payload := map[string]string{
		"path":    path,
		"content": content,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	url := fmt.Sprintf("%s/fs/write", c.baseURL)
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		logger.Error("CCW WriteFile request failed", "error", err.Error(), "path", path)
		return fmt.Errorf("write file request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("CCW returned status %d", resp.StatusCode)
	}

	logger.Debug("CCW WriteFile successful", "path", path)
	return nil
}

func (c *Client) ReadFile(path string) (string, error) {
	url := fmt.Sprintf("%s/fs/read?path=%s", c.baseURL, path)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		logger.Error("CCW ReadFile request failed", "error", err.Error(), "path", path)
		return "", fmt.Errorf("read file request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("CCW returned status %d", resp.StatusCode)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	logger.Debug("CCW ReadFile successful", "path", path)
	return string(content), nil
}

// Network Operations

func (c *Client) DownloadFile(url, savePath string) error {
	payload := map[string]string{
		"url":  url,
		"path": savePath,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	apiURL := fmt.Sprintf("%s/net/download", c.baseURL)
	resp, err := c.httpClient.Post(apiURL, "application/json", bytes.NewReader(data))
	if err != nil {
		logger.Error("CCW DownloadFile request failed", "error", err.Error(), "url", url)
		return fmt.Errorf("download file request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("CCW returned status %d", resp.StatusCode)
	}

	logger.Debug("CCW DownloadFile successful", "url", url, "save_path", savePath)
	return nil
}

// Shell Operations

type ShellExecRequest struct {
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
	WorkDir string   `json:"workdir,omitempty"`
}

type ShellExecResponse struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

func (c *Client) ExecuteCommand(command string, args []string, workDir string) (*ShellExecResponse, error) {
	payload := ShellExecRequest{
		Command: command,
		Args:    args,
		WorkDir: workDir,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	url := fmt.Sprintf("%s/shell/exec", c.baseURL)
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		logger.Error("CCW ExecuteCommand request failed", "error", err.Error(), "command", command)
		return nil, fmt.Errorf("execute command request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("CCW returned status %d", resp.StatusCode)
	}

	var result ShellExecResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	logger.Debug("CCW ExecuteCommand successful", "command", command, "exit_code", result.ExitCode)
	return &result, nil
}

// Health check

func (c *Client) Ping() error {
	url := fmt.Sprintf("%s/health", c.baseURL)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("ping request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("CCW health check failed with status %d", resp.StatusCode)
	}

	return nil
}
