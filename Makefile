# Makefile for User API

# Variables
BINARY=user-api
SOURCE_CMD=cmd/server/main.go

# Build the application
build:
	go build -o ${BINARY} ${SOURCE_CMD}

# Run the application
run:
	go run ${SOURCE_CMD}

# Install dependencies
deps:
	go mod tidy

# Run tests
test:
	go test ./...

# Run tests with coverage
test-cover:
	go test -cover ./...

# Generate SQLC code
sqlc:
	sqlc generate

# Run database migrations
migrate-up:
	migrate -database "${DB_URL}" -path db/migrations up

# Downgrade database migrations
migrate-down:
	migrate -database "${DB_URL}" -path db/migrations down

# Build Docker image
docker-build:
	docker build -t ${BINARY} .

# Run Docker container
docker-run:
	docker run -p 8080:8080 ${BINARY}

# Clean build artifacts
clean:
	rm -f ${BINARY}

# Help
help:
	@echo "Available commands:"
	@echo "  build       - Build the application"
	@echo "  run         - Run the application"
	@echo "  deps        - Install dependencies"
	@echo "  test        - Run tests"
	@echo "  test-cover  - Run tests with coverage"
	@echo "  sqlc        - Generate SQLC code"
	@echo "  migrate-up  - Run database migrations"
	@echo "  migrate-down - Downgrade database migrations"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run  - Run Docker container"
	@echo "  clean       - Clean build artifacts"
	@echo "  help        - Show this help message"

.PHONY: build run deps test test-cover sqlc migrate-up migrate-down docker-build docker-run clean help