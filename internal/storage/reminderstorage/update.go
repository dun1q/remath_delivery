package reminderstorage

import (
	"context"

	"remath/internal/models"
)

func (storage Storage) SetStatus(ctx context.Context, id int64, previous, next string) (models.Reminder, error) {
	result, err := storage.Pool.Exec(ctx, `
		UPDATE reminders
		SET status = $1
		WHERE id = $2 AND status = $3`,
		next, id, previous)

	if err != nil {
		return models.Reminder{}, err
	}

	if result.RowsAffected() == 0 {
		return models.Reminder{}, models.ErrConflict
	}

	return storage.GetReminder(ctx, id)
}