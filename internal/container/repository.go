package container

import (
	"sync"
	"time"

	"runtainer/pkg/logger"
)

// Repository handles container data persistence
type Repository struct {
	containers map[string]*Container
	mutex      sync.RWMutex
}

// NewRepository creates a new container repository
func NewRepository() *Repository {
	return &Repository{
		containers: make(map[string]*Container),
	}
}

// Create stores a new container
func (r *Repository) Create(container *Container) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	container.CreatedAt = time.Now()
	r.containers[container.ID] = container

	logger.Info("Container stored in repository", "id", container.ID)
	return nil
}

// GetByID retrieves a container by ID
func (r *Repository) GetByID(id string) (*Container, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	container, exists := r.containers[id]
	if !exists {
		return nil, ErrContainerNotFound
	}

	return container, nil
}

// List returns all containers
func (r *Repository) List() ([]*Container, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	containers := make([]*Container, 0, len(r.containers))
	for _, container := range r.containers {
		containers = append(containers, container)
	}

	return containers, nil
}

// Update modifies an existing container
func (r *Repository) Update(container *Container) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.containers[container.ID]; !exists {
		return ErrContainerNotFound
	}

	r.containers[container.ID] = container
	logger.Debug("Container updated in repository", "id", container.ID)
	return nil
}

// Delete removes a container from the repository
func (r *Repository) Delete(id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.containers[id]; !exists {
		return ErrContainerNotFound
	}

	delete(r.containers, id)
	logger.Info("Container removed from repository", "id", id)
	return nil
}

// Count returns the number of containers
func (r *Repository) Count() int {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return len(r.containers)
}
