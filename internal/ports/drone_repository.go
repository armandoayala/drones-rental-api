package ports

import "github.com/armlabs/drones-rental-api/internal/domain/entities"

// DroneRepository is the output port (interface) that use cases rely on.
// Concrete adapters in internal/adapters/repository must satisfy this contract.
type DroneRepository interface {
	Save(drone *entities.Drone) error
	FindAll() ([]*entities.Drone, error)
	FindByID(id string) (*entities.Drone, error)
	Update(drone *entities.Drone) error
	Delete(id string) error
	ExistsByCode(code string) (bool, error)
}
