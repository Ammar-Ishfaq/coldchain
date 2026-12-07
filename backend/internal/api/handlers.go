package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/mqtt"
	"github.com/go-chi/chi/v5"
)

// Handler wraps the database for HTTP handlers
type Handler struct {
	database  *db.Database
	mqttSub   *mqtt.Subscriber
	apiKey    string
}

// NewHandler creates a new API handler
func NewHandler(database *db.Database, mqttSub *mqtt.Subscriber) *Handler {
	apiKey := os.Getenv("COLDCHAIN_API_KEY")
	if apiKey == "" {
		apiKey = "dev-key-change-in-production"
	}
	return &Handler{
		database: database,
		mqttSub:  mqttSub,
		apiKey:   apiKey,
	}
}

// APIKeyAuth middleware checks for a valid API key
func (h *Handler) APIKeyAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip auth for health and dashboard
		if r.URL.Path == "/health" || r.URL.Path == "/" || r.URL.Path == "/dashboard" {
			next.ServeHTTP(w, r)
			return
		}
		// Allow dashboard assets without auth
		if len(r.URL.Path) > 8 && r.URL.Path[:8] == "/assets/" {
			next.ServeHTTP(w, r)
			return
		}

		key := r.Header.Get("X-API-Key")
		if key == "" {
			key = r.URL.Query().Get("api_key")
		}
		if key != h.apiKey {
			respondError(w, http.StatusUnauthorized, "Unauthorized: invalid or missing API key")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// SecurityHeaders middleware adds standard security headers
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'")
		next.ServeHTTP(w, r)
	})
}

var validSensorID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// ListSensors returns all sensors with latest readings
func (h *Handler) ListSensors(w http.ResponseWriter, r *http.Request) {
	sensors, err := h.database.GetSensors()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch sensors")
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
		respondError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if req.ID == "" || len(req.ID) > 64 || !validSensorID.MatchString(req.ID) {
		respondError(w, http.StatusBadRequest, "id is required, max 64 chars, alphanumeric/hyphen/underscore")
		return
	}
	if req.Name == "" || len(req.Name) > 128 {
		respondError(w, http.StatusBadRequest, "name is required, max 128 chars")
		return
	}
	if req.Location != "" && len(req.Location) > 128 {
		respondError(w, http.StatusBadRequest, "location max 128 chars")
		return
	}

	validTypes := map[string]bool{"cold_room": true, "truck": true, "vaccine_fridge": true, "freezer": true}
	if req.Type == "" {
		req.Type = "cold_room"
	} else if !validTypes[req.Type] {
		respondError(w, http.StatusBadRequest, "type must be one of: cold_room, truck, vaccine_fridge, freezer")
		return
	}

	if req.MinTemp == 0 {
		req.MinTemp = 2.0
	}
	if req.MaxTemp == 0 {
		req.MaxTemp = 8.0
	}
	if req.MinTemp >= req.MaxTemp {
		respondError(w, http.StatusBadRequest, "min_temp must be less than max_temp")
		return
	}
	if req.MinTemp < -55 || req.MaxTemp > 125 {
		respondError(w, http.StatusBadRequest, "temperature range must be between -55C and 125C")
		return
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
		respondError(w, http.StatusConflict, "Sensor already exists")
		return
	}

	// Add to MQTT cache so it immediately receives alerts
	if h.mqttSub != nil {
		h.mqttSub.AddSensor(sensor)
	}

	respondJSON(w, http.StatusCreated, sensor)
}

// GetSensorReadings returns historical readings
func (h *Handler) GetSensorReadings(w http.ResponseWriter, r *http.Request) {
	sensorID := chi.URLParam(r, "id")
	if sensorID == "" || len(sensorID) > 64 || !validSensorID.MatchString(sensorID) {
		respondError(w, http.StatusBadRequest, "invalid sensor id")
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			if l > 1000 {
				l = 1000
			}
			limit = l
		}
	}

	readings, err := h.database.GetReadings(sensorID, limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch readings")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"sensor_id": sensorID,
		"readings":  readings,
		"count":     len(readings),
	})
}

// GetSensorAlerts returns alert history for a sensor with pagination
func (h *Handler) GetSensorAlerts(w http.ResponseWriter, r *http.Request) {
	sensorID := chi.URLParam(r, "id")
	if sensorID == "" || len(sensorID) > 64 || !validSensorID.MatchString(sensorID) {
		respondError(w, http.StatusBadRequest, "invalid sensor id")
		return
	}

	limit := 100
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			if l > 1000 {
				l = 1000
			}
			limit = l
		}
	}

	offset := 0
	if oStr := r.URL.Query().Get("offset"); oStr != "" {
		if o, err := strconv.Atoi(oStr); err == nil && o >= 0 {
			offset = o
		}
	}

	alerts, err := h.database.GetSensorAlerts(sensorID, limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch alerts")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"sensor_id": sensorID,
		"alerts":    alerts,
		"count":     len(alerts),
		"limit":     limit,
		"offset":    offset,
	})
}

// ResolveAlert marks an alert as resolved
func (h *Handler) ResolveAlert(w http.ResponseWriter, r *http.Request) {
	alertIDStr := chi.URLParam(r, "id")
	alertID, err := strconv.Atoi(alertIDStr)
	if err != nil || alertID <= 0 {
		respondError(w, http.StatusBadRequest, "invalid alert id")
		return
	}

	if err := h.database.ResolveAlert(alertID); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to resolve alert")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "resolved"})
}

// GetActiveAlerts returns unresolved alerts
func (h *Handler) GetActiveAlerts(w http.ResponseWriter, r *http.Request) {
	alerts, err := h.database.GetActiveAlerts()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch alerts")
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
		respondError(w, http.StatusInternalServerError, "Failed to fetch stats")
		return
	}

	respondJSON(w, http.StatusOK, stats)
}

// SeedDemoData populates demo sensors for first run
func (h *Handler) SeedDemoData() {
	if os.Getenv("COLDCHAIN_SEED_DEMO") != "true" {
		return
	}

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

	now := time.Now().UTC()
	for i := range demoSensors {
		demoSensors[i].CreatedAt = now
		_ = h.database.InsertSensor(&demoSensors[i])
		if h.mqttSub != nil {
			h.mqttSub.AddSensor(&demoSensors[i])
		}
	}

	// Insert some demo readings
	now = time.Now().UTC()
	for i := 0; i < 24; i++ {
		temp := 4.0 + float64(i%5) - 2.0 // fluctuate between 2-7C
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
