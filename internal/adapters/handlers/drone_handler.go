package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/armlabs/drones-rental-api/internal/domain/entities"
	"github.com/armlabs/drones-rental-api/internal/usecases"
)

// --- Request / Response DTOs ---

type registerDroneRequest struct {
	Brand           string              `json:"brand"            binding:"required"`
	Model           string              `json:"model"            binding:"required"`
	MaxPayload      int                 `json:"max_payload"      binding:"required,gt=0"`
	BatteryCapacity int                 `json:"battery_capacity" binding:"required,gt=0"`
	Status          entities.DroneStatus `json:"status"`
}

type updateDroneRequest struct {
	Brand           string              `json:"brand"`
	Model           string              `json:"model"`
	MaxPayload      int                 `json:"max_payload"`
	BatteryCapacity int                 `json:"battery_capacity"`
	Status          entities.DroneStatus `json:"status"`
}

type droneResponse struct {
	ID              string              `json:"id"`
	Code            string              `json:"code"`
	Brand           string              `json:"brand"`
	Model           string              `json:"model"`
	MaxPayload      int                 `json:"max_payload"`
	BatteryCapacity int                 `json:"battery_capacity"`
	Status          entities.DroneStatus `json:"status"`
}

func toResponse(d *entities.Drone) droneResponse {
	return droneResponse{
		ID:              d.ID,
		Code:            d.Code,
		Brand:           d.Brand,
		Model:           d.Model,
		MaxPayload:      d.MaxPayload,
		BatteryCapacity: d.BatteryCapacity,
		Status:          d.Status,
	}
}

// --- Handler ---

// DroneHandler is the input adapter that translates HTTP requests into use-case calls.
type DroneHandler struct {
	interactor *usecases.DroneInteractor
}

// NewDroneHandler creates a DroneHandler with the provided interactor.
func NewDroneHandler(interactor *usecases.DroneInteractor) *DroneHandler {
	return &DroneHandler{interactor: interactor}
}

// RegisterRoutes mounts all drone routes on the given RouterGroup.
func (h *DroneHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("", h.Register)
	rg.GET("", h.List)
	rg.GET("/:id", h.GetByID)
	rg.PUT("/:id", h.Update)
	rg.DELETE("/:id", h.Delete)
}

// Register handles POST /armlabs/v1/drones
func (h *DroneHandler) Register(c *gin.Context) {
	var req registerDroneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	drone, err := h.interactor.RegisterDrone(usecases.RegisterDroneInput{
		Brand:           req.Brand,
		Model:           req.Model,
		MaxPayload:      req.MaxPayload,
		BatteryCapacity: req.BatteryCapacity,
		Status:          req.Status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, toResponse(drone))
}

// List handles GET /armlabs/v1/drones
func (h *DroneHandler) List(c *gin.Context) {
	drones, err := h.interactor.ListDrones()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	result := make([]droneResponse, len(drones))
	for i, d := range drones {
		result[i] = toResponse(d)
	}
	c.JSON(http.StatusOK, result)
}

// GetByID handles GET /armlabs/v1/drones/:id
func (h *DroneHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	drone, err := h.interactor.GetDroneByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toResponse(drone))
}

// Update handles PUT /armlabs/v1/drones/:id
func (h *DroneHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req updateDroneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	drone, err := h.interactor.UpdateDrone(id, usecases.UpdateDroneInput{
		Brand:           req.Brand,
		Model:           req.Model,
		MaxPayload:      req.MaxPayload,
		BatteryCapacity: req.BatteryCapacity,
		Status:          req.Status,
	})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toResponse(drone))
}

// Delete handles DELETE /armlabs/v1/drones/:id
func (h *DroneHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.interactor.DeleteDrone(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
