package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// Database wraps the SQLite connection
type Database struct {
	conn *sql.DB
}

// Sensor represents a cold storage monitoring unit
type Sensor struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Location   string    `json:"location"`
	Type       string    `json:"type"` // "cold_room", "truck", "vaccine_fridge"
	MinTemp    float64   `json:"min_temp"`
	MaxTemp    float64   `json:"max_temp"`
	CreatedAt  time.Time `json:"created_at"`
	LastReading *Reading `json:"last_reading,omitempty"`
}

// Reading represents a single temperature measurement
type Reading struct {
	ID        int       `json:"id"`
	SensorID  string    `json:"sensor_id"`
	Temp      float64   `json:"temp"`
	DoorOpen  bool      `json:"door_open"`
	Battery   int       `json:"battery"`
	Timestamp time.Time `json:"timestamp"`
}

// Alert represents a temperature threshold violation
type Alert struct {
	ID         int        `json:"id"`
	SensorID   string     `json:"sensor_id"`
	Type       string     `json:"type"` // "HIGH_TEMP", "LOW_TEMP", "DOOR_OPEN", "BATTERY_LOW"
	Message    string     `json:"message"`
	Temp       float64    `json:"temp,omitempty"`
	Resolved   bool       `json:"resolved"`
	CreatedAt  time.Time  `json:"created_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

// New opens a SQLite database connection
func New(path string) (*Database, error) {
	conn, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_journal_mode=WAL&_pragma=foreign_keys(ON)")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	conn.SetMaxOpenConns(10)
	conn.SetMaxIdleConns(5)
	conn.SetConnMaxLifetime(5 * time.Minute)

	return &Database{conn: conn}, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.conn.Close()
}

// Migrate creates tables if they don't exist
func (d *Database) Migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS sensors (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		location TEXT,
		type TEXT DEFAULT 'cold_room',
		min_temp REAL DEFAULT 2.0,
		max_temp REAL DEFAULT 8.0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS readings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sensor_id TEXT NOT NULL,
		temp REAL NOT NULL,
		door_open BOOLEAN DEFAULT FALSE,
		battery INTEGER DEFAULT 100,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (sensor_id) REFERENCES sensors(id)
	);

	CREATE INDEX IF NOT EXISTS idx_readings_sensor_time ON readings(sensor_id, timestamp);

	CREATE TABLE IF NOT EXISTS alerts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sensor_id TEXT NOT NULL,
		type TEXT NOT NULL,
		message TEXT,
		temp REAL,
		resolved BOOLEAN DEFAULT FALSE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		resolved_at DATETIME,
		FOREIGN KEY (sensor_id) REFERENCES sensors(id)
	);

	CREATE INDEX IF NOT EXISTS idx_alerts_sensor ON alerts(sensor_id);
	CREATE INDEX IF NOT EXISTS idx_alerts_active ON alerts(resolved, created_at);
	`

	_, err := d.conn.Exec(schema)
	return err
}

// InsertSensor registers a new sensor
func (d *Database) InsertSensor(s *Sensor) error {
	_, err := d.conn.Exec(
		"INSERT INTO sensors (id, name, location, type, min_temp, max_temp) VALUES (?, ?, ?, ?, ?, ?)",
		s.ID, s.Name, s.Location, s.Type, s.MinTemp, s.MaxTemp,
	)
	return err
}

