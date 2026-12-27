package cmd

import (
	"fmt"

	"expense-tracker/pkg/storage"
	"expense-tracker/pkg/tracker"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

var (
	listCategory string
	listMonth    string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all expenses",
	Long:  `Displays all expenses in a formatted table. Filter by category or month (YYYY-MM).`,
	Example: `  expense-tracker list
  expense-tracker list --month 2026-07
  expense-tracker list --category Food`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		category, month, err := normalizeFilters(listCategory, listMonth)
		if err != nil {
			return err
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

		filtered := tracker.FilterExpenses(expenses, category, month)
		if len(filtered) == 0 {
			color.Yellow("No expenses match the specified filters.")
			return nil
		}

		sortExpensesForDisplay(filtered)

		table := tablewriter.NewTable(cmd.OutOrStdout())
		table.Header("#", "ID", "Date", "Amount", "Category", "Description")

		total := 0.0

		for i, exp := range filtered {
			if err := table.Append(
				fmt.Sprintf("%d", i+1),
				exp.ID,
				exp.Date.Format("2006-01-02"),
				fmt.Sprintf("$%.2f", exp.Amount),
				exp.Category,
				exp.Description,
			); err != nil {
				return err
			}

			total += exp.Amount
		}

		if err := table.Render(); err != nil {
			return err
		}

		color.New(color.Bold).Printf("\nTotal Expenses shown: ")
		color.New(color.FgGreen, color.Bold).Printf("$%.2f\n", total)

		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(
		&listCategory,
		"category",
		"c",
		"",
		"Filter expenses by category",
	)

	listCmd.Flags().StringVarP(
		&listMonth,
		"month",
		"m",
		"",
		"Filter expenses by month (format: YYYY-MM)",
	)

	RootCmd.AddCommand(listCmd)
}
