package reminder_service_api

import (
	"remath/internal/models"
	"remath/internal/pb/reminder_api"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func reminderResponse(reminder models.Reminder) *reminder_api.Reminder {
	return &reminder_api.Reminder{
		Id:        reminder.ID,
		StudentId: reminder.StudentID,
		Email:     reminder.Email,
		DueAt:     timestamppb.New(reminder.DueAt),
		Status:    reminder.Status,
		CreatedAt: timestamppb.New(reminder.CreatedAt),
	}
}

func settingsResponse(settings models.NotificationSettings) *reminder_api.NotificationSettings {
	return &reminder_api.NotificationSettings{
		StudentId: settings.StudentID,
		Enabled:   settings.Enabled,
	}
}