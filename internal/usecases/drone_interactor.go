package usecases

import (
	"errors"
	"fmt"
	"math/rand"

	"github.com/google/uuid"

	"github.com/armlabs/drones-rental-api/internal/domain/entities"
	"github.com/armlabs/drones-rental-api/internal/ports"
)

// codeAlphabet contains the characters used to generate the drone code suffix.
const codeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// RegisterDroneInput holds the data required to register a new drone.
type RegisterDroneInput struct {
	Brand           string
	Model           string
	MaxPayload      int
	BatteryCapacity int
	Status          entities.DroneStatus
}

// UpdateDroneInput holds the data allowed when updating a drone.
type UpdateDroneInput struct {
	Brand           string
	Model           string
	MaxPayload      int
	BatteryCapacity int
	Status          entities.DroneStatus
}

// DroneInteractor orchestrates all drone use cases.
type DroneInteractor struct {
	repo ports.DroneRepository
}

// NewDroneInteractor creates a new DroneInteractor with the provided repository.
func NewDroneInteractor(repo ports.DroneRepository) *DroneInteractor {
	return &DroneInteractor{repo: repo}
}

// RegisterDrone creates and persists a new Drone with an auto-generated unique Code.
func (i *DroneInteractor) RegisterDrone(input RegisterDroneInput) (*entities.Drone, error) {
	if input.Brand == "" {
		return nil, errors.New("brand is required")
	}
	if input.Model == "" {
		return nil, errors.New("model is required")
	}
	if input.MaxPayload <= 0 {
		return nil, errors.New("max_payload must be greater than zero")
	}
	if input.BatteryCapacity <= 0 {
		return nil, errors.New("battery_capacity must be greater than zero")
	}

	status := input.Status
	if status == "" {
		status = entities.StatusAvailable
	}

	code, err := i.generateUniqueCode()
	if err != nil {
		return nil, fmt.Errorf("generating code: %w", err)
	}

	drone := &entities.Drone{
		ID:              uuid.New().String(),
		Code:            code,
		Brand:           input.Brand,
		Model:           input.Model,
		MaxPayload:      input.MaxPayload,
		BatteryCapacity: input.BatteryCapacity,
		Status:          status,
	}

	if err := i.repo.Save(drone); err != nil {
		return nil, fmt.Errorf("saving drone: %w", err)
	}
	return drone, nil
}

// ListDrones returns all registered drones.
func (i *DroneInteractor) ListDrones() ([]*entities.Drone, error) {
	return i.repo.FindAll()
}

// GetDroneByID retrieves a single drone by its ID.
func (i *DroneInteractor) GetDroneByID(id string) (*entities.Drone, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	return i.repo.FindByID(id)
}

// UpdateDrone modifies the mutable fields of an existing drone.
func (i *DroneInteractor) UpdateDrone(id string, input UpdateDroneInput) (*entities.Drone, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}

	drone, err := i.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if input.Brand != "" {
		drone.Brand = input.Brand
	}
	if input.Model != "" {
		drone.Model = input.Model
	}
	if input.MaxPayload > 0 {
		drone.MaxPayload = input.MaxPayload
	}
	if input.BatteryCapacity > 0 {
		drone.BatteryCapacity = input.BatteryCapacity
	}
	if input.Status != "" {
		drone.Status = input.Status
	}

	if err := i.repo.Update(drone); err != nil {
		return nil, fmt.Errorf("updating drone: %w", err)
	}
	return drone, nil
}

// DeleteDrone removes a drone from the repository.
func (i *DroneInteractor) DeleteDrone(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return i.repo.Delete(id)
}

// generateUniqueCode produces an "AL-DRONE-XXXX" code that does not collide
// with any existing code in the repository.
func (i *DroneInteractor) generateUniqueCode() (string, error) {
	const maxAttempts = 10
	for attempt := 0; attempt < maxAttempts; attempt++ {
		suffix := randomSuffix(4)
		code := fmt.Sprintf("AL-DRONE-%s", suffix)

		exists, err := i.repo.ExistsByCode(code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", errors.New("could not generate a unique drone code after maximum attempts")
}

func randomSuffix(n int) string {
	b := make([]byte, n)
	for idx := range b {
		b[idx] = codeAlphabet[rand.Intn(len(codeAlphabet))]
	}
	return string(b)
}
