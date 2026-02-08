package scheduler

import (
	"context"
	"errors"
	"time"

	"github.com/go-co-op/gocron/v2"
	"go.uber.org/zap"
)

var ErrIntervalRequired = errors.New("scheduler interval must be greater than zero")
var ErrTaskTimeoutRequired = errors.New("scheduler task timeout must be greater than zero")

type QueueClient interface {
	EnqueueHeartbeat(ctx context.Context, source string) error
}

type Options struct {
	Enabled           bool
	HeartbeatInterval time.Duration
	TaskTimeout       time.Duration
}

func GenerateJobs(options Options, queueClient QueueClient) ([]Job, error) {
	if !options.Enabled {
		return nil, nil
	}

	if queueClient == nil {
		zap.S().Warn("scheduler is enabled but queue is disabled, scheduler will not start")
		return nil, nil
	}

	if options.HeartbeatInterval <= 0 {
		return nil, ErrIntervalRequired
	}

	if options.TaskTimeout <= 0 {
		return nil, ErrTaskTimeoutRequired
	}

	return []Job{
		{
			Definition: gocron.DurationJob(options.HeartbeatInterval),
			Task: gocron.NewTask(func() {
				taskContext, cancel := context.WithTimeout(context.Background(), options.TaskTimeout)
				defer cancel()

				if err := queueClient.EnqueueHeartbeat(taskContext, "gocron"); err != nil {
					zap.S().Errorf("failed to enqueue heartbeat job: %v", err)
				}
			}),
		},
	}, nil
}
