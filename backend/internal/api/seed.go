package api

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
)

// DemoSensors are the units the simulator drives.
var DemoSensors = []db.Sensor{
	{ID: "S001", Name: "Vaccine Fridge · City Hospital", Location: "Boston", Type: "vaccine_fridge", MinTemp: 2, MaxTemp: 8},
	{ID: "S002", Name: "Cold Room · Dairy Processing", Location: "Chicago", Type: "cold_room", MinTemp: 0, MaxTemp: 4},
	{ID: "S003", Name: "Reefer Truck TK-447", Location: "Seattle → Portland", Type: "truck", MinTemp: -2, MaxTemp: 5},
	{ID: "S004", Name: "Blast Freezer · Seafood", Location: "Miami", Type: "freezer", MinTemp: -25, MaxTemp: -15},
}

// SeedDemo adds demo sensors and 24 h of history to an empty database.
func SeedDemo(d *db.Database) error {
	existing, err := d.GetSensors()
	if err != nil || len(existing) > 0 {
		return err
	}
	now := time.Now().UTC().Truncate(time.Second)
	for i, s := range DemoSensors {
		s.CreatedAt = now
		if err := d.InsertSensor(&s); err != nil {
			return err
		}
		mid, span := (s.MinTemp+s.MaxTemp)/2, (s.MaxTemp-s.MinTemp)/2
		for k := 288; k >= 1; k-- { // every 5 minutes
			t := mid + span*0.45*math.Sin(float64(k)/17+float64(i)) + (rand.Float64()-0.5)*span*0.2
			if _, err := d.InsertReading(&db.Reading{SensorID: s.ID, Temp: math.Round(t*100) / 100,
				Battery: 96 - i*7 + k/60, Timestamp: now.Add(-time.Duration(k) * 5 * time.Minute)}); err != nil {
				return err
			}
		}
	}
	return nil
}
