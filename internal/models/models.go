package models

import (
	"errors"
	"time"
)

var (
	ErrInvalid          = errors.New("invalid input")
	ErrNotFound         = errors.New("reminder not found")
	ErrConflict         = errors.New("reminder cannot be cancelled")
	ErrDeliveryNotFound = errors.New("delivery result not found")
)

type Reminder struct {
	ID        int64
	StudentID int64
	Email     string
	DueAt     time.Time
	Status    string
	CreatedAt time.Time
}

type ReminderInput struct {
	StudentID int64
	Email     string
	DueAt     time.Time
}

type NotificationSettings struct {
	StudentID int64
	Enabled   bool
}

type Delivery struct {
	ReminderID int64
	Status     string
	Reason     string
	CreatedAt  time.Time
}

type DispatchResult struct {
	Allowed bool
	Email   string
	Reason  string
}

type DispatchRequested struct {
	ReminderID int64 `json:"reminder_id"`
}