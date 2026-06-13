package cmd

import (
	"errors"
	"fmt"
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
)

var updateCmd = &cobra.Command{
	Use:   "update [id|number]",
	Short: "Update an existing expense",
	Long:  `Modifies specific fields (amount, category, description, date) of an existing expense by ID or list number.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := strings.TrimSpace(args[0])

		path, err := storage.GetDatabasePath(dbPathFlag)
		if err != nil {
			return err
		}

		expenses, err := storage.LoadExpenses(path)
		if err != nil {
			return err
		}

		// Resolve id if user passed a numeric index
		id := target
		if n, perr := strconv.Atoi(target); perr == nil && n >= 1 {
			if n > len(expenses) {
				return fmt.Errorf("expense #%d not found (only %d expense(s) exist)", n, len(expenses))
			}
			id = expenses[n-1].ID
		}

		var amountPtr *float64
		if cmd.Flags().Changed("amount") {
			amountPtr = &updateAmount
		}

		var categoryPtr *string
		if cmd.Flags().Changed("category") {
			categoryPtr = &updateCategory
		}

		var descriptionPtr *string
		if cmd.Flags().Changed("description") {
			descriptionPtr = &updateDescription
		}

		var datePtr *time.Time
		if cmd.Flags().Changed("date") {
			parsedDate, err := tryMultipleDateParsers(updateDateStr)
			if err != nil {
				return fmt.Errorf("invalid date: %w", err)
			}
			datePtr = &parsedDate
		}

		if amountPtr == nil && categoryPtr == nil && descriptionPtr == nil && datePtr == nil {
			return errors.New("at least one field flag (--amount, --category, --description, --date) must be provided to update")
		}

		// Capture previous values for nicer output
		var prev storage.Expense
		for _, e := range expenses {
			if e.ID == id {
				prev = e
				break
			}
		}

		updatedExpenses, updatedExp, err := tracker.UpdateExpense(expenses, id, amountPtr, categoryPtr, descriptionPtr, datePtr)
		if err != nil {
			if errors.Is(err, tracker.ErrNotFound) {
				return fmt.Errorf("expense with ID %q not found", id)
			}
			return err
		}

		if err := storage.SaveExpenses(path, updatedExpenses); err != nil {
			return err
		}

		color.Green("✓ Expense %s updated successfully!", id)
		// Show before -> after for changed fields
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
			fmt.Printf("  Date:        %s -> %s\n", prev.Date.Format("2006-01-02"), updatedExp.Date.Format("2006-01-02"))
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
	updateCmd.Flags().Float64VarP(&updateAmount, "amount", "a", 0.0, "New amount of the expense")
	updateCmd.Flags().StringVarP(&updateCategory, "category", "c", "", "New category of the expense")
	updateCmd.Flags().StringVarP(&updateDescription, "description", "d", "", "New description of the expense")
	updateCmd.Flags().StringVarP(&updateDateStr, "date", "t", "", "New date of the expense (YYYY-MM-DD)")

	RootCmd.AddCommand(updateCmd)
}
