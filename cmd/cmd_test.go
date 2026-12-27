package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"expense-tracker/pkg/storage"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func resetAllFlags(cmd *cobra.Command) {
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		f.Changed = false
		_ = f.Value.Set(f.DefValue)
	})
	cmd.PersistentFlags().VisitAll(func(f *pflag.Flag) {
		f.Changed = false
		_ = f.Value.Set(f.DefValue)
	})
	for _, sub := range cmd.Commands() {
		resetAllFlags(sub)
	}
}

func runCLI(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	resetAllFlags(RootCmd)

	var out bytes.Buffer
	RootCmd.SetOut(&out)
	RootCmd.SetErr(&out)
	RootCmd.SetIn(strings.NewReader(stdin))
	RootCmd.SetArgs(args)

	err := RootCmd.Execute()
	return out.String(), err
}

func TestResolveExpenseTarget(t *testing.T) {
	d1 := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 7, 2, 0, 0, 0, 0, time.UTC)
	d3 := time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC)

	expenses := []storage.Expense{
		{ID: "12345678", Date: d1},
		{ID: "00000002", Date: d2},
		{ID: "00000000", Date: d3},
	}
	filtered := []storage.Expense{
		{ID: "00000000", Date: d3},
		{ID: "00000002", Date: d2},
		{ID: "12345678", Date: d1},
	}

	// Canonical list index 1 -> "00000000"
	id, num, err := resolveExpenseTarget(expenses, filtered, "1")
	if err != nil || id != "00000000" || num != 1 {
		t.Fatalf("expected (00000000, 1, nil), got (%q, %d, %v)", id, num, err)
	}

	// All-numeric ID greater than len(filtered)
	id, num, err = resolveExpenseTarget(expenses, filtered, "12345678")
	if err != nil || id != "12345678" || num != 3 {
		t.Fatalf("expected (12345678, 3, nil), got (%q, %d, %v)", id, num, err)
	}

	// Zero-padded numeric ID must match exact ID, not list #2
	id, num, err = resolveExpenseTarget(expenses, filtered, "00000002")
	if err != nil || id != "00000002" || num != 2 {
		t.Fatalf("expected (00000002, 2, nil), got (%q, %d, %v)", id, num, err)
	}

	// Zero-padded all-zeros ID must match exact ID, not reject as <= 0
	id, num, err = resolveExpenseTarget(expenses, filtered, "00000000")
	if err != nil || id != "00000000" || num != 1 {
		t.Fatalf("expected (00000000, 1, nil), got (%q, %d, %v)", id, num, err)
	}

	// Plain "0" must fail
	if _, _, err := resolveExpenseTarget(expenses, filtered, "0"); err == nil {
		t.Fatal("expected error for list number 0")
	}

	// Missing numeric ID / out of range
	if _, _, err := resolveExpenseTarget(expenses, filtered, "99"); err == nil {
		t.Fatal("expected error for out-of-range list number 99")
	}
}

func TestAddInteractiveEOFAndValidation(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "expenses.json")

	// EOF on interactive stdin must return an error instead of looping forever.
	if _, err := runCLI(t, "", "--db-path", dbPath, "add"); err == nil {
		t.Fatal("expected error on EOF stdin without --amount, got nil")
	}

	// Invalid amount followed by EOF must return an error.
	if _, err := runCLI(t, "notanumber", "--db-path", dbPath, "add"); err == nil {
		t.Fatal("expected error on invalid amount with EOF, got nil")
	}

	// NaN / Inf via flag must be rejected.
	if _, err := runCLI(t, "", "--db-path", dbPath, "add", "--amount", "NaN"); err == nil {
		t.Fatal("expected error for --amount NaN")
	}
	if _, err := runCLI(t, "", "--db-path", dbPath, "add", "--amount", "+Inf"); err == nil {
		t.Fatal("expected error for --amount +Inf")
	}

	// Interactive prompt with currency formatting succeeds.
	if _, err := runCLI(t, "$1,234.56\n", "--db-path", dbPath, "add", "-c", "Food", "--date", "2026-07-10"); err != nil {
		t.Fatalf("interactive add failed: %v", err)
	}

	items, err := storage.LoadExpenses(dbPath)
	if err != nil {
		t.Fatalf("LoadExpenses failed: %v", err)
	}
	if len(items) != 1 || items[0].Amount != 1234.56 {
		t.Fatalf("unexpected saved items: %+v", items)
	}
}

