package reminderservice

import (
	"context"
	"log"
	"time"
)

func (service *Service) RunDispatcher(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			service.dispatchDue(ctx)
		}
	}
}

func (service *Service) dispatchDue(ctx context.Context) {
	ids, err := service.storage.GetDueIDs(ctx)
	if err != nil {
		log.Printf("get due reminders: %v", err)
		return
	}

	for _, id := range ids {
		if ctx.Err() != nil {
			return
		}

		err = service.producer.SendDispatchRequested(ctx, id)
		if err != nil {
			log.Printf("publish reminder %d: %v", id, err)
			return
		}

		err = service.storage.MarkDispatched(ctx, id)
		if err != nil {
			log.Printf("mark reminder %d: %v", id, err)
			return
		}

		log.Printf("published reminder %d", id)
	}
}