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

# Build a static Linux binary with debug symbols stripped
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/opsboard ./cmd/server

# --- Stage 2: Minimal production runtime image ---
FROM alpine:3.20

# Create a non-root user and group
RUN addgroup -S appgroup && adduser -S -G appgroup appuser

WORKDIR /app

# Copy compiled binary and web assets (templates + static CSS/JS)
COPY --from=builder --chown=appuser:appgroup /out/opsboard /app/opsboard
COPY --chown=appuser:appgroup web /app/web

# Prepare writable data directory for incidents.json persistence
RUN mkdir -p /app/data && chown -R appuser:appgroup /app/data

# Runtime configuration (matches cmd/server/main.go environment variables)
ENV PORT=8080 \
    DATA_FILE=/app/data/incidents.json

EXPOSE 8080

# Run as non-root user
USER appuser

# Verify application health using the built-in /health endpoint
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- "http://127.0.0.1:${PORT}/health" >/dev/null || exit 1

ENTRYPOINT ["/app/opsboard"]

