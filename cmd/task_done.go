package cmd

import (
	"fmt"

	"github.com/SachinDas246/pit/internal/task"
	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var taskDoneCmd = &cobra.Command{
	Use:   "done <task-id>",
	Short: "Mark a task as completed",
	Long:  `Mark a task as completed using its ID (or short ID).`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get current project
		projectName, err := workspace.GetCurrentProject()
		if err != nil {
			return fmt.Errorf("no project checked out. Use 'pit checkout <project>' first")
		}

		taskID := args[0]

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

		// Complete task
		if err := task.CompleteTask(projectName, matchedTaskID); err != nil {
			return err
		}

		fmt.Printf("✓ Marked task as completed\n")
		return nil
	},
}
