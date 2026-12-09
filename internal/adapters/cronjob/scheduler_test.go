package cronjob

import (
	"context"
	"testing"
	"time"

	applicationjob "github.com/fidelis27/secretaria-backend/internal/application/job"
)

type queueStub struct {
	jobs chan applicationjob.Job
}

func (queue *queueStub) Enqueue(_ context.Context, queuedJob applicationjob.Job) error {
	queue.jobs <- queuedJob
	return nil
}

func TestSchedulerCreatesCronJobs(t *testing.T) {
	scheduler, err := New("UTC")
	if err != nil {
		t.Fatal(err)
	}
	queue := &queueStub{jobs: make(chan applicationjob.Job, 1)}
	defer scheduler.Stop()
	if err := scheduler.Start("@every 10ms", queue); err != nil {
		t.Fatal(err)
	}

	select {
	case queuedJob := <-queue.jobs:
		if queuedJob.Type != "demo.log" {
			t.Fatalf("unexpected scheduled job type: %q", queuedJob.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("scheduled job did not run")
	}
}

func TestSchedulerRejectsInvalidCron(t *testing.T) {
	scheduler, err := New("UTC")
	if err != nil {
		t.Fatal(err)
	}
	queue := &queueStub{jobs: make(chan applicationjob.Job, 1)}
	if err := scheduler.Start("not a cron schedule", queue); err == nil {
		t.Fatal("invalid cron schedule should be rejected")
	}
}
