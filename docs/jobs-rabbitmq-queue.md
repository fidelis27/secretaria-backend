# RabbitMQ job queue

## Purpose

RabbitMQ is a message broker for reliable asynchronous communication between producers and consumers. It is useful when the project grows into multiple services or needs advanced routing and acknowledgements.

## Core concepts

- **Producer:** sends a message.
- **Exchange:** routes messages to queues.
- **Queue:** stores messages until a consumer receives them.
- **Consumer:** receives and processes messages.
- **Acknowledgement:** tells the broker that processing succeeded.
- **Dead-letter exchange:** receives messages that could not be processed.

## Architecture

```mermaid
flowchart LR
    H["HTTP handler"] --> P["RabbitMQ producer"]
    C["Cron"] --> P
    P --> X["Exchange"]
    X --> Q["email queue"]
    Q --> W1["Email worker 1"]
    Q --> W2["Email worker 2"]
    W1 --> E["Email provider"]
    W2 --> E
```

## Exchange design

Start with a topic exchange and explicit routing keys:

```text
secretaria.email.send
secretaria.report.generate
secretaria.enrollment.created
```

Queues subscribe by routing pattern. For example:

```text
secretaria.email.*
```

## Message format

Use JSON and include:

```json
{
  "messageId": "stable-idempotency-key",
  "type": "secretaria.email.send",
  "version": 1,
  "occurredAt": "2026-12-05T15:57:57Z",
  "correlationId": "request-456",
  "payload": {
    "to": "student@example.com",
    "template": "enrollment-confirmation"
  }
}
```

The application should not send raw SQL models or mutable domain objects.

## Reliability

A reliable producer should:

- mark messages as persistent;
- declare durable exchanges and queues;
- publish after confirming the broker accepted the message;
- handle publish confirmation failures.

A consumer should:

- acknowledge only after success;
- reject temporary failures with retry routing or delays;
- reject permanent failures to a dead-letter queue;
- set a prefetch limit to avoid consuming too many jobs;
- use a correlation ID in logs.

## Retry and dead letters

Do not continuously redeliver immediately:

```text
email queue
  -> temporary failure
  -> retry exchange
  -> retry queue with TTL
  -> email queue

permanent failure
  -> dead-letter exchange
  -> dead-letter queue
```

The failed queue should have a human-visible retry or discard workflow.

## Atomicity with PostgreSQL

Publishing to RabbitMQ after a PostgreSQL commit has the same loss problem as domain events:

```text
database write succeeds
broker publish fails
message is lost
```

Use a transactional outbox in PostgreSQL as the source of truth. A dispatcher reads outbox rows and publishes them to RabbitMQ, then marks them published.

## Operations

Monitor:

- queue depth;
- consumer count;
- unacknowledged messages;
- redelivery count;
- dead-letter volume;
- publish confirmation latency;
- broker memory and disk alarms.

## When to use RabbitMQ

Choose RabbitMQ when routing, acknowledgements and communication between multiple services justify another moving part. For one process sending one type of email, MariaDB or Redis is usually simpler.
