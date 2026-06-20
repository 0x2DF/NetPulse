# NetPulse

NetPulse is a lightweight infrastructure monitoring platform built as a Go learning project. It will register endpoints, run scheduled HTTP health checks, persist historical results, and generate alerts.

## Requirements

- Go 1.25.11+
- Docker and Docker Compose
- Optional: `golangci-lint` for local linting

## Project Structure

```text
cmd/netpulse        application entrypoint
internal/api        REST API layer
internal/config     environment-based configuration
internal/domain     core domain types
internal/monitoring HTTP health check execution
internal/storage    persistence layer
internal/scheduler  check scheduling
internal/worker     concurrent check execution
internal/alerting   alert evaluation
pkg                 future public packages
```

## Configuration

Configuration is loaded from environment variables. Copy `.env.example` to `.env` for local development, or export values directly in your shell.

| Variable | Default | Description |
| --- | --- | --- |
| `NETPULSE_ENV` | `development` | Runtime environment name |
| `NETPULSE_HTTP_ADDR` | `:8080` | HTTP listen address |
| `NETPULSE_DATABASE_URL` | `postgres://netpulse:netpulse@localhost:5432/netpulse?sslmode=disable` | PostgreSQL connection URL |
| `NETPULSE_SHUTDOWN_TIMEOUT_SECONDS` | `30` | Graceful shutdown timeout |
| `NETPULSE_CHECK_TIMEOUT_SECONDS` | `5` | HTTP check timeout |
| `NETPULSE_WORKER_COUNT` | `4` | Worker pool size |
| `NETPULSE_FAILURE_THRESHOLD` | `3` | Consecutive failures before alerting |
| `POSTGRES_USER` | `netpulse` | Local Docker PostgreSQL user |
| `POSTGRES_PASSWORD` | `netpulse` | Local Docker PostgreSQL password |
| `POSTGRES_DB` | `netpulse` | Local Docker PostgreSQL database |
| `POSTGRES_PORT` | `5432` | Host port bound to local PostgreSQL |

Invalid configuration prevents the application from starting.

## Local Development

Create a local environment file:

```sh
cp .env.example .env
```

On PowerShell:

```powershell
Copy-Item .env.example .env
```

Start PostgreSQL:

```sh
make compose-up
```

Docker Compose starts PostgreSQL only; the Go application runs separately with `make run`. PostgreSQL is exposed on the host at `127.0.0.1:5432` by default, and the default `NETPULSE_DATABASE_URL` connects to that database.

Run tests:

```sh
make test
```

Storage integration tests connect to PostgreSQL when it is available. They run migrations before exercising repositories and roll migrations back afterward. The application runs pending migrations on startup.

Build the application:

```sh
make build
```

Run the application:

```sh
make run
```

The API is available at the configured `NETPULSE_HTTP_ADDR`:

```http
POST /api/endpoints
GET /api/endpoints?limit=50&offset=0
GET /api/endpoints/{id}
```

Stop local services:

```sh
make compose-down
```

Database files are stored in the named Docker volume `postgres_data`, so `make compose-down` preserves local data. To remove the database volume, run `docker compose down -v`.
