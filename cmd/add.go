package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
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
	formats := []string{
		"2006-01-02",
		"2006/01/02",
		"02-01-2006",
		"02/01/2006",
	}

	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf(
		"unrecognized date format: %s (try YYYY-MM-DD, YYYY/MM/DD, DD-MM-YYYY, or DD/MM/YYYY)",
		s,
	)
}

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new expense",
	Long:  `Logs a new expense with the specified amount, category, description, and date.`,
	Example: `  expense-tracker add -a 12.50 -c Food --description "Lunch"
  expense-tracker add --amount 40 --category Transport --date 2026-07-27
  expense-tracker add`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := storage.GetDatabasePath(dbPathFlag)
		if err != nil {
			return err
		}

		addCategory = strings.TrimSpace(addCategory)
		addDescription = strings.TrimSpace(addDescription)
		addDateStr = strings.TrimSpace(addDateStr)

		if addCategory == "" {
			addCategory = "General"
		}

		// Amount: allow interactive entry when flag not provided.
		if !cmd.Flags().Changed("amount") {
			reader := bufio.NewReader(cmd.InOrStdin())

			for {
				fmt.Print("Amount (e.g. 12.34): ")

				raw, readErr := reader.ReadString('\n')
				if readErr != nil && !errors.Is(readErr, io.EOF) {
					return fmt.Errorf("failed to read amount: %w", readErr)
				}

				raw = strings.TrimSpace(raw)
				if raw == "" {
					if errors.Is(readErr, io.EOF) {
						return fmt.Errorf("amount is required")
					}
					fmt.Println("Amount is required.")
					continue
				}

				// Strip $ and commas.
				raw = strings.ReplaceAll(raw, "$", "")
				raw = strings.ReplaceAll(raw, ",", "")

				val, perr := strconv.ParseFloat(raw, 64)
				if perr != nil || math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 {
					if errors.Is(readErr, io.EOF) {
						return fmt.Errorf("invalid amount %q: enter a positive finite number like 12.34", raw)
					}
					fmt.Println("Invalid amount. Enter a positive number like 12.34")
					continue
				}

				addAmount = val
				break
			}
		}

		if math.IsNaN(addAmount) || math.IsInf(addAmount, 0) || addAmount <= 0 {
			return fmt.Errorf("amount must be a finite number greater than 0")
		}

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

		var newExp storage.Expense
		err = storage.WithLock(path, func() error {
			expenses, err := storage.LoadExpenses(path)
			if err != nil {
				return err
			}

			updatedExpenses, created, err := tracker.AddExpense(
				expenses,
				addAmount,
				addCategory,
				addDescription,
				date,
			)
			if err != nil {
				return err
			}

			if err := storage.SaveExpenses(path, updatedExpenses); err != nil {
				return err
			}

			newExp = created
			return nil
		})
		if err != nil {
			return err
		}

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
	addCmd.Flags().Float64VarP(
		&addAmount,
		"amount",
		"a",
		0.0,
		"Amount of the expense (must be greater than 0)",
	)

	addCmd.Flags().StringVarP(
		&addCategory,
		"category",
		"c",
		"General",
		"Category of the expense",
	)

	addCmd.Flags().StringVarP(
		&addDateStr,
		"date",
		"d",
		"",
		"Date of the expense: YYYY-MM-DD, YYYY/MM/DD, DD-MM-YYYY, or DD/MM/YYYY (defaults to today)",
	)

	addCmd.Flags().StringVar(
		&addDescription,
		"description",
		"",
		"Description of the expense",
	)

	RootCmd.AddCommand(addCmd)
}
