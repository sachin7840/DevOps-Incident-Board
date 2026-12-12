# DevOps Incident Board

A lightweight incident management web app built with Go (`net/http` and `html/template`) and vanilla HTML/CSS/JS. It includes an interactive dashboard, a JSON-backed store, Kubernetes liveness/readiness probes, and a Prometheus `/metrics` endpoint.

## Documentation

- [Code Structure & Architecture](docs/code-structure.md) — folder layout, Go package responsibilities, and request/data flow.
- [UI Overview](docs/ui-guide.md) — breakdown of the dashboard layout, filters, probe simulator, and modals.

## Features

- Create, filter, and update incidents (`SEV-1` to `SEV-4`) across statuses (`Open`, `Investigating`, `Mitigated`, `Resolved`).
- Automatic timeline entries whenever an incident is created or its status, severity, or notes are updated.
- Thread-safe in-memory store persisted to a local JSON file (`incidents.json`), seeded with sample data on first startup.
- Kubernetes `/health` and `/ready` endpoints, plus a readiness toggle in the UI to test `503 Service Unavailable` behavior.
- Prometheus metrics exported in text exposition format at `/metrics`.

## Prerequisites

- Go 1.22+ (to run or build locally), or
- Docker (to run in a container)

## Quick Start

### Run locally with Go

```bash
go run ./cmd/server
```

Or compile and run the binary:

```bash
go build -o opsboard ./cmd/server
./opsboard
```

Open `http://localhost:8080/` in your browser.

### Run with Docker

Build the image:

```bash
docker build -t devops-incident-board:v1.0.0 .
```

Start the container with a named volume so incident updates persist across restarts:

```bash
docker run -d -p 8080:8080 -v opsboard-data:/app/data --name devops-board devops-incident-board:v1.0.0
```

Check container status and endpoints:

```bash
docker ps
curl http://localhost:8080/health
curl http://localhost:8080/ready
```

## Configuration

| Variable | Default | Description |
| :--- | :--- | :--- |
| `PORT` | `8080` | HTTP server listen port |
| `DATA_FILE` | `incidents.json` (local) / `/app/data/incidents.json` (Docker) | Path to the JSON persistence file |

## Endpoints

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/` | Web dashboard UI |
| `GET` | `/health` | Liveness probe (`200 OK`) |
| `GET` | `/ready` | Readiness probe (`200 OK` or `503 Service Unavailable`) |
| `GET` | `/metrics` | Prometheus metrics (`text/plain; version=0.0.4`) |
| `GET` | `/api/incidents` | List all incidents as JSON |
| `POST` | `/api/incidents` | Create a new incident (`201 Created`) |
| `PUT` | `/api/incidents/{id}` | Update status, severity, assignee, or add a note |
| `GET` | `/api/metrics` | JSON summary of incident counts |
| `GET` | `/api/toggle-readiness` | Toggle store health state for readiness probe testing |
