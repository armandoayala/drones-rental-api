package entities

// DroneStatus represents the operational state of a drone.
type DroneStatus string

const (
	StatusAvailable   DroneStatus = "Available"
	StatusRented      DroneStatus = "Rented"
	StatusMaintenance DroneStatus = "Maintenance"
)

// Drone is the core enterprise business entity.
type Drone struct {
	ID              string
	Code            string      // Unique alphanumeric code, e.g. AL-DRONE-A3F2
	Brand           string
	Model           string
	MaxPayload      int         // in grams
	BatteryCapacity int         // in mAh
	Status          DroneStatus
}
