package task

import (
	"time"

	"github.com/google/uuid"
)

// Task represents a task in PIT
type Task struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// NewTask creates a new task with the given status
func NewTask(description, status string) *Task {
	return &Task{
		ID:          uuid.New().String(),
		Description: description,
		Status:      status,
		CreatedAt:   time.Now(),
	}
}
