package cmd

import (
	"fmt"

	"github.com/SachinDas246/pit/internal/project"
	"github.com/spf13/cobra"
)

var projectCreateCmd = &cobra.Command{
	Use:   "create <project-name>",
	Short: "Create a new project",
	Long:  `Create a new project with the specified name.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]

		if err := project.CreateProject(projectName); err != nil {
			return err
		}

		fmt.Printf("✓ Created project '%s'\n", projectName)
		return nil
	},
}
