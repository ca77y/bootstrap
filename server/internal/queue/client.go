package queue

import (
	"context"
	"errors"
	"fmt"
	"time"

	queuejobs "bootstrap/internal/queue/jobs"
	"bootstrap/internal/queue/workers"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

var ErrMissingDatabaseURL = errors.New("queue database url is required")
var ErrNotInitialized = errors.New("queue client is not initialized")

type Options struct {
	DatabaseURL string
	WorkerCount int
	JobTimeout  time.Duration
}

type Client struct {
	client *river.Client[pgx.Tx]
	pool   *pgxpool.Pool
}

func NewClient(ctx context.Context, options Options) (*Client, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("checking context: %w", err)
	}

	if options.DatabaseURL == "" {
		return nil, ErrMissingDatabaseURL
	}

	workerCount := options.WorkerCount
	if workerCount < 1 {
		workerCount = 1
	}

	databasePool, err := pgxpool.New(ctx, options.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("creating queue pool: %w", err)
	}

	driver := riverpgxv5.New(databasePool)

	migrator, err := rivermigrate.New(driver, nil)
	if err != nil {
		databasePool.Close()
		return nil, fmt.Errorf("creating river migrator: %w", err)
	}

	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		databasePool.Close()
		return nil, fmt.Errorf("running river migrations: %w", err)
	}

	riverWorkers := river.NewWorkers()
	river.AddWorker(riverWorkers, workers.NewHeartbeatWorker())

	client, err := river.NewClient(driver, &river.Config{
		JobTimeout: options.JobTimeout,
		Queues: map[string]river.QueueConfig{
			"default": {
				MaxWorkers: workerCount,
			},
		},
		Workers: riverWorkers,
	})
	if err != nil {
		databasePool.Close()
		return nil, fmt.Errorf("creating river client: %w", err)
	}

	if err := client.Start(ctx); err != nil {
		databasePool.Close()
		return nil, fmt.Errorf("starting river client: %w", err)
	}

	return &Client{
		client: client,
		pool:   databasePool,
	}, nil
}

func (c *Client) EnqueueHeartbeat(ctx context.Context, source string) error {
	if c == nil || c.client == nil {
		return ErrNotInitialized
	}

	_, err := c.client.Insert(ctx, &queuejobs.HeartbeatJobArgs{
		Source:      source,
		TriggeredAt: time.Now().UTC(),
	}, nil)
	if err != nil {
		return fmt.Errorf("inserting heartbeat job: %w", err)
	}

	return nil
}

func (c *Client) Shutdown(ctx context.Context) error {
	if c == nil {
		return nil
	}

	if c.client != nil {
		if err := c.client.Stop(ctx); err != nil {
			return fmt.Errorf("stopping river client: %w", err)
		}
		c.client = nil
	}

	if c.pool != nil {
		c.pool.Close()
		c.pool = nil
	}

	return nil
}
