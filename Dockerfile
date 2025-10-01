# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o zamski-vibe-guard .

# Final stage with plugins
FROM alpine:latest

# Install base dependencies
RUN apk --no-cache add \
    ca-certificates \
    curl \
    bash \
    jq

# Install k6 (performance testing plugin)
RUN curl -L https://github.com/grafana/k6/releases/download/v1.3.0/k6-v1.3.0-linux-amd64.tar.gz | \
    tar -xz --strip-components=1 -C /usr/local/bin k6-v1.3.0-linux-amd64/k6 && \
    chmod +x /usr/local/bin/k6

# Future plugin installation examples (commented for reference):
# Install gitleaks (security scanning plugin)
# RUN curl -sSfL https://github.com/gitleaks/gitleaks/releases/download/v8.18.0/gitleaks_8.18.0_linux_x64.tar.gz | \
#     tar -xz -C /usr/local/bin gitleaks

# Install additional tools as needed
# RUN apk add --no-cache nodejs npm python3

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /build/zamski-vibe-guard /usr/local/bin/zamski-vibe-guard

# Verify installations
RUN zamski-vibe-guard --version && \
    k6 version

# Set the binary as entrypoint
ENTRYPOINT ["zamski-vibe-guard"]

# Default command is help
CMD ["--help"]
