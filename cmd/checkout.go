package cmd

import (
	"fmt"

	"github.com/SachinDas246/pit/internal/project"
	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var checkoutCmd = &cobra.Command{
	Use:   "checkout <project-name>",
	Short: "Switch to a project",
	Long:  `Set the active project context.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]

		// Verify project exists
		if !project.ProjectExists(projectName) {
			return fmt.Errorf("project '%s' not found", projectName)
		}

		// Set current project
		if err := workspace.SetCurrentProject(projectName); err != nil {
			return err
		}

		fmt.Printf("✓ Switched to project '%s'\n", projectName)
		return nil
	},
}
