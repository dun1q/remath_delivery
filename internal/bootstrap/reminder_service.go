package bootstrap

import (
	"remath/internal/producer/reminder_producer"
	"remath/internal/services/reminderservice"
	"remath/internal/storage/redisstorage"
	"remath/internal/storage/reminderstorage"

	"github.com/segmentio/kafka-go"
)

func InitReminderService(storage *reminderstorage.Storage, cache redisstorage.Redis, writer *kafka.Writer) *reminderservice.Service {
	producer := reminder_producer.Producer{
		Writer: writer,
	}

	return reminderservice.New(storage, cache, producer)
}