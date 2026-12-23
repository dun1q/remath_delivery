package delivery_service_api

import (
	"remath/internal/models"
	"remath/internal/pb/delivery_api"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func deliveryResponse(delivery models.Delivery) *delivery_api.Delivery {
	return &delivery_api.Delivery{
		ReminderId: delivery.ReminderID,
		Status:     delivery.Status,
		Reason:     delivery.Reason,
		CreatedAt:  timestamppb.New(delivery.CreatedAt),
	}
}