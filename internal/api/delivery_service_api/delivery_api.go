package delivery_service_api

import (
	"remath/internal/pb/delivery_api"
	"remath/internal/services/deliveryservice"
)

type DeliveryServiceAPI struct {
	delivery_api.UnimplementedDeliveryServiceServer
	service *deliveryservice.Service
}

func NewDeliveryServiceAPI(service *deliveryservice.Service) *DeliveryServiceAPI {
	return &DeliveryServiceAPI{service: service}
}