// GetSensorByID returns a single sensor by ID
func (d *Database) GetSensorByID(id string) (*Sensor, error) {
	row := d.conn.QueryRow(`
		SELECT s.id, s.name, s.location, s.type, s.min_temp, s.max_temp, s.created_at,
			r.id, r.temp, r.door_open, r.battery, r.timestamp
		FROM sensors s
		LEFT JOIN (
			SELECT sensor_id, MAX(timestamp) as max_ts
			FROM readings WHERE sensor_id = ? GROUP BY sensor_id
		) latest ON s.id = latest.sensor_id
		LEFT JOIN readings r ON s.id = r.sensor_id AND r.timestamp = latest.max_ts
		WHERE s.id = ?
	`, id, id)

	var s Sensor
	var rID sql.NullInt64
	var rTemp sql.NullFloat64
	var rDoor sql.NullBool
	var rBatt sql.NullInt64
	var rTime sql.NullTime

	err := row.Scan(
		&s.ID, &s.Name, &s.Location, &s.Type, &s.MinTemp, &s.MaxTemp, &s.CreatedAt,
		&rID, &rTemp, &rDoor, &rBatt, &rTime,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if rID.Valid {
		s.LastReading = &Reading{
			ID:        int(rID.Int64),
			SensorID:  s.ID,
			Temp:      rTemp.Float64,
			DoorOpen:  rDoor.Bool,
			Battery:   int(rBatt.Int64),
			Timestamp: rTime.Time,
		}
	}

	return &s, nil
}

// GetSensors returns all sensors with their latest reading
func (d *Database) GetSensors() ([]Sensor, error) {
	rows, err := d.conn.Query(`
		SELECT s.id, s.name, s.location, s.type, s.min_temp, s.max_temp, s.created_at,
			r.id, r.temp, r.door_open, r.battery, r.timestamp
		FROM sensors s
		LEFT JOIN (
			SELECT sensor_id, MAX(timestamp) as max_ts
			FROM readings GROUP BY sensor_id
		) latest ON s.id = latest.sensor_id
		LEFT JOIN readings r ON s.id = r.sensor_id AND r.timestamp = latest.max_ts
		ORDER BY s.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sensors []Sensor = []Sensor{}
	for rows.Next() {
		var s Sensor
		var rID sql.NullInt64
		var rTemp sql.NullFloat64
		var rDoor sql.NullBool
		var rBatt sql.NullInt64
		var rTime sql.NullTime

		err := rows.Scan(
			&s.ID, &s.Name, &s.Location, &s.Type, &s.MinTemp, &s.MaxTemp, &s.CreatedAt,
			&rID, &rTemp, &rDoor, &rBatt, &rTime,
		)
		if err != nil {
			return nil, err
		}

		if rID.Valid {
			s.LastReading = &Reading{
				ID:        int(rID.Int64),
				SensorID:  s.ID,
				Temp:      rTemp.Float64,
				DoorOpen:  rDoor.Bool,
				Battery:   int(rBatt.Int64),
				Timestamp: rTime.Time,
			}
		}

		sensors = append(sensors, s)
	}

	return sensors, rows.Err()
}

// InsertReading stores a sensor measurement
func (d *Database) InsertReading(r *Reading) error {
	_, err := d.conn.Exec(
		"INSERT INTO readings (sensor_id, temp, door_open, battery, timestamp) VALUES (?, ?, ?, ?, ?)",
		r.SensorID, r.Temp, r.DoorOpen, r.Battery, r.Timestamp,
	)
	return err
}

// GetReadings returns historical readings for a sensor
func (d *Database) GetReadings(sensorID string, limit int) ([]Reading, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	rows, err := d.conn.Query(
		"SELECT id, sensor_id, temp, door_open, battery, timestamp FROM readings WHERE sensor_id = ? ORDER BY timestamp DESC LIMIT ?",
		sensorID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var readings []Reading
	for rows.Next() {
		var r Reading
		err := rows.Scan(&r.ID, &r.SensorID, &r.Temp, &r.DoorOpen, &r.Battery, &r.Timestamp,
		)
		if err != nil {
			return nil, err
		}
		readings = append(readings, r)
	}

	return readings, rows.Err()
}

// InsertAlert creates a new alert
func (d *Database) InsertAlert(a *Alert) error {
	_, err := d.conn.Exec(
		"INSERT INTO alerts (sensor_id, type, message, temp, created_at) VALUES (?, ?, ?, ?, ?)",
		a.SensorID, a.Type, a.Message, a.Temp, a.CreatedAt,
	)
	return err
}

// ResolveAlert marks an alert as resolved
func (d *Database) ResolveAlert(alertID int) error {
	_, err := d.conn.Exec(
		"UPDATE alerts SET resolved = TRUE, resolved_at = ? WHERE id = ?",
		time.Now().UTC(), alertID,
	)
	return err
}

// GetActiveAlerts returns unresolved alerts
func (d *Database) GetActiveAlerts() ([]Alert, error) {
	rows, err := d.conn.Query(
		"SELECT id, sensor_id, type, message, temp, resolved, created_at FROM alerts WHERE resolved = FALSE ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []Alert
	for rows.Next() {
		var a Alert
		err := rows.Scan(&a.ID, &a.SensorID, &a.Type, &a.Message, &a.Temp, &a.Resolved, &a.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}

	return alerts, rows.Err()
}

// GetSensorAlerts returns paginated alerts for a specific sensor
func (d *Database) GetSensorAlerts(sensorID string, limit int, offset int) ([]Alert, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := d.conn.Query(
		"SELECT id, sensor_id, type, message, temp, resolved, created_at, resolved_at FROM alerts WHERE sensor_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?",
		sensorID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []Alert
	for rows.Next() {
		var a Alert
		var resolvedAt sql.NullTime
		err := rows.Scan(&a.ID, &a.SensorID, &a.Type, &a.Message, &a.Temp, &a.Resolved, &a.CreatedAt, &resolvedAt,
		)
		if err != nil {
			return nil, err
		}
		if resolvedAt.Valid {
			a.ResolvedAt = &resolvedAt.Time
		}
		alerts = append(alerts, a)
	}

	return alerts, rows.Err()
}

// GetDashboardStats returns summary statistics
func (d *Database) GetDashboardStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total sensors
	var sensorCount int
	if err := d.conn.QueryRow("SELECT COUNT(*) FROM sensors").Scan(&sensorCount); err != nil {
		return nil, fmt.Errorf("sensor count: %w", err)
	}
	stats["total_sensors"] = sensorCount

	// Active alerts
	var alertCount int
	if err := d.conn.QueryRow("SELECT COUNT(*) FROM alerts WHERE resolved = FALSE").Scan(&alertCount); err != nil {
		return nil, fmt.Errorf("alert count: %w", err)
	}
	stats["active_alerts"] = alertCount

	// Latest average temp
	var avgTemp sql.NullFloat64
	if err := d.conn.QueryRow(`
		SELECT AVG(temp) FROM readings
		WHERE timestamp > datetime('now', '-1 hour')
	`).Scan(&avgTemp); err != nil {
		return nil, fmt.Errorf("avg temp: %w", err)
	}
	if avgTemp.Valid {
		stats["avg_temp_last_hour"] = avgTemp.Float64
	} else {
		stats["avg_temp_last_hour"] = 0.0
	}

	// Total readings today
	var readingsToday int
	if err := d.conn.QueryRow("SELECT COUNT(*) FROM readings WHERE date(timestamp) = date('now')").Scan(&readingsToday); err != nil {
		return nil, fmt.Errorf("readings today: %w", err)
	}
	stats["readings_today"] = readingsToday

	return stats, nil
}
