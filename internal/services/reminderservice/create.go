package reminderservice

import (
	"context"
	"strings"

	"remath/internal/models"
)

func (service *Service) Create(ctx context.Context, input models.ReminderInput) (models.Reminder, error) {
	input.Email = strings.TrimSpace(input.Email)

	if err := validateReminder(input); err != nil {
		return models.Reminder{}, err
	}

	reminder, err := service.storage.SaveReminder(ctx, input)
	if err != nil {
		return models.Reminder{}, err
	}

	return reminder, nil
}