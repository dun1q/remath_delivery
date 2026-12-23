package deliverystorage

import (
	"context"

	"remath/internal/models"
)

func (storage Storage) SaveDelivery(ctx context.Context, delivery models.Delivery) error {
	const query = `
		INSERT INTO deliveries (reminder_id, status, reason)
		VALUES ($1, $2, $3)
		ON CONFLICT (reminder_id) DO NOTHING`

	_, err := storage.Pool.Exec(ctx, query,
		delivery.ReminderID,
		delivery.Status,
		delivery.Reason,
	)

	return err
}