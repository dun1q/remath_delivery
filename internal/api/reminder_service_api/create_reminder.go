package reminder_service_api

import (
	"context"

	"remath/internal/api"
	"remath/internal/models"
	"remath/internal/pb/reminder_api"
)

func (handler *ReminderServiceAPI) CreateReminder(ctx context.Context, request *reminder_api.CreateReminderRequest) (*reminder_api.Reminder, error) {
	dueAt := request.GetDueAt()

	if dueAt == nil || dueAt.CheckValid() != nil {
		return nil, api.Error(models.ErrInvalid)
	}

	input := models.ReminderInput{
		StudentID: request.GetStudentId(),
		Email:     request.GetEmail(),
		DueAt:     dueAt.AsTime(),
	}

	reminder, err := handler.service.Create(ctx, input)
	if err != nil {
		return nil, api.Error(err)
	}

	return reminderResponse(reminder), nil
}