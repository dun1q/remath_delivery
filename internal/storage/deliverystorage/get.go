package deliverystorage

import (
	"context"
	"errors"

	"remath/internal/models"

	"github.com/jackc/pgx/v5"
)

func (storage Storage) GetDelivery(ctx context.Context, id int64) (models.Delivery, error) {
	var delivery models.Delivery

	const query = `
		SELECT reminder_id, status, reason, created_at
		FROM deliveries
		WHERE reminder_id = $1`

	err := storage.Pool.QueryRow(ctx, query, id).Scan(
		&delivery.ReminderID,
		&delivery.Status,
		&delivery.Reason,
		&delivery.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.Delivery{}, models.ErrDeliveryNotFound
	}

	if err != nil {
		return models.Delivery{}, err
	}

	return delivery, nil
}