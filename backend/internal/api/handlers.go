// Package api serves the REST and live-stream interface.
package api

import (
	"crypto/subtle"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/events"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/monitor"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const chartPoints = 600

// Handler holds the API dependencies.
type Handler struct {
	DB            *db.Database
	Hub           *events.Hub
	Monitor       *monitor.Monitor
	APIKey        string
	MQTTConnected func() bool
}

// Routes mounts everything under /api/v1.
func (h *Handler) Routes(r chi.Router) {
	r.Use(h.auth)
	r.Get("/stream", h.stream) // long-lived: no timeout, no compression
	r.Group(func(r chi.Router) {
		r.Use(middleware.Timeout(30*time.Second), middleware.Compress(5))
		r.Get("/sensors", h.listSensors)
		r.Post("/sensors", h.createSensor)
		r.Put("/sensors/{id}", h.updateSensor)
		r.Get("/sensors/{id}/readings", h.readings)
		r.Get("/sensors/{id}/alerts", h.sensorAlerts)
		r.Get("/sensors/{id}/report", h.report)
		r.Get("/sensors/{id}/export.csv", h.export)
		r.Get("/alerts/active", h.activeAlerts)
		r.Post("/alerts/{id}/acknowledge", h.alertAction(h.DB.AcknowledgeAlert, "acknowledged"))
		r.Post("/alerts/{id}/resolve", h.alertAction(h.DB.ResolveAlert, "resolved"))
		r.Get("/stats", h.stats)
	})
}

func (h *Handler) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-API-Key")), []byte(h.APIKey)) != 1 {
			fail(w, http.StatusUnauthorized, "invalid or missing API key")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// SecurityHeaders adds browser hardening headers.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:")
		next.ServeHTTP(w, r)
	})
}

// stream pushes events as Server-Sent Events.
func (h *Handler) stream(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	ch, cancel := h.Hub.Subscribe()
	defer cancel()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	fmt.Fprint(w, ": connected\n\n")
	if rc.Flush() != nil {
		return
	}
	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ping.C:
			fmt.Fprint(w, ": ping\n\n")
		case ev, ok := <-ch:
			if !ok {
				return
			}
			b, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", b)
		}
		if rc.Flush() != nil {
			return
		}
	}
}

func (h *Handler) listSensors(w http.ResponseWriter, _ *http.Request) {
	sensors, err := h.DB.GetSensors()
	if err != nil {
		internal(w, err)
		return
	}
	for i := range sensors {
		sensors[i].Online = h.Monitor.Online(sensors[i])
	}
	reply(w, http.StatusOK, map[string]any{"sensors": sensors, "count": len(sensors)})
}

var validID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Limits are pointers so that 0 °C is a real value rather than "unset".
type sensorInput struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Location string   `json:"location"`
	Type     string   `json:"type"`
	MinTemp  *float64 `json:"min_temp"`
	MaxTemp  *float64 `json:"max_temp"`
}

var sensorTypes = map[string]bool{"cold_room": true, "truck": true, "vaccine_fridge": true, "freezer": true}

func (in sensorInput) sensor() (*db.Sensor, error) {
	s := &db.Sensor{ID: in.ID, Name: strings.TrimSpace(in.Name), Location: strings.TrimSpace(in.Location), Type: in.Type, MinTemp: 2, MaxTemp: 8}
	if s.Type == "" {
		s.Type = "cold_room"
	}
	if in.MinTemp != nil {
		s.MinTemp = *in.MinTemp
	}
	if in.MaxTemp != nil {
		s.MaxTemp = *in.MaxTemp
	}
	switch {
	case !validID.MatchString(s.ID):
		return nil, errors.New("id must be 1-64 letters, digits, hyphens or underscores")
	case s.Name == "" || len(s.Name) > 128 || len(s.Location) > 128:
		return nil, errors.New("name is required; name and location are limited to 128 characters")
	case !sensorTypes[s.Type]:
		return nil, errors.New("type must be cold_room, truck, vaccine_fridge or freezer")
	case s.MinTemp >= s.MaxTemp:
		return nil, errors.New("min_temp must be below max_temp")
	case s.MinTemp < -55 || s.MaxTemp > 125:
		return nil, errors.New("limits must be between -55 and 125")
	}
	return s, nil
}

func decodeSensor(w http.ResponseWriter, r *http.Request, id string) *db.Sensor {
	var in sensorInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		fail(w, http.StatusBadRequest, "invalid JSON")
		return nil
	}
	if id != "" {
		in.ID = id
	}
	s, err := in.sensor()
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return nil
	}
	return s
}

