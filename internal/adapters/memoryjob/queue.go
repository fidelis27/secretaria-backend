package memoryjob

import (
	"context"
	"log/slog"
	"sync"
	"time"

	applicationjob "github.com/fidelis27/secretaria-backend/internal/application/job"
)

type Queue struct {
	jobs        chan applicationjob.Job
	processors  map[string]applicationjob.Processor
	maxAttempt  int
	workerCount int
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	once        sync.Once
	stopped     bool
	mutex       sync.RWMutex
}

func New(bufferSize int, workerCount int) *Queue {
	if bufferSize < 1 {
		bufferSize = 1
	}
	if workerCount < 1 {
		workerCount = 1
	}
	return &Queue{
		jobs:        make(chan applicationjob.Job, bufferSize),
		processors:  make(map[string]applicationjob.Processor),
		maxAttempt:  3,
		workerCount: workerCount,
	}
}

func (queue *Queue) Register(jobType string, processor applicationjob.Processor) {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	queue.processors[jobType] = processor
}

func (queue *Queue) Start(ctx context.Context) {
	queue.mutex.Lock()
	queue.stopped = false
	queue.mutex.Unlock()

	workerCtx, cancel := context.WithCancel(ctx)
	queue.cancel = cancel

	queue.wg.Add(queue.workerCount)
	for range queue.workerCount {
		go queue.runWorker(workerCtx)
	}
}

func (queue *Queue) runWorker(ctx context.Context) {
	defer queue.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case queuedJob := <-queue.jobs:
			queue.process(ctx, queuedJob)
		}
	}
}

func (queue *Queue) process(ctx context.Context, queuedJob applicationjob.Job) {
	queue.mutex.RLock()
	processor, exists := queue.processors[queuedJob.Type]
	queue.mutex.RUnlock()
	if !exists {
		slog.Error("no processor registered for memory job",
			"job_id", queuedJob.ID,
			"job_type", queuedJob.Type,
		)
		return
	}

	if err := processor.Process(ctx, queuedJob); err == nil {
		return
	} else if queuedJob.Attempt+1 < queue.maxAttempt {
		queuedJob.Attempt++
		delay := time.Duration(queuedJob.Attempt) * 100 * time.Millisecond
		slog.Warn("memory job failed; retry scheduled",
			"job_id", queuedJob.ID,
			"job_type", queuedJob.Type,
			"attempt", queuedJob.Attempt,
			"error", err,
		)
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
			select {
			case queue.jobs <- queuedJob:
			case <-ctx.Done():
			}
		}
		return
	} else {
		slog.Error("memory job failed after maximum attempts",
			"job_id", queuedJob.ID,
			"job_type", queuedJob.Type,
			"attempt", queuedJob.Attempt+1,
			"error", err,
		)
	}
}

func (queue *Queue) Enqueue(ctx context.Context, queuedJob applicationjob.Job) error {
	queue.mutex.RLock()
	stopped := queue.stopped
	queue.mutex.RUnlock()
	if stopped {
		return applicationjob.ErrQueueStopped
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case queue.jobs <- queuedJob:
		return nil
	default:
		return applicationjob.ErrQueueFull
	}
}

func (queue *Queue) Stop() {
	queue.once.Do(func() {
		queue.mutex.Lock()
		queue.stopped = true
		queue.mutex.Unlock()
		if queue.cancel != nil {
			queue.cancel()
		}
		queue.wg.Wait()
	})
}
