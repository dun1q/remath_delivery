package reminderstorage

import "context"

func (storage Storage) GetDueIDs(ctx context.Context) ([]int64, error) {
	const query = `
		SELECT id
		FROM reminders
		WHERE status = 'pending'
		AND due_at <= now()
		AND dispatched_at IS NULL
		ORDER BY due_at, id
		LIMIT 100`

	rows, err := storage.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64

	for rows.Next() {
		var id int64

		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	return ids, rows.Err()
}

func (storage Storage) MarkDispatched(ctx context.Context, id int64) error {
	const query = `
		UPDATE reminders
		SET dispatched_at = now()
		WHERE id = $1 AND dispatched_at IS NULL`

	_, err := storage.Pool.Exec(ctx, query, id)

	return err
}