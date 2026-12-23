package bootstrap

import (
	"log"

	"remath/config"
	"remath/internal/storage/deliverystorage"
)

func InitDeliveryStorage(cfg config.Config) *deliverystorage.Storage {
	storage, err := deliverystorage.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	return storage
}