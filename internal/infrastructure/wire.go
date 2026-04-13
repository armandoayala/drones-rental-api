//go:build wireinject

package infrastructure

import (
	"github.com/google/wire"

	"github.com/armlabs/drones-rental-api/internal/adapters/handlers"
	"github.com/armlabs/drones-rental-api/internal/adapters/repository"
	"github.com/armlabs/drones-rental-api/internal/ports"
	"github.com/armlabs/drones-rental-api/internal/usecases"
)

// providerSet groups all constructors for wire.
var providerSet = wire.NewSet(
	repository.NewInMemoryDroneRepository,
	wire.Bind(new(ports.DroneRepository), new(*repository.InMemoryDroneRepository)),
	usecases.NewDroneInteractor,
	handlers.NewDroneHandler,
	NewServer,
)

// InitializeServer is the wire injector. Run `make wire` to regenerate wire_gen.go.
func InitializeServer() (*Server, error) {
	wire.Build(providerSet)
	return nil, nil
}
