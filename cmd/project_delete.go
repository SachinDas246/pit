package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/SachinDas246/pit/internal/project"
	"github.com/spf13/cobra"
)

var (
	forceDelete bool
)

var projectDeleteCmd = &cobra.Command{
	Use:   "delete <project-name>",
	Short: "Delete a project",
	Long:  `Delete a project and all its associated data (tasks, statuses). Requires confirmation unless -y flag is used.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]

		// Check if project exists
		if !project.ProjectExists(projectName) {
			return fmt.Errorf("project '%s' not found", projectName)
		}

		// Ask for confirmation unless -y flag is used
		if !forceDelete {
			fmt.Printf("Are you sure you want to delete project '%s'? This will delete all tasks and statuses. (y/N): ", projectName)
			
			reader := bufio.NewReader(os.Stdin)
			response, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("failed to read input: %w", err)
			}

			response = strings.TrimSpace(strings.ToLower(response))
			if response != "y" && response != "yes" {
				fmt.Println("Deletion cancelled")
				return nil
			}
		}

		// Delete the project
		if err := project.RemoveProject(projectName); err != nil {
			return err
		}

		fmt.Printf("✓ Deleted project '%s'\n", projectName)
		return nil
	},
}

func init() {
	projectDeleteCmd.Flags().BoolVarP(&forceDelete, "yes", "y", false, "Skip confirmation prompt")
}
