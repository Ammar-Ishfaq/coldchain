// Package mqtt ingests device messages.
package mqtt

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"regexp"
	"strings"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/monitor"
	paho "github.com/eclipse/paho.mqtt.golang"
)

// Config describes the broker connection.
type Config struct{ Broker, Username, Password, Prefix string }

// Subscriber consumes readings and device status.
type Subscriber struct {
	mon    *monitor.Monitor
	client paho.Client
}

var validID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Start connects in the background, retrying until the broker is reachable.
func Start(cfg Config, mon *monitor.Monitor) *Subscriber {
	s := &Subscriber{mon: mon}
	opts := paho.NewClientOptions().
		AddBroker(cfg.Broker).
		SetClientID(fmt.Sprintf("coldchain-backend-%08x", rand.Uint32())).
		SetUsername(cfg.Username).SetPassword(cfg.Password).
		SetAutoReconnect(true).SetConnectRetry(true).
		SetConnectRetryInterval(2 * time.Second).SetMaxReconnectInterval(time.Minute).
		SetConnectionLostHandler(func(_ paho.Client, err error) { log.Printf("MQTT connection lost: %v", err) }).
		SetOnConnectHandler(func(c paho.Client) {
			topics := map[string]byte{cfg.Prefix + "/sensor/+/reading": 1, cfg.Prefix + "/sensor/+/status": 1}
			if t := c.SubscribeMultiple(topics, s.handle); t.Wait() && t.Error() != nil {
				log.Printf("MQTT subscribe: %v", t.Error())
				return
			}
			log.Printf("MQTT connected to %s", cfg.Broker)
		})
	s.client = paho.NewClient(opts)
	s.client.Connect()
	return s
}

// Connected reports broker reachability.
func (s *Subscriber) Connected() bool { return s.client.IsConnectionOpen() }

// Stop disconnects.
func (s *Subscriber) Stop() { s.client.Disconnect(250) }

type payload struct {
	SensorID  string   `json:"sensor_id"`
	Temp      *float64 `json:"temp"`
	DoorOpen  bool     `json:"door_open"`
	Battery   *int     `json:"battery"`
	Timestamp string   `json:"timestamp"`
	Buffered  bool     `json:"buffered"`
}

func (s *Subscriber) handle(_ paho.Client, msg paho.Message) {
	parts := strings.Split(msg.Topic(), "/")
	if len(parts) < 3 {
		return
	}
	id, kind := parts[len(parts)-2], parts[len(parts)-1]
	if kind == "status" {
		var st struct {
			Online *bool `json:"online"`
		}
		// A retained "offline" is replayed on every subscribe and is still true.
		if json.Unmarshal(msg.Payload(), &st) == nil && st.Online != nil && !*st.Online {
			s.mon.DeviceDown(id)
		}
		return
	}
	r, live, err := Decode(id, msg.Payload(), time.Now().UTC())
	if err == nil {
		err = s.mon.Ingest(r, live)
	}
	if err != nil {
		log.Printf("MQTT %s rejected: %v", msg.Topic(), err)
	}
}

// Decode validates a reading published on the topic for topicID.
func Decode(topicID string, body []byte, now time.Time) (*db.Reading, bool, error) {
	var p payload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, false, err
	}
	switch {
	case !validID.MatchString(p.SensorID) || p.SensorID != topicID:
		return nil, false, errors.New("sensor_id missing or does not match topic")
	case p.Temp == nil || *p.Temp < -55 || *p.Temp > 125:
		return nil, false, errors.New("temp missing or out of range")
	case p.Battery == nil || *p.Battery < 0 || *p.Battery > 100:
		return nil, false, errors.New("battery missing or out of range")
	}
	// Devices without a synced clock omit the timestamp.
	ts, err := time.Parse(time.RFC3339, p.Timestamp)
	if err != nil || ts.Before(now.Add(-7*24*time.Hour)) || ts.After(now.Add(5*time.Minute)) {
		ts = now
	}
	return &db.Reading{SensorID: p.SensorID, Temp: *p.Temp, DoorOpen: p.DoorOpen, Battery: *p.Battery, Timestamp: ts.UTC()}, !p.Buffered, nil
}
