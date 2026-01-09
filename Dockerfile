# Build Go binary
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy dependency files and download
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
# -o main: name the output file "main"
# cmd/api/main.go: entry point of the application
RUN go build -o main cmd/api/main.go


#####

# Run binary
FROM alpine:3.18

WORKDIR /app

# Copy binary from the builder stage
COPY --from=builder /app/main .
# Copy migrations
COPY --from=builder /app/migrations ./migrations
# Copy .env file
COPY .env .

# Expose port
EXPOSE 8080

# Run app
CMD ["/app/main"]