package scheduler

import (
	"context"
	"log"
	"time"
)

type Runnable interface {
	Run(ctx context.Context)
}

type Runner struct {
	interval time.Duration
	jobs     []Runnable
}

func New(interval time.Duration, jobs ...Runnable) *Runner {
	return &Runner{
		interval: interval,
		jobs:     jobs,
	}
}

func (r *Runner) Start(ctx context.Context) {
	r.runAll(ctx)

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			r.runAll(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (r *Runner) runAll(ctx context.Context) {
	for _, job := range r.jobs {
		runJob(ctx, job)
	}
}

func runJob(ctx context.Context, job Runnable) {
	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("[scheduler] job panic recovered: %v", rec)
		}
	}()
	job.Run(ctx)
}
