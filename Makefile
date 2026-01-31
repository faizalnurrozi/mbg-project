.PHONY: help proto test test-unit test-integration migrate-up migrate-down run build clean docker-up docker-down

# Default target
help:
	@echo "Available targets:"
	@echo "  proto              - Generate gRPC code from proto files"
	@echo "  test               - Run all tests"
	@echo "  test-unit          - Run unit tests"
	@echo "  test-integration   - Run integration tests"
	@echo "  migrate-up         - Run database migrations"
	@echo "  migrate-down       - Rollback last migration"
	@echo "  run                - Run the application"
	@echo "  build              - Build the application"
	@echo "  clean              - Clean build artifacts"
	@echo "  docker-up          - Start Docker containers"
	@echo "  docker-down        - Stop Docker containers"
	@echo "  lint               - Run linter"
	@echo "  coverage           - Generate test coverage report"

# Generate protobuf code
proto:
	@echo "Generating protobuf code..."
	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/**/*.proto

# Run all tests
test:
	@echo "Running all tests..."
	@go test -v -race -cover ./...

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	@go test -v -race -short ./...

# Run integration tests
test-integration:
	@echo "Running integration tests..."
	@go test -v -race -run Integration ./...

# Generate test coverage
coverage:
	@echo "Generating coverage report..."
	@go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run database migrations up
migrate-up: build
	@echo "Running migrations..."
	@./bin/migrate up

# Rollback last migration
migrate-down: build
	@echo "Rolling back migration..."
	@./bin/migrate down

# Run migration status
migrate-status: build
	@echo "Migration status..."
	@./bin/migrate status

# Run the REST API server
run-rest: build
	@echo "Running REST API server..."
	@./bin/rest-api

# Run the gRPC server
run-grpc: build
	@echo "Running gRPC server..."
	@./bin/grpc-gateway

# Run the application (defaults to REST API)
run: run-rest

# Build the application
build:
	@echo "Building application..."
	@mkdir -p bin
	@CGO_ENABLED=0 go build -o bin/rest-api cmd/rest-api/main.go
	@CGO_ENABLED=0 go build -o bin/grpc-gateway cmd/api-gateway/main.go
	@CGO_ENABLED=0 go build -o bin/migrate cmd/migrate/main.go

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html

# Start Docker containers
docker-up:
	@echo "Starting Docker containers..."
	@docker-compose up -d

# Stop Docker containers
docker-down:
	@echo "Stopping Docker containers..."
	@docker-compose down

# Build production Docker image
docker-build:
	@echo "Building production Docker image..."
	@docker build -t mbg-inventory:latest .

# Run production environment
docker-run-prod:
	@echo "Starting production environment..."
	@docker-compose -f docker-compose.prod.yml up -d

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Install development tools
install-tools:
	@echo "Installing development tools..."
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run go mod tidy
tidy:
	@go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Vet code
vet:
	@echo "Vetting code..."
	@go vet ./...

# Run performance benchmarks with k6
benchmark:
	@echo "Running performance benchmarks..."
	@docker run --rm -i \
		-v $(PWD)/tests/performance:/scripts \
		--network mbg-project_default \
		grafana/k6 run /scripts/auth_test.js
	@docker run --rm -i \
		-v $(PWD)/tests/performance:/scripts \
		--network mbg-project_default \
		grafana/k6 run /scripts/inventory_test.js
	@docker run --rm -i \
		-v $(PWD)/tests/performance:/scripts \
		--network mbg-project_default \
		grafana/k6 run /scripts/order_test.js

# Run auth benchmark only
benchmark-auth:
	@docker run --rm -i \
		-v $(PWD)/tests/performance:/scripts \
		--network mbg-project_default \
		grafana/k6 run /scripts/auth_test.js

# Run inventory benchmark only
benchmark-inventory:
	@docker run --rm -i \
		-v $(PWD)/tests/performance:/scripts \
		--network mbg-project_default \
		grafana/k6 run /scripts/inventory_test.js

# Run order benchmark only
benchmark-order:
	@docker run --rm -i \
		-v $(PWD)/tests/performance:/scripts \
		--network mbg-project_default \
		grafana/k6 run /scripts/order_test.js
