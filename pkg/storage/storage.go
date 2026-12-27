package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Expense represents a single expense record.
type Expense struct {
	ID          string    `json:"id"`
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
}

// GetDatabasePath resolves the database path:
// 1. Returns flagPath if provided.
// 2. Returns environment variable EXPENSE_DB_PATH if set.
// 3. Defaults to ~/.config/expense-tracker/expenses.json.
func GetDatabasePath(flagPath string) (string, error) {
	if flagPath != "" {
		return flagPath, nil
	}

	if envPath := os.Getenv("EXPENSE_DB_PATH"); envPath != "" {
		return envPath, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}

	defaultDir := filepath.Join(home, ".config", "expense-tracker")
	return filepath.Join(defaultDir, "expenses.json"), nil
}

// LoadExpenses loads the list of expenses from the JSON file.
// If the file does not exist, it returns an empty slice and no error.
func LoadExpenses(dbPath string) ([]Expense, error) {
	file, err := os.Open(dbPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Expense{}, nil
		}
		return nil, fmt.Errorf("failed to open database file: %w", err)
	}
	defer file.Close()

	var expenses []Expense
	dec := json.NewDecoder(file)
	if err := dec.Decode(&expenses); err != nil {
		if err == io.EOF {
			return []Expense{}, nil
		}
		return nil, fmt.Errorf("failed to parse database JSON: %w", err)
	}

	if expenses == nil {
		expenses = []Expense{}
	}

	return expenses, nil
}

// SaveExpenses saves the list of expenses atomically to the JSON file.
func SaveExpenses(dbPath string, expenses []Expense) error {
	if expenses == nil {
		expenses = []Expense{}
	}

	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}

	tempFile, err := os.CreateTemp(dir, "expenses-*.json.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer func() {
		if tempFile != nil {
			tempFile.Close()
			os.Remove(tempFile.Name())
		}
	}()

	enc := json.NewEncoder(tempFile)
	enc.SetIndent("", "  ")
	if err := enc.Encode(expenses); err != nil {
		return fmt.Errorf("failed to encode expenses to JSON: %w", err)
	}

	if err := tempFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync temporary file: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("failed to close temporary file: %w", err)
	}
	name := tempFile.Name()
	tempFile = nil // prevent defer from removing/closing it

	if err := os.Rename(name, dbPath); err != nil {
		os.Remove(name)
		return fmt.Errorf("failed to replace database file: %w", err)
	}

	return nil
}

// WithLock executes fn while holding an exclusive advisory lock for dbPath.
func WithLock(dbPath string, fn func() error) error {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}

	lockPath := dbPath + ".lock"
	lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("failed to open database lock file: %w", err)
	}
	defer lockFile.Close()

	if err := lockFileExclusive(lockFile); err != nil {
		return fmt.Errorf("failed to lock database: %w", err)
	}
	defer func() {
		_ = unlockFile(lockFile)
	}()

	return fn()
}
