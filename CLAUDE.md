# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
make run          # run the API (port 8080)
make build        # compile to ./drone-api binary
make test         # run all tests with race detector
make wire         # regenerate wire_gen.go after changing wire.go
make tidy         # go mod tidy

# Run a single test
go test -v -run TestRegisterDrone_Success ./internal/usecases/...
```

## Architecture

Clean Architecture + Ports & Adapters. Dependency flow: `adapters → usecases → domain`. No layer may import from a layer outside this direction.

```
internal/
  domain/entities/     # Pure Go structs — no framework deps (Drone, DroneStatus)
  ports/               # Output port interfaces (DroneRepository) consumed by use cases
  usecases/            # DroneInteractor — all business logic lives here
  adapters/
    handlers/          # Input adapter: Gin HTTP handlers → use cases
    repository/        # Output adapter: in-memory map+mutex implementing DroneRepository port
  infrastructure/      # Gin server setup + Wire DI wiring
cmd/main.go            # Calls infrastructure.InitializeServer() and starts on :8080
```

## Dependency Injection (Wire)

`infrastructure/wire.go` (build tag `wireinject`) declares providers for `wire gen`. `infrastructure/wire_gen.go` (build tag `!wireinject`) is the generated output actually compiled. After any change to constructors or the provider set, run `make wire`.

## API

Base path: `/armlabs/v1/drones`
All five standard operations: `POST /`, `GET /`, `GET /:id`, `PUT /:id`, `DELETE /:id`

Drone codes are auto-generated in the format `AL-DRONE-XXXX` (4 random uppercase alphanumeric chars) inside `DroneInteractor.generateUniqueCode()` — never supplied by the caller.

## Persistence

In-memory only (`InMemoryDroneRepository`). To swap in a real DB, implement the `ports.DroneRepository` interface and rebind it in `wire.go`.
