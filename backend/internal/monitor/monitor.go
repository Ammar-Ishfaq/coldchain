// Package monitor turns readings into incidents.
package monitor

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/events"
)

// Alert types.
const (
	HighTemp   = "HIGH_TEMP"
	LowTemp    = "LOW_TEMP"
	DoorOpen   = "DOOR_OPEN"
	BatteryLow = "BATTERY_LOW"
	Offline    = "SENSOR_OFFLINE"
)

// Config tunes the alert rules.
type Config struct {
	Hysteresis   float64       // degrees back inside the limit before an alert clears
	DoorGrace    time.Duration // how long a door may stay open
	OfflineAfter time.Duration // silence that counts as a dead sensor
}

// DefaultConfig suits a 10-30 s publish interval.
var DefaultConfig = Config{Hysteresis: 0.3, DoorGrace: 30 * time.Second, OfflineAfter: 90 * time.Second}

// Monitor owns the alert state machine.
type Monitor struct {
	db     *db.Database
	hub    *events.Hub
	cfg    Config
	Notify func(db.Alert) // optional; called when an alert opens or clears

	// ops serialises alert decisions, so a sweep cannot reopen what a
	// concurrent reading has just cleared.
	ops       sync.Mutex
	mu        sync.Mutex
	lastSeen  map[string]time.Time // server receive time, immune to device clock skew
	doorSince map[string]time.Time
	started   time.Time
	now       func() time.Time
}

// New builds a monitor.
func New(database *db.Database, hub *events.Hub, cfg Config) *Monitor {
	return &Monitor{db: database, hub: hub, cfg: cfg,
		lastSeen: map[string]time.Time{}, doorSince: map[string]time.Time{},
		started: time.Now().UTC(), now: func() time.Time { return time.Now().UTC() }}
}

// Online reports whether the sensor has been heard from recently.
func (m *Monitor) Online(s db.Sensor) bool {
	m.mu.Lock()
	seen, ok := m.lastSeen[s.ID]
	m.mu.Unlock()
	if !ok && s.LastReading != nil {
		seen, ok = s.LastReading.Timestamp, true
	}
	age := m.now().Sub(seen)
	// A device clock running ahead is tolerated only slightly.
	return ok && age >= -10*time.Second && age <= m.cfg.OfflineAfter
}

// Ingest stores a reading and updates incidents. live is false for readings a
// device buffered while disconnected: they are recorded but raise nothing.
func (m *Monitor) Ingest(r *db.Reading, live bool) error {
	m.ops.Lock()
	defer m.ops.Unlock()
	s, err := m.db.GetSensor(r.SensorID)
	if errors.Is(err, db.ErrNotFound) {
		return fmt.Errorf("sensor %q is not registered", r.SensorID)
	} else if err != nil {
		return err
	}
	stale := s.LastReading != nil && r.Timestamp.Before(s.LastReading.Timestamp)
	inserted, err := m.db.InsertReading(r)
	if err != nil || !inserted {
		return err
	}
	now := m.now()
	m.mu.Lock()
	m.lastSeen[r.SensorID] = now
	m.mu.Unlock()
	m.clear(r.SensorID, Offline, now)
	m.hub.Publish("reading", r)
	if !live || stale {
		return nil
	}

	switch {
	case r.Temp > s.MaxTemp:
		m.raise(r, HighTemp, fmt.Sprintf("%.2f°C is above the %.1f°C limit", r.Temp, s.MaxTemp), now)
	case r.Temp <= s.MaxTemp-m.cfg.Hysteresis:
		m.clear(r.SensorID, HighTemp, now)
	}
	switch {
	case r.Temp < s.MinTemp:
		m.raise(r, LowTemp, fmt.Sprintf("%.2f°C is below the %.1f°C limit", r.Temp, s.MinTemp), now)
	case r.Temp >= s.MinTemp+m.cfg.Hysteresis:
		m.clear(r.SensorID, LowTemp, now)
	}
	switch {
	case r.Battery < 20:
		m.raise(r, BatteryLow, fmt.Sprintf("Battery at %d%%", r.Battery), now)
	case r.Battery >= 25:
		m.clear(r.SensorID, BatteryLow, now)
	}

	m.mu.Lock()
	since, open := m.doorSince[r.SensorID]
	if r.DoorOpen && !open {
		since = now
		m.doorSince[r.SensorID] = now
	} else if !r.DoorOpen {
		delete(m.doorSince, r.SensorID)
	}
	m.mu.Unlock()
	if !r.DoorOpen {
		m.clear(r.SensorID, DoorOpen, now)
	} else if now.Sub(since) >= m.cfg.DoorGrace {
		m.raise(r, DoorOpen, "Door has been left open", now)
	}
	return nil
}

// DeviceDown handles an MQTT last-will message.
func (m *Monitor) DeviceDown(sensorID string) {
	m.ops.Lock()
	defer m.ops.Unlock()
	s, err := m.db.GetSensor(sensorID)
	if err != nil {
		return
	}
	m.mu.Lock()
	m.lastSeen[sensorID] = time.Time{}
	m.mu.Unlock()
	m.offline(*s, "Device dropped its broker connection")
}

// Sweep raises alerts that depend on time passing rather than on a message.
func (m *Monitor) Sweep() {
	m.ops.Lock()
	defer m.ops.Unlock()
	sensors, err := m.db.GetSensors()
	if err != nil {
		log.Printf("monitor sweep: %v", err)
		return
	}
	now := m.now()
	for _, s := range sensors {
		// After a restart, give every device one window to report.
		if now.Sub(m.started) > m.cfg.OfflineAfter && now.Sub(s.CreatedAt) > m.cfg.OfflineAfter && !m.Online(s) {
			m.offline(s, fmt.Sprintf("No data for over %s", m.cfg.OfflineAfter))
		}
		m.mu.Lock()
		since, open := m.doorSince[s.ID]
		m.mu.Unlock()
		if open && now.Sub(since) >= m.cfg.DoorGrace && s.LastReading != nil {
			m.raise(s.LastReading, DoorOpen, "Door has been left open", now)
		}
	}
}

// Run sweeps until ctx ends.
func (m *Monitor) Run(ctx context.Context) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.Sweep()
		}
	}
}

func (m *Monitor) offline(s db.Sensor, msg string) {
	r := &db.Reading{SensorID: s.ID}
	if s.LastReading != nil {
		r = s.LastReading
	}
	m.raise(r, Offline, msg, m.now())
}

func (m *Monitor) raise(r *db.Reading, typ, msg string, at time.Time) {
	a := db.Alert{SensorID: r.SensorID, Type: typ, Message: msg, Temp: math.Round(r.Temp*100) / 100, CreatedAt: at}
	opened, err := m.db.OpenAlert(&a)
	if err != nil {
		log.Printf("open alert: %v", err)
	}
	if opened {
		m.emit(a)
	}
}

func (m *Monitor) clear(sensorID, typ string, at time.Time) {
	a, err := m.db.CloseAlert(sensorID, typ, at)
	if err != nil {
		log.Printf("close alert: %v", err)
	} else if a != nil {
		m.emit(*a)
	}
}

func (m *Monitor) emit(a db.Alert) {
	m.hub.Publish("alert", a)
	if m.Notify != nil {
		m.Notify(a)
	}
}
