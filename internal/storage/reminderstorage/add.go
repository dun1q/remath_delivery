package reminderstorage

import (
	"context"

	"remath/internal/models"
)

func (storage Storage) SaveReminder(ctx context.Context, input models.ReminderInput) (models.Reminder, error) {
	reminder := models.Reminder{
		StudentID: input.StudentID,
		Email:     input.Email,
		DueAt:     input.DueAt,
	}

	const addReminder = `
		INSERT INTO reminders (student_id, email, due_at)
		VALUES ($1, $2, $3)
		RETURNING id, status, created_at`

	err := storage.Pool.QueryRow(ctx, addReminder,
		input.StudentID, input.Email, input.DueAt).
		Scan(&reminder.ID, &reminder.Status, &reminder.CreatedAt)

	if err != nil {
		return models.Reminder{}, err
	}

	return reminder, nil
}