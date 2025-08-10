package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type CLIConfig struct {
	BaseURL     string
	MasterToken string
}

func main() {
	var (
		baseURL     = flag.String("url", "http://localhost:8080", "Runtainer server URL")
		masterToken = flag.String("token", "", "Master token for authentication")
		command     = flag.String("cmd", "", "Command to execute (create, list, start, stop, delete)")
		containerID = flag.String("id", "", "Container ID")
		image       = flag.String("image", "ccw-node:latest", "Container image")
		configFile  = flag.String("config", "", "JSON config file for container creation")
		zipFile     = flag.String("zip", "", "ZIP file to initialize container")
	)
	flag.Parse()

	if *masterToken == "" {
		fmt.Fprintf(os.Stderr, "Error: Master token is required\n")
		os.Exit(1)
	}

	config := &CLIConfig{
		BaseURL:     *baseURL,
		MasterToken: *masterToken,
	}

	client := NewRuntainerClient(config)

	switch *command {
	case "create":
		handleCreate(client, *image, *configFile, *zipFile)
	case "list":
		handleList(client)
	case "start":
		if *containerID == "" {
			fmt.Fprintf(os.Stderr, "Error: Container ID is required for start command\n")
			os.Exit(1)
		}
		handleStart(client, *containerID)
	case "stop":
		if *containerID == "" {
			fmt.Fprintf(os.Stderr, "Error: Container ID is required for stop command\n")
			os.Exit(1)
		}
		handleStop(client, *containerID)
	case "delete":
		if *containerID == "" {
			fmt.Fprintf(os.Stderr, "Error: Container ID is required for delete command\n")
			os.Exit(1)
		}
		handleDelete(client, *containerID)
	case "status":
		if *containerID == "" {
			fmt.Fprintf(os.Stderr, "Error: Container ID is required for status command\n")
			os.Exit(1)
		}
		handleStatus(client, *containerID)
	default:
		fmt.Printf("Usage: %s [options] -cmd <command>\n", os.Args[0])
		fmt.Printf("Commands: create, list, start, stop, delete, status\n")
		flag.PrintDefaults()
		os.Exit(1)
	}
}

func handleCreate(client *RuntainerClient, image, configFile, zipFile string) {
	req := CreateContainerRequest{
		Image: image,
		Config: ContainerConfig{
			Env:     make(map[string]string),
			Ports:   []PortMapping{},
			Volumes: []VolumeMapping{},
		},
	}

	if configFile != "" {
		data, err := os.ReadFile(configFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading config file: %v\n", err)
			os.Exit(1)
		}
		if err := json.Unmarshal(data, &req.Config); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing config file: %v\n", err)
			os.Exit(1)
		}
	}

	if zipFile != "" {
		data, err := os.ReadFile(zipFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading ZIP file: %v\n", err)
			os.Exit(1)
		}
		req.InitZipBase64 = encodeBase64(data)
	}

	resp, err := client.CreateContainer(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating container: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Container created successfully:\n")
	fmt.Printf("ID: %s\n", resp.ContainerID)
	fmt.Printf("Status: %s\n", resp.Status)
	fmt.Printf("CCW Port: %d\n", resp.CCWPort)
}

func handleList(client *RuntainerClient) {
	containers, err := client.ListContainers()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing containers: %v\n", err)
		os.Exit(1)
	}

	if len(containers) == 0 {
		fmt.Println("No containers found")
		return
	}

	fmt.Printf("%-36s %-15s %-10s %-8s\n", "ID", "IMAGE", "STATUS", "CCW_PORT")
	fmt.Println(string(make([]byte, 75)))
	for _, container := range containers {
		fmt.Printf("%-36s %-15s %-10s %-8d\n",
			container.ContainerID,
			container.Image,
			container.Status,
			container.CCWPort)
	}
}

func handleStart(client *RuntainerClient, containerID string) {
	if err := client.StartContainer(containerID); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting container: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Container %s started successfully\n", containerID)
}

func handleStop(client *RuntainerClient, containerID string) {
	if err := client.StopContainer(containerID); err != nil {
		fmt.Fprintf(os.Stderr, "Error stopping container: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Container %s stopped successfully\n", containerID)
}

func handleDelete(client *RuntainerClient, containerID string) {
	if err := client.DeleteContainer(containerID); err != nil {
		fmt.Fprintf(os.Stderr, "Error deleting container: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Container %s deleted successfully\n", containerID)
}

func handleStatus(client *RuntainerClient, containerID string) {
	container, err := client.GetContainer(containerID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting container status: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Container Status:\n")
	fmt.Printf("ID: %s\n", container.ContainerID)
	fmt.Printf("Image: %s\n", container.Image)
	fmt.Printf("Status: %s\n", container.Status)
	fmt.Printf("CCW Port: %d\n", container.CCWPort)
	fmt.Printf("Created At: %s\n", container.CreatedAt.Format("2006-01-02 15:04:05"))
}
