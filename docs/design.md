# RFC-001: NetPulse

**Status:** Draft  
**Author:** Pa Res  
**Date:** 2026-06-10  
**Target Language:** Go  
**Version:** 1.0

---

# 1. Overview

NetPulse is a lightweight infrastructure monitoring platform designed as a learning project to explore backend engineering concepts relevant to modern SaaS systems.

The system periodically performs health checks against registered endpoints, stores historical results, generates alerts based on configurable conditions, and exposes APIs for management and reporting.

The primary objective is not to compete with mature monitoring solutions such as Prometheus, Nagios, Zabbix, or Datadog, but rather to provide a vehicle for practicing:

- Go concurrency patterns
- API development
- Background job execution
- Scheduling
- Event-driven processing
- Data modeling
- Operational concerns
- Containerized deployments

---

# 2. Problem Statement

Modern backend systems frequently require:

- Scheduled execution
- Concurrent task processing
- Health monitoring
- Alert generation
- Historical data retention
- Operational visibility

These concerns appear in many domains beyond monitoring.

NetPulse provides a constrained problem space through which these engineering challenges can be explored and implemented from first principles.

---

# 3. Goals

## Functional Goals

The system shall:

1. Register monitored endpoints.
2. Periodically execute health checks.
3. Persist check results.
4. Generate alerts based on failure conditions.
5. Expose REST APIs for configuration and reporting.
6. Support graceful shutdown.
7. Support horizontal scaling of monitoring workers.

## Educational Goals

The project should demonstrate:

- Idiomatic Go
- Context propagation
- Worker pools
- Concurrent processing
- Clean architecture
- Dependency injection
- Integration testing
- Docker-based deployment

---

# 4. Non-Goals

The following are explicitly out of scope:

## Prometheus Compatibility

The system will not:

- Implement PromQL
- Implement time-series compression
- Support exporters
- Provide Prometheus federation

## Enterprise Features

The system will not initially support:

- Multi-tenancy
- SSO
- RBAC
- Distributed clustering
- High-availability failover

## Agent-Based Monitoring

Version 1 focuses on external health checks.

Host-level metrics such as:

- CPU
- Memory
- Disk

are deferred to future versions.

---

# 5. Requirements

## Functional Requirements

### FR-1 Endpoint Registration

Users shall be able to register endpoints.

Example:

```json
{
  "name": "Google",
  "url": "https://google.com",
  "intervalSeconds": 60
}
```

### FR-2 Endpoint Monitoring

The system shall execute checks according to the configured interval.

### FR-3 Historical Storage

Results shall be persisted for later retrieval.

### FR-4 Alert Generation

The system shall generate alerts when failure conditions occur.

### FR-5 Alert Resolution

The system shall automatically resolve alerts once service health recovers.

### FR-6 Reporting API

Users shall be able to retrieve:

- Endpoint status
- Historical results
- Active alerts

---

## Non-Functional Requirements

### NFR-1 Scale

Support:

- 1,000 monitored endpoints
- 60-second minimum interval

### NFR-2 Availability

Single-instance deployment target:

- 99% uptime

### NFR-3 API Latency

95th percentile:

- <100ms

for read operations.

### NFR-4 Shutdown

Graceful shutdown shall complete within:

- 30 seconds

---

# 6. Architecture

## High-Level Architecture

```text
                 +-------------+
                 | REST API    |
                 +------+------+
                        |
                        v
                 +-------------+
                 | PostgreSQL  |
                 +-------------+
                        ^
                        |
                        |
      +-----------------+----------------+
      |                                  |
      v                                  v

+-------------+                 +-------------+
| Scheduler   |                 | Alert Engine|
+------+------+                 +------+------+
       |                                ^
       |                                |
       v                                |
+-------------+                         |
| Job Queue   |-------------------------+
+------+------+
       |
       v

+-------------+
| Workers     |
+------+------+ 
       |
       v

+-------------+
| HTTP Checks |
+-------------+
```

---

# 7. Domain Model

## Endpoint

Represents a monitored target.

Attributes:

| Field | Type |
|---------|---------|
| id | UUID |
| name | string |
| url | string |
| interval_seconds | integer |
| enabled | boolean |

---

## Check Result

Represents a single monitoring execution.

| Field | Type |
|---------|---------|
| id | bigint |
| endpoint_id | UUID |
| timestamp | datetime |
| latency_ms | integer |
| status_code | integer |
| success | boolean |

---

## Alert

Represents a detected issue.

| Field | Type |
|---------|---------|
| id | UUID |
| endpoint_id | UUID |
| state | enum |
| created_at | datetime |
| resolved_at | datetime |

---

# 8. Component Design

## API Layer

Responsibilities:

- Request validation
- Authentication (future)
- Response formatting
- Error handling

