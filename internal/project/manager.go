package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SachinDas246/pit/internal/status"
)

// CreateProject creates a new project
func CreateProject(name string) error {
	// Validate name
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("project name cannot be empty")
	}

	// Check if project already exists
	if ProjectExists(name) {
		return fmt.Errorf("project '%s' already exists", name)
	}

	// Create and save project
	project := NewProject(name)
	if err := SaveProject(project); err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}

	// Initialize default statuses for the project
	if err := status.InitializeDefaultStatuses(name); err != nil {
		return fmt.Errorf("failed to initialize statuses: %w", err)
	}

	return nil
}

// GetProjectList returns all projects
func GetProjectList() ([]*Project, error) {
	projects, err := ListProjects()
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}
	return projects, nil
}

// GetProject retrieves a specific project by name
func GetProject(name string) (*Project, error) {
	project, err := LoadProject(name)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	return project, nil
}

// RemoveProject deletes a project and its tasks and statuses
func RemoveProject(name string) error {
	if !ProjectExists(name) {
		return fmt.Errorf("project '%s' not found", name)
	}

	// Delete project file
	if err := DeleteProject(name); err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	// Delete associated tasks file
	tasksDir, err := getTasksDir()
	if err == nil {
		taskFilePath := filepath.Join(tasksDir, name+".json")
		if fileExists(taskFilePath) {
			os.Remove(taskFilePath) // Ignore error if file doesn't exist
		}
	}

	// Delete associated statuses file
	statusesDir, err := getStatusesDir()
	if err == nil {
		statusFilePath := filepath.Join(statusesDir, name+".json")
		if fileExists(statusFilePath) {
			os.Remove(statusFilePath) // Ignore error if file doesn't exist
		}
	}

	return nil
}

// Helper functions to get directories
func getTasksDir() (string, error) {
	pitDir, err := getPitDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(pitDir, "tasks"), nil
}

func getStatusesDir() (string, error) {
	pitDir, err := getPitDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(pitDir, "statuses"), nil
}

func getPitDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".pit"), nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}
