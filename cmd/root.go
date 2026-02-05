package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pit",
	Short: "PIT - A Git-like terminal project and task manager",
	Long: `PIT is a terminal-based project management CLI tool inspired by Git's 
command design and workflow. It allows you to manage multiple projects, 
switch between them, and manage tasks within each project.`,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Add subcommands
	rootCmd.AddCommand(projectCmd)
	rootCmd.AddCommand(checkoutCmd)
	rootCmd.AddCommand(currentCmd)
	rootCmd.AddCommand(taskCmd)
	rootCmd.AddCommand(statusCmd)
}
