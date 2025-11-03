# Stage 1: Build the Go app
FROM golang:1.25 AS builder

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum first (for dependency caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source
COPY . .

# Build the Go binary
RUN go build -o main .

# Stage 2: Run the app in a lightweight container
FROM debian:bookworm-slim

WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Expose port 8080 (same as in your code)
EXPOSE 8080

# Command to run the app
CMD ["./main"]
