# Multi-stage build for optimized image size

# Build stage
FROM golang:1.25-alpine AS builder

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates git

# Set working directory
WORKDIR /build

# Copy go mod files first for better caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -a -installsuffix cgo \
    -ldflags="-w -s -X main.version=$(git describe --tags --always || echo 'dev')" \
    -o fusion-probe .

# Final stage - minimal image
FROM alpine:3.23

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata \
    && rm -rf /var/cache/apk/*

# Create non-root user
RUN addgroup -g 1000 -S fusion && \
    adduser -u 1000 -S fusion -G fusion

WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder /build/fusion-probe .

# Copy config file with proper permissions
COPY --from=builder --chown=fusion:fusion /build/config.yaml .

# Switch to non-root user
USER fusion

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q --spider http://localhost:8080/health || exit 1

# Command to run the binary
ENTRYPOINT ["/app/fusion-probe"]
CMD ["--config", "/app/config.yaml"]