package db

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"opsboard/internal/models"
)

// Store represents thread-safe database storage for OpsBoard
type Store struct {
	mu        sync.RWMutex
	incidents map[string]*models.Incident
	filePath  string
	healthy   bool
}

// NewStore initializes a new Store with production seed data
func NewStore(filePath string) (*Store, error) {
	s := &Store{
		incidents: make(map[string]*models.Incident),
		filePath:  filePath,
		healthy:   true,
	}

	// Try loading from file, otherwise seed initial data
	if err := s.loadFromFile(); err != nil || len(s.incidents) == 0 {
		s.seedInitialData()
		s.saveToFileLocked()
	}

	return s, nil
}

// Ping checks database health (used by /ready probe)
func (s *Store) Ping() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.healthy
}

// SetHealthy updates the database health state (used for testing readiness probe failures)
func (s *Store) SetHealthy(healthy bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.healthy = healthy
}

// GetAll returns all incidents sorted by creation time (newest first)
func (s *Store) GetAll() []*models.Incident {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.Incident, 0, len(s.incidents))
	for _, inc := range s.incidents {
		result = append(result, inc)
	}

	// Sort newest first
	for i := 0; i < len(result)-1; i++ {
		for j := i + 1; j < len(result); j++ {
			if result[i].CreatedAt.Before(result[j].CreatedAt) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	return result
}

// GetByID fetches a specific incident by ID
func (s *Store) GetByID(id string) (*models.Incident, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	inc, exists := s.incidents[id]
	return inc, exists
}

// Create adds a new incident to the store
func (s *Store) Create(req models.IncidentCreateRequest) *models.Incident {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := fmt.Sprintf("INC-%d", time.Now().UnixNano()%1000000)
	now := time.Now()

	inc := &models.Incident{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		Severity:    req.Severity,
		Status:      models.StatusOpen,
		Assignee:    req.Assignee,
		Service:     req.Service,
		CreatedAt:   now,
		UpdatedAt:   now,
		Timeline: []models.TimelineEvent{
			{
				ID:         fmt.Sprintf("EVT-%d", time.Now().UnixNano()%100000),
				IncidentID: id,
				Timestamp:  now,
				Author:     req.Assignee,
				Message:    fmt.Sprintf("Incident created with severity %s", req.Severity),
				EventType:  "created",
			},
		},
	}

	s.incidents[id] = inc
	s.saveToFileLocked()
	return inc
}

// Update modifies an existing incident's status/severity/assignee
func (s *Store) Update(id string, req models.IncidentUpdateRequest) (*models.Incident, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	inc, exists := s.incidents[id]
	if !exists {
		return nil, fmt.Errorf("incident %s not found", id)
	}

	now := time.Now()
	if req.Status != "" && req.Status != inc.Status {
		inc.Timeline = append(inc.Timeline, models.TimelineEvent{
			ID:         fmt.Sprintf("EVT-%d", now.UnixNano()%100000),
			IncidentID: id,
			Timestamp:  now,
			Author:     req.Assignee,
			Message:    fmt.Sprintf("Status updated from %s to %s", inc.Status, req.Status),
			EventType:  "status_change",
		})
		inc.Status = req.Status
	}

	if req.Severity != "" && req.Severity != inc.Severity {
		inc.Timeline = append(inc.Timeline, models.TimelineEvent{
			ID:         fmt.Sprintf("EVT-%d", now.UnixNano()%100000),
			IncidentID: id,
			Timestamp:  now,
			Author:     req.Assignee,
			Message:    fmt.Sprintf("Severity changed from %s to %s", inc.Severity, req.Severity),
			EventType:  "severity_change",
		})
		inc.Severity = req.Severity
	}

	if req.Assignee != "" {
		inc.Assignee = req.Assignee
	}

	if req.Note != "" {
		inc.Timeline = append(inc.Timeline, models.TimelineEvent{
			ID:         fmt.Sprintf("EVT-%d", now.UnixNano()%100000),
			IncidentID: id,
			Timestamp:  now,
			Author:     req.Assignee,
			Message:    req.Note,
			EventType:  "note",
		})
	}

	inc.UpdatedAt = now
	s.saveToFileLocked()
	return inc, nil
}

// GetMetrics aggregates incident statistics
func (s *Store) GetMetrics() models.MetricsSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summary := models.MetricsSummary{
		SeverityCounts: map[string]int{
			models.Sev1: 0, models.Sev2: 0, models.Sev3: 0, models.Sev4: 0,
		},
		StatusCounts: map[string]int{
			models.StatusOpen: 0, models.StatusInvestigating: 0, models.StatusMitigated: 0, models.StatusResolved: 0,
		},
	}

	summary.TotalIncidents = len(s.incidents)
	for _, inc := range s.incidents {
		summary.SeverityCounts[inc.Severity]++
		summary.StatusCounts[inc.Status]++

		if inc.Status != models.StatusResolved {
			summary.OpenIncidents++
		}
		if inc.Severity == models.Sev1 && inc.Status != models.StatusResolved {
			summary.CriticalSev1++
		}
		if inc.Status == models.StatusResolved && inc.UpdatedAt.After(time.Now().Add(-24*time.Hour)) {
			summary.ResolvedToday++
		}
	}

	return summary
}

