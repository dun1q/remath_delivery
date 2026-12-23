package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"remath/config"
	"remath/internal/bootstrap"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	cfg, err := config.Load("reminder")
	if err != nil {
		log.Fatal(err)
	}

	storage := bootstrap.InitReminderStorage(cfg)
	defer storage.Pool.Close()

	cache := bootstrap.InitRedisStorage(cfg)
	defer cache.Client.Close()

	writer := bootstrap.InitProducer(cfg)
	defer writer.Close()

	service := bootstrap.InitReminderService(storage, cache, writer)

	done := make(chan struct{})

	go func() {
		defer close(done)
		service.RunDispatcher(ctx)
	}()

	server, gateway := bootstrap.InitReminderAPI(ctx, service)

	bootstrap.AppRun(ctx, cfg, server, gateway, "reminder")

	cancel()
	<-done
}