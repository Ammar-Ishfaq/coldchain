package mqtt

import (
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"sync"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/eclipse/paho.mqtt.golang"
)

// Subscriber handles incoming MQTT messages from ESP32 sensors
type Subscriber struct {
	database     *db.Database
	client       mqtt.Client
	clientID     string
	sensorCache  map[string]*db.Sensor
	mu           sync.RWMutex
	stopCh       chan struct{}
	stoppedCh    chan struct{}
}

// NewSubscriber creates a new MQTT subscriber
func NewSubscriber(database *db.Database) *Subscriber {
	return &Subscriber{
		database:    database,
		clientID:    "coldchain-backend",
		sensorCache: make(map[string]*db.Sensor),
		stopCh:      make(chan struct{}),
		stoppedCh:   make(chan struct{}),
	}
}

// sensorPayload matches the JSON sent by ESP32 firmware
type sensorPayload struct {
	SensorID  string  `json:"sensor_id"`
	Temp      float64 `json:"temp"`
	DoorOpen  bool    `json:"door_open"`
	Battery   int     `json:"battery"`
	Timestamp string  `json:"timestamp"`
}

var validSensorID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Start connects to MQTT broker and subscribes to sensor topics
func (s *Subscriber) Start(brokerURL, topic string) {
	defer close(s.stoppedCh)

	// Pre-load sensor cache
	s.refreshCache()

	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(s.clientID)
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(5 * time.Second)
	opts.SetMaxReconnectInterval(60 * time.Second)
	opts.SetKeepAlive(30 * time.Second)
	opts.SetPingTimeout(10 * time.Second)
	opts.SetConnectionLostHandler(func(client mqtt.Client, err error) {
		log.Printf("MQTT connection lost: %v", err)
	})
	opts.SetOnConnectHandler(func(client mqtt.Client) {
		log.Printf("MQTT connected. Subscribing to %s", topic)
		if token := client.Subscribe(topic, 1, s.messageHandler); token.Wait() && token.Error() != nil {
			log.Printf("Subscribe error: %v", token.Error())
		}
	})

	s.client = mqtt.NewClient(opts)

	// Retry initial connection with backoff
	for {
		if token := s.client.Connect(); token.Wait() && token.Error() == nil {
			break
		} else {
			log.Printf("MQTT connection failed: %v. Retrying...", token.Error())
		}
		select {
		case <-s.stopCh:
			return
		case <-time.After(5 * time.Second):
		}
	}

	// Wait for shutdown signal
	<-s.stopCh

	log.Println("MQTT subscriber shutting down...")
	s.client.Disconnect(250)
	log.Println("MQTT subscriber stopped")
}

// Stop signals the subscriber to shut down gracefully
func (s *Subscriber) Stop() {
	close(s.stopCh)
	<-s.stoppedCh
}

// refreshCache loads all sensors into memory
func (s *Subscriber) refreshCache() {
	sensors, err := s.database.GetSensors()
	if err != nil {
		log.Printf("Failed to load sensor cache: %v", err)
		return
	}
	s.mu.Lock()
	for i := range sensors {
		s.sensorCache[sensors[i].ID] = &sensors[i]
	}
	s.mu.Unlock()
}

// getSensor looks up a sensor from the in-memory cache
func (s *Subscriber) getSensor(id string) *db.Sensor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sensorCache[id]
}

// addSensor adds a newly registered sensor to the cache
func (s *Subscriber) addSensor(sensor *db.Sensor) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sensorCache[sensor.ID] = sensor
}

