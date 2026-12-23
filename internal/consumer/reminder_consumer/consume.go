package reminder_consumer

import (
	"context"
	"encoding/json"
	"log"

	"remath/internal/models"
	"remath/internal/services/deliveryservice"

	"github.com/segmentio/kafka-go"
)

func Consume(ctx context.Context, reader *kafka.Reader, service *deliveryservice.Service) {
	for {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() == nil {
				log.Print(err)
			}
			return
		}

		var event models.DispatchRequested

		err = json.Unmarshal(message.Value, &event)

		if err != nil || event.ReminderID <= 0 {
			log.Printf("invalid message at offset %d", message.Offset)
		} else {
			log.Printf("received reminder %d", event.ReminderID)

			err = service.HandleEvent(ctx, event)
			if err != nil {
				log.Printf("reminder %d: %v", event.ReminderID, err)
				return
			}
		}

		err = reader.CommitMessages(ctx, message)
		if err != nil {
			log.Print(err)
			return
		}
	}
}