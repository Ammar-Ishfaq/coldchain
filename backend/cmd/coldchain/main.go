package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/api"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
	"github.com/Ammar-Ishfaq/coldchain/backend/internal/mqtt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	var (
		addr   = flag.String("addr", ":8080", "HTTP server address")
		dbPath = flag.String("db", "coldchain.db", "SQLite database path")
	)
	flag.Parse()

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
	go mqttSub.Start("test.mosquitto.org:1883", "coldchain/sensor/+/reading")

	// Setup HTTP router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(middleware.AllowContentType("application/json"))

	// Seed demo data
	apiHandler := api.NewHandler(database)
	apiHandler.SeedDemoData()

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/sensors", apiHandler.ListSensors)
		r.Post("/sensors", apiHandler.RegisterSensor)
		r.Get("/sensors/{id}/readings", apiHandler.GetSensorReadings)
		r.Get("/sensors/{id}/alerts", apiHandler.GetSensorAlerts)
		r.Get("/alerts/active", apiHandler.GetActiveAlerts)
		r.Get("/stats", apiHandler.GetDashboardStats)
	})

	// Serve embedded web dashboard
	r.Get("/dashboard", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<!DOCTYPE html>
<html>
<head><title>ColdChain Dashboard</title></head>
<body>
  <div id="root"></div>
  <script>
    // Embedded dashboard placeholder
    document.getElementById('root').innerHTML = '<h1>ColdChain Dashboard</h1><p>Build the React app and embed here.</p>';
  </script>
</body>
</html>`))
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
