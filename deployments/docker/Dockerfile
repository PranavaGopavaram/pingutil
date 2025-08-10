# Multi-stage build for minimal, secure container
FROM golang:1.21-alpine AS builder

# Install security updates and build tools
RUN apk update && apk add --no-cache \
    git \
    ca-certificates \
    tzdata \
    && update-ca-certificates

# Create non-root user for security
RUN adduser -D -s /bin/sh appuser

# Set working directory
WORKDIR /build

# Copy go modules files first for better caching
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build the application with security flags
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o pingutil ./cmd/pingutil

# Final minimal image
FROM scratch

# Import from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/passwd /etc/passwd

# Copy our static executable
COPY --from=builder /build/pingutil /pingutil

# Use non-root user
USER appuser

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/pingutil", "--target", "8.8.8.8", "--count", "1"]

# Default command
ENTRYPOINT ["/pingutil"]

# Metadata
LABEL maintainer="PingUtil Team <team@pingutil.dev>" \
      description="Enterprise-grade ping utility with high-precision timing" \
      version="1.0.0" \
      org.opencontainers.image.source="https://github.com/pingutil/pingutil"