func (s *Store) seedInitialData() {
	now := time.Now()
	seeds := []*models.Incident{
		{
			ID:          "INC-809123",
			Title:       "High API Latency on Payments Endpoint",
			Description: "P99 latency elevated to 4.2s across payment gateway microservices. Error rate at 6.8%.",
			Severity:    models.Sev1,
			Status:      models.StatusInvestigating,
			Assignee:    "Alex SRE (On-Call)",
			Service:     "payment-gateway",
			CreatedAt:   now.Add(-45 * time.Minute),
			UpdatedAt:   now.Add(-10 * time.Minute),
			Timeline: []models.TimelineEvent{
				{
					ID:         "EVT-1001",
					IncidentID: "INC-809123",
					Timestamp:  now.Add(-45 * time.Minute),
					Author:     "Alertmanager",
					Message:    "HighLatencyAlert triggered: P99 > 2.0s for 5m",
					EventType:  "created",
				},
				{
					ID:         "EVT-1002",
					IncidentID: "INC-809123",
					Timestamp:  now.Add(-30 * time.Minute),
					Author:     "Alex SRE",
					Message:    "Investigating database pool exhaustion in Redis cache layer",
					EventType:  "note",
				},
			},
		},
		{
			ID:          "INC-704112",
			Title:       "PostgreSQL Persistent Volume Capacity Warning",
			Description: "Disk usage on primary DB volume exceeded 85% threshold.",
			Severity:    models.Sev2,
			Status:      models.StatusMitigated,
			Assignee:    "Sarah DevOps",
			Service:     "postgres-db",
			CreatedAt:   now.Add(-3 * time.Hour),
			UpdatedAt:   now.Add(-1 * time.Hour),
			Timeline: []models.TimelineEvent{
				{
					ID:         "EVT-2001",
					IncidentID: "INC-704112",
					Timestamp:  now.Add(-3 * time.Hour),
					Author:     "Prometheus",
					Message:    "PersistentVolumeUsageHigh alert triggered (86%)",
					EventType:  "created",
				},
				{
					ID:         "EVT-2002",
					IncidentID: "INC-704112",
					Timestamp:  now.Add(-1 * time.Hour),
					Author:     "Sarah DevOps",
					Message:    "Purged audit WAL logs and increased PVC storage allocation",
					EventType:  "status_change",
				},
			},
		},
		{
			ID:          "INC-502901",
			Title:       "Ingress Controller SSL Certificate Renewal",
			Description: "ACM wildcard SSL certificate successfully auto-renewed.",
			Severity:    models.Sev4,
			Status:      models.StatusResolved,
			Assignee:    "System Automations",
			Service:     "ingress-alb",
			CreatedAt:   now.Add(-12 * time.Hour),
			UpdatedAt:   now.Add(-11 * time.Hour),
			Timeline: []models.TimelineEvent{
				{
					ID:         "EVT-3001",
					IncidentID: "INC-502901",
					Timestamp:  now.Add(-12 * time.Hour),
					Author:     "AWS ACM",
					Message:    "Certificate renewed for *.opsboard.internal",
					EventType:  "created",
				},
			},
		},
	}

	for _, inc := range seeds {
		s.incidents[inc.ID] = inc
	}
}

func (s *Store) loadFromFile() error {
	if s.filePath == "" {
		return nil
	}
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return err
	}
	var incs []*models.Incident
	if err := json.Unmarshal(data, &incs); err != nil {
		return err
	}
	for _, inc := range incs {
		s.incidents[inc.ID] = inc
	}
	return nil
}

func (s *Store) saveToFileLocked() error {
	if s.filePath == "" {
		return nil
	}
	result := make([]*models.Incident, 0, len(s.incidents))
	for _, inc := range s.incidents {
		result = append(result, inc)
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.filePath, data, 0644)
}
