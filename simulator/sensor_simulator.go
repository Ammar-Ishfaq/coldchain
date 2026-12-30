// Command simulator stands in for ESP32 devices: same topics, same last will.
//
// The demo scenario walks through a warm excursion, a door left open and a
// device losing power, so every alert type can be shown in about three minutes.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"os/signal"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type device struct {
	id            string
	target, temp  float64
	spread        float64
	battery       float64
	door, powered bool
	client        mqtt.Client
}

func main() {
	broker := flag.String("broker", "tcp://localhost:1883", "MQTT broker URL")
	prefix := flag.String("prefix", "coldchain", "topic prefix")
	interval := flag.Duration("interval", 3*time.Second, "publish interval")
	scenario := flag.Bool("scenario", true, "play the demo incidents on a loop")
	flag.Parse()

	devices := []*device{
		{id: "S001", target: 5, spread: 0.3, battery: 96},
		{id: "S002", target: 2, spread: 0.25, battery: 89},
		{id: "S003", target: 1.5, spread: 0.4, battery: 24},
		{id: "S004", target: -20, spread: 0.5, battery: 75},
	}
	for _, d := range devices {
		d.temp, d.powered = d.target, true
		status := fmt.Sprintf("%s/sensor/%s/status", *prefix, d.id)
		d.client = mqtt.NewClient(mqtt.NewClientOptions().AddBroker(*broker).
			SetClientID("sim-"+d.id).
			SetUsername(os.Getenv("COLDCHAIN_MQTT_USERNAME")).SetPassword(os.Getenv("COLDCHAIN_MQTT_PASSWORD")).
			SetConnectRetry(true).SetConnectRetryInterval(time.Second).SetAutoReconnect(true).
			SetWill(status, `{"online":false}`, 1, true).
			SetOnConnectHandler(func(c mqtt.Client) { c.Publish(status, 1, true, `{"online":true}`) }))
		if t := d.client.Connect(); t.Wait() && t.Error() != nil {
			log.Fatal(t.Error())
		}
	}
	log.Printf("simulating %d sensors against %s", len(devices), *broker)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	tick := time.NewTicker(*interval)
	defer tick.Stop()
	start := time.Now()
	for {
		if *scenario {
			play(devices, *prefix, time.Since(start)%(3*time.Minute))
		}
		for _, d := range devices {
			d.publish(*prefix)
		}
		select {
		case <-tick.C:
		case <-quit:
			for _, d := range devices {
				d.client.Disconnect(100)
			}
			return
		}
	}
}

func between(t time.Duration, from, to int) bool {
	return t >= time.Duration(from)*time.Second && t < time.Duration(to)*time.Second
}

func play(ds []*device, prefix string, t time.Duration) {
	ds[1].target = 2
	if between(t, 20, 75) {
		ds[1].target = 6.5 // compressor struggling
	}
	ds[2].door = between(t, 45, 100)
	// S004 loses power: the last will is simulated by publishing it.
	off := between(t, 90, 140)
	if off == ds[3].powered {
		ds[3].powered = !off
		ds[3].client.Publish(fmt.Sprintf("%s/sensor/%s/status", prefix, ds[3].id), 1, true, fmt.Sprintf(`{"online":%t}`, !off))
	}
}

func (d *device) publish(prefix string) {
	if !d.powered {
		return
	}
	goal := d.target
	if d.door {
		goal += 2.5
	}
	d.temp += (goal-d.temp)*0.2 + (rand.Float64()-0.5)*d.spread
	d.battery = math.Max(d.battery-0.02, 5)
	body, _ := json.Marshal(map[string]any{
		"sensor_id": d.id, "temp": math.Round(d.temp*100) / 100, "door_open": d.door,
		"battery": int(d.battery), "timestamp": time.Now().UTC().Format(time.RFC3339),
	})
	d.client.Publish(fmt.Sprintf("%s/sensor/%s/reading", prefix, d.id), 1, false, body)
}
