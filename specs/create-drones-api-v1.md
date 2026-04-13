Act as a Senior Backend Engineer expert in Go. Create a REST API for drone rental management under the "ArmLabs" brand.

### Mandatory Technical Requirements:
1. **Language:** Go (Golang).
2. **Architecture:** Clean Architecture combined with Ports & Adapters nomenclature. The Dependency Rule must be strictly respected. Structure the project into the following layers:
   - `internal/domain/entities`: Enterprise business rules (pure data structures, such as the Drone entity).
   - `internal/usecases`: Application business rules (Interactor). Orchestrates the CRUD operations by calling the *Output Ports*.
   - `internal/ports`: Contracts (Interfaces). This layer holds the interfaces that *use cases* need to communicate with the external world (e.g., `DroneRepository`).
   - `internal/adapters/handlers`: Input adapters (HTTP Transport using Gin or Echo) that call the *use cases*.
   - `internal/adapters/repository`: Output adapters (Concrete implementation of the in-memory database that satisfies the `DroneRepository` *port*).
   - `internal/infrastructure`: Frameworks, drivers, web server configuration, and dependency injection.
3. **Persistence:** In-memory database (use a map with a mutex for concurrency) implemented in the `adapters/repository` layer.
4. **Dependency Injection:** Use `google/wire`. Create the `wire.go` file in the infrastructure layer to coordinate the creation of the server, handlers, use cases, and repositories.
5. **Routes:** The base path must be `armlabs/v1/drones`.

### Entity (Domain):
Create the `Drone` entity with the following basic attributes:
- ID (UUID or internally generated string).
- Code (Unique alphanumeric code).
- Brand (Brand name).
- Model (Model name).
- MaxPayload (Maximum payload weight in grams).
- BatteryCapacity (Capacity in mAh).
- Status (Enum: Available, Rented, Maintenance).

### Use Cases:
Create an Interactor to manage the following flows:
- **RegisterDroneUseCase:** Registers a drone and contains the logic to automatically generate the unique `Code` (e.g., AL-DRONE-XXXX).
- **ListDronesUseCase:** Lists all drones.
- **GetDroneByIDUseCase:** Retrieves a drone by its ID.
- **UpdateDroneUseCase:** Modifies the data of an existing drone.
- **DeleteDroneUseCase:** Removes a drone.

### Additional Artifacts:
1. **Dockerfile:** Optimized for Go (multi-stage build).
2. **Makefile:** Include basic commands:
   - `make build`: Compiles the binary.
   - `make run`: Runs the application.
   - `make test`: Runs unit tests.
   - `make wire`: Runs `wire gen ./...` in the appropriate directory to update dependency injection.
3. **Unit Tests:** Create tests mainly focused on the `internal/usecases` layer, using *mocks* for the repository *ports*, ensuring that the application logic and code generation work in isolation.

Generate the code following Go best practices (clean code, explicit error handling, and small interfaces).