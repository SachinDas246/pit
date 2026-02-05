package cmd

import (
	"fmt"

	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var currentCmd = &cobra.Command{
	Use:   "current",
	Short: "Show current project",
	Long:  `Display the currently active project.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName, err := workspace.GetCurrentProject()
		if err != nil {
			fmt.Println("No project checked out")
			fmt.Println("Use 'pit checkout <project>' to switch to a project")
			return nil
		}

		fmt.Printf("Current project: %s\n", projectName)
		return nil
	},
}
