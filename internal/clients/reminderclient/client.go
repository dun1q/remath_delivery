package reminderclient

import (
	"context"
	"time"

	"remath/internal/models"
	"remath/internal/pb/reminder_api"
)

type Client struct {
	RPC reminder_api.ReminderServiceClient
}

func (client Client) CheckDispatch(ctx context.Context, id int64) (models.DispatchResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	response, err := client.RPC.CheckDispatch(
		ctx,
		&reminder_api.CheckDispatchRequest{
			ReminderId: id,
		},
	)

	if err != nil {
		return models.DispatchResult{}, err
	}

	return models.DispatchResult{
		Allowed: response.Allowed,
		Email:   response.Email,
		Reason:  response.Reason,
	}, nil
}