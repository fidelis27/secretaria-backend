# Jobs and queues

This guide explains the concepts needed to add scheduled or asynchronous work to this project. It documents the options, but none of the queue implementations is active yet.

## Terminology

- **Job:** one unit of work, such as sending an email or generating a report.
- **Queue:** a place where jobs wait for a worker.
- **Worker:** a process or goroutine that executes jobs.
- **Producer:** code that creates a job.
- **Retry:** an attempt to execute a job again after a temporary failure.
- **Cron:** a scheduler that creates jobs or starts work at a defined time.
- **Outbox:** a database record that guarantees a job is not lost after a successful write.

## Cron does not replace a queue

Cron and queues solve different problems:

```text
Cron: "When should this happen?"
Queue: "Where does the work wait and who executes it?"
```

Examples:

- Every day at 06:00, create a job to send reminder emails.
- Every 5 minutes, create a job to synchronize pending records.
- After a student enrollment succeeds, add one email job to the queue.

An enrollment should not send an email synchronously inside the HTTP request. A cron expression should not send the email itself; it should usually add a job to a queue.

## Current project flow

The server currently registers the HTTP API, PostgreSQL repositories and an in-process `Bus` in [main.go](../cmd/server/main.go). The `Bus` broadcasts domain events to WebSocket subscribers:

```text
HTTP handler -> use case -> PostgreSQL -> EventService -> Bus -> WebSocket
```

The existing `Bus` is not a durable queue. Its channels are memory-only, drop events when a subscriber is busy and lose jobs after a process restart.

A queue implementation should sit behind an application port instead of being called directly by handlers:

```text
HTTP/cron -> application service -> job queue port -> queue adapter -> worker
```

That allows [main.go](../cmd/server/main.go) to replace one adapter by another without rewriting HTTP handlers.

## Send-email example

A job payload should contain identifiers, not hidden application state:

```json
{
  "jobId": "job-123",
  "type": "email.send",
  "to": "student@example.com",
  "template": "enrollment-confirmation",
  "correlationId": "request-456",
  "attempt": 0
}
```

The email should be sent only by the worker. HTTP handlers and cron jobs should enqueue it.

## Options

| Option | Storage | Multiple processes | Restart behavior | Complexity | Recommended first use |
| --- | --- | --- | --- | --- | --- |
| [In-memory queue](jobs-memory-queue.md) | Process memory | No | Jobs are lost | Low | Learning and local experiments |
| [MariaDB queue](jobs-mariadb-queue.md) | MariaDB | Yes | Jobs remain durable | Medium | Small deployments already using MariaDB |
| [Redis queue](jobs-redis-queue.md) | Redis | Yes | Depends on persistence and queue implementation | Medium | Horizontal workers and fast jobs |
| [RabbitMQ queue](jobs-rabbitmq-queue.md) | RabbitMQ broker | Yes | Durable with correct settings | High | Robust service-to-service messaging |

## Cron

See [cron.md](cron.md) for scheduling syntax and Go examples. Cron is usually the producer of queued work, not the queue itself.

## Delivery guarantees

Queues and schedulers cannot guarantee exactly-once delivery by themselves. An external email provider may fail or succeed while the response is lost.

For a production email flow, each job should be idempotent:

1. Generate a stable job or email ID.
2. Record the processing result.
3. Ask the provider to use the same idempotency key for retries.
4. Use `at-least-once` semantics and tolerate duplicate deliveries.

## Planned implementation order

1. Learn workers, channels, cancellation and graceful shutdown with the in-memory queue.
2. Add MariaDB persistence and retry states.
3. Replace or supplement it with Redis or RabbitMQ if multiple processes need to consume jobs.
4. Add cron scheduling only after the queue has a stable interface.
