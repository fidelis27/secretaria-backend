# Cron and scheduled jobs

## What cron means

Cron is a scheduler. It starts commands or jobs at defined wall-clock times.

Examples:

- `0 6 * * *`: every day at 06:00;
- `*/15 * * * *`: every 15 minutes;
- `0 0 * * 1`: every Monday at 00:00;
- `0 3 1 * *`: at 03:00 on the first day of every month.

Cron answers **when** work should happen. A queue answers **where** work waits and **who** executes it.

## Cron fields

```text
┌ minute (0-59)
│ ┌ hour (0-23)
│ │ ┌ day of month (1-31)
│ │ │ ┌ month (1-12)
│ │ │ │ ┌ day of week (0-7)
│ │ │ │ │
* * * * *
```

Examples:

```text
0 6 * * *     06:00 every day
*/10 * * * *  at minutes 0, 10, 20, 30, 40 and 50
30 23 * * 1-5 23:30 Monday through Friday
```

The server's timezone must be documented. Prefer UTC unless a local school timezone is an explicit requirement.

## Cron in Go

For learning and for small deployments, a library such as `github.com/robfig/cron/v3` can start scheduled work in the server process:

```go
c := cron.New()

_, err := c.AddFunc("0 6 * * *", func() {
    // Create jobs in the queue here.
})
if err != nil {
    return err
}

c.Start()
```

Before committing to this pattern, confirm the scheduler library has the desired timezone support and shutdown behavior.

Do not run the email provider directly inside `AddFunc`. Add a `SendReminderEmails` job or call an application use case that enqueues one job per recipient.

## Cron inside the API process

Advantages:

- no extra deployable process;
- easy local development;
- shared configuration and DI in `main`;
- simple to start for a small project.

Risks:

- every API replica runs the schedule;
- a deployment restart can interrupt a tick;
- a second replica can duplicate jobs;
- a long job blocks or competes with HTTP resources.

Use a database or Redis lock if multiple replicas must execute a scheduler. A cron expression alone is not distributed locking.

## Cron as a separate process

In production, a scheduler can run as a second service or in the platform's scheduler:

```text
Platform cron -> POST /internal/jobs/reminders
```

Internal endpoints require separate authentication or signed service credentials. Do not expose an unauthenticated job endpoint.

The API should create queue jobs. The platform cron should not contain business logic or direct PostgreSQL writes.

## Exact scheduling versus catch-up

A scheduler can miss executions during downtime. Define whether missing executions should:

- be skipped;
- run once after startup;
- recreate the intended work for every missed interval.

For example, a once-daily reminder can run late. A 5-minute sync may need the latest data only and should not replay every missed 5-minute interval.

## Idempotency

A cron tick must be safe to repeat. Use a stable key based on the schedule and target:

```text
reminder:2026-12-05:student-123
```

Store or deduplicate this key in Redis or PostgreSQL. A unique constraint or idempotency table prevents the same scheduled run from adding duplicate jobs.

## Observability

Every scheduled execution should log:

- schedule name;
- scheduled time;
- actual start time;
- correlation ID;
- created job count;
- duration;
- result;
- error.

Do not place secrets or complete email payloads in logs.

## Recommended first implementation

1. Add an application use case that creates queue jobs.
2. Add one in-memory queue and worker.
3. Add a cron scheduler for a `health` or `send-reminder` experiment.
4. Run exactly one scheduler replica or add a distributed lock.
5. Move to PostgreSQL or Redis only after the interface and tests are stable.
