package monitor

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/events"
)

func setup(t *testing.T) (*Monitor, *db.Database, *time.Time) {
	t.Helper()
	d, err := db.New(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if err := d.Migrate(); err != nil {
		t.Fatal(err)
	}
	clock := time.Now().UTC().Truncate(time.Second)
	if err := d.InsertSensor(&db.Sensor{ID: "S1", Name: "x", Type: "cold_room", MinTemp: 0, MaxTemp: 4, CreatedAt: clock}); err != nil {
		t.Fatal(err)
	}
	m := New(d, events.NewHub(), DefaultConfig)
	m.now, m.started = func() time.Time { return clock }, clock
	return m, d, &clock
}

func send(t *testing.T, m *Monitor, clock *time.Time, temp float64, door bool) {
	t.Helper()
	*clock = clock.Add(10 * time.Second)
	if err := m.Ingest(&db.Reading{SensorID: "S1", Temp: temp, DoorOpen: door, Battery: 90, Timestamp: *clock}, true); err != nil {
		t.Fatal(err)
	}
}

func open(t *testing.T, d *db.Database) map[string]int {
	t.Helper()
	as, err := d.GetActiveAlerts()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for _, a := range as {
		out[a.Type]++
	}
	return out
}

func TestOneAlertPerIncidentWithHysteresis(t *testing.T) {
	m, d, clock := setup(t)
	for i := 0; i < 5; i++ {
		send(t, m, clock, 6, false)
	}
	if got := open(t, d)[HighTemp]; got != 1 {
		t.Fatalf("open = %d, want 1", got)
	}
	send(t, m, clock, 3.9, false) // inside the limit but within hysteresis
	if open(t, d)[HighTemp] != 1 {
		t.Fatal("cleared inside the hysteresis band")
	}
	send(t, m, clock, 3, false)
	if open(t, d)[HighTemp] != 0 {
		t.Fatal("did not clear")
	}
}

func TestDoorGrace(t *testing.T) {
	m, d, clock := setup(t)
	send(t, m, clock, 2, true)
	if open(t, d)[DoorOpen] != 0 {
		t.Fatal("alerted before grace period")
	}
	*clock = clock.Add(time.Minute)
	m.Sweep()
	if open(t, d)[DoorOpen] != 1 {
		t.Fatal("no door alert")
	}
	send(t, m, clock, 2, false)
	if open(t, d)[DoorOpen] != 0 {
		t.Fatal("door alert did not clear")
	}
}

func TestSilentSensorThenRecovery(t *testing.T) {
	m, d, clock := setup(t)
	send(t, m, clock, 2, false)
	*clock = clock.Add(5 * time.Minute)
	m.Sweep()
	m.Sweep()
	if open(t, d)[Offline] != 1 {
		t.Fatal("no offline alert")
	}
	send(t, m, clock, 2, false)
	if open(t, d)[Offline] != 0 {
		t.Fatal("offline alert did not clear")
	}
}

func TestBufferedAndDuplicateReadings(t *testing.T) {
	m, d, clock := setup(t)
	send(t, m, clock, 2, false)
	old := &db.Reading{SensorID: "S1", Temp: 9, Battery: 90, Timestamp: clock.Add(-time.Hour)}
	for i := 0; i < 2; i++ {
		c := *old
		if err := m.Ingest(&c, false); err != nil {
			t.Fatal(err)
		}
	}
	rs, _ := d.GetReadings("S1", 10)
	if len(rs) != 2 || len(open(t, d)) != 0 {
		t.Fatalf("readings=%d alerts=%v", len(rs), open(t, d))
	}
}

func TestSameSecondDoorChangeIsKept(t *testing.T) {
	m, d, clock := setup(t)
	for _, door := range []bool{false, true} {
		if err := m.Ingest(&db.Reading{SensorID: "S1", Temp: 2, DoorOpen: door, Battery: 90, Timestamp: *clock}, true); err != nil {
			t.Fatal(err)
		}
	}
	if rs, _ := d.GetReadings("S1", 10); len(rs) != 2 {
		t.Fatalf("readings = %d, want 2", len(rs))
	}
}

func TestSummarise(t *testing.T) {
	base := time.Now()
	var rs []db.Reading
	for i, v := range []float64{2, 6, 6, 2, 7} {
		rs = append(rs, db.Reading{Temp: v, Timestamp: base.Add(time.Duration(i) * time.Minute)})
	}
	r := Summarise(rs, 0, 4, 5*time.Minute)
	if r.Excursions != 2 || r.MinutesOutside != 2 || r.InRangePct != 40 || r.MKT <= r.Avg || r.MKT > r.Max {
		t.Fatalf("%+v", r)
	}
}

func TestDownsampleKeepsSpikes(t *testing.T) {
	start := time.Now().UTC()
	rs := make([]db.Reading, 5000)
	for i := range rs {
		rs[i] = db.Reading{Temp: 2, Timestamp: start.Add(time.Duration(i) * 30 * time.Second)}
	}
	rs[1234].Temp, rs[4321].Temp = 30, -30
	out := Downsample(rs, 600)
	if len(out) > 600 {
		t.Fatalf("points = %d, want at most 600", len(out))
	}
	lo, hi := out[0].Temp, out[0].Temp
	for i, r := range out {
		lo, hi = min(lo, r.Temp), max(hi, r.Temp)
		if i > 0 && !r.Timestamp.After(out[i-1].Timestamp) {
			t.Fatal("not in time order")
		}
	}
	if lo != -30 || hi != 30 {
		t.Fatalf("range = %v..%v, spikes were lost", lo, hi)
	}
}
