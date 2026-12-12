# Code Structure & Architecture

The application is a single Go binary with no third-party Go dependencies. All routing, template rendering, metrics formatting, and file persistence use the Go standard library.

## Directory Layout

```text
.
├── cmd/
│   └── server/
│       └── main.go              # Entry point, HTTP router, env config, graceful shutdown
├── internal/
│   ├── db/
│   │   └── db.go                # Thread-safe store (sync.RWMutex), JSON file sync, seed data
│   ├── handlers/
│   │   └── handlers.go          # UI, REST API, /health, /ready, and /metrics handlers
│   └── models/
│       └── incident.go          # Incident, TimelineEvent, request payloads, and MetricsSummary
├── web/
│   ├── static/
│   │   ├── css/style.css        # Dark theme styles, severity/status badges, modal layout
│   │   └── js/app.js            # Filtering, modal interactions, API fetch calls
│   └── templates/
│       └── index.html           # Go html/template dashboard page
├── docs/
│   ├── images/
│   │   ├── dashboard-overview.png
│   │   ├── incident-queue-timeline.png
│   │   ├── endpoints-modal.png
│   │   └── report-incident-modal.png
│   ├── code-structure.md
│   └── ui-guide.md
├── Dockerfile                   # Multi-stage build (golang:1.22-alpine -> alpine:3.20)
├── .dockerignore
├── .gitignore
└── go.mod                       # Go 1.22 module definition
```

## Request & Data Flow

```mermaid
flowchart LR
    Browser[Web Browser] -->|GET / & static assets| Server[cmd/server/main.go]
    Browser -->|GET/POST/PUT /api/*| Server
    K8s[Kubernetes Probes] -->|GET /health, /ready| Server
    Prom[Prometheus] -->|GET /metrics| Server

    Server --> Handlers[internal/handlers/handlers.go]
    Handlers -->|Render HTML| Template[web/templates/index.html]
    Handlers -->|Read / Write| Store[internal/db/db.go]
    Store --> Mem[(In-Memory Map)]
    Store --> Disk[(incidents.json)]
```

## Component Notes

### `cmd/server/main.go`
- Reads `PORT` (defaults to `8080`) and `DATA_FILE` (defaults to `incidents.json`).
- Resolves `web/templates/index.html` and `web/static` relative to the current working directory.
- Registers routes on `http.ServeMux` and handles `SIGINT` / `SIGTERM` with a 10-second graceful shutdown timeout.

### `internal/models/incident.go`
- Defines severity constants (`SEV-1` through `SEV-4`) and status constants (`Open`, `Investigating`, `Mitigated`, `Resolved`).
- Defines `Incident`, `TimelineEvent`, `IncidentCreateRequest`, `IncidentUpdateRequest`, and `MetricsSummary`.

### `internal/db/db.go`
- Wraps an in-memory `map[string]*models.Incident` with `sync.RWMutex`.
- Loads existing records from `DATA_FILE` on startup; if the file is missing or empty, seeds three sample incidents and writes the file.
- Tracks a `healthy` boolean flag exposed via `Ping()` and `SetHealthy(bool)` for `/ready` probe testing.

### `internal/handlers/handlers.go`
- `ServeDashboard`: Fetches incidents and metrics and executes `index.html`.
- `HealthProbe` / `ReadinessProbe`: Return JSON status payloads (`200 OK` or `503 Service Unavailable`).
- `PrometheusMetrics`: Exposes `opsboard_http_requests_total`, `opsboard_incidents_total`, `opsboard_open_incidents`, `opsboard_incidents_by_severity`, and `opsboard_incidents_by_status`.
- `APIGetIncidents`, `APICreateIncident`, `APIUpdateIncident`, `APIMetricsSummary`, `APIToggleReadiness`: JSON endpoints consumed by the frontend and external callers.

### `web/`
- Server-side rendered initial HTML via Go's `html/template`, enhanced on the client by `web/static/js/app.js` for filtering, modal forms, and readiness toggling without any frontend build step.

