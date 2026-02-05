package cmd

import (
	"fmt"
	"strconv"

	"github.com/SachinDas246/pit/internal/status"
	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var statusSetDefaultCmd = &cobra.Command{
	Use:   "set-default <name-or-index>",
	Short: "Set default status",
	Long:  `Set a status as the default for new tasks. New tasks will automatically get this status.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get current project
		projectName, err := workspace.GetCurrentProject()
		if err != nil {
			return fmt.Errorf("no project checked out. Use 'pit checkout <project>' first")
		}

		identifier := args[0]

		// Get statuses to show the name
		statuses, err := status.ListStatuses(projectName)
		if err != nil {
			return err
		}

		// Find status name for display
		var statusName string
		if idx, err := strconv.Atoi(identifier); err == nil {
			if idx >= 0 && idx < len(statuses) {
				statusName = statuses[idx].Name
			}
		} else {
			statusName = identifier
		}

		// Set default status
		if err := status.SetDefaultStatus(projectName, identifier); err != nil {
			return err
		}

		fmt.Printf("✓ Set '%s' as default status for new tasks\n", statusName)
		return nil
	},
}
