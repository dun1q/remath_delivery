package reminderstorage

import (
	"context"
	"errors"

	"remath/internal/models"

	"github.com/jackc/pgx/v5"
)

func (storage Storage) UpdateSettings(ctx context.Context, studentID int64, enabled bool) (models.NotificationSettings, error) {
	const query = `
		INSERT INTO notification_settings (student_id, enabled)
		VALUES ($1, $2)
		ON CONFLICT (student_id)
		DO UPDATE SET enabled = EXCLUDED.enabled
		RETURNING student_id, enabled`

	var settings models.NotificationSettings

	err := storage.Pool.QueryRow(ctx, query, studentID, enabled).
		Scan(&settings.StudentID, &settings.Enabled)

	if err != nil {
		return models.NotificationSettings{}, err
	}

	return settings, nil
}

func (storage Storage) GetSettings(ctx context.Context, studentID int64) (models.NotificationSettings, error) {
	const query = `
		SELECT enabled
		FROM notification_settings
		WHERE student_id = $1`

	settings := models.NotificationSettings{
		StudentID: studentID,
		Enabled:   true,
	}

	err := storage.Pool.QueryRow(ctx, query, studentID).
		Scan(&settings.Enabled)

	if errors.Is(err, pgx.ErrNoRows) {
		return settings, nil
	}

	if err != nil {
		return models.NotificationSettings{}, err
	}

	return settings, nil
}