func (h *Handler) createSensor(w http.ResponseWriter, r *http.Request) {
	s := decodeSensor(w, r, "")
	if s == nil {
		return
	}
	if _, err := h.DB.GetSensor(s.ID); err == nil {
		fail(w, http.StatusConflict, "sensor already exists")
		return
	}
	if err := h.DB.InsertSensor(s); err != nil {
		if _, lookup := h.DB.GetSensor(s.ID); lookup == nil {
			fail(w, http.StatusConflict, "sensor already exists")
			return
		}
		internal(w, err)
		return
	}
	h.Hub.Publish("sensor", s)
	reply(w, http.StatusCreated, s)
}

func (h *Handler) updateSensor(w http.ResponseWriter, r *http.Request) {
	s := decodeSensor(w, r, chi.URLParam(r, "id"))
	if s == nil {
		return
	}
	if err := h.DB.UpdateSensor(s); err != nil {
		respondErr(w, err)
		return
	}
	h.Hub.Publish("sensor", s)
	reply(w, http.StatusOK, s)
}

func intParam(r *http.Request, name string, def, max int) int {
	v, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil || v <= 0 {
		return def
	}
	return min(v, max)
}

func (h *Handler) readings(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var rs []db.Reading
	var err error
	// ?hours= returns the whole period thinned for a chart; ?limit= the latest rows.
	if hours := intParam(r, "hours", 0, 24*31); hours > 0 {
		rs, err = h.DB.ReadingsSince(id, time.Now().Add(-time.Duration(hours)*time.Hour))
		rs = monitor.Downsample(rs, chartPoints)
		slices.Reverse(rs) // newest first, like ?limit=
	} else {
		rs, err = h.DB.GetReadings(id, intParam(r, "limit", 100, 1000))
	}
	if err != nil {
		internal(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"sensor_id": id, "readings": rs, "count": len(rs)})
}

func (h *Handler) sensorAlerts(w http.ResponseWriter, r *http.Request) {
	as, err := h.DB.GetSensorAlerts(chi.URLParam(r, "id"), intParam(r, "limit", 100, 1000), intParam(r, "offset", 0, 1<<30))
	if err != nil {
		internal(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"alerts": as, "count": len(as)})
}

// history loads the sensor and its readings for the requested number of hours.
func (h *Handler) history(w http.ResponseWriter, r *http.Request) (*db.Sensor, []db.Reading, int, bool) {
	s, err := h.DB.GetSensor(chi.URLParam(r, "id"))
	if err != nil {
		respondErr(w, err)
		return nil, nil, 0, false
	}
	hours := intParam(r, "hours", 24, 24*31)
	rs, err := h.DB.ReadingsSince(s.ID, time.Now().Add(-time.Duration(hours)*time.Hour))
	if err != nil {
		internal(w, err)
		return nil, nil, 0, false
	}
	return s, rs, hours, true
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
	s, rs, hours, ok := h.history(w, r)
	if ok {
		reply(w, http.StatusOK, map[string]any{"sensor_id": s.ID, "hours": hours, "report": monitor.Summarise(rs, s.MinTemp, s.MaxTemp, 5*time.Minute)})
	}
}

func (h *Handler) export(w http.ResponseWriter, r *http.Request) {
	s, rs, _, ok := h.history(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.csv"`, s.ID))
	c := csv.NewWriter(w)
	c.Write([]string{"timestamp", "sensor_id", "temp_c", "door_open", "battery_pct", "in_range"})
	for _, x := range rs {
		c.Write([]string{x.Timestamp.UTC().Format(time.RFC3339), x.SensorID, strconv.FormatFloat(x.Temp, 'f', 2, 64),
			strconv.FormatBool(x.DoorOpen), strconv.Itoa(x.Battery), strconv.FormatBool(x.Temp >= s.MinTemp && x.Temp <= s.MaxTemp)})
	}
	c.Flush()
}

func (h *Handler) activeAlerts(w http.ResponseWriter, _ *http.Request) {
	as, err := h.DB.GetActiveAlerts()
	if err != nil {
		internal(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"alerts": as, "count": len(as)})
}

func (h *Handler) alertAction(do func(int) error, status string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(chi.URLParam(r, "id"))
		if err != nil {
			fail(w, http.StatusBadRequest, "invalid alert id")
			return
		}
		if err := do(id); err != nil {
			respondErr(w, err)
			return
		}
		h.Hub.Publish("alert", map[string]any{"id": id, "status": status})
		reply(w, http.StatusOK, map[string]string{"status": status})
	}
}

func (h *Handler) stats(w http.ResponseWriter, _ *http.Request) {
	s, err := h.DB.GetStats()
	if err != nil {
		internal(w, err)
		return
	}
	reply(w, http.StatusOK, struct {
		db.Stats
		MQTT bool `json:"mqtt_connected"`
	}{s, h.MQTTConnected()})
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func fail(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"error": msg})
}

func internal(w http.ResponseWriter, err error) {
	log.Printf("internal error: %v", err)
	fail(w, http.StatusInternalServerError, "internal error")
}

func respondErr(w http.ResponseWriter, err error) {
	if errors.Is(err, db.ErrNotFound) {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	internal(w, err)
}
