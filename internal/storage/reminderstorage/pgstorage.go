package reminderstorage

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
	reminders := `
		CREATE TABLE IF NOT EXISTS reminders (
			id BIGSERIAL PRIMARY KEY,
			student_id BIGINT NOT NULL CHECK (student_id > 0),
			email TEXT NOT NULL,
			due_at TIMESTAMPTZ NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`

	settings := `
		CREATE TABLE IF NOT EXISTS notification_settings (
			student_id BIGINT PRIMARY KEY CHECK (student_id > 0),
			enabled BOOLEAN NOT NULL DEFAULT true
		)`

	dispatch := `
		ALTER TABLE reminders
		ADD COLUMN IF NOT EXISTS dispatched_at TIMESTAMPTZ`

	tables := []string{reminders, settings, dispatch}

	for _, query := range tables {
		result, err := storage.Pool.Exec(ctx, query)
		if err != nil {
			return err
		}

		log.Print(result.String())
	}

	return nil
}