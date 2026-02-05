package cmd

import (
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Manage statuses",
	Long:  `List, insert, and delete statuses in the current project.`,
}

func init() {
	statusCmd.AddCommand(statusListCmd)
	statusCmd.AddCommand(statusInsertCmd)
	statusCmd.AddCommand(statusDeleteCmd)
	statusCmd.AddCommand(statusSetDefaultCmd)
}
