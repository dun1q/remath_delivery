package reminder_service_api

import (
	"remath/internal/pb/reminder_api"
	"remath/internal/services/reminderservice"
)

type ReminderServiceAPI struct {
	reminder_api.UnimplementedReminderServiceServer
	service *reminderservice.Service
}

func NewReminderServiceAPI(service *reminderservice.Service) *ReminderServiceAPI {
	return &ReminderServiceAPI{service: service}
}