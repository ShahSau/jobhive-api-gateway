FROM golang:1.25.1-alpine3.22 AS builder

WORKDIR /app

# Download dependencies first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o jobhive-service ./cmd/gateway

# Stage 2: Create a minimal runtime image
FROM alpine:latest

WORKDIR /app

# Copy only the built binary from builder stage
COPY --from=builder /app/jobhive-service .
COPY config ./config 

# Run the service
CMD ["/app/jobhive-service"]

