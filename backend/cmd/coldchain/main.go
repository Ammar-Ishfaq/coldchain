package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/api"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/mqtt"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/web"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	var (
		addr       = flag.String("addr", ":8080", "HTTP server address")
		dbPath     = flag.String("db", "coldchain.db", "SQLite database path")
		mqttBroker = flag.String("mqtt-broker", "tcp://test.mosquitto.org:1883", "MQTT broker URL")
		mqttTopic  = flag.String("mqtt-topic", "coldchain/sensor/+/reading", "MQTT topic to subscribe")
		seedDemo   = flag.Bool("seed-demo", false, "Seed demo data on first run")
	)
	flag.Parse()

	// Seed demo flag from env overrides CLI
	if os.Getenv("COLDCHAIN_SEED_DEMO") == "true" {
		*seedDemo = true
	}

	// Initialize database
	database, err := db.New(*dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	log.Println("Database initialized:", *dbPath)

	// Start MQTT subscriber
	mqttSub := mqtt.NewSubscriber(database)
	go mqttSub.Start(*mqttBroker, *mqttTopic)

	// Setup HTTP router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(middleware.Compress(5))
	r.Use(api.SecurityHeaders)

	// Seed demo data
	apiHandler := api.NewHandler(database, mqttSub)
	if *seedDemo {
		apiHandler.SeedDemoData()
	}

	r.Use(apiHandler.APIKeyAuth)

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/sensors", apiHandler.ListSensors)
		r.Post("/sensors", apiHandler.RegisterSensor)
		r.Get("/sensors/{id}/readings", apiHandler.GetSensorReadings)
		r.Get("/sensors/{id}/alerts", apiHandler.GetSensorAlerts)
		r.Get("/alerts/active", apiHandler.GetActiveAlerts)
		r.Post("/alerts/{id}/resolve", apiHandler.ResolveAlert)
		r.Get("/stats", apiHandler.GetDashboardStats)
	})

	// Serve embedded web dashboard with SPA fallback
	fileServer := web.Handler()
	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		// API routes already handled above
		// If path looks like a file, try to serve it
		if strings.Contains(r.URL.Path, ".") && !strings.HasSuffix(r.URL.Path, "/") {
			fileServer.ServeHTTP(w, r)
			return
		}
		// Otherwise serve index.html for SPA routing
		w.Header().Set("Content-Type", "text/html")
		w.Write(web.IndexHTML())
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Start server
	srv := &http.Server{
		Addr:    *addr,
		Handler: r,
	}

	go func() {
		log.Printf("Server starting on %s", *addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful MQTT shutdown
	mqttSub.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
