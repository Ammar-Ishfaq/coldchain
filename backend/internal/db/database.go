// Package db is the SQLite persistence layer.
package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// ErrNotFound is returned when the addressed row does not exist.
var ErrNotFound = errors.New("not found")

// Database wraps the SQLite connection.
type Database struct{ conn *sql.DB }

// Sensor is one monitored cold-storage unit.
type Sensor struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Location    string    `json:"location"`
	Type        string    `json:"type"`
	MinTemp     float64   `json:"min_temp"`
	MaxTemp     float64   `json:"max_temp"`
	CreatedAt   time.Time `json:"created_at"`
	LastReading *Reading  `json:"last_reading,omitempty"`
	Online      bool      `json:"online"`
}

// Reading is a single measurement.
type Reading struct {
	ID        int       `json:"id"`
	SensorID  string    `json:"sensor_id"`
	Temp      float64   `json:"temp"`
	DoorOpen  bool      `json:"door_open"`
	Battery   int       `json:"battery"`
	Timestamp time.Time `json:"timestamp"`
}

// Alert is one incident. At most one is open per sensor and type.
type Alert struct {
	ID             int        `json:"id"`
	SensorID       string     `json:"sensor_id"`
	Type           string     `json:"type"`
	Message        string     `json:"message"`
	Temp           float64    `json:"temp"`
	Resolved       bool       `json:"resolved"`
	CreatedAt      time.Time  `json:"created_at"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
}

// New opens the database at path.
func New(path string) (*Database, error) {
	conn, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_time_format=sqlite")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// A single writer avoids SQLITE_BUSY between MQTT ingestion and the API.
	conn.SetMaxOpenConns(1)
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	return &Database{conn: conn}, nil
}

// Close closes the database.
func (d *Database) Close() error { return d.conn.Close() }

// Migrate creates or upgrades the schema.
func (d *Database) Migrate() error {
	if _, err := d.conn.Exec(`
	CREATE TABLE IF NOT EXISTS sensors (
		id TEXT PRIMARY KEY, name TEXT NOT NULL, location TEXT,
		type TEXT DEFAULT 'cold_room', min_temp REAL DEFAULT 2.0, max_temp REAL DEFAULT 8.0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP);
	CREATE TABLE IF NOT EXISTS readings (
		id INTEGER PRIMARY KEY AUTOINCREMENT, sensor_id TEXT NOT NULL REFERENCES sensors(id),
		temp REAL NOT NULL, door_open BOOLEAN DEFAULT FALSE, battery INTEGER DEFAULT 100,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP);
	CREATE INDEX IF NOT EXISTS idx_readings_sensor_time ON readings(sensor_id, timestamp);
	CREATE TABLE IF NOT EXISTS alerts (
		id INTEGER PRIMARY KEY AUTOINCREMENT, sensor_id TEXT NOT NULL REFERENCES sensors(id),
		type TEXT NOT NULL, message TEXT, temp REAL, resolved BOOLEAN DEFAULT FALSE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP, resolved_at DATETIME);
	CREATE INDEX IF NOT EXISTS idx_alerts_sensor ON alerts(sensor_id);
	CREATE INDEX IF NOT EXISTS idx_alerts_active ON alerts(resolved, created_at);
	`); err != nil {
		return err
	}
	var has int
	if err := d.conn.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('alerts') WHERE name='acknowledged_at'`).Scan(&has); err != nil {
		return err
	}
	if has == 0 {
		if _, err := d.conn.Exec(`ALTER TABLE alerts ADD COLUMN acknowledged_at DATETIME`); err != nil {
			return err
		}
	}
	// Older versions raised an alert per message; keep only the first open one.
	_, err := d.conn.Exec(`
	UPDATE alerts SET resolved = TRUE, resolved_at = CURRENT_TIMESTAMP
	WHERE resolved = FALSE AND id NOT IN (SELECT MIN(id) FROM alerts WHERE resolved = FALSE GROUP BY sensor_id, type);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_alerts_one_open ON alerts(sensor_id, type) WHERE resolved = FALSE;`)
	return err
}

