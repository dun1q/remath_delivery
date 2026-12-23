package bootstrap

import (
	"remath/internal/clients/mailclient"
	"remath/internal/clients/reminderclient"
	"remath/internal/pb/reminder_api"
	"remath/internal/services/deliveryservice"
	"remath/internal/storage/deliverystorage"

	"google.golang.org/grpc"
)

func InitDeliveryService(storage *deliverystorage.Storage, conn *grpc.ClientConn, smtpAddr string) *deliveryservice.Service {
	reminder := reminderclient.Client{
		RPC: reminder_api.NewReminderServiceClient(conn),
	}

	mailer := mailclient.Client{
		Addr: smtpAddr,
	}

	return deliveryservice.New(storage, reminder, mailer)
}