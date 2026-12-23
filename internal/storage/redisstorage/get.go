package redisstorage

import (
	"context"
	"strconv"

	"remath/internal/models"
)

func (cache Redis) Get(ctx context.Context, studentID int64) (models.NotificationSettings, error) {
	key := settingsKey(studentID)

	value, err := cache.Client.Get(ctx, key).Result()
	if err != nil {
		return models.NotificationSettings{}, err
	}

	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return models.NotificationSettings{}, err
	}

	settings := models.NotificationSettings{
		StudentID: studentID,
		Enabled:   enabled,
	}

	return settings, nil
}