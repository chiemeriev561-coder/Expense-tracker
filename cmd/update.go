package cmd

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"expense-tracker/pkg/storage"
	"expense-tracker/pkg/tracker"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	updateAmount      float64
	updateCategory    string
	updateDescription string
	updateDateStr     string

	// These are used only to match the visible list order when updating by number.
	updateListCategory string
	updateListMonth    string
)

var updateCmd = &cobra.Command{
	Use:     "update [id|number]",
	Aliases: []string{"edit", "modify"},
	Short:   "Update an existing expense",
	Long: `Modifies amount, category, description, and/or date of an existing expense.

The expense can be selected by ID or by the 1-based number shown in 'expense-tracker list'.

If you are updating by number from a filtered list, pass the same filters using:
  --list-category
  --list-month

Examples:
  expense-tracker list
  expense-tracker update 3 --amount 18.75

  expense-tracker list --month 2026-07
  expense-tracker update 2 --list-month 2026-07 --amount 20

  expense-tracker update 550e8400-e29b-41d4-a716-446655440000 --category Food`,
	Example: `  expense-tracker update 3 --amount 18.75
  expense-tracker update 3 --category Food --description "Dinner"
  expense-tracker update 2 --list-month 2026-07 --amount 20
  expense-tracker update 550e8400-e29b-41d4-a716-446655440000 --date 2026-07-27`,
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

		// Normalize list filters.
		filterCategory := strings.TrimSpace(updateListCategory)
		filterMonth := strings.TrimSpace(updateListMonth)

		if filterMonth != "" {
			if _, err := time.Parse("2006-01", filterMonth); err != nil {
				return fmt.Errorf("invalid month %q: expected YYYY-MM, e.g. 2026-07", filterMonth)
			}
		}

		filtered := tracker.FilterExpenses(expenses, filterCategory, filterMonth)

		// Match the same display order used by "list".
		sort.Slice(filtered, func(i, j int) bool {
			if filtered[i].Date.Equal(filtered[j].Date) {
				return filtered[i].ID < filtered[j].ID
			}
			return filtered[i].Date.After(filtered[j].Date)
		})

		var (
			id         string
			listNumber int
		)

		// If target is numeric, treat it as a 1-based list number first.
		if n, convErr := strconv.Atoi(target); convErr == nil {
			if n < 1 {
				return fmt.Errorf("expense list number must be greater than 0")
			}

			if n <= len(filtered) {
				id = filtered[n-1].ID
				listNumber = n
			} else {
				// Fallback: maybe the user passed a numeric ID.
				foundByID := false
				for _, e := range expenses {
					if e.ID == target {
						foundByID = true
						break
					}
				}

				if foundByID {
					id = target

					for i, e := range filtered {
						if e.ID == id {
							listNumber = i + 1
							break
						}
					}
				} else {
					if len(filtered) == 0 {
						return fmt.Errorf("no expenses match the specified list filters")
					}

					return fmt.Errorf(
						"expense #%d not found in the current list (only %d expense(s) shown)",
						n,
						len(filtered),
					)
				}
			}
		} else {
			// Otherwise, treat it as an ID.
			id = target

			found := false
			for _, e := range expenses {
				if e.ID == id {
					found = true
					break
				}
			}

			if !found {
				return fmt.Errorf("expense with ID %q not found", id)
			}

			// Try to find its visible list number, if present in filtered output.
			for i, e := range filtered {
				if e.ID == id {
					listNumber = i + 1
					break
				}
			}
		}

		// Prepare update fields.
		var amountPtr *float64
		if cmd.Flags().Changed("amount") {
			if math.IsNaN(updateAmount) || math.IsInf(updateAmount, 0) || updateAmount <= 0 {
				return fmt.Errorf("amount must be a positive number greater than 0")
			}

			amountPtr = &updateAmount
		}

		var categoryPtr *string
		if cmd.Flags().Changed("category") {
			updateCategory = strings.TrimSpace(updateCategory)

			if updateCategory == "" {
				return fmt.Errorf("category cannot be empty")
			}

			categoryPtr = &updateCategory
		}

		var descriptionPtr *string
		if cmd.Flags().Changed("description") {
			updateDescription = strings.TrimSpace(updateDescription)

			// Empty description is allowed because it can clear the existing description.
			descriptionPtr = &updateDescription
		}

		var datePtr *time.Time
		if cmd.Flags().Changed("date") {
			updateDateStr = strings.TrimSpace(updateDateStr)

			if updateDateStr == "" {
				return fmt.Errorf("date cannot be empty")
			}

			parsedDate, err := tryMultipleDateParsers(updateDateStr)
			if err != nil {
				return fmt.Errorf("invalid date: %w", err)
			}

			datePtr = &parsedDate
		}

		if amountPtr == nil && categoryPtr == nil && descriptionPtr == nil && datePtr == nil {
			return errors.New("at least one field flag (--amount, --category, --description, --date) must be provided")
		}

		// Capture previous values for nicer before/after output.
		var prev storage.Expense
		foundPrev := false

		for _, e := range expenses {
			if e.ID == id {
				prev = e
				foundPrev = true
				break
			}
		}

		if !foundPrev {
			return fmt.Errorf("expense with ID %q not found", id)
		}

		updatedExpenses, updatedExp, err := tracker.UpdateExpense(
			expenses,
			id,
			amountPtr,
			categoryPtr,
			descriptionPtr,
			datePtr,
		)
		if err != nil {
			if errors.Is(err, tracker.ErrNotFound) {
				return fmt.Errorf("expense with ID %q not found", id)
			}

			return err
		}

		if err := storage.SaveExpenses(path, updatedExpenses); err != nil {
			return err
		}

		if listNumber > 0 {
			color.Green("✓ Expense #%d updated successfully (ID: %s)!", listNumber, id)
		} else {
			color.Green("✓ Expense updated successfully (ID: %s)!", id)
		}

		// Show before -> after for changed fields.
		if amountPtr != nil {
			fmt.Printf("  Amount:      $%.2f -> $%.2f\n", prev.Amount, updatedExp.Amount)
		} else {
			fmt.Printf("  Amount:      $%.2f\n", updatedExp.Amount)
		}

		if categoryPtr != nil {
			fmt.Printf("  Category:    %s -> %s\n", prev.Category, updatedExp.Category)
		} else {
			fmt.Printf("  Category:    %s\n", updatedExp.Category)
		}

		if datePtr != nil {
			fmt.Printf(
				"  Date:        %s -> %s\n",
				prev.Date.Format("2006-01-02"),
				updatedExp.Date.Format("2006-01-02"),
			)
		} else {
			fmt.Printf("  Date:        %s\n", updatedExp.Date.Format("2006-01-02"))
		}

		if descriptionPtr != nil {
			fmt.Printf("  Description: %q -> %q\n", prev.Description, updatedExp.Description)
		} else if updatedExp.Description != "" {
			fmt.Printf("  Description: %s\n", updatedExp.Description)
		}

		return nil
	},
}

func init() {
	updateCmd.Flags().Float64VarP(
		&updateAmount,
		"amount",
		"a",
		0.0,
		"New amount of the expense (must be greater than 0)",
	)

	updateCmd.Flags().StringVarP(
		&updateCategory,
		"category",
		"c",
		"",
		"New category of the expense",
	)

	updateCmd.Flags().StringVar(
		&updateDescription,
		"description",
		"",
		"New description of the expense",
	)

	updateCmd.Flags().StringVarP(
		&updateDateStr,
		"date",
		"d",
		"",
		"New date: YYYY-MM-DD, YYYY/MM/DD, DD-MM-YYYY, or DD/MM/YYYY",
	)

	updateCmd.Flags().StringVar(
		&updateListCategory,
		"list-category",
		"",
		"Filter the visible list by category when selecting by number",
	)

	updateCmd.Flags().StringVar(
		&updateListMonth,
		"list-month",
		"",
		"Filter the visible list by month when selecting by number (format: YYYY-MM)",
	)

	RootCmd.AddCommand(updateCmd)
}
