package deliverystorage

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	Pool *pgxpool.Pool
}

func New(databaseURL string) (*Storage, error) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	storage := &Storage{Pool: pool}

	err = storage.initTables(ctx)
	if err != nil {
		pool.Close()
		return nil, err
	}

	return storage, nil
}

func (storage Storage) initTables(ctx context.Context) error {
	deliveries := `
		CREATE TABLE IF NOT EXISTS deliveries (
			reminder_id BIGINT PRIMARY KEY CHECK (reminder_id > 0),
			status TEXT NOT NULL CHECK (status IN ('sent', 'failed', 'skipped')),
			reason TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`

	result, err := storage.Pool.Exec(ctx, deliveries)
	if err != nil {
		return err
	}

	log.Print(result.String())

	return nil
}