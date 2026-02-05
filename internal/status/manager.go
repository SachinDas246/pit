package status

import (
	"fmt"
	"strconv"
	"strings"
)

// ListStatuses returns all statuses for a project in order
func ListStatuses(projectName string) ([]*Status, error) {
	statuses, err := LoadStatuses(projectName)
	if err != nil {
		return nil, fmt.Errorf("failed to load statuses: %w", err)
	}

	return statuses, nil
}

// InsertStatus inserts a new status at the specified position
func InsertStatus(projectName, name string, position int) error {
	// Validate name
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("status name cannot be empty")
	}

	// Load existing statuses
	statuses, err := LoadStatuses(projectName)
	if err != nil {
		return err
	}

	// Check if status name already exists
	for _, s := range statuses {
		if s.Name == name {
			return fmt.Errorf("status '%s' already exists", name)
		}
	}

	// Validate position
	if position < 0 || position > len(statuses) {
		return fmt.Errorf("invalid position %d (must be between 0 and %d)", position, len(statuses))
	}

	// Create new status
	newStatus := NewStatus(name, position)

	// Insert at position and reorder
	newStatuses := make([]*Status, 0, len(statuses)+1)
	for i := 0; i < position; i++ {
		statuses[i].Order = i
		newStatuses = append(newStatuses, statuses[i])
	}
	newStatuses = append(newStatuses, newStatus)
	for i := position; i < len(statuses); i++ {
		statuses[i].Order = i + 1
		newStatuses = append(newStatuses, statuses[i])
	}

	// Save updated statuses
	return SaveStatuses(projectName, newStatuses)
}

// DeleteStatus deletes a status by name or index
// Note: Caller must validate that status is not in use before calling this
func DeleteStatus(projectName, identifier string) (*Status, error) {
	// Load existing statuses
	statuses, err := LoadStatuses(projectName)
	if err != nil {
		return nil, err
	}

	// Must have at least one status
	if len(statuses) <= 1 {
		return nil, fmt.Errorf("cannot delete the last status")
	}

	// Find status to delete (by name or index)
	var statusToDelete *Status
	var deleteIndex int

	// Try parsing as index first
	if idx, err := strconv.Atoi(identifier); err == nil {
		if idx < 0 || idx >= len(statuses) {
			return nil, fmt.Errorf("invalid index %d (must be between 0 and %d)", idx, len(statuses)-1)
		}
		deleteIndex = idx
		statusToDelete = statuses[idx]
	} else {
		// Search by name
		found := false
		for i, s := range statuses {
			if s.Name == identifier {
				deleteIndex = i
				statusToDelete = s
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("status '%s' not found", identifier)
		}
	}

	// Remove status and reorder
	newStatuses := make([]*Status, 0, len(statuses)-1)
	for i, s := range statuses {
		if i == deleteIndex {
			continue
		}
		if i > deleteIndex {
			s.Order = s.Order - 1
		}
		newStatuses = append(newStatuses, s)
	}

	// Save updated statuses
	if err := SaveStatuses(projectName, newStatuses); err != nil {
		return nil, err
	}

	return statusToDelete, nil
}

// GetStatusByName finds a status by name
func GetStatusByName(projectName, name string) (*Status, error) {
	statuses, err := LoadStatuses(projectName)
	if err != nil {
		return nil, err
	}

	for _, s := range statuses {
		if s.Name == name {
			return s, nil
		}
	}

	return nil, fmt.Errorf("status '%s' not found", name)
}

// GetDefaultStatus returns the default status name
func GetDefaultStatus(projectName string) (string, error) {
	statuses, err := LoadStatuses(projectName)
	if err != nil {
		return "", err
	}

	if len(statuses) == 0 {
		return "", fmt.Errorf("no statuses found for project")
	}

	// Find status with IsDefault flag
	for _, s := range statuses {
		if s.IsDefault {
			return s.Name, nil
		}
	}

	// Fallback to first status if no default is set
	return statuses[0].Name, nil
}

// SetDefaultStatus sets a status as the default (unsets others)
func SetDefaultStatus(projectName, identifier string) error {
	statuses, err := LoadStatuses(projectName)
	if err != nil {
		return err
	}

	// Find the status to set as default
	var targetStatus *Status
	
	// Try parsing as index first
	if idx, err := strconv.Atoi(identifier); err == nil {
		if idx < 0 || idx >= len(statuses) {
			return fmt.Errorf("invalid index %d (must be between 0 and %d)", idx, len(statuses)-1)
		}
		targetStatus = statuses[idx]
	} else {
		// Search by name
		for _, s := range statuses {
			if s.Name == identifier {
				targetStatus = s
				break
			}
		}
		if targetStatus == nil {
			return fmt.Errorf("status '%s' not found", identifier)
		}
	}

	// Unset all defaults and set the new one
	for _, s := range statuses {
		s.IsDefault = false
	}
	targetStatus.IsDefault = true

	// Save updated statuses
	return SaveStatuses(projectName, statuses)
}

// StatusExists checks if a status exists in a project
func StatusExists(projectName, statusName string) bool {
	_, err := GetStatusByName(projectName, statusName)
	return err == nil
}
