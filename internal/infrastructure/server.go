package infrastructure

import (
	"github.com/gin-gonic/gin"

	"github.com/armlabs/drones-rental-api/internal/adapters/handlers"
)

// Server wraps the Gin engine and wires up all routes.
type Server struct {
	engine *gin.Engine
}

// NewServer creates a configured Server with all routes registered.
func NewServer(droneHandler *handlers.DroneHandler) *Server {
	engine := gin.Default()

	v1 := engine.Group("/armlabs/v1/drones")
	droneHandler.RegisterRoutes(v1)

	return &Server{engine: engine}
}

// Run starts the HTTP server on the given address (e.g. ":8080").
func (s *Server) Run(addr string) error {
	return s.engine.Run(addr)
}
