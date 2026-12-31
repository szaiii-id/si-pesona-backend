ifneq (,$(wildcard ./.env))
    include .env
    export
endif

.PHONY: dev build test test-repo fmt vet migrate-up migrate-down seed-minimal seed-demo seed-admin seed-all docker-up docker-down docker-seed

dev:
	go run ./cmd/api

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/si-pesona ./cmd/api
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/si-pesona-seed ./cmd/seed

test:
	go test ./...

test-repo:
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -v ./internal/repository/...

fmt:
	gofmt -w cmd internal

vet:
	go vet ./...

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

seed-minimal:
	SEED_MODE=minimal go run ./cmd/seed

seed-demo:
	SEED_MODE=demo go run ./cmd/seed

seed-admin:
	SEED_MODE=admin go run ./cmd/seed

seed-all:
	SEED_MODE=all go run ./cmd/seed

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-seed:
	docker compose --profile tools run --rm seed
