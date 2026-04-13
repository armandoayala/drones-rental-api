package repository

import (
	"fmt"
	"sync"

	"github.com/armlabs/drones-rental-api/internal/domain/entities"
)

// InMemoryDroneRepository is the output adapter that satisfies the DroneRepository port.
// It stores drones in a thread-safe in-memory map.
type InMemoryDroneRepository struct {
	mu     sync.RWMutex
	store  map[string]*entities.Drone
	codes  map[string]struct{}
}

// NewInMemoryDroneRepository creates a ready-to-use InMemoryDroneRepository.
func NewInMemoryDroneRepository() *InMemoryDroneRepository {
	return &InMemoryDroneRepository{
		store: make(map[string]*entities.Drone),
		codes: make(map[string]struct{}),
	}
}

func (r *InMemoryDroneRepository) Save(drone *entities.Drone) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[drone.ID] = drone
	r.codes[drone.Code] = struct{}{}
	return nil
}

func (r *InMemoryDroneRepository) FindAll() ([]*entities.Drone, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*entities.Drone, 0, len(r.store))
	for _, d := range r.store {
		result = append(result, d)
	}
	return result, nil
}

func (r *InMemoryDroneRepository) FindByID(id string) (*entities.Drone, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.store[id]
	if !ok {
		return nil, fmt.Errorf("drone with id %q not found", id)
	}
	return d, nil
}

func (r *InMemoryDroneRepository) Update(drone *entities.Drone) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.store[drone.ID]; !ok {
		return fmt.Errorf("drone with id %q not found", drone.ID)
	}
	r.store[drone.ID] = drone
	return nil
}

func (r *InMemoryDroneRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.store[id]
	if !ok {
		return fmt.Errorf("drone with id %q not found", id)
	}
	delete(r.codes, d.Code)
	delete(r.store, id)
	return nil
}

func (r *InMemoryDroneRepository) ExistsByCode(code string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.codes[code]
	return ok, nil
}
