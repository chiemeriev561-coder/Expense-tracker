package cmd

import (
	"errors"
	"fmt"
	"math"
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

		filterCategory, filterMonth, err := normalizeFilters(updateListCategory, updateListMonth)
		if err != nil {
			return err
		}

		// Prepare update fields before acquiring lock.
		var amountPtr *float64
		if cmd.Flags().Changed("amount") {
			if math.IsNaN(updateAmount) || math.IsInf(updateAmount, 0) || updateAmount <= 0 {
				return fmt.Errorf("amount must be a positive number greater than 0")
			}
			val := updateAmount
			amountPtr = &val
		}

		var categoryPtr *string
		if cmd.Flags().Changed("category") {
			cat := strings.TrimSpace(updateCategory)
			if cat == "" {
				return fmt.Errorf("category cannot be empty")
			}
			categoryPtr = &cat
		}

		var descriptionPtr *string
		if cmd.Flags().Changed("description") {
			desc := strings.TrimSpace(updateDescription)
			// Empty description is allowed because it can clear the existing description.
			descriptionPtr = &desc
		}

		var datePtr *time.Time
		if cmd.Flags().Changed("date") {
			dateStr := strings.TrimSpace(updateDateStr)
			if dateStr == "" {
				return fmt.Errorf("date cannot be empty")
			}

			parsedDate, err := tryMultipleDateParsers(dateStr)
			if err != nil {
				return fmt.Errorf("invalid date: %w", err)
			}

			datePtr = &parsedDate
		}

		if amountPtr == nil && categoryPtr == nil && descriptionPtr == nil && datePtr == nil {
			return errors.New("at least one field flag (--amount, --category, --description, --date) must be provided")
		}

		path, err := storage.GetDatabasePath(dbPathFlag)
		if err != nil {
			return err
		}

		var (
			emptyDB    bool
			id         string
			listNumber int
			prev       storage.Expense
			updatedExp storage.Expense
		)

		err = storage.WithLock(path, func() error {
			expenses, err := storage.LoadExpenses(path)
			if err != nil {
				return err
			}

			if len(expenses) == 0 {
				emptyDB = true
				return nil
			}

			filtered := tracker.FilterExpenses(expenses, filterCategory, filterMonth)
			sortExpensesForDisplay(filtered)

			var resolveErr error
			id, listNumber, resolveErr = resolveExpenseTarget(expenses, filtered, target)
			if resolveErr != nil {
				return resolveErr
			}

			for _, e := range expenses {
				if e.ID == id {
					prev = e
					break
				}
			}

			updatedExpenses, updated, err := tracker.UpdateExpense(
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

			updatedExp = updated
			return nil
		})
		if err != nil {
			return err
		}

		if emptyDB {
			color.Yellow("No expenses found. Use 'expense-tracker add' to log your first expense!")
			return nil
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
