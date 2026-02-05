package task

import (
	"fmt"
	"strings"
	"time"

	"github.com/SachinDas246/pit/internal/project"
	"github.com/SachinDas246/pit/internal/status"
)

// AddTaskToProject adds a new task to a project
func AddTaskToProject(projectName, description string) (*Task, error) {
	// Validate description
	description = strings.TrimSpace(description)
	if description == "" {
		return nil, fmt.Errorf("task description cannot be empty")
	}

	// Verify project exists
	if !project.ProjectExists(projectName) {
		return nil, fmt.Errorf("project '%s' not found", projectName)
	}

	// Get default status (first status in the list)
	defaultStatus, err := status.GetDefaultStatus(projectName)
	if err != nil {
		return nil, fmt.Errorf("failed to get default status: %w", err)
	}

	// Create and add task
	task := NewTask(description, defaultStatus)
	if err := AddTask(projectName, task); err != nil {
		return nil, fmt.Errorf("failed to add task: %w", err)
	}

	return task, nil
}

// ListProjectTasks returns all tasks for a project
func ListProjectTasks(projectName string) ([]*Task, error) {
	// Verify project exists
	if !project.ProjectExists(projectName) {
		return nil, fmt.Errorf("project '%s' not found", projectName)
	}

	tasks, err := LoadTasks(projectName)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}

	return tasks, nil
}

// SetTaskStatus changes a task's status
func SetTaskStatus(projectName, taskID, newStatus string) error {
	// Verify project exists
	if !project.ProjectExists(projectName) {
		return fmt.Errorf("project '%s' not found", projectName)
	}

	// Find and update task
	task, err := FindTaskByID(projectName, taskID)
	if err != nil {
		return err
	}

	// Set new status
	task.Status = newStatus

	// Update CompletedAt if status is "done"
	if newStatus == "done" {
		now := time.Now()
		task.CompletedAt = &now
	} else {
		// Clear CompletedAt if moving away from done
		task.CompletedAt = nil
	}

	if err := UpdateTask(projectName, task); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	return nil
}

// CompleteTask marks a task as completed (legacy - calls SetTaskStatus)
func CompleteTask(projectName, taskID string) error {
	return SetTaskStatus(projectName, taskID, "done")
}

// RemoveTask deletes a task from a project
func RemoveTask(projectName, taskID string) error {
	// Verify project exists
	if !project.ProjectExists(projectName) {
		return fmt.Errorf("project '%s' not found", projectName)
	}

	if err := DeleteTask(projectName, taskID); err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	return nil
}
