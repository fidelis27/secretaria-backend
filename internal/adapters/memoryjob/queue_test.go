package memoryjob

import (
	"context"
	"testing"
	"time"

	applicationjob "github.com/fidelis27/secretaria-backend/internal/application/job"
)

func TestQueueProcessesRegisteredJob(t *testing.T) {
	queue := New(10, 2)
	processed := make(chan applicationjob.Job, 1)
	queue.Register("demo.log", applicationjob.ProcessorFunc(func(_ context.Context, queuedJob applicationjob.Job) error {
		processed <- queuedJob
		return nil
	}))
	queue.Start(context.Background())
	defer queue.Stop()

	queuedJob, err := applicationjob.New("demo.log", map[string]string{"message": "hello"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := queue.Enqueue(context.Background(), queuedJob); err != nil {
		t.Fatal(err)
	}

	select {
	case result := <-processed:
		if result.ID != queuedJob.ID {
			t.Fatalf("expected job %q, got %q", queuedJob.ID, result.ID)
		}
	case <-time.After(time.Second):
		t.Fatal("job was not processed")
	}
}

func TestQueueRetriesFailedJob(t *testing.T) {
	queue := New(10, 1)
	attempts := make(chan int, 2)
	queue.Register("retry.log", applicationjob.ProcessorFunc(func(_ context.Context, queuedJob applicationjob.Job) error {
		attempts <- queuedJob.Attempt + 1
		if queuedJob.Attempt == 0 {
			return context.DeadlineExceeded
		}
		return nil
	}))
	queue.Start(context.Background())
	defer queue.Stop()

	queuedJob, err := applicationjob.New("retry.log", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := queue.Enqueue(context.Background(), queuedJob); err != nil {
		t.Fatal(err)
	}

	select {
	case <-attempts:
	case <-time.After(time.Second):
		t.Fatal("job was not processed")
	}
	select {
	case <-attempts:
	case <-time.After(time.Second):
		t.Fatal("job was not retried")
	}
}

func TestQueueRejectsFullBuffer(t *testing.T) {
	queue := New(1, 1)
	block := make(chan struct{})
	queue.Register("demo.log", applicationjob.ProcessorFunc(func(_ context.Context, _ applicationjob.Job) error {
		<-block
		return nil
	}))
	queue.Start(context.Background())
	defer func() {
		close(block)
		queue.Stop()
	}()

	first, err := applicationjob.New("demo.log", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := applicationjob.New("demo.log", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := queue.Enqueue(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if err := queue.Enqueue(context.Background(), second); err != applicationjob.ErrQueueFull {
		t.Fatalf("expected ErrQueueFull, got %v", err)
	}
}
