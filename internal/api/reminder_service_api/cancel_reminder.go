package reminder_service_api

import (
	"context"

	"remath/internal/api"
	"remath/internal/pb/reminder_api"
)

func (handler *ReminderServiceAPI) CancelReminder(ctx context.Context, request *reminder_api.CancelReminderRequest) (*reminder_api.Reminder, error) {
	reminder, err := handler.service.Cancel(ctx, request.GetId())

	if err != nil {
		return nil, api.Error(err)
	}

	return reminderResponse(reminder), nil
}