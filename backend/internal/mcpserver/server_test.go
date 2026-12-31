package mcpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/events"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/monitor"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}

func connect(t *testing.T, url, key string) (*mcp.ClientSession, error) {
	t.Helper()
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	return c.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint: url, HTTPClient: &http.Client{Transport: bearer(key)},
	}, nil)
}

func setup(t *testing.T, write bool) (*httptest.Server, *db.Database) {
	t.Helper()
	d, err := db.New(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	if err := d.Migrate(); err != nil {
		t.Fatal(err)
	}
	if err := d.InsertSensor(&db.Sensor{ID: "S1", Name: "x", Type: "cold_room", MinTemp: 0, MaxTemp: 4}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.OpenAlert(&db.Alert{SensorID: "S1", Type: "high_temp", CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	hub := events.NewHub()
	s := &Server{DB: d, Hub: hub, Monitor: monitor.New(d, hub, monitor.DefaultConfig), AllowWrite: write}
	ts := httptest.NewServer(s.Handler("secret"))
	t.Cleanup(ts.Close)
	return ts, d
}

func TestRejectsWrongKey(t *testing.T) {
	ts, _ := setup(t, false)
	if _, err := connect(t, ts.URL, "wrong"); err == nil {
		t.Fatal("connected with a wrong key")
	}
}

func TestTools(t *testing.T) {
	for _, write := range []bool{false, true} {
		ts, d := setup(t, write)
		cs, err := connect(t, ts.URL, "secret")
		if err != nil {
			t.Fatal(err)
		}
		defer cs.Close()
		call := func(name string, args map[string]any) bool {
			res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
			return err == nil && !res.IsError
		}
		tools, err := cs.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if want := map[bool]int{false: 4, true: 6}[write]; len(tools.Tools) != want {
			t.Fatalf("write=%v: %d tools, want %d", write, len(tools.Tools), want)
		}
		for name, args := range map[string]map[string]any{
			"list_sensors": {}, "get_report": {"sensor_id": "S1"}, "get_readings": {"sensor_id": "S1"}, "get_alerts": {},
		} {
			if !call(name, args) {
				t.Errorf("%s failed", name)
			}
		}
		if call("get_report", map[string]any{"sensor_id": "nope"}) {
			t.Error("report for an unknown sensor succeeded")
		}
		if got := call("resolve_alert", map[string]any{"alert_id": 1}); got != write {
			t.Errorf("write=%v: resolve succeeded=%v", write, got)
		}
		open, err := d.GetActiveAlerts()
		if err != nil {
			t.Fatal(err)
		}
		if (len(open) == 0) != write {
			t.Errorf("write=%v: %d alerts open", write, len(open))
		}
	}
}
