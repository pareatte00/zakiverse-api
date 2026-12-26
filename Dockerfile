# syntax=docker/dockerfile:1

# Keep the standard Atlas distribution pinned for both amd64 and arm64.
FROM arigaio/atlas:0.38.0@sha256:9883fdf5290020022ad0ac91fe20b846d32f93c19f68dfd3cf3b327c3e1b7e1a AS atlas

# ──────────────────────────────────────────────
# Stage 1: Build
# ──────────────────────────────────────────────
FROM golang:1.26-alpine AS builder

WORKDIR /build

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Build binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /build/zakiverse-api ./cmd/main.go

# ──────────────────────────────────────────────
# Stage 2: Runtime
# ──────────────────────────────────────────────
FROM alpine:3.21 AS runtime

# Install runtime dependencies and the pinned migration CLI.
RUN apk --no-cache add ca-certificates tzdata
COPY --from=atlas --chmod=0755 /atlas /usr/local/bin/atlas
RUN atlas version

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/zakiverse-api /app/zakiverse-api

# Copy docs (openapi.json)
COPY docs/ /app/docs/

# Copy database schema and migrations
COPY database/schema/ /app/database/schema/
COPY database/migrations/ /app/database/migrations/

# Copy entrypoint script
COPY entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["/app/entrypoint.sh"]
CMD ["/app/zakiverse-api"]
