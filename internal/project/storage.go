package project

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/SachinDas246/pit/pkg/fileutil"
)

// SaveProject saves a project to disk
func SaveProject(p *Project) error {
	projectsDir, err := fileutil.GetProjectsDir()
	if err != nil {
		return fmt.Errorf("failed to get projects directory: %w", err)
	}

	if err := fileutil.EnsureDir(projectsDir); err != nil {
		return fmt.Errorf("failed to create projects directory: %w", err)
	}

	filePath := filepath.Join(projectsDir, p.Name+".json")
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal project: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write project file: %w", err)
	}

	return nil
}

// LoadProject loads a project from disk by name
func LoadProject(name string) (*Project, error) {
	projectsDir, err := fileutil.GetProjectsDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get projects directory: %w", err)
	}

	filePath := filepath.Join(projectsDir, name+".json")
	if !fileutil.FileExists(filePath) {
		return nil, fmt.Errorf("project '%s' not found", name)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read project file: %w", err)
	}

	var project Project
	if err := json.Unmarshal(data, &project); err != nil {
		return nil, fmt.Errorf("failed to unmarshal project: %w", err)
	}

	return &project, nil
}

// ListProjects returns all projects
func ListProjects() ([]*Project, error) {
	projectsDir, err := fileutil.GetProjectsDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get projects directory: %w", err)
	}

	if !fileutil.FileExists(projectsDir) {
		return []*Project{}, nil
	}

	entries, err := os.ReadDir(projectsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read projects directory: %w", err)
	}

	var projects []*Project
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		name := entry.Name()[:len(entry.Name())-5] // Remove .json extension
		project, err := LoadProject(name)
		if err != nil {
			continue // Skip invalid projects
		}
		projects = append(projects, project)
	}

	return projects, nil
}

// DeleteProject removes a project from disk
func DeleteProject(name string) error {
	projectsDir, err := fileutil.GetProjectsDir()
	if err != nil {
		return fmt.Errorf("failed to get projects directory: %w", err)
	}

	filePath := filepath.Join(projectsDir, name+".json")
	if !fileutil.FileExists(filePath) {
		return fmt.Errorf("project '%s' not found", name)
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete project file: %w", err)
	}

	return nil
}

// ProjectExists checks if a project exists
func ProjectExists(name string) bool {
	projectsDir, err := fileutil.GetProjectsDir()
	if err != nil {
		return false
	}

	filePath := filepath.Join(projectsDir, name+".json")
	return fileutil.FileExists(filePath)
}
