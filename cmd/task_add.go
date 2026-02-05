package cmd

import (
	"fmt"

	"github.com/SachinDas246/pit/internal/task"
	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var taskAddCmd = &cobra.Command{
	Use:   "add <description>",
	Short: "Add a new task",
	Long:  `Add a new task to the current project.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get current project
		projectName, err := workspace.GetCurrentProject()
		if err != nil {
			return fmt.Errorf("no project checked out. Use 'pit checkout <project>' first")
		}

		// Join all args as description (allows multi-word descriptions)
		description := ""
		for i, arg := range args {
			if i > 0 {
				description += " "
			}
			description += arg
		}

		// Add task
		newTask, err := task.AddTaskToProject(projectName, description)
		if err != nil {
			return err
		}

		fmt.Printf("✓ Added task: %s\n", newTask.Description)
		fmt.Printf("  ID: %s\n", newTask.ID[:8]) // Show first 8 chars of UUID
		return nil
	},
}
