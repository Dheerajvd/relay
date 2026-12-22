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

Create `.env` from the sample in [docs/environment.md](docs/environment.md).

```bash
docker compose -f deployments/docker-compose.yml up -d
go mod tidy
set -a && source .env && set +a
migrate -path migrations -database "$RELAY_DATABASE_URL" up
go run ./cmd/api
```

The API loads `.env` from the working directory when the file is present.
Process environment variables override values from `.env`.

Check the service with `curl -i http://localhost:8080/health/live` and
`curl -i http://localhost:8080/health/ready`.

## Configuration

Environment keys, defaults, and the local sample are documented in
[docs/environment.md](docs/environment.md).
