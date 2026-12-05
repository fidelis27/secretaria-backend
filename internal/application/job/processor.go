package job

import (
	"context"
	"log/slog"
)

type ProcessorFunc func(context.Context, Job) error

func (processor ProcessorFunc) Process(ctx context.Context, job Job) error {
	return processor(ctx, job)
}

type LogProcessor struct{}

func (LogProcessor) Process(ctx context.Context, job Job) error {
	slog.InfoContext(ctx, "memory job processed",
		"job_id", job.ID,
		"job_type", job.Type,
		"correlation_id", job.CorrelationID,
		"attempt", job.Attempt,
	)
	return nil
}
