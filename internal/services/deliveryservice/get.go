package deliveryservice

import (
	"context"

	"remath/internal/models"
)

func (service *Service) Get(ctx context.Context, id int64) (models.Delivery, error) {
	if id <= 0 {
		return models.Delivery{}, models.ErrInvalid
	}

	return service.storage.GetDelivery(ctx, id)
}