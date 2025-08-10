# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the server binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o runtainer cmd/server/main.go

# Build the CLI binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o runtainer-cli cmd/cli/*.go

# Final stage
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies
RUN apk --no-cache add ca-certificates curl docker-cli

# Create non-root user
RUN addgroup -g 1000 runtainer && \
    adduser -D -s /bin/sh -u 1000 -G runtainer runtainer

# Copy binaries from builder
COPY --from=builder /app/runtainer /app/runtainer-cli /usr/local/bin/

# Copy configuration files if any
COPY --from=builder /app/data /app/data

# Change ownership
RUN chown -R runtainer:runtainer /app

# Switch to non-root user
USER runtainer

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/health || exit 1

# Run the server
CMD ["runtainer"]