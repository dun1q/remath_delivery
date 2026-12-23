package reminderservice

import (
	"context"
	"log"
	"sync"

	"remath/internal/models"
)

type Storage interface {
	SaveReminder(context.Context, models.ReminderInput) (models.Reminder, error)
	GetReminder(context.Context, int64) (models.Reminder, error)
	SetStatus(context.Context, int64, string, string) (models.Reminder, error)
	UpdateSettings(context.Context, int64, bool) (models.NotificationSettings, error)
	GetSettings(context.Context, int64) (models.NotificationSettings, error)
	GetDueIDs(context.Context) ([]int64, error)
	MarkDispatched(context.Context, int64) error
}

type Cache interface {
	Get(context.Context, int64) (models.NotificationSettings, error)
	Set(context.Context, models.NotificationSettings) error
	Delete(context.Context, int64) error
}

type Producer interface {
	SendDispatchRequested(context.Context, int64) error
}

type Service struct {
	storage    Storage
	cache      Cache
	producer   Producer
	settingsMu sync.Mutex
}

func New(storage Storage, cache Cache, producer Producer) *Service {
	return &Service{
		storage:  storage,
		cache:    cache,
		producer: producer,
	}
}

func (service *Service) clearCache(ctx context.Context, studentID int64) {
	if err := service.cache.Delete(ctx, studentID); err != nil {
		log.Printf("delete settings cache: %v", err)
	}
}