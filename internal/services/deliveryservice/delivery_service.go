package deliveryservice

import (
	"context"

	"remath/internal/models"
)

type Storage interface {
	SaveDelivery(context.Context, models.Delivery) error
	DeliveryExists(context.Context, int64) (bool, error)
	GetDelivery(context.Context, int64) (models.Delivery, error)
}

type Reminder interface {
	CheckDispatch(context.Context, int64) (models.DispatchResult, error)
}

type Mailer interface {
	Send(string, int64) error
}

type Service struct {
	storage  Storage
	reminder Reminder
	mailer   Mailer
}

func New(storage Storage, reminder Reminder, mailer Mailer) *Service {
	return &Service{
		storage:  storage,
		reminder: reminder,
		mailer:   mailer,
	}
}