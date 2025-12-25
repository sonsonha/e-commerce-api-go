.PHONY: help run migrate test clean docker-up docker-down

help: ## Hiển thị help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

run: ## Chạy server
	@go run cmd/server/main.go

migrate: ## Chạy database migrations
	@go run cmd/migrate/main.go

test: ## Chạy tests
	@go test ./... -v

test-coverage: ## Chạy tests với coverage
	@go test ./... -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Xóa các file build
	@rm -rf bin/
	@rm -f coverage.out coverage.html

docker-up: ## Khởi động Docker containers (PostgreSQL, Redis)
	@docker-compose up -d
	@echo "Waiting for services to be ready..."
	@sleep 5

docker-down: ## Dừng Docker containers
	@docker-compose down

docker-logs: ## Xem logs của Docker containers
	@docker-compose logs -f

setup: docker-up migrate ## Setup project (start Docker + run migrations)
	@echo "Setup completed!"

