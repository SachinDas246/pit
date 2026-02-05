package cmd

import (
	"fmt"
	"strconv"

	"github.com/SachinDas246/pit/internal/status"
	"github.com/SachinDas246/pit/internal/workspace"
	"github.com/spf13/cobra"
)

var statusInsertCmd = &cobra.Command{
	Use:   "insert <name> <position>",
	Short: "Insert a new status",
	Long:  `Insert a new status at the specified position. Existing statuses at or after this position will be shifted.`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get current project
		projectName, err := workspace.GetCurrentProject()
		if err != nil {
			return fmt.Errorf("no project checked out. Use 'pit checkout <project>' first")
		}

		statusName := args[0]
		position, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid position '%s': must be a number", args[1])
		}

		// Insert status
		if err := status.InsertStatus(projectName, statusName, position); err != nil {
			return err
		}

		fmt.Printf("✓ Inserted status '%s' at position %d\n", statusName, position)
		return nil
	},
}
