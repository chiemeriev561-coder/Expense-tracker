package cmd

import (
	"fmt"
	"os"
	"sort"
	"strconv"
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

// sortExpensesForDisplay orders expenses newest-first with ID as deterministic tie-breaker.
func sortExpensesForDisplay(expenses []storage.Expense) {
	sort.Slice(expenses, func(i, j int) bool {
		if expenses[i].Date.Equal(expenses[j].Date) {
			return expenses[i].ID < expenses[j].ID
		}
		return expenses[i].Date.After(expenses[j].Date)
	})
}

// resolveExpenseTarget resolves target as either a 1-based list index in filtered
// or an expense ID in expenses.
func resolveExpenseTarget(expenses, filtered []storage.Expense, target string) (string, int, error) {
	findByID := func(id string) (bool, int) {
		found := false
		for _, e := range expenses {
			if e.ID == id {
				found = true
				break
			}
		}
		if !found {
			return false, 0
		}
		for i, e := range filtered {
			if e.ID == id {
				return true, i + 1
			}
		}
		return true, 0
	}

	if n, convErr := strconv.Atoi(target); convErr == nil && strconv.Itoa(n) == target {
		if n >= 1 && n <= len(filtered) {
			return filtered[n-1].ID, n, nil
		}

		// Fallback: numeric string may be an all-digit expense ID.
		if found, listNum := findByID(target); found {
			return target, listNum, nil
		}

		if n < 1 {
			return "", 0, fmt.Errorf("expense list number must be greater than 0")
		}
		if len(filtered) == 0 {
			return "", 0, fmt.Errorf("no expenses match the specified filters")
		}
		return "", 0, fmt.Errorf(
			"expense #%d not found in the current list (only %d expense(s) shown)",
			n,
			len(filtered),
		)
	}

	if found, listNum := findByID(target); found {
		return target, listNum, nil
	}

	return "", 0, fmt.Errorf("expense with ID %q not found", target)
}
