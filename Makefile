.PHONY: build test dev migrate-up migrate-down lint kafka-up debezium-setup indexer-run docker-up docker-down tidy

BINARY_API=bin/api
BINARY_WORKER=bin/worker
BINARY_INDEXER=bin/indexer
MIGRATIONS_DIR=migrations
DB_URL?=postgres://postgres:root@localhost:5432/postgres?sslmode=disable

build:
	go build -o $(BINARY_API) ./cmd/api
	go build -o $(BINARY_WORKER) ./cmd/worker
	go build -o $(BINARY_INDEXER) ./cmd/indexer

test:
	go test -v -race ./...

lint:
	golangci-lint run ./...

migrate-up:
	@echo "Running migrations up..."
	@powershell -Command "Get-ChildItem $(MIGRATIONS_DIR)\*.up.sql | ForEach-Object { \
		Write-Host \"Applying $$_\"; \
		psql \"$(DB_URL)\" -f $$_.FullName; \
	}"

migrate-down:
	@echo "Running migrations down..."
	@powershell -Command "Get-ChildItem $(MIGRATIONS_DIR)\*.down.sql | Sort-Object Name -Descending | ForEach-Object { \
		Write-Host \"Reverting $$_\"; \
		psql \"$(DB_URL)\" -f $$_.FullName; \
	}"

dev:
	docker compose -f deployments/docker-compose.dev.yml up -d postgres redis rabbitmq elasticsearch
	@echo "Waiting for services to be ready..."
	@sleep 5
	$(MAKE) migrate-up
	go run ./cmd/api

kafka-up:
	docker compose -f deployments/docker-compose.dev.yml up -d zookeeper kafka kafka-connect
	@echo "Kafka services started"

debezium-setup:
	@echo "Setting up Debezium connector..."
	bash deployments/setup-debezium.sh

indexer-run:
	go run ./cmd/indexer

docker-up:
	docker compose -f deployments/docker-compose.dev.yml up -d

docker-down:
	docker compose -f deployments/docker-compose.dev.yml down

tidy:
	go mod tidy
