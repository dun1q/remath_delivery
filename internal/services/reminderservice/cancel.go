package reminderservice

import (
	"context"

	"remath/internal/models"
)

func (service *Service) Cancel(ctx context.Context, id int64) (models.Reminder, error) {
	if id <= 0 {
		return models.Reminder{}, models.ErrInvalid
	}

	reminder, err := service.storage.GetReminder(ctx, id)
	if err != nil {
		return models.Reminder{}, err
	}

	if reminder.Status != "pending" {
		return models.Reminder{}, models.ErrConflict
	}

	return service.storage.SetStatus(ctx, id, reminder.Status, "cancelled")
}