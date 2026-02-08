package jobs

import (
	"time"

	"github.com/riverqueue/river"
)

type HeartbeatJobArgs struct {
	Source      string    `json:"source"`
	TriggeredAt time.Time `json:"triggeredAt"`
}

func (HeartbeatJobArgs) Kind() string {
	return "example_heartbeat"
}

func (HeartbeatJobArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: "default"}
}
