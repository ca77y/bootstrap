package scheduler

import (
	"context"
	"fmt"

	"github.com/go-co-op/gocron/v2"
)

type Scheduler struct {
	scheduler gocron.Scheduler
	enabled   bool
}

type Job struct {
	Definition gocron.JobDefinition
	Task       gocron.Task
}

func New(enabled bool) (*Scheduler, error) {
	if !enabled {
		return &Scheduler{enabled: false}, nil
	}

	s, err := gocron.NewScheduler()
	if err != nil {
		return nil, fmt.Errorf("creating scheduler: %w", err)
	}

	return &Scheduler{
		scheduler: s,
		enabled:   true,
	}, nil
}

func (s *Scheduler) Start(ctx context.Context, jobs []Job) error {
	if !s.enabled {
		return nil
	}

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("checking context: %w", err)
	}

	for _, job := range jobs {
		if _, err := s.scheduler.NewJob(job.Definition, job.Task); err != nil {
			return fmt.Errorf("registering scheduled job: %w", err)
		}
	}

	s.scheduler.Start()
	return nil
}

func (s *Scheduler) Stop(ctx context.Context) error {
	if !s.enabled {
		return nil
	}

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("checking context: %w", err)
	}

	if err := s.scheduler.Shutdown(); err != nil {
		return fmt.Errorf("stopping scheduler: %w", err)
	}

	return nil
}
