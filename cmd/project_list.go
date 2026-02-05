package cmd

import (
	"fmt"

	"github.com/SachinDas246/pit/internal/project"
	"github.com/SachinDas246/pit/internal/task"
	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all projects",
	Long:  `Display all available projects with task completion statistics.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projects, err := project.GetProjectList()
		if err != nil {
			return err
		}

		if len(projects) == 0 {
			fmt.Println("No projects found. Create one with 'pit project create <name>'")
			return nil
		}

		// Get current project
		currentProject, _ := workspace.GetCurrentProject()

		fmt.Println("Projects:")
		for _, p := range projects {
			// Get task statistics for this project
			tasks, err := task.LoadTasks(p.Name)
			totalTasks := 0
			completedTasks := 0
			
			if err == nil {
				totalTasks = len(tasks)
				for _, t := range tasks {
					if t.Status == "done" {
						completedTasks++
					}
				}
			}

			// Add current marker if this is the active project
			currentMarker := ""
			if p.Name == currentProject {
				currentMarker = " - current"
			}

			// Display project with task stats
			fmt.Printf("  • %s (%d/%d tasks)%s\n", p.Name, completedTasks, totalTasks, currentMarker)
		}

		return nil
	},
}
