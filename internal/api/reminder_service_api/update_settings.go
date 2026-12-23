package reminder_service_api

import (
	"context"

	"remath/internal/api"
	"remath/internal/models"
	"remath/internal/pb/reminder_api"
)

func (handler *ReminderServiceAPI) UpdateSettings(ctx context.Context, request *reminder_api.UpdateSettingsRequest) (*reminder_api.NotificationSettings, error) {
	if request.Enabled == nil {
		return nil, api.Error(models.ErrInvalid)
	}

	settings, err := handler.service.UpdateSettings(
		ctx,
		request.GetId(),
		request.GetEnabled(),
	)

	if err != nil {
		return nil, api.Error(err)
	}

	return settingsResponse(settings), nil
}