The API layer must contain no business logic.

---

## Scheduler

Responsibilities:

- Determine when checks should execute
- Enqueue monitoring jobs

The scheduler should remain stateless.

---

## Worker Pool

Responsibilities:

- Execute checks
- Persist results
- Emit events

Workers process jobs concurrently.

---

## Alert Engine

Responsibilities:

- Evaluate monitoring outcomes
- Create alerts
- Resolve alerts

The alert engine consumes monitoring events.

---

# 9. Concurrency Model

## Motivation

Monitoring is naturally parallel.

Sequential execution would increase check latency and reduce scalability.

---

## Worker Pool Design

Jobs are submitted through a channel:

```go
type CheckJob struct {
    EndpointID uuid.UUID
}
```

Workers continuously consume jobs.

```text
Scheduler
    |
    v

Job Queue

    |
    +---- Worker 1
    +---- Worker 2
    +---- Worker 3
    +---- Worker N
```

---

## Context Usage

Every monitoring request receives a context.

```go
ctx, cancel := context.WithTimeout(...)
```

Used for:

- Timeouts
- Shutdown propagation
- Cancellation

---

# 10. Data Model

## endpoints

```sql
CREATE TABLE endpoints (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    interval_seconds INTEGER NOT NULL,
    enabled BOOLEAN NOT NULL
);
```

---

## check_results

```sql
CREATE TABLE check_results (
    id BIGSERIAL PRIMARY KEY,
    endpoint_id UUID NOT NULL,
    checked_at TIMESTAMP NOT NULL,
    latency_ms INTEGER,
    status_code INTEGER,
    success BOOLEAN NOT NULL
);
```

---

## alerts

```sql
CREATE TABLE alerts (
    id UUID PRIMARY KEY,
    endpoint_id UUID NOT NULL,
    state TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    resolved_at TIMESTAMP
);
```

---

# 11. API Design

## Create Endpoint

### Request

```http
POST /api/endpoints
```

```json
{
  "name": "Google",
  "url": "https://google.com",
  "intervalSeconds": 60
}
```

### Response

```json
{
  "id": "..."
}
```

---

## List Endpoints

```http
GET /api/endpoints
```

---

## Endpoint History

```http
GET /api/endpoints/{id}/results
```

---

## Active Alerts

```http
GET /api/alerts
```

---

# 12. Failure Handling

## Target Timeout

Problem:

A monitored endpoint hangs indefinitely.

Mitigation:

- Context timeout
- Request cancellation

---

## Database Failure

Problem:

Results cannot be persisted.

Mitigation:

- Retry with backoff
- Log failures
- Increment error metrics

---

## Worker Crash

Problem:

Worker panics.

Mitigation:

- Recover panic
- Log incident
- Continue processing

---

## Scheduler Failure

Problem:

No new jobs generated.

Mitigation:

- Health checks
- Monitoring metrics
- Process restart

---

# 13. Observability

## Logs

Structured JSON logs.

Example:

```json
{
  "endpoint": "google",
  "latency_ms": 120,
  "success": true
}
```

---

## Metrics

Prometheus metrics:

```text
netpulse_checks_total

netpulse_check_failures_total

netpulse_active_alerts

netpulse_check_duration_seconds
```

---

## Health Endpoint

```http
GET /healthz
```

Returns:

```json
{
  "status": "healthy"
}
```

---

# 14. Deployment

## Development

Docker Compose:

```text
api
postgres
```

---

## Production

Single-instance deployment.

Future:

- Kubernetes
- Horizontal worker scaling

---

# 15. Alternatives Considered

## Use Prometheus

### Advantages

- Mature ecosystem
- Proven scalability
- Rich query language

### Disadvantages

- Does not provide implementation experience
- Educational goals not satisfied

Decision:

Rejected.

This project exists to explore implementation details rather than deploy a production monitoring stack.

---

## Use Redis Queue

Advantages:

- Simplicity

Disadvantages:

- Additional operational dependency

Decision:

Deferred.

In-memory channels are sufficient for v1.

---

# 16. Future Work

## Agent-Based Monitoring

Support collection of:

- CPU
- Memory
- Disk

---

## Notification Integrations

Support:

- Slack
- Email
- Teams

---

## Event Streaming

Introduce:

- NATS
- Redis Streams
- Kafka

---

## Multi-Tenancy

Support multiple organizations.

---

# 17. Success Criteria

The project is considered successful when:

1. 1,000 endpoints can be monitored concurrently.
2. Historical monitoring data is persisted.
3. Alerts are generated and resolved automatically.
4. Graceful shutdown is implemented.
5. Unit and integration test coverage exceeds 80%.
6. The system can be deployed via Docker Compose.
7. The codebase demonstrates idiomatic Go and clean architecture principles.