// InsertSensor registers a sensor.
func (d *Database) InsertSensor(s *Sensor) error {
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now().UTC()
	}
	_, err := d.conn.Exec(`INSERT INTO sensors (id,name,location,type,min_temp,max_temp,created_at) VALUES (?,?,?,?,?,?,?)`,
		s.ID, s.Name, s.Location, s.Type, s.MinTemp, s.MaxTemp, s.CreatedAt)
	return err
}

// UpdateSensor changes a sensor's editable fields.
func (d *Database) UpdateSensor(s *Sensor) error {
	return mustAffect(d.conn.Exec(`UPDATE sensors SET name=?,location=?,type=?,min_temp=?,max_temp=? WHERE id=?`,
		s.Name, s.Location, s.Type, s.MinTemp, s.MaxTemp, s.ID))
}

const sensorSelect = `
	SELECT s.id, s.name, COALESCE(s.location,''), s.type, s.min_temp, s.max_temp, s.created_at,
		r.id, r.temp, r.door_open, r.battery, r.timestamp
	FROM sensors s
	LEFT JOIN readings r ON r.id = (SELECT id FROM readings WHERE sensor_id = s.id ORDER BY timestamp DESC, id DESC LIMIT 1)`

func scanSensor(row interface{ Scan(...any) error }) (Sensor, error) {
	var s Sensor
	var id, batt sql.NullInt64
	var temp sql.NullFloat64
	var door sql.NullBool
	var ts sql.NullTime
	err := row.Scan(&s.ID, &s.Name, &s.Location, &s.Type, &s.MinTemp, &s.MaxTemp, &s.CreatedAt, &id, &temp, &door, &batt, &ts)
	if err == nil && id.Valid {
		s.LastReading = &Reading{ID: int(id.Int64), SensorID: s.ID, Temp: temp.Float64, DoorOpen: door.Bool, Battery: int(batt.Int64), Timestamp: ts.Time}
	}
	return s, err
}

