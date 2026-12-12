# syntax=docker/dockerfile:1

# --- Stage 1: Build the Go binary ---
FROM golang:1.22-alpine AS builder

WORKDIR /src

# Copy module manifest first to leverage Docker layer caching
COPY go.mod ./
RUN go mod download

# Copy Go source code
COPY cmd ./cmd
COPY internal ./internal

# Build a static, stripped binary (inherits target OS/arch for amd64 or arm64 builds)
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/opsboard ./cmd/server

# --- Stage 2: Minimal runtime image ---
FROM alpine:3.20

# Use a fixed numeric non-root UID/GID so Kubernetes runAsNonRoot works across Minikube, EKS, and GKE
RUN addgroup -g 10001 -S appgroup && adduser -u 10001 -S -G appgroup appuser

WORKDIR /app

# Copy compiled binary and web assets
COPY --from=builder --chown=10001:10001 /out/opsboard /app/opsboard
COPY --chown=10001:10001 web /app/web

# Writable data directory for JSON persistence (or volume/PVC mount)
RUN mkdir -p /app/data && chown -R 10001:10001 /app/data

ENV PORT=8080 \
    DATA_FILE=/app/data/incidents.json

EXPOSE 8080

USER 10001:10001

ENTRYPOINT ["/app/opsboard"]
