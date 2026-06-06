package cmd

import (
	"errors"
	"fmt"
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
	Use:   "update [id]",
	Short: "Update an existing expense",
	Long:  `Modifies specific fields (amount, category, description, date) of an existing expense by ID.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]

		path, err := storage.GetDatabasePath(dbPathFlag)
		if err != nil {
			return err
		}

		expenses, err := storage.LoadExpenses(path)
		if err != nil {
			return err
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
			parsedDate, err := time.Parse("2006-01-02", updateDateStr)
			if err != nil {
				return fmt.Errorf("invalid date format, must be YYYY-MM-DD: %w", err)
			}
			datePtr = &parsedDate
		}

		if amountPtr == nil && categoryPtr == nil && descriptionPtr == nil && datePtr == nil {
			return errors.New("at least one field flag (--amount, --category, --description, --date) must be provided to update")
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
		fmt.Printf("  Amount:      $%.2f\n", updatedExp.Amount)
		fmt.Printf("  Category:    %s\n", updatedExp.Category)
		fmt.Printf("  Date:        %s\n", updatedExp.Date.Format("2006-01-02"))
		if updatedExp.Description != "" {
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
