package cmd

import (
	"fmt"
	"sort"
	"strings"

	"expense-tracker/pkg/storage"
	"expense-tracker/pkg/tracker"

	"github.com/fatih/color"
	"github.com/mattn/go-runewidth"
	"github.com/spf13/cobra"
)

var (
	summaryCategory string
	summaryMonth    string
)

var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Show a summary of expenses",
	Long:  `Displays total expenses and a breakdown of spending by category, with optional filtering.`,
	Example: `  expense-tracker summary
  expense-tracker summary --month 2026-07
  expense-tracker summary --category Food --month 2026-07`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		category, month, err := normalizeFilters(summaryCategory, summaryMonth)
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

		summary := tracker.CalculateSummary(filtered)

		title := "EXPENSE SUMMARY"

		if month != "" {
			title = fmt.Sprintf("EXPENSE SUMMARY FOR %s", month)
		}

		if category != "" {
			title = fmt.Sprintf("%s (%s)", title, strings.ToUpper(category))
		}

		color.New(color.Bold, color.FgCyan).Printf("\n=== %s ===\n", title)

		fmt.Printf("Total Spending: ")
		color.New(color.FgGreen, color.Bold).Printf("$%.2f\n", summary.Total)
		fmt.Println()

		type CatTotal struct {
			Name   string
			Amount float64
		}

		var breakdowns []CatTotal

		for name, amt := range summary.CategoryBreakdown {
			breakdowns = append(breakdowns, CatTotal{
				Name:   name,
				Amount: amt,
			})
		}

		// Sort by amount descending.
		// Use name ascending as a tie-breaker for stable output.
		sort.Slice(breakdowns, func(i, j int) bool {
			if breakdowns[i].Amount == breakdowns[j].Amount {
				return breakdowns[i].Name < breakdowns[j].Name
			}
			return breakdowns[i].Amount > breakdowns[j].Amount
		})

		maxNameWidth := 0
		for _, b := range breakdowns {
			if w := runewidth.StringWidth(b.Name); w > maxNameWidth {
				maxNameWidth = w
			}
		}

		fmt.Println("Category Breakdown:")

		const barWidth = 20

		for _, b := range breakdowns {
			var percentage float64
			var filled int

			if summary.Total > 0 {
				percentage = (b.Amount / summary.Total) * 100
				filled = int((b.Amount / summary.Total) * float64(barWidth))

				if filled < 0 {
					filled = 0
				}

				if filled > barWidth {
					filled = barWidth
				}
			}

			bar := color.CyanString(strings.Repeat("█", filled)) +
				color.WhiteString(strings.Repeat("░", barWidth-filled))

			padWidth := maxNameWidth - runewidth.StringWidth(b.Name)
			if padWidth < 0 {
				padWidth = 0
			}
			padding := strings.Repeat(" ", padWidth)

			fmt.Printf(
				"  %s%s  [%s]  %s  (%s)\n",
				color.New(color.Bold).Sprint(b.Name),
				padding,
				bar,
				color.GreenString("$%.2f", b.Amount),
				color.YellowString("%.1f%%", percentage),
			)
		}

		fmt.Println()

		return nil
	},
}

func init() {
	summaryCmd.Flags().StringVarP(
		&summaryCategory,
		"category",
		"c",
		"",
		"Filter summary by category",
	)

	summaryCmd.Flags().StringVarP(
		&summaryMonth,
		"month",
		"m",
		"",
		"Filter summary by month (format: YYYY-MM)",
	)

	RootCmd.AddCommand(summaryCmd)
}
