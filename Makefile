SHELL := /bin/sh

.PHONY: build run test lint docker-up docker-down migrate-up migrate-down

build:
\tgo build -o bin/api cmd/api/main.go

run:
\tgo run cmd/api/main.go

test:
\tgo test ./... -v -cover

lint:
\tgolangci-lint run

docker-up:
\tdocker-compose up --build

docker-down:
\tdocker-compose down -v

migrate-up:
\tmigrate -path migrations -database "postgres://user:password@localhost:5432/pr_service?sslmode=disable" up

migrate-down:
\tmigrate -path migrations -database "postgres://user:password@localhost:5432/pr_service?sslmode=disable" down


