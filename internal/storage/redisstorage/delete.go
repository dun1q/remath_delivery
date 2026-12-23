package redisstorage

import (
	"context"
)

func (cache Redis) Delete(ctx context.Context, studentID int64) error {
	key := settingsKey(studentID)

	return cache.Client.Del(ctx, key).Err()
}