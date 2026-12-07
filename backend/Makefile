.PHONY: up down api worker test lint build

up:
	docker compose up -d

down:
	docker compose down

api:
	go run ./cmd/api

worker:
	go run ./cmd/worker

test:
	go test ./...

lint:
	go vet ./...

build:
	go build -o bin/ ./cmd/...
