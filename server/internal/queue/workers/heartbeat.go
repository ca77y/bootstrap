package workers

import (
	"context"

	queuejobs "bootstrap/internal/queue/jobs"

	"github.com/riverqueue/river"
	"go.uber.org/zap"
)

type HeartbeatWorker struct {
	river.WorkerDefaults[queuejobs.HeartbeatJobArgs]
}

func NewHeartbeatWorker() *HeartbeatWorker {
	return &HeartbeatWorker{}
}

func (w *HeartbeatWorker) Work(_ context.Context, job *river.Job[queuejobs.HeartbeatJobArgs]) error {
	zap.S().Infow(
		"processed heartbeat queue job",
		"source",
		job.Args.Source,
		"triggeredAt",
		job.Args.TriggeredAt,
	)
	return nil
}
