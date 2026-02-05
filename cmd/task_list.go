package cmd

import (
	"fmt"

	"github.com/SachinDas246/pit/internal/task"
	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var taskListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Long:  `Display all tasks in the current project.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get current project
		projectName, err := workspace.GetCurrentProject()
		if err != nil {
			return fmt.Errorf("no project checked out. Use 'pit checkout <project>' first")
		}

		// Get tasks
		tasks, err := task.ListProjectTasks(projectName)
		if err != nil {
			return err
		}

		if len(tasks) == 0 {
			fmt.Printf("No tasks in project '%s'\n", projectName)
			fmt.Println("Add a task with 'pit task add <description>'")
			return nil
		}

		fmt.Printf("Tasks in '%s':\n", projectName)
		for i, t := range tasks {
			// Show short ID (first 8 chars)
			shortID := t.ID
			if len(shortID) > 8 {
				shortID = shortID[:8]
			}

			// Display task with status name
			fmt.Printf("  %d. [%s] [%s] %s\n", i+1, shortID, t.Status, t.Description)
		}

		// Summary - count tasks by status
		statusCounts := make(map[string]int)
		for _, t := range tasks {
			statusCounts[t.Status]++
		}

		fmt.Println()
		for status, count := range statusCounts {
			fmt.Printf("%d task(s) with status '%s'\n", count, status)
		}

		return nil
	},
}
