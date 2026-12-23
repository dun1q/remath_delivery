package api

import (
	"errors"
	"log"

	"remath/internal/models"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Error(err error) error {
	switch {
	case errors.Is(err, models.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, models.ErrNotFound),
		errors.Is(err, models.ErrDeliveryNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, models.ErrConflict):
		return status.Error(codes.Aborted, err.Error())

	default:
		log.Printf("request failed: %v", err)
		return status.Error(codes.Internal, "internal server error")
	}
}