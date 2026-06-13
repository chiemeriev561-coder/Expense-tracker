package cmd

import (
	"fmt"
	"expense-tracker/pkg/storage"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [number]",
	Short: "delete an expense by its list number",
	Long:  `Removes the expense at the specified position in the list (1-based index).`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// prase the number
		var index int
		if _, err := fmt.Sscan(args[0], &index); err != nil || index < 1 {
			return fmt.Errorf("invalid number %q (must be a positive integer)", args[0])
		}

		
		path, err :=storage.GetDatabasePath(dbPathFlag)
		if err !=nil {
			return err
		}

		expenses, err := storage.LoadExpenses(path)
		if err != nil{
			return err
		}
		
		if index >len(expenses) {
			return fmt.Errorf("errors #%d not found (only %d expense(s) exist)",index, len(expenses))
		}

		// Get the actual expense to show which ID is being deleted 
		deleted := expenses[index-1]
		updatedExpenses := append(expenses[:index-1], expenses[index:]...)

		if err := storage.SaveExpenses(path, updatedExpenses); err != nil {
			return err
		}

		color.Red("* Expense #%d deleted successfully (ID:%s).", index, deleted.ID)
		return nil
	},
}




		