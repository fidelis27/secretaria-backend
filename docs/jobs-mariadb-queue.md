# MariaDB job queue

## Purpose

A MariaDB queue persists jobs in the same database as the application. It is suitable for a small deployment that already relies on MariaDB and needs jobs to survive process restarts.

## Recommended model

Create a dedicated table, for example `email_jobs` or a generic `jobs` table:

| Column | Purpose |
| --- | --- |
| `id` | UUID or primary key |
| `type` | Job type such as `email.send` |
| `payload` | JSON job payload |
| `status` | `pending`, `processing`, `completed` or `failed` |
| `attempt` | Number of starts |
| `max_attempt` | Retry limit |
| `available_at` | Earliest execution time |
| `started_at` | Lease start |
| `completed_at` | Completion time |
| `last_error` | Safe, truncated error message |
| `correlation_id` | Tracing and audit value |

## Producer

Enqueueing inside the same transaction as the entity write provides stronger consistency:

```text
BEGIN
  INSERT enrollment
  INSERT job
COMMIT
```

This is the core idea of a transactional outbox. It prevents the email job from disappearing when the database write succeeds but the queue operation fails.

Do not enqueue only after a later HTTP response is sent. The worker and producer may have already disconnected.

## Worker claim

Every worker must atomically claim a pending job. Avoid this pattern:

```sql
SELECT ... WHERE status = 'pending';
UPDATE ... SET status = 'processing';
```

Two workers can claim the same row between separate statements. Use a transaction or a database-specific atomic update with the same limit and lease condition.

The worker also needs a lease. A job marked `processing` forever if the worker crashes. On startup or periodically, stale leases return to `pending` or `failed`.

## Retry

Every execution should:

1. increment `attempt`;
2. execute the external operation;
3. set `completed` on success;
4. set `available_at = now + backoff` on temporary failure;
5. set `failed` when `attempt >= max_attempt`.

Use bounded exponential backoff, for example 1 minute, 5 minutes and 15 minutes. Permanent validation errors should not be retried.

## Polling

Use `SELECT` or `UPDATE` with `LIMIT` instead of fetching every row. Polling every 1 second is likely for learning only. A short interval may create database load.

The worker can:

- poll every few seconds;
- stop polling during shutdown;
- run one or several workers;
- use one polling connection or SQL pool.

## Scaling

Multiple API instances can run workers, but each job must be claimed atomically. The database remains a bottleneck if there are many high-throughput jobs.

Before adding this option:

- add a migration;
- add a repository interface;
- add a queue worker lifecycle;
- add metrics for pending, processing and failed counts;
- add integration tests.

## Connection with cron

A cron worker can insert pending jobs at its schedule. It can also repair overdue jobs or dispatch pending jobs, but a MariaDB queue itself already provides persistence.

## Limitations

- database load grows with polling and job volume;
- MariaDB is not a push-based broker;
- a row lease must handle crashes and clock differences;
- JSON payload validation is the application worker's responsibility;
- large payloads belong in object storage or a different queue.

