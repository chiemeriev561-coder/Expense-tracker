package tracker

import (
	"encoding/hex"
	"errors"
	"math"
	"testing"
	"time"

	"expense-tracker/pkg/storage"
)

func TestGenerateID(t *testing.T) {
	seen := make(map[string]struct{}, 200)
	for i := 0; i < 200; i++ {
		id := GenerateID()
		if len(id) != 8 {
			t.Fatalf("expected 8-char ID, got %q (len %d)", id, len(id))
		}
		if _, err := hex.DecodeString(id); err != nil {
			t.Fatalf("expected valid hex ID, got %q: %v", id, err)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("unexpected duplicate ID %q in 200 generations", id)
		}
		seen[id] = struct{}{}
	}
}

func TestAddExpense(t *testing.T) {
	now := time.Date(2026, 7, 15, 10, 0, 0, 0, time.UTC)

	t.Run("valid expense trims fields and defaults empty category", func(t *testing.T) {
		expenses, added, err := AddExpense(nil, 25.50, "   ", "  Coffee  ", now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(expenses) != 1 {
			t.Fatalf("expected 1 expense, got %d", len(expenses))
		}
		if added.Category != "General" {
			t.Errorf("expected category 'General', got %q", added.Category)
		}
		if added.Description != "Coffee" {
			t.Errorf("expected trimmed description 'Coffee', got %q", added.Description)
		}
		if added.Amount != 25.50 {
			t.Errorf("expected amount 25.50, got %v", added.Amount)
		}
		if added.ID == "" {
			t.Errorf("expected non-empty ID")
		}
	})

	t.Run("rejects invalid amounts", func(t *testing.T) {
		invalidAmounts := []float64{0, -10, math.NaN(), math.Inf(1), math.Inf(-1)}
		for _, amt := range invalidAmounts {
			if _, _, err := AddExpense(nil, amt, "Food", "test", now); err == nil {
				t.Errorf("expected error for amount %v, got nil", amt)
			}
		}
	})
}

func TestUpdateExpense(t *testing.T) {
	d1 := time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC)
	initial := []storage.Expense{
		{ID: "aaaa1111", Amount: 10, Category: "Food", Description: "Snack", Date: d1},
	}

	t.Run("updates provided fields and clears description", func(t *testing.T) {
		list := append([]storage.Expense(nil), initial...)
		newAmt := 42.25
		newCat := "  Travel  "
		newDesc := "   "
		updatedList, updated, err := UpdateExpense(list, "aaaa1111", &newAmt, &newCat, &newDesc, &d2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if updated.Amount != 42.25 || updated.Category != "Travel" || updated.Description != "" || !updated.Date.Equal(d2) {
			t.Fatalf("unexpected updated expense: %+v", updated)
		}
		if updatedList[0] != updated {
			t.Fatalf("slice element not updated: %+v", updatedList[0])
		}
	})

	t.Run("rejects invalid amounts without mutating", func(t *testing.T) {
		for _, amt := range []float64{0, -5, math.NaN(), math.Inf(1)} {
			list := append([]storage.Expense(nil), initial...)
			a := amt
			if _, _, err := UpdateExpense(list, "aaaa1111", &a, nil, nil, nil); err == nil {
				t.Errorf("expected error for amount %v, got nil", amt)
			}
			if list[0].Amount != 10 {
				t.Errorf("expense mutated on failed update: %+v", list[0])
			}
		}
	})

	t.Run("rejects empty category without mutating", func(t *testing.T) {
		list := append([]storage.Expense(nil), initial...)
		empty := "   "
		amt := 99.0
		if _, _, err := UpdateExpense(list, "aaaa1111", &amt, &empty, nil, nil); err == nil {
			t.Fatal("expected error for empty category, got nil")
		}
		if list[0].Amount != 10 || list[0].Category != "Food" {
			t.Fatalf("expense mutated on failed update: %+v", list[0])
		}
	})

	t.Run("returns ErrNotFound for missing ID", func(t *testing.T) {
		amt := 15.0
		_, _, err := UpdateExpense(initial, "missing", &amt, nil, nil, nil)
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})
}

func TestDeleteExpense(t *testing.T) {
	initial := []storage.Expense{
		{ID: "1", Amount: 10},
		{ID: "2", Amount: 20},
		{ID: "3", Amount: 30},
	}

	got, err := DeleteExpense(append([]storage.Expense(nil), initial...), "2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 || got[0].ID != "1" || got[1].ID != "3" {
		t.Fatalf("unexpected remaining expenses: %+v", got)
	}

	_, err = DeleteExpense(initial, "999")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestFilterExpenses(t *testing.T) {
	expenses := []storage.Expense{
		{ID: "1", Amount: 10, Category: "Food", Date: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)},
		{ID: "2", Amount: 20, Category: "Transport", Date: time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)},
		{ID: "3", Amount: 30, Category: "Food", Date: time.Date(2026, 8, 2, 0, 0, 0, 0, time.UTC)},
	}

	got := FilterExpenses(expenses, " food ", " 2026-07 ")
	if len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("expected only expense 1, got %+v", got)
	}

	all := FilterExpenses(expenses, "", "")
	if len(all) != 3 {
		t.Fatalf("expected 3 expenses, got %d", len(all))
	}
}

func TestCalculateSummary(t *testing.T) {
	expenses := []storage.Expense{
		{ID: "1", Amount: 10.5, Category: "Food"},
		{ID: "2", Amount: 4.5, Category: "Food"},
		{ID: "3", Amount: 20.0, Category: "Transport"},
	}

	sum := CalculateSummary(expenses)
	if sum.Total != 35.0 {
		t.Fatalf("expected total 35.0, got %v", sum.Total)
	}
	if sum.CategoryBreakdown["Food"] != 15.0 || sum.CategoryBreakdown["Transport"] != 20.0 {
		t.Fatalf("unexpected category breakdown: %+v", sum.CategoryBreakdown)
	}

	emptySum := CalculateSummary(nil)
	if emptySum.Total != 0 || len(emptySum.CategoryBreakdown) != 0 {
		t.Fatalf("unexpected empty summary: %+v", emptySum)
	}
}
