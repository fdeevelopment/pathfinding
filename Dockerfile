# ==============================================================================
# Multi-stage Dockerfile for Pathfinding Go Backend (Root Context)
# ==============================================================================

# ------------------------------------------------------------------------------
# Stage 1: Build the static Go binary
# ------------------------------------------------------------------------------
FROM golang:1.23-alpine AS builder

WORKDIR /build

# Copy go module dependencies
COPY backend/go.mod ./
RUN go mod download 2>/dev/null || true

# Copy backend source code
COPY backend/ .

# Compile a statically linked, stripped Linux binary
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /build/pathfinding-server main.go

# ------------------------------------------------------------------------------
# Stage 2: Minimal, secure production runtime
# ------------------------------------------------------------------------------
FROM alpine:3.20

# Add ca-certificates and curl for container health check
RUN apk --no-cache add ca-certificates curl tzdata

# Create dedicated non-root application user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

# Copy binary and OSM dataset
COPY --from=builder /build/pathfinding-server ./pathfinding-server
COPY backend/data/ ./data/
COPY web/ ./web/

# Secure permissions
RUN chown -R appuser:appgroup /app && chmod +x /app/pathfinding-server

USER appuser

# Expose API port
EXPOSE 8088

# Default environment configuration
ENV PORT=8088 \
    OSM_PATH=data/leer_real_osm.json

# Integrated Healthcheck
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:${PORT}/api/status || exit 1

ENTRYPOINT ["./pathfinding-server"]
