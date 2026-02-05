package cmd

import (
	"fmt"

	"github.com/SachinDas246/pit/internal/status"
	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var statusListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all statuses",
	Long:  `Display all statuses in the current project with their order.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get current project
		projectName, err := workspace.GetCurrentProject()
		if err != nil {
			return fmt.Errorf("no project checked out. Use 'pit checkout <project>' first")
		}

		// Get statuses
		statuses, err := status.ListStatuses(projectName)
		if err != nil {
			return err
		}

		if len(statuses) == 0 {
			fmt.Printf("No statuses in project '%s'\n", projectName)
			return nil
		}

		fmt.Printf("Statuses in '%s':\n", projectName)
		for _, s := range statuses {
			defaultMarker := ""
			if s.IsDefault {
				defaultMarker = " (default)"
			}
			fmt.Printf("  %d. %s%s\n", s.Order, s.Name, defaultMarker)
		}

		return nil
	},
}