func TestListAndSummaryValidateFiltersOnEmptyDB(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "empty.json")

	if _, err := runCLI(t, "", "--db-path", dbPath, "list", "--month", "bad-month"); err == nil {
		t.Fatal("expected list to reject invalid --month even on empty DB")
	}
	if _, err := runCLI(t, "", "--db-path", dbPath, "summary", "--month", "bad-month"); err == nil {
		t.Fatal("expected summary to reject invalid --month even on empty DB")
	}
}

func TestDeleteNumericAndZeroPaddedIDs(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "expenses.json")
	seed := []storage.Expense{
		{ID: "12345678", Amount: 10, Category: "Food", Date: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)},
		{ID: "00000002", Amount: 20, Category: "Travel", Date: time.Date(2026, 7, 2, 0, 0, 0, 0, time.UTC)},
		{ID: "abcd1234", Amount: 30, Category: "Books", Date: time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC)},
	}
	if err := storage.SaveExpenses(dbPath, seed); err != nil {
		t.Fatalf("SaveExpenses failed: %v", err)
	}

	// Delete by numeric ID (> len(filtered)) with --yes
	if _, err := runCLI(t, "", "--db-path", dbPath, "delete", "12345678", "--yes"); err != nil {
		t.Fatalf("delete by numeric ID failed: %v", err)
	}

	// Delete by zero-padded numeric ID with interactive confirmation
	if _, err := runCLI(t, "y\n", "--db-path", dbPath, "delete", "00000002"); err != nil {
		t.Fatalf("delete by zero-padded ID failed: %v", err)
	}

	items, err := storage.LoadExpenses(dbPath)
	if err != nil {
		t.Fatalf("LoadExpenses failed: %v", err)
	}
	if len(items) != 1 || items[0].ID != "abcd1234" {
		t.Fatalf("expected only abcd1234 remaining, got %+v", items)
	}
}

func TestUpdateListAndSummaryWorkflow(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "expenses.json")
	seed := []storage.Expense{
		{ID: "00000002", Amount: 15, Category: "🍔 Food", Description: "Burger", Date: time.Date(2026, 7, 5, 0, 0, 0, 0, time.UTC)},
		{ID: "98765432", Amount: 40, Category: "Transport", Description: "Taxi", Date: time.Date(2026, 7, 6, 0, 0, 0, 0, time.UTC)},
	}
	if err := storage.SaveExpenses(dbPath, seed); err != nil {
		t.Fatalf("SaveExpenses failed: %v", err)
	}

	// Update by numeric ID
	if _, err := runCLI(t, "", "--db-path", dbPath, "update", "98765432", "--amount", "55.5"); err != nil {
		t.Fatalf("update by numeric ID failed: %v", err)
	}

	// Update by list number #2 (sorted newest first -> 00000002 is #2)
	if _, err := runCLI(t, "", "--db-path", dbPath, "update", "2", "--description", ""); err != nil {
		t.Fatalf("update by list number failed: %v", err)
	}

	out, err := runCLI(t, "", "--db-path", dbPath, "list")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if !strings.Contains(out, "98765432") || !strings.Contains(out, "$55.50") {
		t.Fatalf("expected updated expense in list output, got:\n%s", out)
	}

	if _, err := runCLI(t, "", "--db-path", dbPath, "summary"); err != nil {
		t.Fatalf("summary failed: %v", err)
	}
}
