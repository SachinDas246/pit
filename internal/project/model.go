package project

import (
	"time"

	"github.com/google/uuid"
)

// Project represents a project in PIT
type Project struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// NewProject creates a new project with generated ID and timestamp
func NewProject(name string) *Project {
	return &Project{
		ID:        uuid.New().String(),
		Name:      name,
		CreatedAt: time.Now(),
	}
}
