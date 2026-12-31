// Command coldchain runs the monitoring server.
package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/api"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/broker"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/events"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/mcpserver"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/monitor"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/mqtt"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/web"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func env(key, def string) string { return cmp.Or(os.Getenv(key), def) }

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	var (
		addr       = flag.String("addr", ":8080", "HTTP listen address")
		dbPath     = flag.String("db", "coldchain.db", "SQLite database path")
		embedded   = flag.String("embedded-broker", env("COLDCHAIN_EMBEDDED_BROKER", ""), "run an MQTT broker on this address, e.g. :1883")
		brokerURL  = flag.String("mqtt-broker", env("COLDCHAIN_MQTT_BROKER", "tcp://localhost:1883"), "MQTT broker URL")
		prefix     = flag.String("mqtt-prefix", env("COLDCHAIN_MQTT_PREFIX", "coldchain"), "MQTT topic prefix")
		seed       = flag.Bool("seed-demo", os.Getenv("COLDCHAIN_SEED_DEMO") == "true", "seed demo sensors into an empty database")
		offline    = flag.Duration("offline-after", monitor.DefaultConfig.OfflineAfter, "silence before a sensor is offline")
		doorGrace  = flag.Duration("door-grace", monitor.DefaultConfig.DoorGrace, "how long a door may stay open")
		mcpWrite   = flag.Bool("mcp-write", os.Getenv("COLDCHAIN_MCP_WRITE") == "true", "let MCP clients acknowledge and resolve alerts")
		user, pass = os.Getenv("COLDCHAIN_MQTT_USERNAME"), os.Getenv("COLDCHAIN_MQTT_PASSWORD")
	)
	flag.Parse()

	database, err := db.New(*dbPath)
	if err != nil {
		return err
	}
	defer database.Close()
	if err := database.Migrate(); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if *seed {
		if err := api.SeedDemo(database); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
	}

	key := os.Getenv("COLDCHAIN_API_KEY")
	if key == "" {
		key = rand.Text()
		log.Printf("COLDCHAIN_API_KEY not set; using a temporary key for this run: %s", key)
	}

	if *embedded != "" {
		host, _, err := net.SplitHostPort(*embedded)
		if err != nil {
			return err
		}
		if ip := net.ParseIP(host); pass == "" && host != "localhost" && (ip == nil || !ip.IsLoopback()) {
			return errors.New("a broker reachable from the network needs COLDCHAIN_MQTT_USERNAME and COLDCHAIN_MQTT_PASSWORD")
		}
		b, err := broker.Start(*embedded, user, pass)
		if err != nil {
			return fmt.Errorf("embedded broker: %w", err)
		}
		defer b.Close()
		_, port, err := net.SplitHostPort(*embedded)
		if err != nil {
			return err
		}
		*brokerURL = "tcp://127.0.0.1:" + port
		log.Printf("Embedded MQTT broker listening on %s", *embedded)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	hub := events.NewHub()
	cfg := monitor.DefaultConfig
	cfg.OfflineAfter, cfg.DoorGrace = *offline, *doorGrace
	mon := monitor.New(database, hub, cfg)
	if url := os.Getenv("COLDCHAIN_WEBHOOK_URL"); url != "" {
		mon.Notify = webhook(ctx, url)
	}
	sub := mqtt.Start(mqtt.Config{Broker: *brokerURL, Username: user, Password: pass, Prefix: *prefix}, mon)
	defer sub.Stop()
	go mon.Run(ctx)

	static, err := web.Handler()
	if err != nil {
		return err
	}
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, api.SecurityHeaders)
	h := &api.Handler{DB: database, Hub: hub, Monitor: mon, APIKey: key, MQTTConnected: sub.Connected}
	r.Route("/api/v1", h.Routes)
	ai := &mcpserver.Server{DB: database, Hub: hub, Monitor: mon, AllowWrite: *mcpWrite}
	r.Handle("/mcp", ai.Handler(key))
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	r.Handle("/*", static)

	srv := &http.Server{
		Addr: *addr, Handler: r, ReadHeaderTimeout: 10 * time.Second,
		// Cancelling the base context ends open event streams on shutdown.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	errs := make(chan error, 1)
	go func() { errs <- srv.ListenAndServe() }()
	url := *addr
	if strings.HasPrefix(url, ":") {
		url = "localhost" + url
	}
	log.Printf("Dashboard on http://%s", url)

	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return nil
}

// webhook posts alert changes from a queue so a slow endpoint never stalls
// ingestion. The "text" field is what Slack-compatible receivers display.
func webhook(ctx context.Context, url string) func(db.Alert) {
	queue := make(chan db.Alert, 100)
	client := &http.Client{Timeout: 10 * time.Second}
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case a := <-queue:
				state := "ALERT"
				if a.Resolved {
					state = "RESOLVED"
				}
				body, _ := json.Marshal(map[string]any{"text": fmt.Sprintf("%s %s %s: %s", state, a.SensorID, a.Type, a.Message), "alert": a})
				res, err := client.Post(url, "application/json", bytes.NewReader(body))
				if err != nil {
					log.Printf("webhook failed")
					continue
				}
				res.Body.Close()
				if res.StatusCode >= 300 {
					log.Printf("webhook returned %s", res.Status)
				}
			}
		}
	}()
	return func(a db.Alert) {
		select {
		case queue <- a:
		default:
			log.Printf("webhook queue full; dropping alert %d", a.ID)
		}
	}
}
