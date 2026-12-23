package redisstorage

import (
	"context"
	"strconv"

	"remath/internal/models"
)

func (cache Redis) Set(ctx context.Context, settings models.NotificationSettings) error {
	key := settingsKey(settings.StudentID)

	value := strconv.FormatBool(settings.Enabled)

	return cache.Client.Set(ctx, key, value, SettingsTTL).Err()
}