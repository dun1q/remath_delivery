package redisstorage

import (
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const SettingsTTL = 10 * time.Minute

type Redis struct {
	Client *redis.Client
}

func settingsKey(studentID int64) string {
	return fmt.Sprintf("settings:%d", studentID)
}