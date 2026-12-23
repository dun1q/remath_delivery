package deliverystorage

import "context"

func (storage Storage) DeliveryExists(ctx context.Context, id int64) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM deliveries
			WHERE reminder_id = $1
		)`

	var exists bool

	err := storage.Pool.QueryRow(ctx, query, id).Scan(&exists)

	return exists, err
}