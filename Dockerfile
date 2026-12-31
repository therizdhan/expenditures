# Stage 1: Build the Go binary
FROM golang:1.23-alpine AS builder

# Set working directory
WORKDIR /app

# Install git and ca-certificates if needed
RUN apk add --no-cache git

# Copy dependency files
COPY go.mod go.sum* ./
RUN go mod download

# Copy source code
COPY . .

# Run tests during build to ensure code integrity
RUN go test -v ./...

# Build static binary with CGO disabled (pure Go sqlite)
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o expenditures ./cmd/server

# Stage 2: Minimal runtime image
FROM alpine:latest

# Set working directory
WORKDIR /app

# Install ca-certificates and tzdata if needed
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/expenditures .

# Expose the port
EXPOSE 8080

# Running the web
CMD ["./expenditures"]
