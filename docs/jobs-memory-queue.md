# In-memory job queue

## Purpose

An in-memory queue is the simplest implementation for learning Go jobs and workers. It is not a durable queue and must not be the only implementation used for critical production work.

## What it teaches

- buffered and unbuffered channels;
- goroutines and worker pools;
- `context.Context`;
- `sync.WaitGroup`;
- producer/consumer separation;
- graceful shutdown;
- backpressure;
- cancellation and timeout.

## Architecture

```mermaid
flowchart LR
    H["HTTP handler or cron"] --> P["Producer"]
    P --> C["chan Job"]
    C --> W1["Worker 1"]
    C --> W2["Worker 2"]
    W1 --> E["Email adapter"]
    W2 --> E
```

The queue lives inside one server process:

```text
internal/application/jobs/
  port.go
  email_job.go
internal/adapters/memory/
  email_queue.go
internal/adapters/email/
  smtp_sender.go
```

Exact package names can change, but the direction of dependencies should remain:

```text
main -> adapter -> application interface
```

## Job interface

The application layer should define behavior instead of depending on channels or HTTP types:

```go
type EmailJob struct {
    ID            string
    To            string
    Template      string
    CorrelationID string
}

type EmailQueue interface {
    Enqueue(ctx context.Context, job EmailJob) error
}
```

The concrete adapter owns the channel and starts the workers. Workers call an email-sender interface, never an HTTP handler.

## Worker behavior

A worker should:

1. wait for a job from the channel;
2. check whether its context is cancelled;
3. execute with a timeout;
4. retry only temporary failures;
5. log the job ID and correlation ID;
6. return to the queue loop.

Example loop shape:

```go
for {
    select {
    case <-ctx.Done():
        return
    case job := <-jobs:
        process(ctx, job)
    }
}
```

## Backpressure

Use a bounded channel rather than an unbounded slice. When it is full:

- stop accepting work with `429` or `503`, when appropriate;
- log the rejected job;
- or block until a worker becomes available.

Blocking inside an HTTP handler is still risky because a slow queue can tie up request capacity.

## Limits

- no durability;
- no work across application restarts;
- no sharing across multiple API instances;
- no transaction or acknowledgement model;
- no automatic visibility timeout;
- bounded memory can still fill or grow until the process fails.

The existing [Bus](application/event/bus.go) has a similar loss model. It is suitable for live WebSocket fan-out, not a persistent email queue.

## Connection with cron

A cron scheduler can call `EmailQueue.Enqueue`. A cron tick is the producer; the memory queue is the delivery mechanism.

## Before moving to another queue

Keep the application-facing `EmailQueue` interface stable. Its memory implementation can later be replaced by MariaDB, Redis or RabbitMQ.

