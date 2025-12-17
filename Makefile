.PHONY: help build run clean

# Default target
help:
	@echo "Available commands:"
	@echo "  make install    - Install dependencies"
	@echo "  make build      - Build the server binary"
	@echo "  make run        - Run the server"
	@echo "  make clean      - Clean build artifacts"

# Install dependencies
install:
	@echo "📦 Installing dependencies..."
	go mod download
	go mod tidy

# Build the server
build:
	@echo "🔨 Building server..."
	go build -o bin/server ./cmd/server

# Run the server
run: build
	@echo "🚀 Starting server..."
	./bin/server

# Run server directly (development)
dev:
	@echo "🚀 Starting server in development mode..."
	go run ./cmd/server

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	rm -rf bin/
	go clean
