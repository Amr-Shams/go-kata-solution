package main

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"time"
)

type Job func(context.Context) error

type Scheduler struct {
	logger *slog.Logger
}

func NewScheduler(l *slog.Logger) *Scheduler {
	if l == nil {
		l = slog.Default()
	}
	return &Scheduler{logger: l}
}

func (s *Scheduler) Run(ctx context.Context, job Job) error {
	base := 5 * time.Second

	t := time.NewTimer(base)
	if !t.Stop() {
		<-t.C
	}
	defer t.Stop()

	for {
		// 1. Calculate Jitter (±10% of 5s = ±500ms)
		jitter := time.Duration(rand.Int64N(1001)-500) * time.Millisecond
		delay := base + jitter

		t.Reset(delay)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			start := time.Now()
			err := job(ctx)
			duration := time.Since(start)

			if err != nil {
				s.logger.Error("job failed",
					"error", err,
					"duration", duration,
				)
			} else {
				s.logger.Info("job completed",
					"duration", duration,
				)
			}

		}
	}
}

func main() {
	s := NewScheduler(nil)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	job := func(ctx context.Context) error {
		println("Job executing...")
		return nil
	}

	err := s.Run(ctx, job)
	if err != nil && err != context.DeadlineExceeded {
		println("Scheduler finished with error:", err.Error())
	}
}
