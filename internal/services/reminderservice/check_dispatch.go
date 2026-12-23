package reminderservice

import (
	"context"

	"remath/internal/models"
)

func (service *Service) CheckDispatch(ctx context.Context, id int64) (models.DispatchResult, error) {
	if id <= 0 {
		return models.DispatchResult{}, models.ErrInvalid
	}

	reminder, err := service.storage.GetReminder(ctx, id)
	if err != nil {
		return models.DispatchResult{}, err
	}

	if reminder.Status != "pending" {
		return models.DispatchResult{
			Reason: "reminder is not pending",
		}, nil
	}

	settings, err := service.GetSettings(ctx, reminder.StudentID)
	if err != nil {
		return models.DispatchResult{}, err
	}

	if !settings.Enabled {
		return models.DispatchResult{
			Reason: "notifications disabled",
		}, nil
	}

	return models.DispatchResult{
		Allowed: true,
		Email:   reminder.Email,
	}, nil
}