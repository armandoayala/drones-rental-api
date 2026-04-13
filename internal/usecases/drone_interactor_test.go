package usecases_test

import (
	"errors"
	"fmt"
	"regexp"
	"sync"
	"testing"

	"github.com/armlabs/drones-rental-api/internal/domain/entities"
	"github.com/armlabs/drones-rental-api/internal/usecases"
)

// --- Mock Repository ---

type mockDroneRepository struct {
	mu     sync.RWMutex
	drones map[string]*entities.Drone
	codes  map[string]struct{}
}

func newMockRepo() *mockDroneRepository {
	return &mockDroneRepository{
		drones: make(map[string]*entities.Drone),
		codes:  make(map[string]struct{}),
	}
}

func (m *mockDroneRepository) Save(d *entities.Drone) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.drones[d.ID] = d
	m.codes[d.Code] = struct{}{}
	return nil
}

func (m *mockDroneRepository) FindAll() ([]*entities.Drone, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]*entities.Drone, 0, len(m.drones))
	for _, d := range m.drones {
		result = append(result, d)
	}
	return result, nil
}

func (m *mockDroneRepository) FindByID(id string) (*entities.Drone, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, ok := m.drones[id]
	if !ok {
		return nil, fmt.Errorf("drone %q not found", id)
	}
	return d, nil
}

func (m *mockDroneRepository) Update(d *entities.Drone) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.drones[d.ID]; !ok {
		return fmt.Errorf("drone %q not found", d.ID)
	}
	m.drones[d.ID] = d
	return nil
}

func (m *mockDroneRepository) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.drones[id]
	if !ok {
		return fmt.Errorf("drone %q not found", id)
	}
	delete(m.codes, d.Code)
	delete(m.drones, id)
	return nil
}

func (m *mockDroneRepository) ExistsByCode(code string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.codes[code]
	return ok, nil
}

// --- Helpers ---

var codePattern = regexp.MustCompile(`^AL-DRONE-[A-Z0-9]{4}$`)

func validInput() usecases.RegisterDroneInput {
	return usecases.RegisterDroneInput{
		Brand:           "DJI",
		Model:           "Phantom 4",
		MaxPayload:      500,
		BatteryCapacity: 5870,
	}
}

// --- Tests ---

func TestRegisterDrone_Success(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())

	drone, err := interactor.RegisterDrone(validInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if drone.ID == "" {
		t.Error("expected non-empty ID")
	}
	if !codePattern.MatchString(drone.Code) {
		t.Errorf("code %q does not match pattern AL-DRONE-XXXX", drone.Code)
	}
	if drone.Brand != "DJI" {
		t.Errorf("expected brand DJI, got %s", drone.Brand)
	}
	if drone.Status != entities.StatusAvailable {
		t.Errorf("expected default status Available, got %s", drone.Status)
	}
}

func TestRegisterDrone_DefaultsToAvailable(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())
	drone, err := interactor.RegisterDrone(validInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if drone.Status != entities.StatusAvailable {
		t.Errorf("expected Available, got %s", drone.Status)
	}
}

func TestRegisterDrone_ValidationErrors(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())

	cases := []struct {
		name  string
		input usecases.RegisterDroneInput
	}{
		{"missing brand", usecases.RegisterDroneInput{Model: "X", MaxPayload: 100, BatteryCapacity: 100}},
		{"missing model", usecases.RegisterDroneInput{Brand: "X", MaxPayload: 100, BatteryCapacity: 100}},
		{"zero payload", usecases.RegisterDroneInput{Brand: "X", Model: "X", MaxPayload: 0, BatteryCapacity: 100}},
		{"zero battery", usecases.RegisterDroneInput{Brand: "X", Model: "X", MaxPayload: 100, BatteryCapacity: 0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := interactor.RegisterDrone(tc.input)
			if err == nil {
				t.Error("expected validation error, got nil")
			}
		})
	}
}

func TestRegisterDrone_GeneratesUniqueCode(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())

	codes := make(map[string]struct{})
	for i := 0; i < 20; i++ {
		drone, err := interactor.RegisterDrone(validInput())
		if err != nil {
			t.Fatalf("unexpected error on iteration %d: %v", i, err)
		}
		if _, dup := codes[drone.Code]; dup {
			t.Errorf("duplicate code generated: %s", drone.Code)
		}
		codes[drone.Code] = struct{}{}
	}
}

func TestListDrones(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())

	for i := 0; i < 3; i++ {
		if _, err := interactor.RegisterDrone(validInput()); err != nil {
			t.Fatalf("register error: %v", err)
		}
	}

	drones, err := interactor.ListDrones()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(drones) != 3 {
		t.Errorf("expected 3 drones, got %d", len(drones))
	}
}

func TestGetDroneByID_Found(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())
	created, _ := interactor.RegisterDrone(validInput())

	found, err := interactor.GetDroneByID(created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("expected ID %s, got %s", created.ID, found.ID)
	}
}

func TestGetDroneByID_NotFound(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())
	_, err := interactor.GetDroneByID("non-existent-id")
	if err == nil {
		t.Error("expected error for non-existent ID")
	}
}

func TestGetDroneByID_EmptyID(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())
	_, err := interactor.GetDroneByID("")
	if err == nil {
		t.Error("expected error for empty ID")
	}
}

func TestUpdateDrone_Success(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())
	created, _ := interactor.RegisterDrone(validInput())

	updated, err := interactor.UpdateDrone(created.ID, usecases.UpdateDroneInput{
		Brand:  "Autel",
		Status: entities.StatusRented,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Brand != "Autel" {
		t.Errorf("expected brand Autel, got %s", updated.Brand)
	}
	if updated.Status != entities.StatusRented {
		t.Errorf("expected status Rented, got %s", updated.Status)
	}
	// Unchanged fields remain
	if updated.Model != "Phantom 4" {
		t.Errorf("expected model Phantom 4, got %s", updated.Model)
	}
}

func TestUpdateDrone_NotFound(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())
	_, err := interactor.UpdateDrone("ghost-id", usecases.UpdateDroneInput{Brand: "X"})
	if err == nil {
		t.Error("expected error for non-existent drone")
	}
}

func TestDeleteDrone_Success(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())
	created, _ := interactor.RegisterDrone(validInput())

	if err := interactor.DeleteDrone(created.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err := interactor.GetDroneByID(created.ID)
	if err == nil {
		t.Error("expected drone to be deleted")
	}
}

func TestDeleteDrone_NotFound(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())
	err := interactor.DeleteDrone("ghost-id")
	if err == nil {
		t.Error("expected error for non-existent drone")
	}
}

func TestDeleteDrone_EmptyID(t *testing.T) {
	interactor := usecases.NewDroneInteractor(newMockRepo())
	err := interactor.DeleteDrone("")
	if !errors.Is(err, err) || err == nil {
		t.Error("expected error for empty ID")
	}
}
