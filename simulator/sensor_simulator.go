package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eclipse/paho.mqtt.golang"
)

// VirtualSensor simulates one ESP32 device
type VirtualSensor struct {
	ID       string
	MinTemp  float64
	MaxTemp  float64
	BaseTemp float64
	Current  float64
	Battery  int
	DoorOpen bool
}

func main() {
	broker := "tcp://test.mosquitto.org:1883"
	if len(os.Args) > 1 {
		broker = os.Args[1]
	}

	sensors := []*VirtualSensor{
		{ID: "S001", MinTemp: 2.0, MaxTemp: 8.0, BaseTemp: 4.5, Battery: 100},
		{ID: "S002", MinTemp: 0.0, MaxTemp: 4.0, BaseTemp: 2.0, Battery: 92},
		{ID: "S003", MinTemp: -2.0, MaxTemp: 5.0, BaseTemp: 1.5, Battery: 78},
	}

	opts := mqtt.NewClientOptions()
	opts.AddBroker(broker)
	opts.SetClientID("coldchain-simulator-" + fmt.Sprintf("%d", time.Now().Unix()))
	opts.SetConnectRetry(true)
	opts.SetAutoReconnect(true)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		fmt.Printf("Failed to connect to MQTT broker %s: %v\n", broker, token.Error())
		os.Exit(1)
	}
	fmt.Printf("Connected to MQTT broker: %s\n", broker)
	fmt.Printf("Simulating %d sensors. Press Ctrl+C to stop.\n", len(sensors))

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	simulateCycle(client, sensors)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-ticker.C:
			simulateCycle(client, sensors)
		case <-quit:
			fmt.Println("\nShutting down simulator...")
			client.Disconnect(250)
			return
		}
	}
}

func simulateCycle(client mqtt.Client, sensors []*VirtualSensor) {
	now := time.Now().UTC()

	for _, s := range sensors {
		drift := (rand.Float64() - 0.5) * 1.5
		s.Current = s.BaseTemp + drift

		if rand.Float64() < 0.05 {
			s.Current = s.MaxTemp + rand.Float64()*3.0
		}

		if rand.Float64() < 0.03 {
			s.DoorOpen = true
		} else {
			s.DoorOpen = false
		}

		s.Battery -= rand.Intn(2)
		if s.Battery < 15 {
			s.Battery = 100
		}

		payload := map[string]interface{}{
			"sensor_id": s.ID,
			"temp":      round(s.Current, 2),
			"door_open": s.DoorOpen,
			"battery":   s.Battery,
			"timestamp": now.Format(time.RFC3339),
		}

		data, _ := json.Marshal(payload)
		topic := fmt.Sprintf("coldchain/sensor/%s/reading", s.ID)

		token := client.Publish(topic, 1, false, data)
		token.Wait()

		if token.Error() != nil {
			fmt.Printf("Publish failed for %s: %v\n", s.ID, token.Error())
		} else {
			fmt.Printf("[%s] %s: %.1fC | door=%v | batt=%d%%\n",
				now.Format("15:04:05"), s.ID, s.Current, s.DoorOpen, s.Battery)
		}
	}
}

func round(val float64, precision int) float64 {
	p := float64(1)
	for i := 0; i < precision; i++ {
		p *= 10
	}
	return float64(int(val*p+0.5)) / p
}
