package job

import (
	"context"
	"errors"
)

var ErrQueueFull = errors.New("job queue is full")
var ErrQueueStopped = errors.New("job queue is stopped")

type Queue interface {
	Enqueue(ctx context.Context, job Job) error
}

type Processor interface {
	Process(ctx context.Context, job Job) error
}
