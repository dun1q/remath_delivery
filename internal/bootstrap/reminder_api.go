package bootstrap

import (
	"context"
	"log"

	"remath/internal/api/reminder_service_api"
	"remath/internal/pb/reminder_api"
	"remath/internal/services/reminderservice"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

func InitReminderAPI(ctx context.Context, service *reminderservice.Service) (*grpc.Server, *runtime.ServeMux) {
	api := reminder_service_api.NewReminderServiceAPI(service)

	server := grpc.NewServer()
	reminder_api.RegisterReminderServiceServer(server, api)

	gateway := runtime.NewServeMux(GatewayJSON)

	if err := reminder_api.RegisterReminderServiceHandlerServer(ctx, gateway, api); err != nil {
		log.Fatal(err)
	}

	return server, gateway
}