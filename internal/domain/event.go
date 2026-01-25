package domain

import "github.com/google/uuid"

// ProgressEvent представляет событие прогресса выполнения задачи
type ProgressEvent struct {
	TaskID       uuid.UUID  `json:"task_id"`
	Status       TaskStatus `json:"status"`
	Progress     float64    `json:"progress"`
	Message      string     `json:"message,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
}

// EventType представляет тип события
type EventType string

const (
	EventTypeProgress  EventType = "progress"
	EventTypeComplete  EventType = "complete"
	EventTypeError     EventType = "error"
	EventTypeCancelled EventType = "cancelled"
)
