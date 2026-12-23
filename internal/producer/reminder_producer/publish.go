package reminder_producer

import (
	"context"
	"encoding/json"
	"strconv"

	"remath/internal/models"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	Writer *kafka.Writer
}

func (producer Producer) SendDispatchRequested(ctx context.Context, id int64) error {
	event := models.DispatchRequested{
		ReminderID: id,
	}

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return producer.Writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(strconv.FormatInt(id, 10)),
		Value: data,
	})
}