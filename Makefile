SHELL := /bin/sh

.PHONY: build run test lint docker-up docker-down migrate-up migrate-down

build:
	go build -o bin/api cmd/api/main.go

run:
	go run cmd/api/main.go

test:
	go test ./... -v -cover

lint:
	golangci-lint run

docker-up:
	docker-compose up --build

docker-down:
	docker-compose down -v

migrate-up:
	migrate -path migrations -database "postgres://user:password@localhost:5432/pr_service?sslmode=disable" up

migrate-down:
	migrate -path migrations -database "postgres://user:password@localhost:5432/pr_service?sslmode=disable" down


