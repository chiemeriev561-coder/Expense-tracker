package cmd

import (
	"errors"
	"fmt"

	"expense-tracker/pkg/storage"
	"expense-tracker/pkg/tracker"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete an expense by ID",
	Long:  `Removes the expense with the specified unique ID from the tracker database.`,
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

		updatedExpenses, err := tracker.DeleteExpense(expenses, id)
		if err != nil {
			if errors.Is(err, tracker.ErrNotFound) {
				return fmt.Errorf("expense with ID %q not found", id)
			}
			return err
		}

		if err := storage.SaveExpenses(path, updatedExpenses); err != nil {
			return err
		}

		color.Red("✗ Expense %s deleted successfully.", id)
		return nil
	},
}

func init() {
	RootCmd.AddCommand(deleteCmd)
}
