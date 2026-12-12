package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"sync/atomic"
	"time"

	"opsboard/internal/db"
	"opsboard/internal/models"
)

type Handler struct {
	store        *db.Store
	templates    *template.Template
	requestCount uint64
	startTime    time.Time
}

func NewHandler(store *db.Store, templatePath string) (*Handler, error) {
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse templates: %w", err)
	}

	return &Handler{
		store:     store,
		templates: tmpl,
		startTime: time.Now(),
	}, nil
}

// ServeDashboard renders the main web UI
func (h *Handler) ServeDashboard(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&h.requestCount, 1)
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	incidents := h.store.GetAll()
	metrics := h.store.GetMetrics()

	data := struct {
		Incidents []*models.Incident
		Metrics   models.MetricsSummary
	}{
		Incidents: incidents,
		Metrics:   metrics,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// HealthProbe implements Kubernetes Liveness Probe (/health)
func (h *Handler) HealthProbe(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&h.requestCount, 1)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "UP",
		"component": "devops-incident-board",
		"uptime_s":  int(time.Since(h.startTime).Seconds()),
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// ReadinessProbe implements Kubernetes Readiness Probe (/ready)
func (h *Handler) ReadinessProbe(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&h.requestCount, 1)
	w.Header().Set("Content-Type", "application/json")

	if !h.store.Ping() {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "DOWN",
			"reason":  "Database connection unready",
			"code":    503,
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "READY",
		"database": "connected",
		"code":     200,
	})
}

// APIToggleReadiness allows simulating database disconnect/reconnect for K8s readiness probe testing
func (h *Handler) APIToggleReadiness(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&h.requestCount, 1)
	w.Header().Set("Content-Type", "application/json")

	current := h.store.Ping()
	newStatus := !current
	h.store.SetHealthy(newStatus)

	statusText := "CONNECTED"
	code := 200
	if !newStatus {
		statusText = "UNREADY (DB DISCONNECTED)"
		code = 503
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ready":    newStatus,
		"status":   statusText,
		"code":     code,
	})
}

// PrometheusMetrics exports metrics in Prometheus Exposition Text Format (/metrics)
func (h *Handler) PrometheusMetrics(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&h.requestCount, 1)
	metrics := h.store.GetMetrics()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP opsboard_http_requests_total Total HTTP requests received\n")
	fmt.Fprintf(w, "# TYPE opsboard_http_requests_total counter\n")
	fmt.Fprintf(w, "opsboard_http_requests_total %d\n\n", atomic.LoadUint64(&h.requestCount))

	fmt.Fprintf(w, "# HELP opsboard_incidents_total Total incident count\n")
	fmt.Fprintf(w, "# TYPE opsboard_incidents_total gauge\n")
	fmt.Fprintf(w, "opsboard_incidents_total %d\n\n", metrics.TotalIncidents)

	fmt.Fprintf(w, "# HELP opsboard_open_incidents Total active non-resolved incidents\n")
	fmt.Fprintf(w, "# TYPE opsboard_open_incidents gauge\n")
	fmt.Fprintf(w, "opsboard_open_incidents %d\n\n", metrics.OpenIncidents)

	fmt.Fprintf(w, "# HELP opsboard_incidents_by_severity Incident count grouped by severity\n")
	fmt.Fprintf(w, "# TYPE opsboard_incidents_by_severity gauge\n")
	for sev, count := range metrics.SeverityCounts {
		fmt.Fprintf(w, "opsboard_incidents_by_severity{severity=\"%s\"} %d\n", sev, count)
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "# HELP opsboard_incidents_by_status Incident count grouped by status\n")
	fmt.Fprintf(w, "# TYPE opsboard_incidents_by_status gauge\n")
	for st, count := range metrics.StatusCounts {
		fmt.Fprintf(w, "opsboard_incidents_by_status{status=\"%s\"} %d\n", st, count)
	}
}

// APIGetIncidents handles GET /api/incidents
func (h *Handler) APIGetIncidents(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&h.requestCount, 1)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.store.GetAll())
}

// APICreateIncident handles POST /api/incidents
func (h *Handler) APICreateIncident(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&h.requestCount, 1)
	w.Header().Set("Content-Type", "application/json")

	var req models.IncidentCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	if req.Title == "" || req.Severity == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Title and Severity are required"})
		return
	}

	inc := h.store.Create(req)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(inc)
}

// APIUpdateIncident handles PUT /api/incidents/{id}
func (h *Handler) APIUpdateIncident(w http.ResponseWriter, r *http.Request, id string) {
	atomic.AddUint64(&h.requestCount, 1)
	w.Header().Set("Content-Type", "application/json")

	var req models.IncidentUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	updated, err := h.store.Update(id, req)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(updated)
}

// APIMetricsSummary handles GET /api/metrics
func (h *Handler) APIMetricsSummary(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&h.requestCount, 1)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.store.GetMetrics())
}
