package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"expense-tracker/pkg/storage"
	"expense-tracker/pkg/tracker"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	addAmount      float64
	addCategory    string
	addDescription string
	addDateStr     string
)

// tryMultipleDateParsers attempts to parse a date using common formats.
func tryMultipleDateParsers(s string) (time.Time, error) {
	formats := []string{"2006-01-02", "2006/01/02", "02-01-2006", "02/01/2006"}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized date format: %s", s)
}

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new expense",
	Long:  `Logs a new expense with the specified amount, category, description, and date.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Resolve DB path
		path, err := storage.GetDatabasePath(dbPathFlag)
		if err != nil {
			return err
		}

		// Amount: allow interactive entry when flag not provided
		if !cmd.Flags().Changed("amount") {
			reader := bufio.NewReader(os.Stdin)
			for {
				fmt.Print("Amount (e.g. 12.34): ")
				raw, _ := reader.ReadString('\n')
				raw = strings.TrimSpace(raw)
				if raw == "" {
					fmt.Println("Amount is required.")
					continue
				}
				// strip $ and commas
				raw = strings.ReplaceAll(raw, "$", "")
				raw = strings.ReplaceAll(raw, ",", "")
				val, perr := strconv.ParseFloat(raw, 64)
				if perr != nil || val <= 0 {
					fmt.Println("Invalid amount. Enter a positive number like 12.34")
					continue
				}
				addAmount = val
				break
			}
		}

		// Parse date
		var date time.Time
		if addDateStr != "" {
			parsed, err := tryMultipleDateParsers(addDateStr)
			if err != nil {
				return fmt.Errorf("invalid date: %w", err)
			}
			date = parsed
		} else {
			date = time.Now()
		}

		// Load existing expenses
		expenses, err := storage.LoadExpenses(path)
		if err != nil {
			return err
		}

		// Add expense
		updatedExpenses, newExp, err := tracker.AddExpense(expenses, addAmount, addCategory, addDescription, date)
		if err != nil {
			return err
		}

		// Save back to disk
		if err := storage.SaveExpenses(path, updatedExpenses); err != nil {
			return err
		}

		// Print confirmation
		color.Green("✓ Expense added successfully!")
		fmt.Printf("  ID:          %s\n", color.CyanString(newExp.ID))
		fmt.Printf("  Amount:      $%.2f\n", newExp.Amount)
		fmt.Printf("  Category:    %s\n", newExp.Category)
		fmt.Printf("  Date:        %s\n", newExp.Date.Format("2006-01-02"))
		if newExp.Description != "" {
			fmt.Printf("  Description: %s\n", newExp.Description)
		}

		return nil
	},
}

func init() {
	addCmd.Flags().Float64VarP(&addAmount, "amount", "a", 0.0, "Amount of the expense (must be greater than 0)")
	addCmd.Flags().StringVarP(&addCategory, "category", "c", "General", "Category of the expense")
	addCmd.Flags().StringVarP(&addDescription, "description", "d", "", "Description of the expense")
	addCmd.Flags().StringVarP(&addDateStr, "date", "t", "", "Date of the expense in YYYY-MM-DD format (defaults to today)")

	RootCmd.AddCommand(addCmd)
}
