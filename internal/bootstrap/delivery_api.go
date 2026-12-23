package bootstrap

import (
	"context"
	"log"

	"remath/internal/api/delivery_service_api"
	"remath/internal/pb/delivery_api"
	"remath/internal/services/deliveryservice"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

func InitDeliveryAPI(ctx context.Context, service *deliveryservice.Service) (*grpc.Server, *runtime.ServeMux) {
	api := delivery_service_api.NewDeliveryServiceAPI(service)

	server := grpc.NewServer()
	delivery_api.RegisterDeliveryServiceServer(server, api)

	gateway := runtime.NewServeMux(GatewayJSON)

	if err := delivery_api.RegisterDeliveryServiceHandlerServer(ctx, gateway, api); err != nil {
		log.Fatal(err)
	}

	return server, gateway
}