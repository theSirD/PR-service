SHELL := /bin/sh

.PHONY: build run test lint docker-up docker-down migrate-up migrate-down integration e2e-up e2e-test e2e-down e2e k6-load k6-bulk

build:
	go build -o bin/api cmd/api/main.go

run:
	go run cmd/api/main.go

test:
	go test ./... -v -cover

lint:
	golangci-lint run

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down -v

migrate-up:
	migrate -path migrations -database "postgres://user:password@localhost:5432/pr_service?sslmode=disable" up

migrate-down:
	migrate -path migrations -database "postgres://user:password@localhost:5432/pr_service?sslmode=disable" down

integration:
	go test ./tests/integration -v

e2e-up:
	docker compose up -d --build

e2e-test:
	go test ./tests/e2e -v

e2e-down:
	docker compose down -v

e2e: e2e-up e2e-test e2e-down

k6-load:
	docker run --rm -e BASE_URL=http://host.docker.internal:8080 -v $(PWD)/scripts:/scripts grafana/k6 run /scripts/load_test.js

k6-bulk:
	docker run --rm -e BASE_URL=http://host.docker.internal:8080 -v $(PWD)/scripts:/scripts grafana/k6 run /scripts/bulk_deactivate_perf.js

