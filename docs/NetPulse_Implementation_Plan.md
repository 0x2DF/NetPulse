
# NetPulse Implementation Plan

Derived from RFC-001.

## Objective

Implement NetPulse incrementally, delivering a working system at the end of each phase while progressively introducing concurrency, persistence, alerting, observability, and deployment concerns.

---

# Phase 0 - Project Foundation

## Goals

Establish project structure and development workflow.

## Deliverables

- Go module initialization
- Repository structure
- Configuration management
- Docker Compose for local development
- PostgreSQL container
- CI pipeline
- Linting and formatting

## Tasks

### Repository Setup

- Initialize Go module
- Create README
- Configure Makefile
- Configure environment variables

### Project Structure

```text
cmd/netpulse
internal/
    api/
    scheduler/
    worker/
    alerting/
    storage/
    domain/
    config/
pkg/
```

### CI/CD

- GitHub Actions
- go test
- golangci-lint
- Build verification

## Exit Criteria

- Application builds successfully
- CI pipeline passes
- PostgreSQL available locally

---

# Phase 1 - Domain Model & Persistence

## Goals

Implement core entities and database access.

## Deliverables

- Database schema
- Repository layer
- Migrations

## Tasks

### Database Migrations

Create:

- endpoints
- check_results
- alerts

### Domain Models

Implement:

- Endpoint
- CheckResult
- Alert

### Repository Interfaces

Create repositories for:

- Endpoint management
- Check result storage
- Alert management

### Integration Tests

Verify:

- CRUD operations
- Migration execution

## Exit Criteria

- Database schema created automatically
- Repository tests pass

---

# Phase 2 - REST API Foundation

## Goals

Expose endpoint management APIs.

## Deliverables

- HTTP server
- Routing
- Validation
- Error handling

## Tasks

### Endpoint APIs

Implement:

- POST /api/endpoints
- GET /api/endpoints
- GET /api/endpoints/{id}

### Validation

Validate:

- URL format
- Interval range
- Required fields

### Error Handling

Standardized API responses.

## Exit Criteria

- Endpoints can be created and listed
- API integration tests pass

---

# Phase 3 - Monitoring Engine

## Goals

Perform health checks manually.

## Deliverables

- HTTP monitoring client
- Check execution service
- Result persistence

## Tasks

### HTTP Checker

Capture:

- Response status
- Latency
- Success/failure

### Timeouts

Implement:

- Context-based cancellation
- Configurable timeout

### Persistence

Store:

- Check results
- Execution timestamps

## Exit Criteria

- Manual check execution works
- Results persisted successfully

---

# Phase 4 - Scheduler

## Goals

Automate check execution.

## Deliverables

- Scheduler service
- Job generation

## Tasks

### Scheduling Logic

- Poll enabled endpoints
- Generate jobs at configured intervals

### Lifecycle

- Start scheduler
- Stop scheduler gracefully

### Testing

Verify timing accuracy.

## Exit Criteria

- Checks execute automatically
- Scheduler survives long runtimes

---

# Phase 5 - Worker Pool

## Goals

Introduce concurrency.

## Deliverables

- Job queue
- Worker pool
- Graceful shutdown

## Tasks

### Queue Design

```go
type CheckJob struct {
    EndpointID uuid.UUID
}
```

### Worker Implementation

- Configurable worker count
- Concurrent execution
- Panic recovery

### Shutdown

- Context propagation
- Job draining

## Exit Criteria

- Multiple checks run concurrently
- Graceful shutdown verified

---

# Phase 6 - Alert Engine

## Goals

Generate and resolve alerts.

## Deliverables

- Alert evaluation service
- Alert lifecycle management

## Tasks

### Alert Rules

Initial rule:

- Create alert after N consecutive failures

### Alert Resolution

- Resolve when endpoint recovers

### Storage

Persist:

- Active alerts
- Historical alerts

## Exit Criteria

- Alerts generated correctly
- Alerts resolve automatically

---

# Phase 7 - Reporting APIs

## Goals

Expose monitoring data.

## Deliverables

- History endpoints
- Alert endpoints

## Tasks

### Results API

```http
GET /api/endpoints/{id}/results
```

### Alerts API

```http
GET /api/alerts
```

### Pagination

Support:

- limit
- offset

## Exit Criteria

- Monitoring history retrievable
- Active alerts visible

---

# Phase 8 - Observability

## Goals

Add operational visibility.

## Deliverables

- Structured logging
- Prometheus metrics
- Health endpoints

## Tasks

### Logging

Emit JSON logs for:

- Check execution
- Scheduler activity
- Alert generation

### Metrics

Implement:

- netpulse_checks_total
- netpulse_check_failures_total
- netpulse_active_alerts
- netpulse_check_duration_seconds

### Health Endpoint

```http
GET /healthz
```

## Exit Criteria

- Metrics exposed
- Logs structured
- Health endpoint operational

---

# Phase 9 - Reliability & Hardening

## Goals

Handle failures gracefully.

## Deliverables

- Retry logic
- Backoff
- Recovery mechanisms

## Tasks

### Database Failure Handling

- Retry writes
- Log failures

### Worker Recovery

- Recover from panics
- Continue processing

### Shutdown Validation

- Simulate in-flight jobs

## Exit Criteria

- Failure scenarios tested
- System remains operational

---

# Phase 10 - Deployment

## Goals

Deploy complete application.

## Deliverables

- Docker images
- Docker Compose stack
- Deployment documentation

## Tasks

### Containerization

Services:

- netpulse
- postgres

### Documentation

Document:

- Local setup
- Configuration
- Deployment

## Exit Criteria

- Clean deployment on new machine
- End-to-end monitoring works

---

# Phase 11 - Testing & Performance

## Goals

Validate project success criteria.

## Deliverables

- Load testing
- Coverage reports

## Tasks

### Functional Validation

Verify:

- Endpoint registration
- Automated checks
- Alert generation
- Alert resolution

### Scale Testing

Target:

- 1,000 endpoints
- 60-second intervals

### Coverage

Target:

- >80% test coverage

## Exit Criteria

- Success criteria met
- Release candidate produced

---

# Recommended Milestones

## Milestone 1

Phases 0-2

Result:

- CRUD API
- Persistent storage

## Milestone 2

Phases 3-5

Result:

- Automated monitoring system

## Milestone 3

Phases 6-8

Result:

- Alerting and observability

## Milestone 4

Phases 9-11

Result:

- Production-ready educational project
