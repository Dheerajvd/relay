# Environment variables

Copy the sample below into a local `.env` file in the repository root. The API loads `.env` from the working directory when the file is present. Process environment variables override values from `.env`.

`.env` is gitignored. Do not commit secrets or machine-specific credentials.

## Sample

```bash
RELAY_ENV=development
RELAY_HTTP_ADDRESS=:8080
RELAY_DATABASE_URL=postgres://relay:relay_local_only@localhost:5433/relay?sslmode=disable
RELAY_HTTP_READ_TIMEOUT=5s
RELAY_HTTP_WRITE_TIMEOUT=10s
RELAY_HTTP_IDLE_TIMEOUT=60s
RELAY_HTTP_SHUTDOWN_TIMEOUT=10s
RELAY_DB_MAX_CONNS=10
RELAY_DB_MIN_CONNS=1
RELAY_DB_MAX_CONN_LIFETIME=30m
RELAY_DB_MAX_CONN_IDLE_TIME=5m
RELAY_DB_HEALTH_CHECK_PERIOD=30s
```

The sample database URL matches local Docker Compose: Postgres is published on host port `5433` because `5432` is commonly already in use.

## Keys

| Key | Required | Default | Purpose |
|---|---|---|---|
| `RELAY_ENV` | No | `development` | Runtime environment. Allowed values: `development`, `test`, `production`. Development enables debug-level JSON logs. |
| `RELAY_HTTP_ADDRESS` | No | `:8080` | Address the API HTTP server listens on. |
| `RELAY_DATABASE_URL` | Yes | none | PostgreSQL connection URL used by the API pool. Startup fails if this is empty. |
| `RELAY_HTTP_READ_TIMEOUT` | No | `5s` | Maximum time to read an HTTP request, including the body. Must be a positive Go duration. |
| `RELAY_HTTP_WRITE_TIMEOUT` | No | `10s` | Maximum time to write an HTTP response. Must be a positive Go duration. |
| `RELAY_HTTP_IDLE_TIMEOUT` | No | `60s` | Maximum idle time for keep-alive connections. Must be a positive Go duration. |
| `RELAY_HTTP_SHUTDOWN_TIMEOUT` | No | `10s` | Time allowed for graceful HTTP shutdown after SIGINT or SIGTERM. Must be a positive Go duration. |
| `RELAY_DB_MAX_CONNS` | No | `10` | Maximum connections in the PostgreSQL pool. Must be greater than `0`. |
| `RELAY_DB_MIN_CONNS` | No | `1` | Minimum connections kept in the PostgreSQL pool. Must be `0` or greater, and cannot exceed `RELAY_DB_MAX_CONNS`. |
| `RELAY_DB_MAX_CONN_LIFETIME` | No | `30m` | Maximum lifetime of a pooled connection before it is closed. Must be a positive Go duration. |
| `RELAY_DB_MAX_CONN_IDLE_TIME` | No | `5m` | Maximum idle time of a pooled connection before it is closed. Must be a positive Go duration. |
| `RELAY_DB_HEALTH_CHECK_PERIOD` | No | `30s` | Interval between pool health checks. Must be a positive Go duration. |

Duration values use Go syntax, for example `5s`, `1m`, or `30m`.
