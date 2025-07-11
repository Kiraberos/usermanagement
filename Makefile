.PHONY: build run test test-coverage lint docker-build docker-run docker-down setup-env clean swagger swagger-serve

# Default config
SERVICE_NAME=user-management-api
BUILD_DIR=./build
MAIN_FILE=./cmd/app/main.go

# Build the application
build:
	@echo "Building $(SERVICE_NAME)..."
	@go build -o $(BUILD_DIR)/$(SERVICE_NAME) $(MAIN_FILE)

# Run the application locally
run:
	@echo "Running $(SERVICE_NAME)..."
	@go run $(MAIN_FILE)

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -cover -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Generate Swagger documentation
swagger:
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/app/main.go --parseDependency --parseInternal
	@echo "Swagger documentation has been generated in ./docs"

# Serve Swagger UI locally (for development)
swagger-serve:
	@echo "Starting a local server to serve Swagger UI at http://localhost:8082/swagger/index.html"
	@SERVER_PORT=8082 go run $(MAIN_FILE)

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

# Build docker image
docker-build:
	@echo "Building Docker image..."
	@docker-compose build

# Run with docker-compose
docker-run:
	@echo "Starting services with Docker Compose..."
	@docker-compose up -d

# Stop and remove containers
docker-down:
	@echo "Stopping services..."
	@docker-compose down

# Setup environment
setup-env:
	@echo "Setting up environment..."
	@cp .env.example .env
	@echo "Done! Please edit .env file with your settings."

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
