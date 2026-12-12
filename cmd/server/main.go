package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"opsboard/internal/db"
	"opsboard/internal/handlers"
)

func main() {
	port := getEnv("PORT", "8080")
	dataFile := getEnv("DATA_FILE", "incidents.json")

	// Determine template and static directory paths
	baseDir, _ := os.Getwd()
	templatePath := filepath.Join(baseDir, "web", "templates", "index.html")
	staticDir := filepath.Join(baseDir, "web", "static")

	log.Printf("Starting DevOps Incident Board Platform...")
	log.Printf("Loading database from: %s", dataFile)

	// Initialize Database Store
	store, err := db.NewStore(dataFile)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize HTTP Handlers
	h, err := handlers.NewHandler(store, templatePath)
	if err != nil {
		log.Fatalf("Failed to initialize handlers: %v", err)
	}

	// Create Router
	mux := http.NewServeMux()

	// Static Assets (/static/)
	fileServer := http.FileServer(http.Dir(staticDir))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	// Web UI & Core Probes
	mux.HandleFunc("/", h.ServeDashboard)
	mux.HandleFunc("/health", h.HealthProbe)
	mux.HandleFunc("/ready", h.ReadinessProbe)
	mux.HandleFunc("/metrics", h.PrometheusMetrics)

	// REST API Endpoints
	mux.HandleFunc("/api/toggle-readiness", h.APIToggleReadiness)
	mux.HandleFunc("/api/metrics", h.APIMetricsSummary)
	mux.HandleFunc("/api/incidents", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.APIGetIncidents(w, r)
		case http.MethodPost:
			h.APICreateIncident(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Dynamic REST API for individual incidents (/api/incidents/{id})
	mux.HandleFunc("/api/incidents/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) < 3 {
			http.Error(w, "Invalid incident URL", http.StatusBadRequest)
			return
		}
		id := parts[2]

		switch r.Method {
		case http.MethodPut:
			h.APIUpdateIncident(w, r, id)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Configure HTTP Server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start Server in Background Goroutine
	go func() {
		log.Printf("==========================================================")
		log.Printf("OpsBoard Server listening on http://localhost:%s", port)
		log.Printf(" - Web Dashboard:      http://localhost:%s/", port)
		log.Printf(" - Liveness Probe:     http://localhost:%s/health", port)
		log.Printf(" - Readiness Probe:    http://localhost:%s/ready", port)
		log.Printf(" - Prometheus Metrics: http://localhost:%s/metrics", port)
		log.Printf("==========================================================")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Listen for OS Interrupt Signals (SIGINT, SIGTERM) for Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down OpsBoard server gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("OpsBoard server stopped cleanly.")
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
