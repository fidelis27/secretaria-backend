package cronjob

import (
	"context"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"

	applicationjob "github.com/fidelis27/secretaria-backend/internal/application/job"
)

type Scheduler struct {
	cron *cron.Cron
}

func New(location string) (*Scheduler, error) {
	locationName := location
	if locationName == "" {
		locationName = "UTC"
	}
	locationInstance, err := time.LoadLocation(locationName)
	if err != nil {
		return nil, err
	}
	cronOptions := []cron.Option{cron.WithLocation(locationInstance)}
	scheduler := cron.New(cronOptions...)
	return &Scheduler{cron: scheduler}, nil
}

func (scheduler *Scheduler) Start(schedule string, queue applicationjob.Queue) error {
	_, err := scheduler.cron.AddFunc(schedule, func() {
		ctx := context.Background()
		queuedJob, err := applicationjob.New("demo.log", map[string]any{
			"message": "cron tick",
		}, "")
		if err != nil {
			slog.ErrorContext(ctx, "could not create scheduled job", "error", err)
			return
		}
		if err := queue.Enqueue(ctx, queuedJob); err != nil {
			slog.ErrorContext(ctx, "could not enqueue scheduled job",
				"job_id", queuedJob.ID,
				"error", err,
			)
		}
	})
	if err != nil {
		return err
	}
	scheduler.cron.Start()
	return nil
}

func (scheduler *Scheduler) Stop() context.Context {
	return scheduler.cron.Stop()
}
