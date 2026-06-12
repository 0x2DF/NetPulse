# NetPulse

NetPulse is a lightweight infrastructure monitoring platform built as a Go learning project. It will register endpoints, run scheduled HTTP health checks, persist historical results, and generate alerts.

## Requirements

- Go 1.25+
- Docker and Docker Compose
- Optional: `golangci-lint` for local linting

## Project Structure

```text
cmd/netpulse        application entrypoint
internal/api        REST API layer
internal/config     environment-based configuration
internal/domain     core domain types
internal/storage    persistence layer
internal/scheduler  check scheduling
internal/worker     concurrent check execution
internal/alerting   alert evaluation
pkg                 future public packages
```

## Configuration

Configuration is loaded from environment variables. Copy `.env.example` for local reference, or export values directly in your shell.

| Variable | Default | Description |
| --- | --- | --- |
| `NETPULSE_ENV` | `development` | Runtime environment name |
| `NETPULSE_HTTP_ADDR` | `:8080` | HTTP listen address |
| `NETPULSE_DATABASE_URL` | `postgres://netpulse:netpulse@localhost:5432/netpulse?sslmode=disable` | PostgreSQL connection URL |
| `NETPULSE_SHUTDOWN_TIMEOUT_SECONDS` | `30` | Graceful shutdown timeout |
| `NETPULSE_CHECK_TIMEOUT_SECONDS` | `5` | HTTP check timeout |
| `NETPULSE_WORKER_COUNT` | `4` | Worker pool size |
| `NETPULSE_FAILURE_THRESHOLD` | `3` | Consecutive failures before alerting |

Invalid configuration prevents the application from starting.

## Local Development

Start PostgreSQL:

```sh
make compose-up
```

Run tests:

```sh
make test
```

Build the application:

```sh
make build
```

Run the application:

```sh
make run
```

Stop local services:

```sh
make compose-down
```

## Epic 1 Status

This foundation includes the Go module, repository layout, configuration loading and validation, Docker Compose PostgreSQL, a Makefile, and CI validation.
