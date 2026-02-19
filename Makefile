.PHONY: build test lint run clean generate help docker-build docker-run

# Default target
help:
	@echo "Available targets:"
	@echo "  build      - Build the server binary"
	@echo "  test       - Run tests"
	@echo "  lint       - Run golangci-lint"
	@echo "  run        - Run the gateway locally"
	@echo "  clean      - Clean build artifacts"
	@echo "  generate   - Generate GraphQL code"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-compose-up - Run both services with docker-compose"
	@echo "  docker-compose-down - Stop docker-compose services"

# Build the application
build:
	go build -o bin/server ./cmd/server

# Run tests
test:
	go test -v -race -coverprofile=coverage.out ./...

# Run tests with coverage report
test-coverage: test
	go tool cover -html=coverage.out

# Run the gateway
run:
	go run ./cmd/server

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out

# Generate GraphQL code
generate:
	go run github.com/99designs/gqlgen generate

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Format code
fmt:
	go fmt ./...

# Build Docker image
docker-build:
	docker build -t hello-gqlgen-gateway:latest .

# Run with Docker Compose (both services)
docker-compose-up:
	docker-compose up --build

# Stop Docker Compose
docker-compose-down:
	docker-compose down
