# syntax=docker/dockerfile:1
FROM golang:1.23-alpine

# Install sqlite dependencies
RUN apk add --no-cache gcc musl-dev sqlite

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum files first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the app
COPY . .

# Build the Go app
RUN go build -o forum

# Expose the app on port 8080
EXPOSE 8080

# Run the binary
CMD ["./forum"]
