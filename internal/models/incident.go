package models

import "time"

// Severity level definitions
const (
	Sev1 = "SEV-1" // Critical Outage
	Sev2 = "SEV-2" // Major Degradation
	Sev3 = "SEV-3" // Minor Issue
	Sev4 = "SEV-4" // Low Impact
)

// Status definitions
const (
	StatusOpen          = "Open"
	StatusInvestigating = "Investigating"
	StatusMitigated     = "Mitigated"
	StatusResolved      = "Resolved"
)

// TimelineEvent represents a timeline entry for an incident
type TimelineEvent struct {
	ID         string    `json:"id"`
	IncidentID string    `json:"incident_id"`
	Timestamp  time.Time `json:"timestamp"`
	Author     string    `json:"author"`
	Message    string    `json:"message"`
	EventType  string    `json:"event_type"` // e.g., "created", "status_change", "note"
}

// Incident represents an SRE incident record
type Incident struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Severity    string          `json:"severity"`
	Status      string          `json:"status"`
	Assignee    string          `json:"assignee"`
	Service     string          `json:"service"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	Timeline    []TimelineEvent `json:"timeline"`
}

// IncidentCreateRequest defines payload for creating a new incident
type IncidentCreateRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Assignee    string `json:"assignee"`
	Service     string `json:"service"`
}

// IncidentUpdateRequest defines payload for updating an incident
type IncidentUpdateRequest struct {
	Status   string `json:"status"`
	Severity string `json:"severity"`
	Assignee string `json:"assignee"`
	Note     string `json:"note"`
}

// MetricsSummary contains aggregated platform metrics
type MetricsSummary struct {
	TotalIncidents   int            `json:"total_incidents"`
	OpenIncidents    int            `json:"open_incidents"`
	CriticalSev1     int            `json:"critical_sev1"`
	ResolvedToday    int            `json:"resolved_today"`
	SeverityCounts   map[string]int `json:"severity_counts"`
	StatusCounts     map[string]int `json:"status_counts"`
}
