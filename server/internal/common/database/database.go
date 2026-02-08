package database

import (
	"context"
	"errors"
	"fmt"

	"bootstrap/ent"
	_ "github.com/lib/pq"
)

var ErrMissingURL = errors.New("database url is required")
var ErrNotConnected = errors.New("database client is not connected")

func Connect(ctx context.Context, databaseURL string) (*ent.Client, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("checking context: %w", err)
	}

	if databaseURL == "" {
		return nil, fmt.Errorf("validating database url: %w", ErrMissingURL)
	}

	client, err := ent.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("opening database connection: %w", err)
	}

	return client, nil
}

func Migrate(ctx context.Context, client *ent.Client) error {
	if client == nil {
		return ErrNotConnected
	}

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("checking context: %w", err)
	}

	if err := client.Schema.Create(ctx); err != nil {
		return fmt.Errorf("running schema migration: %w", err)
	}

	return nil
}

func Close(_ context.Context, client *ent.Client) error {
	if client == nil {
		return nil
	}

	if err := client.Close(); err != nil {
		return fmt.Errorf("closing database client: %w", err)
	}

	return nil
}
