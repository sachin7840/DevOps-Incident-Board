package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"opsboard/internal/db"
	"opsboard/internal/models"
)

func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	dataFile := filepath.Join(t.TempDir(), "incidents.json")
	store, err := db.NewStore(dataFile)
	if err != nil {
		t.Fatalf("failed to initialize test store: %v", err)
	}
	return &Handler{
		store:     store,
		startTime: time.Now(),
	}
}

func TestHealthProbe(t *testing.T) {
	h := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	h.HealthProbe(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	if body["status"] != "UP" {
		t.Fatalf("expected status UP, got %v", body["status"])
	}
}

func TestReadinessProbeAndToggle(t *testing.T) {
	h := newTestHandler(t)

	// Initially ready (200)
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	h.ReadinessProbe(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected initial readiness 200, got %d", rec.Code)
	}

	// Toggle to unready
	toggleReq := httptest.NewRequest(http.MethodGet, "/api/toggle-readiness", nil)
	toggleRec := httptest.NewRecorder()
	h.APIToggleReadiness(toggleRec, toggleReq)
	if toggleRec.Code != http.StatusOK {
		t.Fatalf("expected toggle endpoint 200, got %d", toggleRec.Code)
	}

	// Now readiness probe must fail with 503
	rec2 := httptest.NewRecorder()
	h.ReadinessProbe(rec2, req)
	if rec2.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected unready status 503, got %d", rec2.Code)
	}
}

func TestAPICreateAndGetIncidents(t *testing.T) {
	h := newTestHandler(t)

	payload := models.IncidentCreateRequest{
		Title:    "CI smoke test incident",
		Severity: "SEV-2",
		Service:  "opsboard",
		Assignee: "sre-oncall",
	}
	raw, _ := json.Marshal(payload)

	createReq := httptest.NewRequest(http.MethodPost, "/api/incidents", bytes.NewReader(raw))
	createRec := httptest.NewRecorder()
	h.APICreateIncident(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d (%s)", createRec.Code, createRec.Body.String())
	}

	// Invalid request missing required fields
	badReq := httptest.NewRequest(http.MethodPost, "/api/incidents", strings.NewReader(`{"title":""}`))
	badRec := httptest.NewRecorder()
	h.APICreateIncident(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d", badRec.Code)
	}

	// GET returns list containing created incident
	getReq := httptest.NewRequest(http.MethodGet, "/api/incidents", nil)
	getRec := httptest.NewRecorder()
	h.APIGetIncidents(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", getRec.Code)
	}
	if !strings.Contains(getRec.Body.String(), "CI smoke test incident") {
		t.Fatalf("created incident not found in GET response")
	}
}

func TestPrometheusMetrics(t *testing.T) {
	h := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	h.PrometheusMetrics(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}
	body := rec.Body.String()
	for _, metric := range []string{
		"opsboard_http_requests_total",
		"opsboard_incidents_total",
		"opsboard_open_incidents",
	} {
		if !strings.Contains(body, metric) {
			t.Fatalf("expected metric %q in /metrics output", metric)
		}
	}
}

