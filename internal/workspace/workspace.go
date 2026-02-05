package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SachinDas246/pit/pkg/fileutil"
)

const currentProjectFile = "current_project"

// SetCurrentProject sets the active project
func SetCurrentProject(projectName string) error {
	pitDir, err := fileutil.GetPitDir()
	if err != nil {
		return fmt.Errorf("failed to get pit directory: %w", err)
	}

	if err := fileutil.EnsureDir(pitDir); err != nil {
		return fmt.Errorf("failed to create pit directory: %w", err)
	}

	filePath := filepath.Join(pitDir, currentProjectFile)
	if err := os.WriteFile(filePath, []byte(projectName), 0644); err != nil {
		return fmt.Errorf("failed to write current project: %w", err)
	}

	return nil
}

// GetCurrentProject returns the active project name
func GetCurrentProject() (string, error) {
	pitDir, err := fileutil.GetPitDir()
	if err != nil {
		return "", fmt.Errorf("failed to get pit directory: %w", err)
	}

	filePath := filepath.Join(pitDir, currentProjectFile)
	if !fileutil.FileExists(filePath) {
		return "", fmt.Errorf("no project checked out")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read current project: %w", err)
	}

	projectName := strings.TrimSpace(string(data))
	if projectName == "" {
		return "", fmt.Errorf("no project checked out")
	}

	return projectName, nil
}

// ClearCurrentProject removes the current project
func ClearCurrentProject() error {
	pitDir, err := fileutil.GetPitDir()
	if err != nil {
		return fmt.Errorf("failed to get pit directory: %w", err)
	}

	filePath := filepath.Join(pitDir, currentProjectFile)
	if !fileutil.FileExists(filePath) {
		return nil // Already cleared
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to clear current project: %w", err)
	}

	return nil
}

// HasCurrentProject checks if there is an active project
func HasCurrentProject() bool {
	_, err := GetCurrentProject()
	return err == nil
}
