package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"remath/config"
	"remath/internal/bootstrap"
	"remath/internal/consumer/reminder_consumer"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	cfg, err := config.Load("delivery")
	if err != nil {
		log.Fatal(err)
	}

	storage := bootstrap.InitDeliveryStorage(cfg)
	defer storage.Pool.Close()

	conn := bootstrap.InitReminderConnection(cfg)
	defer conn.Close()

	service := bootstrap.InitDeliveryService(
		storage, conn, cfg.SMTPAddr,
	)

	server, gateway := bootstrap.InitDeliveryAPI(ctx, service)

	reader := bootstrap.InitConsumer(cfg)
	defer reader.Close()

	done := make(chan struct{})

	go func() {
		defer close(done)
		defer cancel()

		reminder_consumer.Consume(ctx, reader, service)
	}()

	bootstrap.AppRun(ctx, cfg, server, gateway, "delivery")

	cancel()
	<-done
}