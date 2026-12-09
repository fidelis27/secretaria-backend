# Redis job queue

## Purpose

Redis is an option for distributed, short-lived jobs when workers need fast delivery and the application can run multiple processes.

## Package choice

Redis can be used in two ways:

- Redis Streams: learn the broker primitives and acknowledgement model;
- a library such as `asynq`: receive retries, scheduling and delayed jobs as maintained features.

For this project, `asynq` is a practical direction because it fits a Go server, but Redis persistence and TLS must still be configured and documented.

## Architecture

```mermaid
flowchart LR
    H["HTTP handler"] --> P["Redis producer"]
    C["Cron"] --> P
    P --> R[("Redis")]
    R --> W1["Worker 1"]
    R --> W2["Worker 2"]
    W1 --> E["Email provider"]
    W2 --> E
```

## Configuration

The queue should use variables in `internal/platform/config` and avoid embedding credentials:

```text
REDIS_ADDR
REDIS_USERNAME
REDIS_PASSWORD
REDIS_TLS
```

Use defaults for local development only. Do not connect production workers without TLS and strong credentials.

## Queue topics

Start with a single queue:

```text
email:default
```

Later, separate queues by work type and priority:

```text
email:critical
email:default
reports:default
```

Multiple queues can prevent a slow report from blocking urgent emails.

## Retry behavior

The queue library should handle:

- attempt counting;
- maximum retry count;
- retry delay and exponential backoff;
- dead-letter or failed-job retention;
- visibility or processing timeout.

The application handler must still validate permanent versus temporary failures.

## Delivery guarantees

Redis is fast, but it is not automatically durable. Persistence settings, replication and backup strategy determine whether accepted jobs survive Redis restarts.

By default, design for at-least-once delivery:

```text
enqueue -> process -> provider success -> mark complete
```

If a worker crashes after provider success but before acknowledgement, the provider can receive the job twice.

## Operations

Production readiness requires:

- queue depth metrics;
- in-progress count;
- failed-job count;
- retry latency;
- oldest pending job age;
- alerting;
- Redis health checks;
- worker graceful shutdown.

## Security

- do not log payload secrets;
- prefer least-privilege Redis credentials;
- isolate tenant data in the application payload;
- use TLS;
- set key and job retention limits;
- restrict network access.

## Connection with cron

Cron creates Redis tasks at a schedule. Cron can run from inside the server or in a separate process. Multiple scheduler instances must use a single-run lock or leader election to avoid duplicate scheduling.

## When to use Redis

Use Redis when the project needs multiple workers, fast queues and horizontal scaling more than transactional SQL coupling. If jobs must be committed atomically with a PostgreSQL write, use the outbox pattern before treating Redis as the source of truth.
