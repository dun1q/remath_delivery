package bootstrap

import (
	"log"

	"remath/config"
	"remath/internal/storage/reminderstorage"
)

func InitReminderStorage(cfg config.Config) *reminderstorage.Storage {
	storage, err := reminderstorage.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	return storage
}