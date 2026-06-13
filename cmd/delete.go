package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"expense-tracker/pkg/storage"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [id|number]",
	Short: "Delete an expense by its ID or list number",
	Long:  `Removes the expense either by its unique ID or by its 1-based list number. A confirmation is requested before deletion.`,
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

		var index int = -1
		// If numeric, treat as 1-based index
		if n, err := strconv.Atoi(target); err == nil && n >= 1 {
			if n > len(expenses) {
				return fmt.Errorf("expense #%d not found (only %d expense(s) exist)", n, len(expenses))
			}
			index = n - 1
		} else {
			// treat as ID
			for i, e := range expenses {
				if e.ID == target {
					index = i
					break
				}
			}
			if index == -1 {
				return fmt.Errorf("expense with ID %q not found", target)
			}
		}

		// Confirm with user
		reader := bufio.NewReader(os.Stdin)
		fmt.Printf("Are you sure you want to delete expense #%d (ID: %s) [y/N]: ", index+1, expenses[index].ID)
		resp, _ := reader.ReadString('\n')
		resp = strings.ToLower(strings.TrimSpace(resp))
		if resp != "y" && resp != "yes" {
			fmt.Println("Aborted.")
			return nil
		}

		deleted := expenses[index]
		updatedExpenses := append(expenses[:index], expenses[index+1:]...)

		if err := storage.SaveExpenses(path, updatedExpenses); err != nil {
			return err
		}

		color.Red("✖ Expense #%d deleted successfully (ID: %s).", index+1, deleted.ID)
		return nil
	},
}




		