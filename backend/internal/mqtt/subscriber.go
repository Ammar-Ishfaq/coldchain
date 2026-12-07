package mqtt

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/eclipse/paho.mqtt.golang"
)

// Subscriber handles incoming MQTT messages from ESP32 sensors
type Subscriber struct {
	database *db.Database
}

// NewSubscriber creates a new MQTT subscriber
func NewSubscriber(database *db.Database) *Subscriber {
	return &Subscriber{database: database}
}

// sensorPayload matches the JSON sent by ESP32 firmware
type sensorPayload struct {
	SensorID  string  `json:"sensor_id"`
	Temp      float64 `json:"temp"`
	DoorOpen  bool    `json:"door_open"`
	Battery   int     `json:"battery"`
	Timestamp string  `json:"timestamp"`
}

// Start connects to MQTT broker and subscribes to sensor topics
func (s *Subscriber) Start(brokerURL, topic string) {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID("coldchain-backend-" + fmt.Sprintf("%d", time.Now().Unix()))
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(5 * time.Second)
	opts.SetOnConnectHandler(func(client mqtt.Client) {
		log.Printf("MQTT connected. Subscribing to %s", topic)
		if token := client.Subscribe(topic, 1, s.messageHandler); token.Wait() && token.Error() != nil {
			log.Printf("Subscribe error: %v", token.Error())
		}
	})

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Printf("MQTT connection failed: %v. Retrying...", token.Error())
		// Will retry via auto-reconnect
	}

	// Keep running
	select {}
}

func (s *Subscriber) messageHandler(client mqtt.Client, msg mqtt.Message) {
	log.Printf("MQTT [%s]: %s", msg.Topic(), string(msg.Payload()))

	var payload sensorPayload
	if err := json.Unmarshal(msg.Payload(), &payload); err != nil {
		log.Printf("Failed to parse MQTT payload: %v", err)
		return
	}

	// Parse timestamp
	ts, err := time.Parse(time.RFC3339, payload.Timestamp)
	if err != nil {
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

func (s *Subscriber) checkAlerts(p *sensorPayload) {
	// Get sensor config
	sensors, err := s.database.GetSensors()
	if err != nil {
		log.Printf("Failed to get sensors for alert check: %v", err)
		return
	}

	var sensor *db.Sensor
	for i := range sensors {
		if sensors[i].ID == p.SensorID {
			sensor = &sensors[i]
			break
		}
	}

	if sensor == nil {
		// Sensor not registered yet, skip alert check
		log.Printf("Sensor %s not registered, skipping alert check", p.SensorID)
		return
	}

	now := time.Now().UTC()

	// High temperature alert
	if p.Temp > sensor.MaxTemp {
		alert := &db.Alert{
			SensorID: p.SensorID,
			Type:     "HIGH_TEMP",
			Message:  fmt.Sprintf("Temperature %.1fC exceeds max threshold %.1fC", p.Temp, sensor.MaxTemp),
			Temp:     p.Temp,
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
			SensorID: p.SensorID,
			Type:     "LOW_TEMP",
			Message:  fmt.Sprintf("Temperature %.1fC below min threshold %.1fC", p.Temp, sensor.MinTemp),
			Temp:     p.Temp,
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
			SensorID: p.SensorID,
			Type:     "DOOR_OPEN",
			Message:  "Cold room door is open",
			Temp:     p.Temp,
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
			SensorID: p.SensorID,
			Type:     "BATTERY_LOW",
			Message:  fmt.Sprintf("Battery at %d%%", p.Battery),
			Temp:     p.Temp,
			CreatedAt: now,
		}
		if err := s.database.InsertAlert(alert); err != nil {
			log.Printf("Failed to insert alert: %v", err)
		} else {
			log.Printf("ALERT: BATTERY_LOW for sensor %s", p.SensorID)
		}
	}
}