func (s *Subscriber) messageHandler(client mqtt.Client, msg mqtt.Message) {
	log.Printf("MQTT [%s]: %s", msg.Topic(), string(msg.Payload()))

	var payload sensorPayload
	if err := json.Unmarshal(msg.Payload(), &payload); err != nil {
		log.Printf("Failed to parse MQTT payload: %v", err)
		return
	}

	// Validate payload
	if err := s.validatePayload(&payload); err != nil {
		log.Printf("Invalid MQTT payload: %v", err)
		return
	}

	// Parse timestamp
	ts, err := time.Parse(time.RFC3339, payload.Timestamp)
	if err != nil {
		ts = time.Now().UTC()
	}
	if ts.Before(time.Now().UTC().Add(-24 * time.Hour)) || ts.After(time.Now().UTC().Add(5 * time.Minute)) {
		ts = time.Now().UTC()
	}

	// Insert reading
	reading := &db.Reading{
		SensorID:  payload.SensorID,
		Temp:      payload.Temp,
		DoorOpen:  payload.DoorOpen,
		Battery:   payload.Battery,
		Timestamp: ts,
	}

	if err := s.database.InsertReading(reading); err != nil {
		log.Printf("Failed to insert reading: %v", err)
		return
	}

	log.Printf("Stored reading: sensor=%s temp=%.2fC door=%v battery=%d%%",
		payload.SensorID, payload.Temp, payload.DoorOpen, payload.Battery)

	// Check thresholds and create alerts
	s.checkAlerts(&payload)
}

func (s *Subscriber) validatePayload(p *sensorPayload) error {
	if p.SensorID == "" || len(p.SensorID) > 64 || !validSensorID.MatchString(p.SensorID) {
		return fmt.Errorf("invalid sensor_id")
	}
	if p.Temp < -55 || p.Temp > 125 {
		return fmt.Errorf("temp out of range: %f", p.Temp)
	}
	if p.Battery < 0 || p.Battery > 100 {
		return fmt.Errorf("battery out of range: %d", p.Battery)
	}
	return nil
}

func (s *Subscriber) checkAlerts(p *sensorPayload) {
	sensor := s.getSensor(p.SensorID)
	if sensor == nil {
		// Try refreshing cache once
		s.refreshCache()
		sensor = s.getSensor(p.SensorID)
		if sensor == nil {
			log.Printf("Sensor %s not registered, skipping alert check", p.SensorID)
			return
		}
	}

	now := time.Now().UTC()

	// High temperature alert
	if p.Temp > sensor.MaxTemp {
		alert := &db.Alert{
			SensorID:  p.SensorID,
			Type:      "HIGH_TEMP",
			Message:   fmt.Sprintf("Temperature %.1fC exceeds max threshold %.1fC", p.Temp, sensor.MaxTemp),
			Temp:      p.Temp,
			CreatedAt: now,
		}
		if err := s.database.InsertAlert(alert); err != nil {
			log.Printf("Failed to insert alert: %v", err)
		} else {
			log.Printf("ALERT: HIGH_TEMP for sensor %s", p.SensorID)
		}
	}

	// Low temperature alert
	if p.Temp < sensor.MinTemp && p.Temp > -100 {
		alert := &db.Alert{
			SensorID:  p.SensorID,
			Type:      "LOW_TEMP",
			Message:   fmt.Sprintf("Temperature %.1fC below min threshold %.1fC", p.Temp, sensor.MinTemp),
			Temp:      p.Temp,
			CreatedAt: now,
		}
		if err := s.database.InsertAlert(alert); err != nil {
			log.Printf("Failed to insert alert: %v", err)
		} else {
			log.Printf("ALERT: LOW_TEMP for sensor %s", p.SensorID)
		}
	}

	// Door open alert
	if p.DoorOpen {
		alert := &db.Alert{
			SensorID:  p.SensorID,
			Type:      "DOOR_OPEN",
			Message:   "Cold room door is open",
			Temp:      p.Temp,
			CreatedAt: now,
		}
		if err := s.database.InsertAlert(alert); err != nil {
			log.Printf("Failed to insert alert: %v", err)
		} else {
			log.Printf("ALERT: DOOR_OPEN for sensor %s", p.SensorID)
		}
	}

	// Battery low alert
	if p.Battery < 20 {
		alert := &db.Alert{
			SensorID:  p.SensorID,
			Type:      "BATTERY_LOW",
			Message:   fmt.Sprintf("Battery at %d%%", p.Battery),
			Temp:      p.Temp,
			CreatedAt: now,
		}
		if err := s.database.InsertAlert(alert); err != nil {
			log.Printf("Failed to insert alert: %v", err)
		} else {
			log.Printf("ALERT: BATTERY_LOW for sensor %s", p.SensorID)
		}
	}
}

// AddSensor adds a sensor to the local cache (called after registration)
func (s *Subscriber) AddSensor(sensor *db.Sensor) {
	s.addSensor(sensor)
}
