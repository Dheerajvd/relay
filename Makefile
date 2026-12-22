SHELL := /bin/sh

ifneq ($(wildcard .env),)
include .env
export
endif

.PHONY: infra-up infra-down run migrate-up migrate-down test fmt

infra-up:
	docker compose -f deployments/docker-compose.yml up -d

infra-down:
	docker compose -f deployments/docker-compose.yml down

run:
	go run ./cmd/api

migrate-up:
	migrate -path migrations -database "$$RELAY_DATABASE_URL" up

migrate-down:
	migrate -path migrations -database "$$RELAY_DATABASE_URL" down 1

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal
