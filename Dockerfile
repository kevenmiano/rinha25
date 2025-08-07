# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies (removed upx to avoid I/O issues)
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o rinha2025 \
    ./main.go

# Final stage
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy the binary
COPY --from=builder /app/rinha2025 /app/rinha2025

# Set timezone
ENV TZ=UTC

# Expose ports
EXPOSE 50051 9092 3322 3320

# Run the application
ENTRYPOINT ["/app/rinha2025"]
CMD ["run"]
