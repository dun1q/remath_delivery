package deliveryservice

import (
	"context"
	"log"
	"time"

	"remath/internal/models"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (service *Service) HandleEvent(ctx context.Context, event models.DispatchRequested) error {
	id := event.ReminderID

	if id <= 0 {
		return models.ErrInvalid
	}

	exists, err := service.storage.DeliveryExists(ctx, id)
	if err != nil {
		return err
	}

	if exists {
		return nil
	}

	delivery := models.Delivery{
		ReminderID: id,
	}

	result, err := service.reminder.CheckDispatch(ctx, id)

	for status.Code(err) == codes.Unavailable ||
		status.Code(err) == codes.DeadlineExceeded {

		log.Printf("reminder %d: %v, retry in 5 seconds", id, err)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}

		result, err = service.reminder.CheckDispatch(ctx, id)
	}

	switch {
	case status.Code(err) == codes.NotFound:
		delivery.Status = "skipped"
		delivery.Reason = "reminder not found"

	case err != nil:
		return err

	case !result.Allowed:
		delivery.Status = "skipped"
		delivery.Reason = result.Reason

	default:
		err = service.mailer.Send(result.Email, id)

		if err != nil {
			delivery.Status = "failed"
			delivery.Reason = err.Error()
		} else {
			delivery.Status = "sent"
		}
	}

	err = service.storage.SaveDelivery(ctx, delivery)
	if err != nil {
		return err
	}

	log.Printf("reminder %d: %s", id, delivery.Status)

	return nil
}
