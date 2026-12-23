package bootstrap

import (
	"log"

	"remath/config"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitReminderConnection(cfg config.Config) *grpc.ClientConn {
	conn, err := grpc.NewClient(
		cfg.ReminderGRPCAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		log.Fatal(err)
	}

	return conn
}