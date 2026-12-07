package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/go-chi/chi/v5"
)

// Handler wraps the database for HTTP handlers
type Handler struct {
	database *db.Database
}

// NewHandler creates a new API handler
func NewHandler(database *db.Database) *Handler {
	return &Handler{database: database}
}

// ListSensors returns all sensors with latest readings
func (h *Handler) ListSensors(w http.ResponseWriter, r *http.Request) {
	sensors, err := h.database.GetSensors()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"sensors": sensors,
		"count":   len(sensors),
	})
}

// RegisterSensor adds a new sensor
func (h *Handler) RegisterSensor(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID       string  `json:"id"`
		Name     string  `json:"name"`
		Location string  `json:"location"`
		Type     string  `json:"type"`
		MinTemp  float64 `json:"min_temp"`
		MaxTemp  float64 `json:"max_temp"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if req.ID == "" || req.Name == "" {
		respondError(w, http.StatusBadRequest, "id and name are required")
		return
	}

	if req.Type == "" {
		req.Type = "cold_room"
	}
	if req.MinTemp == 0 {
		req.MinTemp = 2.0
	}
	if req.MaxTemp == 0 {
		req.MaxTemp = 8.0
	}

	sensor := &db.Sensor{
		ID:       req.ID,
		Name:     req.Name,
		Location: req.Location,
		Type:     req.Type,
		MinTemp:  req.MinTemp,
		MaxTemp:  req.MaxTemp,
	}

	if err := h.database.InsertSensor(sensor); err != nil {
		respondError(w, http.StatusConflict, "Sensor already exists or invalid: "+err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, sensor)
}

// GetSensorReadings returns historical readings
func (h *Handler) GetSensorReadings(w http.ResponseWriter, r *http.Request) {
	sensorID := chi.URLParam(r, "id")
	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	readings, err := h.database.GetReadings(sensorID, limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"sensor_id": sensorID,
		"readings":  readings,
		"count":     len(readings),
	})
}

// GetSensorAlerts returns alert history for a sensor
func (h *Handler) GetSensorAlerts(w http.ResponseWriter, r *http.Request) {
	sensorID := chi.URLParam(r, "id")

	alerts, err := h.database.GetSensorAlerts(sensorID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"sensor_id": sensorID,
		"alerts":    alerts,
		"count":     len(alerts),
	})
}

// GetActiveAlerts returns unresolved alerts
func (h *Handler) GetActiveAlerts(w http.ResponseWriter, r *http.Request) {
	alerts, err := h.database.GetActiveAlerts()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"alerts": alerts,
		"count":  len(alerts),
	})
}

// GetDashboardStats returns overview stats
func (h *Handler) GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.database.GetDashboardStats()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, stats)
}

// SeedDemoData populates demo sensors for first run
func (h *Handler) SeedDemoData() {
	// Only seed if no sensors exist
	existing, _ := h.database.GetSensors()
	if len(existing) > 0 {
		return
	}

	fmt.Println("Seeding demo sensors...")

	demoSensors := []db.Sensor{
		{ID: "S001", Name: "Vaccine Fridge - City Hospital", Location: "Lahore", Type: "vaccine_fridge", MinTemp: 2.0, MaxTemp: 8.0},
		{ID: "S002", Name: "Cold Room - Dairy Processing", Location: "Faisalabad", Type: "cold_room", MinTemp: 0.0, MaxTemp: 4.0},
		{ID: "S003", Name: "Truck TK-447", Location: "Karachi-Multan Route", Type: "truck", MinTemp: -2.0, MaxTemp: 5.0},
	}

	// Insert some demo readings
	now := time.Now().UTC()
	for i := range demoSensors {
		demoSensors[i].CreatedAt = now
		_ = h.database.InsertSensor(&demoSensors[i])
	}

	// Insert some demo readings
	now = time.Now().UTC()
	for i := 0; i < 24; i++ {
		temp := 4.0 + float64(i%5) - 2.0  // fluctuate between 2-7C
		reading := &db.Reading{
			SensorID:  "S001",
			Temp:      temp,
			DoorOpen:  i == 15,
			Battery:   85 + i%15,
			Timestamp: now.Add(-time.Duration(23-i) * time.Hour),
		}
		_ = h.database.InsertReading(reading)
	}

	fmt.Println("Demo data seeded successfully")
}

// Helper functions
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
