package fileutil

import (
	"os"
	"path/filepath"
)

// EnsureDir creates a directory if it doesn't exist
func EnsureDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// FileExists checks if a file exists
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// GetHomeDir returns the user's home directory
func GetHomeDir() (string, error) {
	return os.UserHomeDir()
}

// GetPitDir returns the ~/.pit/ directory path
func GetPitDir() (string, error) {
	home, err := GetHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".pit"), nil
}

// GetProjectsDir returns the ~/.pit/projects/ directory path
func GetProjectsDir() (string, error) {
	pitDir, err := GetPitDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(pitDir, "projects"), nil
}

// GetTasksDir returns the ~/.pit/tasks/ directory path
func GetTasksDir() (string, error) {
	pitDir, err := GetPitDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(pitDir, "tasks"), nil
}
