package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestGetDatabasePath(t *testing.T) {
	t.Setenv("EXPENSE_DB_PATH", "/tmp/from-env.json")

	p, err := GetDatabasePath("/tmp/from-flag.json")
	if err != nil || p != "/tmp/from-flag.json" {
		t.Fatalf("expected flag path, got %q (err=%v)", p, err)
	}

	p, err = GetDatabasePath("")
	if err != nil || p != "/tmp/from-env.json" {
		t.Fatalf("expected env path, got %q (err=%v)", p, err)
	}

	t.Setenv("EXPENSE_DB_PATH", "")
	p, err = GetDatabasePath("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filepath.Base(p) != "expenses.json" {
		t.Fatalf("expected default expenses.json path, got %q", p)
	}
}

func TestLoadAndSaveExpenses(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "nested", "expenses.json")

	// Missing file returns empty non-nil slice.
	loaded, err := LoadExpenses(dbPath)
	if err != nil {
		t.Fatalf("unexpected error for missing file: %v", err)
	}
	if loaded == nil || len(loaded) != 0 {
		t.Fatalf("expected empty non-nil slice, got %#v", loaded)
	}

	// Saving nil slice writes [] and loads back as empty non-nil slice.
	if err := SaveExpenses(dbPath, nil); err != nil {
		t.Fatalf("SaveExpenses(nil) failed: %v", err)
	}
	raw, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(raw) != "[]\n" {
		t.Fatalf("expected '[]\\n' for nil slice, got %q", string(raw))
	}

	// JSON null loads as empty non-nil slice.
	if err := os.WriteFile(dbPath, []byte("null\n"), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	loaded, err = LoadExpenses(dbPath)
	if err != nil || loaded == nil || len(loaded) != 0 {
		t.Fatalf("expected empty non-nil slice for null JSON, got %#v (err=%v)", loaded, err)
	}

	// 0-byte file loads as empty non-nil slice.
	if err := os.WriteFile(dbPath, []byte{}, 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	loaded, err = LoadExpenses(dbPath)
	if err != nil || loaded == nil || len(loaded) != 0 {
		t.Fatalf("expected empty non-nil slice for empty file, got %#v (err=%v)", loaded, err)
	}

	// Invalid JSON returns error.
	if err := os.WriteFile(dbPath, []byte("{not valid"), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if _, err := LoadExpenses(dbPath); err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}

	// Round-trip save and load.
	records := []Expense{
		{
			ID:          "abcd1234",
			Amount:      19.99,
			Category:    "Food",
			Description: "Lunch",
			Date:        time.Date(2026, 7, 27, 0, 0, 0, 0, time.UTC),
		},
	}
	if err := SaveExpenses(dbPath, records); err != nil {
		t.Fatalf("SaveExpenses failed: %v", err)
	}
	loaded, err = LoadExpenses(dbPath)
	if err != nil {
		t.Fatalf("LoadExpenses failed: %v", err)
	}
	if len(loaded) != 1 || loaded[0].ID != "abcd1234" || loaded[0].Amount != 19.99 {
		t.Fatalf("round-trip mismatch: %+v", loaded)
	}
}

func TestWithLockConcurrency(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "expenses.json")

	const workers = 12
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			err := WithLock(dbPath, func() error {
				items, err := LoadExpenses(dbPath)
				if err != nil {
					return err
				}
				items = append(items, Expense{
					ID:     fmt.Sprintf("%08d", idx),
					Amount: float64(idx + 1),
				})
				return SaveExpenses(dbPath, items)
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent WithLock error: %v", err)
	}

	items, err := LoadExpenses(dbPath)
	if err != nil {
		t.Fatalf("LoadExpenses failed: %v", err)
	}
	if len(items) != workers {
		t.Fatalf("expected %d items after locked concurrent writes, got %d", workers, len(items))
	}
}
