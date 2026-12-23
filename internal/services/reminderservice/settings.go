package reminderservice

import (
	"context"
	"log"

	"remath/internal/models"
)

func (service *Service) UpdateSettings(ctx context.Context, studentID int64, enabled bool) (models.NotificationSettings, error) {
	if studentID <= 0 {
		return models.NotificationSettings{}, models.ErrInvalid
	}

	service.settingsMu.Lock()
	defer service.settingsMu.Unlock()

	settings, err := service.storage.UpdateSettings(ctx, studentID, enabled)
	if err != nil {
		return models.NotificationSettings{}, err
	}

	service.clearCache(ctx, studentID)

	return settings, nil
}

func (service *Service) GetSettings(ctx context.Context, studentID int64) (models.NotificationSettings, error) {
	if studentID <= 0 {
		return models.NotificationSettings{}, models.ErrInvalid
	}

	service.settingsMu.Lock()
	defer service.settingsMu.Unlock()

	settings, err := service.cache.Get(ctx, studentID)
	if err == nil {
		return settings, nil
	}

	settings, err = service.storage.GetSettings(ctx, studentID)
	if err != nil {
		return models.NotificationSettings{}, err
	}

	err = service.cache.Set(ctx, settings)
	if err != nil {
		log.Printf("cache settings: %v", err)
	}

	return settings, nil
}