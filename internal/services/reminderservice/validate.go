package reminderservice

import (
	"net/mail"
	"time"

	"remath/internal/models"
)

func validateReminder(input models.ReminderInput) error {
	if input.StudentID <= 0 {
		return models.ErrInvalid
	}

	address, err := mail.ParseAddress(input.Email)
	if err != nil || address.Address != input.Email {
		return models.ErrInvalid
	}

	if !input.DueAt.After(time.Now()) {
		return models.ErrInvalid
	}

	return nil
}