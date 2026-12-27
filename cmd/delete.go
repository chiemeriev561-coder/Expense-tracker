package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"expense-tracker/pkg/storage"
	"expense-tracker/pkg/tracker"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	deleteCategory string
	deleteMonth    string
	deleteYes      bool
)

var deleteCmd = &cobra.Command{
	Use:   "delete [id|number]",
	Short: "Delete an expense by its ID or list number",
	Long: `Removes an expense either by its unique ID or by its 1-based list number.

The list number should match the output of 'expense-tracker list'.
If you use filters with list, use the same filters with delete.

Examples:
  expense-tracker list
  expense-tracker delete 3

  expense-tracker list --month 2026-07
  expense-tracker delete 2 --month 2026-07`,
	Example: `  expense-tracker delete 3
  expense-tracker delete 3 --month 2026-07
  expense-tracker delete 550e8400-e29b-41d4-a716-446655440000
  expense-tracker delete 3 --yes`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := strings.TrimSpace(args[0])
		if target == "" {
			return fmt.Errorf("expense ID or list number is required")
		}

		category, month, err := normalizeFilters(deleteCategory, deleteMonth)
		if err != nil {
			return err
		}

		path, err := storage.GetDatabasePath(dbPathFlag)
		if err != nil {
			return err
		}

		expenses, err := storage.LoadExpenses(path)
		if err != nil {
			return err
		}

		if len(expenses) == 0 {
			color.Yellow("No expenses found. Use 'expense-tracker add' to log your first expense!")
			return nil
		}

		filtered := tracker.FilterExpenses(expenses, category, month)
		sortExpensesForDisplay(filtered)

		targetID, listNumber, err := resolveExpenseTarget(expenses, filtered, target)
		if err != nil {
			return err
		}

		if !deleteYes {
			reader := bufio.NewReader(cmd.InOrStdin())

			if listNumber > 0 {
				fmt.Printf(
					"Are you sure you want to delete expense #%d (ID: %s) [y/N]: ",
					listNumber,
					targetID,
				)
			} else {
				fmt.Printf(
					"Are you sure you want to delete expense ID %s [y/N]: ",
					targetID,
				)
			}

			resp, readErr := reader.ReadString('\n')
			if readErr != nil && !errors.Is(readErr, io.EOF) {
				return fmt.Errorf("failed to read confirmation: %w", readErr)
			}
			resp = strings.ToLower(strings.TrimSpace(resp))

			if resp != "y" && resp != "yes" {
				fmt.Println("Aborted.")
				return nil
			}
		}

		err = storage.WithLock(path, func() error {
			freshExpenses, err := storage.LoadExpenses(path)
			if err != nil {
				return err
			}

			updatedExpenses, err := tracker.DeleteExpense(freshExpenses, targetID)
			if err != nil {
				if errors.Is(err, tracker.ErrNotFound) {
					return fmt.Errorf("expense with ID %q not found", targetID)
				}
				return err
			}

			return storage.SaveExpenses(path, updatedExpenses)
		})
		if err != nil {
			return err
		}

		if listNumber > 0 {
			color.Red("✖ Expense #%d deleted successfully (ID: %s).", listNumber, targetID)
		} else {
			color.Red("✖ Expense deleted successfully (ID: %s).", targetID)
		}

		return nil
	},
}

func init() {
	deleteCmd.Flags().StringVarP(
		&deleteCategory,
		"category",
		"c",
		"",
		"Filter expenses by category before deleting by number",
	)

	deleteCmd.Flags().StringVarP(
		&deleteMonth,
		"month",
		"m",
		"",
		"Filter expenses by month before deleting by number (format: YYYY-MM)",
	)

	deleteCmd.Flags().BoolVarP(
		&deleteYes,
		"yes",
		"y",
		false,
		"Skip confirmation prompt",
	)

	RootCmd.AddCommand(deleteCmd)
}
