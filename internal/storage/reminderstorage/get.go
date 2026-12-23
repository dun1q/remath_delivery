package reminderstorage

import (
	"context"
	"errors"

	"remath/internal/models"

	"github.com/jackc/pgx/v5"
)

func (storage Storage) GetReminder(ctx context.Context, id int64) (models.Reminder, error) {
	var reminder models.Reminder

	const query = `
		SELECT id, student_id, email, due_at, status, created_at
		FROM reminders
		WHERE id = $1`

	err := storage.Pool.QueryRow(ctx, query, id).Scan(
		&reminder.ID,
		&reminder.StudentID,
		&reminder.Email,
		&reminder.DueAt,
		&reminder.Status,
		&reminder.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.Reminder{}, models.ErrNotFound
	}

	if err != nil {
		return models.Reminder{}, err
	}

	return reminder, nil
}