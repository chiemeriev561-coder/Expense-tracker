package cmd

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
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

		category, month, err := normalizeFilters(deleteCategory, deleteMonth)
		if err != nil {
			return err
		}

		filtered := tracker.FilterExpenses(expenses, category, month)
		if len(filtered) == 0 {
			color.Yellow("No expenses match the specified filters.")
			return nil
		}

		// Match the same display order used by "list".
		sort.Slice(filtered, func(i, j int) bool {
			if filtered[i].Date.Equal(filtered[j].Date) {
				return filtered[i].ID < filtered[j].ID
			}
			return filtered[i].Date.After(filtered[j].Date)
		})

		var (
			targetID   string
			listNumber int
		)

		// If target is numeric, treat it as a 1-based list number first.
		if n, err := strconv.Atoi(target); err == nil {
			if n < 1 {
				return fmt.Errorf("expense list number must be greater than 0")
			}

			if n > len(filtered) {
				return fmt.Errorf(
					"expense #%d not found in the current list (only %d expense(s) shown)",
					n,
					len(filtered),
				)
			}

			targetID = filtered[n-1].ID
			listNumber = n
		} else {
			// Otherwise, treat it as an ID.
			targetID = target

			found := false
			for _, e := range expenses {
				if e.ID == targetID {
					found = true
					break
				}
			}

			if !found {
				return fmt.Errorf("expense with ID %q not found", targetID)
			}

			// Try to find its visible list number, if it exists in the filtered list.
			for i, e := range filtered {
				if e.ID == targetID {
					listNumber = i + 1
					break
				}
			}
		}

		// Find the expense in the original unfiltered slice.
		originalIndex := -1
		for i, e := range expenses {
			if e.ID == targetID {
				originalIndex = i
				break
			}
		}

		if originalIndex == -1 {
			return fmt.Errorf("expense with ID %q not found", targetID)
		}

		if !deleteYes {
			reader := bufio.NewReader(os.Stdin)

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

			resp, _ := reader.ReadString('\n')
			resp = strings.ToLower(strings.TrimSpace(resp))

			if resp != "y" && resp != "yes" {
				fmt.Println("Aborted.")
				return nil
			}
		}

		deleted := expenses[originalIndex]

		updatedExpenses := append(expenses[:originalIndex], expenses[originalIndex+1:]...)

		if err := storage.SaveExpenses(path, updatedExpenses); err != nil {
			return err
		}

		if listNumber > 0 {
			color.Red("✖ Expense #%d deleted successfully (ID: %s).", listNumber, deleted.ID)
		} else {
			color.Red("✖ Expense deleted successfully (ID: %s).", deleted.ID)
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
