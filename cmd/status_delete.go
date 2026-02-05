package cmd

import (
	"fmt"
	"strings"

	"github.com/SachinDas246/pit/internal/status"
	"github.com/SachinDas246/pit/internal/task"
	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var statusDeleteCmd = &cobra.Command{
	Use:   "delete <name-or-index>",
	Short: "Delete a status",
	Long:  `Delete a status by name or index. Cannot delete if tasks are using this status.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get current project
		projectName, err := workspace.GetCurrentProject()
		if err != nil {
			return fmt.Errorf("no project checked out. Use 'pit checkout <project>' first")
		}

		identifier := args[0]

		// First, check if any tasks are using this status
		// We need to get the status name first
		statuses, err := status.ListStatuses(projectName)
		if err != nil {
			return err
		}

		// Find the status to delete
		var statusToCheck string
		for _, s := range statuses {
			if s.Name == identifier || fmt.Sprintf("%d", s.Order) == identifier {
				statusToCheck = s.Name
				break
			}
		}

		if statusToCheck != "" {
			// Check if this is the default status
			for _, s := range statuses {
				if s.Name == statusToCheck && s.IsDefault {
					fmt.Printf("⚠ Warning: '%s' is the default status for new tasks\n", statusToCheck)
					break
				}
			}

			// Check if tasks are using this status
			tasks, err := task.LoadTasks(projectName)
			if err != nil {
				return err
			}

			var usingTasks []string
			for _, t := range tasks {
				if t.Status == statusToCheck {
					shortID := t.ID
					if len(shortID) > 8 {
						shortID = shortID[:8]
					}
					usingTasks = append(usingTasks, fmt.Sprintf("%s (%s)", shortID, t.Description))
				}
			}

			if len(usingTasks) > 0 {
				return fmt.Errorf("status '%s' is in use by %d task(s):\n  - %s\nCannot delete without changing these tasks first",
					statusToCheck, len(usingTasks), strings.Join(usingTasks, "\n  - "))
			}
		}

		// Delete status
		deletedStatus, err := status.DeleteStatus(projectName, identifier)
		if err != nil {
			return err
		}

		fmt.Printf("✓ Deleted status '%s'\n", deletedStatus.Name)
		return nil
	},
}
