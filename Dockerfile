# Build Stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

WORKDIR /app

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binaries
# CGO_ENABLED=0 creates a statically linked binary needed for alpine
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/rest-api cmd/rest-api/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/grpc-gateway cmd/api-gateway/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/migrate cmd/migrate/main.go

# Production Stage
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies (ca-certificates for HTTPS)
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Copy binaries from builder
COPY --from=builder /app/bin/ /app/bin/

# Copy migrations (if needed for the migrate binary)
COPY --from=builder /app/migrations /app/migrations

# Set ownership
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Expose ports (REST and gRPC)
EXPOSE 8080 50051

# Default command (can be overridden in docker-compose)
CMD ["/app/bin/rest-api"]
