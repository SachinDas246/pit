package cmd

import (
	"fmt"
	"strconv"

	"github.com/SachinDas246/pit/internal/status"
	"github.com/SachinDas246/pit/internal/task"
	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var taskSetCmd = &cobra.Command{
	Use:   "set <task-id> <status-name-or-index>",
	Short: "Set task status",
	Long:  `Set a task's status using status name or index.`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get current project
		projectName, err := workspace.GetCurrentProject()
		if err != nil {
			return fmt.Errorf("no project checked out. Use 'pit checkout <project>' first")
		}

		taskID := args[0]
		statusIdentifier := args[1]

		// Get statuses to resolve name or index
		statuses, err := status.ListStatuses(projectName)
		if err != nil {
			return err
		}

		// Determine status name from identifier (name or index)
		var statusName string
		
		// Try parsing as index first
		if idx, err := strconv.Atoi(statusIdentifier); err == nil {
			// It's an index
			if idx < 0 || idx >= len(statuses) {
				return fmt.Errorf("invalid status index %d (must be between 0 and %d)", idx, len(statuses)-1)
			}
			statusName = statuses[idx].Name
		} else {
			// It's a name - verify it exists
			found := false
			for _, s := range statuses {
				if s.Name == statusIdentifier {
					statusName = statusIdentifier
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("status '%s' not found", statusIdentifier)
			}
		}

		// Find task by full or partial ID
		tasks, err := task.ListProjectTasks(projectName)
		if err != nil {
			return err
		}

		var matchedTaskID string
		for _, t := range tasks {
			if t.ID == taskID || (len(t.ID) >= len(taskID) && t.ID[:len(taskID)] == taskID) {
				matchedTaskID = t.ID
				break
			}
		}

		if matchedTaskID == "" {
			return fmt.Errorf("task with ID '%s' not found", taskID)
		}

		// Set task status
		if err := task.SetTaskStatus(projectName, matchedTaskID, statusName); err != nil {
			return err
		}

		fmt.Printf("✓ Set task status to '%s'\n", statusName)
		return nil
	},
}
