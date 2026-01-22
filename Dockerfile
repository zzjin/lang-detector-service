# Build stage
FROM golang:1.25 AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -buildvcs=false -ldflags "-s -w -buildid=" -o lang-detector-service ./cmd

# Final stage
FROM alpine:latest

# Install required tools
RUN apk add --no-cache git ca-certificates

WORKDIR /

# Copy binary from builder
COPY --from=builder /app/lang-detector-service /

# Expose port
EXPOSE 8080

# Run the service
CMD ["/lang-detector-service"]
