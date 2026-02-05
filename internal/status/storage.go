package status

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/SachinDas246/pit/pkg/fileutil"
)

// LoadStatuses loads all statuses for a project
func LoadStatuses(projectName string) ([]*Status, error) {
	statusesDir, err := getStatusesDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get statuses directory: %w", err)
	}

	filePath := filepath.Join(statusesDir, projectName+".json")
	if !fileutil.FileExists(filePath) {
		// Return default statuses if file doesn't exist
		return DefaultStatuses(), nil
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read statuses file: %w", err)
	}

	var statusList StatusList
	if err := json.Unmarshal(data, &statusList); err != nil {
		return nil, fmt.Errorf("failed to unmarshal statuses: %w", err)
	}

	return statusList.Statuses, nil
}

// SaveStatuses saves all statuses for a project
func SaveStatuses(projectName string, statuses []*Status) error {
	statusesDir, err := getStatusesDir()
	if err != nil {
		return fmt.Errorf("failed to get statuses directory: %w", err)
	}

	if err := fileutil.EnsureDir(statusesDir); err != nil {
		return fmt.Errorf("failed to create statuses directory: %w", err)
	}

	statusList := StatusList{Statuses: statuses}
	data, err := json.MarshalIndent(statusList, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal statuses: %w", err)
	}

	filePath := filepath.Join(statusesDir, projectName+".json")
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write statuses file: %w", err)
	}

	return nil
}

// InitializeDefaultStatuses creates default statuses for a new project
func InitializeDefaultStatuses(projectName string) error {
	return SaveStatuses(projectName, DefaultStatuses())
}

// getStatusesDir returns the ~/.pit/statuses/ directory path
func getStatusesDir() (string, error) {
	pitDir, err := fileutil.GetPitDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(pitDir, "statuses"), nil
}
