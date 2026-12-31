// Package mcpserver exposes the monitoring data to AI assistants over the
// Model Context Protocol.
package mcpserver

import (
	"cmp"
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/events"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/monitor"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server holds the MCP tool dependencies.
type Server struct {
	DB      *db.Database
	Hub     *events.Hub
	Monitor *monitor.Monitor
	// AllowWrite adds the tools that change alerts.
	AllowWrite bool
}

// Handler serves MCP over streamable HTTP, protected by the API key, which is
// accepted as X-API-Key or as a bearer token.
func (s *Server) Handler(apiKey string) http.Handler {
	srv := s.build()
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	protected := http.NewCrossOriginProtection().Handler(h)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if bearer, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && key == "" {
			key = bearer
		}
		if subtle.ConstantTimeCompare([]byte(key), []byte(apiKey)) != 1 {
			http.Error(w, "invalid or missing API key", http.StatusUnauthorized)
			return
		}
		protected.ServeHTTP(w, r)
	})
}

type noInput struct{}

type overview struct {
	db.Stats
	Sensors []db.Sensor `json:"sensors"`
}

type periodInput struct {
	SensorID string `json:"sensor_id" jsonschema:"sensor id, as returned by list_sensors"`
	Hours    int    `json:"hours,omitempty" jsonschema:"how far back to look, default 24, at most 744"`
}

type reportOutput struct {
	Sensor db.Sensor      `json:"sensor"`
	Hours  int            `json:"hours"`
	Report monitor.Report `json:"report"`
}

type readingsOutput struct {
	Hours    int          `json:"hours"`
	Total    int          `json:"total" jsonschema:"readings in the period; more than are listed means they were thinned"`
	Readings []db.Reading `json:"readings"`
}

type alertsInput struct {
	SensorID string `json:"sensor_id,omitempty" jsonschema:"give an id for that sensor's history; leave empty for all open alerts"`
	Limit    int    `json:"limit,omitempty" jsonschema:"history length, default 20, at most 200"`
}

type alertsOutput struct {
	Alerts []db.Alert `json:"alerts"`
}

type alertInput struct {
	AlertID int `json:"alert_id" jsonschema:"alert id, as returned by get_alerts"`
}

type statusOutput struct {
	Status string `json:"status"`
}

const maxReadings = 200

func (s *Server) build() *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "coldchain", Version: "1.0.0"}, &mcp.ServerOptions{
		Instructions: "Temperature monitoring for cold rooms, trucks and vaccine fridges. Temperatures are in °C and times in UTC. Start with list_sensors.",
	})
	read := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}

	mcp.AddTool(srv, &mcp.Tool{Name: "list_sensors", Annotations: read,
		Description: "Every sensor with its limits, latest reading and online state, plus fleet totals."},
		func(context.Context, *mcp.CallToolRequest, noInput) (*mcp.CallToolResult, overview, error) {
			stats, err := s.DB.GetStats()
			if err != nil {
				return nil, overview{}, hide(err)
			}
			sensors, err := s.DB.GetSensors()
			if err != nil {
				return nil, overview{}, hide(err)
			}
			for i := range sensors {
				sensors[i].Online = s.Monitor.Online(sensors[i])
			}
			return nil, overview{stats, sensors}, nil
		})

	mcp.AddTool(srv, &mcp.Tool{Name: "get_report", Annotations: read,
		Description: "Compliance summary for one sensor: min, max, average, mean kinetic temperature, excursions and minutes outside limits."},
		func(_ context.Context, _ *mcp.CallToolRequest, in periodInput) (*mcp.CallToolResult, reportOutput, error) {
			sensor, rs, hours, err := s.history(in)
			if err != nil {
				return nil, reportOutput{}, err
			}
			return nil, reportOutput{*sensor, hours, monitor.Summarise(rs, sensor.MinTemp, sensor.MaxTemp, 5*time.Minute)}, nil
		})

	mcp.AddTool(srv, &mcp.Tool{Name: "get_readings", Annotations: read,
		Description: "Temperature, door and battery history of one sensor, oldest first. Long periods are thinned, keeping the peaks."},
		func(_ context.Context, _ *mcp.CallToolRequest, in periodInput) (*mcp.CallToolResult, readingsOutput, error) {
			_, rs, hours, err := s.history(in)
			if err != nil {
				return nil, readingsOutput{}, err
			}
			return nil, readingsOutput{hours, len(rs), monitor.Downsample(rs, maxReadings)}, nil
		})

	mcp.AddTool(srv, &mcp.Tool{Name: "get_alerts", Annotations: read,
		Description: "Open alerts, or one sensor's alert history."},
		func(_ context.Context, _ *mcp.CallToolRequest, in alertsInput) (*mcp.CallToolResult, alertsOutput, error) {
			var as []db.Alert
			var err error
			if in.SensorID == "" {
				as, err = s.DB.GetActiveAlerts()
			} else if _, err = s.DB.GetSensor(in.SensorID); errors.Is(err, db.ErrNotFound) {
				return nil, alertsOutput{}, unknownSensor(in.SensorID)
			} else if err == nil {
				as, err = s.DB.GetSensorAlerts(in.SensorID, min(cmp.Or(max(in.Limit, 0), 20), 200), 0)
			}
			if err != nil {
				return nil, alertsOutput{}, hide(err)
			}
			return nil, alertsOutput{as}, nil
		})

	if s.AllowWrite {
		s.addAlertAction(srv, "acknowledge_alert", "Record that somebody has seen an open alert. It stays open.", "acknowledged", false, s.DB.AcknowledgeAlert)
		s.addAlertAction(srv, "resolve_alert", "Close an open alert by hand. If its cause persists a new one opens.", "resolved", true, s.DB.ResolveAlert)
	}
	return srv
}

func (s *Server) addAlertAction(srv *mcp.Server, name, description, status string, destructive bool, do func(int) error) {
	mcp.AddTool(srv, &mcp.Tool{Name: name, Description: description,
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: new(false)}},
		func(_ context.Context, _ *mcp.CallToolRequest, in alertInput) (*mcp.CallToolResult, statusOutput, error) {
			if err := do(in.AlertID); errors.Is(err, db.ErrNotFound) {
				return nil, statusOutput{}, fmt.Errorf("no open alert with id %d", in.AlertID)
			} else if err != nil {
				return nil, statusOutput{}, hide(err)
			}
			s.Hub.Publish("alert", map[string]any{"id": in.AlertID, "status": status})
			return nil, statusOutput{status}, nil
		})
}

func (s *Server) history(in periodInput) (*db.Sensor, []db.Reading, int, error) {
	sensor, err := s.DB.GetSensor(in.SensorID)
	if errors.Is(err, db.ErrNotFound) {
		return nil, nil, 0, unknownSensor(in.SensorID)
	}
	if err != nil {
		return nil, nil, 0, hide(err)
	}
	sensor.Online = s.Monitor.Online(*sensor)
	hours := min(cmp.Or(max(in.Hours, 0), 24), 24*31)
	rs, err := s.DB.ReadingsSince(sensor.ID, time.Now().Add(-time.Duration(hours)*time.Hour))
	if err != nil {
		return nil, nil, 0, hide(err)
	}
	return sensor, rs, hours, nil
}

func unknownSensor(id string) error { return fmt.Errorf("unknown sensor %q", id) }

// hide keeps internal errors in the server log rather than the client.
func hide(err error) error {
	log.Printf("mcp: %v", err)
	return errors.New("internal error")
}
