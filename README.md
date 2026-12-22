# Relay

Reliable asynchronous execution for systems that cannot afford to lose work.

## Phase 2 foundation

Includes the API bootstrap, environment configuration, structured JSON logging,
PostgreSQL connectivity, liveness/readiness endpoints, initial schema migrations,
and local PostgreSQL infrastructure.

## Requirements

- Go 1.23+
- Docker with Compose
- golang-migrate CLI

## Local setup

```bash
cp .env.example .env
docker compose -f deployments/docker-compose.yml up -d
export RELAY_ENV=development
export RELAY_HTTP_ADDRESS=:8080
export RELAY_DATABASE_URL='postgres://relay:relay_local_only@localhost:5432/relay?sslmode=disable'
go mod tidy
migrate -path migrations -database "$RELAY_DATABASE_URL" up
go run ./cmd/api
```

Check the service with `curl -i http://localhost:8080/health/live` and
`curl -i http://localhost:8080/health/ready`.

## Before publishing

Replace `github.com/your-org/relay` in `go.mod` and imports with the actual module path.
The outbox, job submission API, dispatcher, RabbitMQ topology and worker runtime are
intentionally deferred to later milestones.
