package delivery_service_api

import (
	"context"

	"remath/internal/api"
	"remath/internal/pb/delivery_api"
)

func (handler *DeliveryServiceAPI) GetDelivery(ctx context.Context, request *delivery_api.GetDeliveryRequest) (*delivery_api.Delivery, error) {
	delivery, err := handler.service.Get(ctx, request.GetId())

	if err != nil {
		return nil, api.Error(err)
	}

	return deliveryResponse(delivery), nil
}