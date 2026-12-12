# DevOps Incident Board

A lightweight incident management web app built with Go (`net/http` and `html/template`) and vanilla HTML/CSS/JS. It includes an interactive dashboard, a JSON-backed store, Kubernetes liveness/readiness probes, and a Prometheus `/metrics` endpoint.

## Preview

![Dashboard Overview](docs/images/dashboard-overview.png)

![Incident Queue and Live Timeline](docs/images/incident-queue-timeline.png)

## Documentation

- [Code Structure & Architecture](docs/code-structure.md) — folder layout, Go package responsibilities, and request/data flow.
- [UI Overview](docs/ui-guide.md) — dashboard walkthrough with screenshots of the queue, timeline, and modals.

## Features

- Create, filter, and update incidents (`SEV-1` to `SEV-4`) across statuses (`Open`, `Investigating`, `Mitigated`, `Resolved`).
- Automatic timeline entries whenever an incident is created or its status, severity, or notes are updated.
- Thread-safe in-memory store persisted to a JSON file (`DATA_FILE`), seeded with sample data on first startup.
- Kubernetes `/health` and `/ready` endpoints, plus a readiness toggle in the UI to test `503 Service Unavailable` behavior.
- Prometheus metrics exported in text exposition format at `/metrics`.

## Prerequisites

- Go 1.22+ (for local builds), or
- Docker / OCI container runtime (for Docker, Minikube, AWS EKS, or GCP GKE / Cloud Run)

## Running Locally with Go

```bash
go run ./cmd/server
```

Or compile and run the binary:

```bash
go build -o opsboard ./cmd/server
./opsboard
```

Then open `http://<host>:8080/` in your browser on port `8080`.

## Container Build & Deployment

The [Dockerfile](Dockerfile) builds a multi-stage `alpine:3.20` image running as non-root UID `10001` (`USER 10001:10001`) and listening on `0.0.0.0:${PORT}` (`8080` by default). It can be deployed unchanged on Docker, Minikube, AWS EKS, or GCP.

### Build the image

```bash
docker build -t devops-incident-board:v1.0.0 .
```

For multi-architecture clusters (`amd64` and `arm64` nodes):

```bash
docker buildx build --platform linux/amd64,linux/arm64 -t <registry>/devops-incident-board:v1.0.0 --push .
```

### Run as a container

```bash
docker run -d -p 8080:8080 -v opsboard-data:/app/data --name devops-board devops-incident-board:v1.0.0
```

### Verify endpoints

Replace `<host>` with your container host, Minikube IP, Ingress/LoadBalancer hostname, or Cloud Run URL:

```bash
curl http://<host>:8080/health
curl http://<host>:8080/ready
curl http://<host>:8080/metrics
```

### Kubernetes Probes (Minikube / EKS / GKE)

```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 8080
readinessProbe:
  httpGet:
    path: /ready
    port: 8080
```

## Configuration

| Variable | Default | Description |
| :--- | :--- | :--- |
| `PORT` | `8080` | HTTP server listen port (`0.0.0.0:<PORT>`) |
| `DATA_FILE` | `incidents.json` (binary) / `/app/data/incidents.json` (container) | Path to the JSON persistence file |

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
