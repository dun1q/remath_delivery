package reminder_service_api

import (
	"context"

	"remath/internal/api"
	"remath/internal/pb/reminder_api"
)

func (handler *ReminderServiceAPI) CheckDispatch(ctx context.Context, request *reminder_api.CheckDispatchRequest) (*reminder_api.CheckDispatchResponse, error) {
	result, err := handler.service.CheckDispatch(
		ctx,
		request.GetReminderId(),
	)

	if err != nil {
		return nil, api.Error(err)
	}

	return &reminder_api.CheckDispatchResponse{
		Allowed: result.Allowed,
		Email:   result.Email,
		Reason:  result.Reason,
	}, nil
}