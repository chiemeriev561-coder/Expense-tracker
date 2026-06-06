package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	dbPathFlag string
)

// RootCmd represents the base command when called without any subcommands
var RootCmd = &cobra.Command{
	Use:   "expense-tracker",
	Short: "A premium terminal-based Expense Tracker CLI",
	Long: `An elegant command-line interface for tracking expenses.
Manage your personal budget, view spending analytics, and structure your finance directly from the terminal.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := RootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	RootCmd.PersistentFlags().StringVar(&dbPathFlag, "db-path", "", "Path to the JSON database file (defaults to ~/.config/expense-tracker/expenses.json)")
}

// GetDBPath returns the resolved database path.
func GetDBPath() (string, error) {
	// We call our storage resolver with the CLI flag override
	// Since we want to resolve it inside command executions
	return dbPathFlag, nil
}