// GetSensor returns one sensor, or ErrNotFound.
func (d *Database) GetSensor(id string) (*Sensor, error) {
	s, err := scanSensor(d.conn.QueryRow(sensorSelect+` WHERE s.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetSensors returns every sensor with its latest reading.
func (d *Database) GetSensors() ([]Sensor, error) {
	rows, err := d.conn.Query(sensorSelect + ` ORDER BY s.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Sensor{}
	for rows.Next() {
		s, err := scanSensor(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// InsertReading stores a measurement. It reports false for a redelivery
// (an identical reading), which QoS 1 permits. Device clocks have one-second
// resolution, so the timestamp alone does not identify a reading.
func (d *Database) InsertReading(r *Reading) (bool, error) {
	res, err := d.conn.Exec(`INSERT INTO readings (sensor_id,temp,door_open,battery,timestamp)
		SELECT ?,?,?,?,? WHERE NOT EXISTS (SELECT 1 FROM readings WHERE sensor_id=? AND timestamp=? AND temp=? AND door_open=? AND battery=?)`,
		r.SensorID, r.Temp, r.DoorOpen, r.Battery, r.Timestamp, r.SensorID, r.Timestamp, r.Temp, r.DoorOpen, r.Battery)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if n == 1 {
		id, _ := res.LastInsertId()
		r.ID = int(id)
	}
	return n == 1, err
}

func (d *Database) readings(query string, args ...any) ([]Reading, error) {
	rows, err := d.conn.Query(`SELECT id,sensor_id,temp,door_open,battery,timestamp FROM readings `+query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Reading{}
	for rows.Next() {
		var r Reading
		if err := rows.Scan(&r.ID, &r.SensorID, &r.Temp, &r.DoorOpen, &r.Battery, &r.Timestamp); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetReadings returns the newest readings first.
func (d *Database) GetReadings(sensorID string, limit int) ([]Reading, error) {
	return d.readings(`WHERE sensor_id=? ORDER BY timestamp DESC LIMIT ?`, sensorID, limit)
}

// ReadingsSince returns readings from since onwards, oldest first.
func (d *Database) ReadingsSince(sensorID string, since time.Time) ([]Reading, error) {
	return d.readings(`WHERE sensor_id=? AND timestamp>=? ORDER BY timestamp`, sensorID, since.UTC())
}

const alertSelect = `SELECT id,sensor_id,type,COALESCE(message,''),COALESCE(temp,0),resolved,created_at,resolved_at,acknowledged_at FROM alerts `

func (d *Database) alerts(query string, args ...any) ([]Alert, error) {
	rows, err := d.conn.Query(alertSelect+query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Alert{}
	for rows.Next() {
		var a Alert
		var res, ack sql.NullTime
		if err := rows.Scan(&a.ID, &a.SensorID, &a.Type, &a.Message, &a.Temp, &a.Resolved, &a.CreatedAt, &res, &ack); err != nil {
			return nil, err
		}
		if res.Valid {
			a.ResolvedAt = &res.Time
		}
		if ack.Valid {
			a.AcknowledgedAt = &ack.Time
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// OpenAlert inserts a unless one of the same type is already open.
func (d *Database) OpenAlert(a *Alert) (bool, error) {
	res, err := d.conn.Exec(`INSERT OR IGNORE INTO alerts (sensor_id,type,message,temp,created_at) VALUES (?,?,?,?,?)`,
		a.SensorID, a.Type, a.Message, a.Temp, a.CreatedAt)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if n == 1 {
		id, _ := res.LastInsertId()
		a.ID = int(id)
	}
	return n == 1, err
}

// CloseAlert resolves the open alert of a type, returning nil if none was open.
func (d *Database) CloseAlert(sensorID, typ string, at time.Time) (*Alert, error) {
	open, err := d.alerts(`WHERE sensor_id=? AND type=? AND resolved=FALSE`, sensorID, typ)
	if err != nil || len(open) == 0 {
		return nil, err
	}
	a := open[0]
	a.Resolved, a.ResolvedAt = true, &at
	_, err = d.conn.Exec(`UPDATE alerts SET resolved=TRUE, resolved_at=? WHERE id=?`, at, a.ID)
	return &a, err
}

// ResolveAlert closes an alert by hand.
func (d *Database) ResolveAlert(id int) error {
	return mustAffect(d.conn.Exec(`UPDATE alerts SET resolved=TRUE, resolved_at=? WHERE id=? AND resolved=FALSE`, time.Now().UTC(), id))
}

// AcknowledgeAlert records that somebody has seen an open alert.
func (d *Database) AcknowledgeAlert(id int) error {
	return mustAffect(d.conn.Exec(`UPDATE alerts SET acknowledged_at=COALESCE(acknowledged_at,?) WHERE id=? AND resolved=FALSE`, time.Now().UTC(), id))
}

// GetActiveAlerts returns open alerts, newest first.
func (d *Database) GetActiveAlerts() ([]Alert, error) {
	return d.alerts(`WHERE resolved=FALSE ORDER BY created_at DESC, id DESC`)
}

// GetSensorAlerts returns one sensor's alert history.
func (d *Database) GetSensorAlerts(sensorID string, limit, offset int) ([]Alert, error) {
	return d.alerts(`WHERE sensor_id=? ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`, sensorID, limit, offset)
}

// Stats is the dashboard summary.
type Stats struct {
	TotalSensors  int     `json:"total_sensors"`
	ActiveAlerts  int     `json:"active_alerts"`
	AvgTemp       float64 `json:"avg_temp_last_hour"`
	ReadingsToday int     `json:"readings_today"`
}

// GetStats computes the summary.
func (d *Database) GetStats() (s Stats, err error) {
	now := time.Now().UTC()
	err = d.conn.QueryRow(`SELECT
		(SELECT COUNT(*) FROM sensors),
		(SELECT COUNT(*) FROM alerts WHERE resolved=FALSE),
		(SELECT COALESCE(AVG(temp),0) FROM readings WHERE timestamp>=?),
		(SELECT COUNT(*) FROM readings WHERE timestamp>=?)`,
		now.Add(-time.Hour), now.Truncate(24*time.Hour)).Scan(&s.TotalSensors, &s.ActiveAlerts, &s.AvgTemp, &s.ReadingsToday)
	return s, err
}

func mustAffect(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}
