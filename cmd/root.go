package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"expense-tracker/pkg/storage"

	"github.com/spf13/cobra"
)

var (
	dbPathFlag string
)

// RootCmd represents the base command when called without any subcommands.
var RootCmd = &cobra.Command{
	Use:   "expense-tracker",
	Short: "A premium terminal-based Expense Tracker CLI",
	Long: `An elegant command-line interface for tracking expenses.

Quick examples:
  expense-tracker add -a 12.50 -c Food --description "Lunch"
  expense-tracker list --month 2026-07
  expense-tracker summary --category Food
  expense-tracker delete 3`,
	SilenceUsage: true,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := RootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	RootCmd.PersistentFlags().StringVar(
		&dbPathFlag,
		"db-path",
		"",
		"Path to the JSON database file (defaults to ~/.config/expense-tracker/expenses.json)",
	)
}

// GetDBPath returns the resolved database path.
func GetDBPath() (string, error) {
	return storage.GetDatabasePath(dbPathFlag)
}

// normalizeFilters trims filter values and validates month format.
func normalizeFilters(category, month string) (string, string, error) {
	category = strings.TrimSpace(category)
	month = strings.TrimSpace(month)

	if month != "" {
		if _, err := time.Parse("2006-01", month); err != nil {
			return "", "", fmt.Errorf("invalid month %q: expected YYYY-MM, e.g. 2026-07", month)
		}
	}

	return category, month, nil
}
