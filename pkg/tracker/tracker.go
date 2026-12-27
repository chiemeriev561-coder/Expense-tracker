package tracker

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"strings"
	"sync/atomic"
	"time"

	"expense-tracker/pkg/storage"
)

var (
	ErrNotFound = errors.New("expense not found")

	fallbackCounter uint32
)

// GenerateID returns a random 8-character hexadecimal string.
func GenerateID() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		// Fallback to time + monotonic counter if crypto/rand fails
		n := uint32(time.Now().UnixNano()) ^ atomic.AddUint32(&fallbackCounter, 1)
		binary.BigEndian.PutUint32(b, n)
	}
	return hex.EncodeToString(b)
}

func validateAmount(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be a finite number")
	}
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	return nil
}

func generateUniqueID(expenses []storage.Expense) string {
	existing := make(map[string]struct{}, len(expenses))
	for _, exp := range expenses {
		existing[exp.ID] = struct{}{}
	}
	for {
		id := GenerateID()
		if _, exists := existing[id]; !exists {
			return id
		}
	}
}

// AddExpense appends a new expense.
func AddExpense(expenses []storage.Expense, amount float64, category string, description string, date time.Time) ([]storage.Expense, storage.Expense, error) {
	if err := validateAmount(amount); err != nil {
		return nil, storage.Expense{}, err
	}
	category = strings.TrimSpace(category)
	if category == "" {
		category = "General"
	}

	newExpense := storage.Expense{
		ID:          generateUniqueID(expenses),
		Amount:      amount,
		Category:    category,
		Description: strings.TrimSpace(description),
		Date:        date,
	}

	expenses = append(expenses, newExpense)
	return expenses, newExpense, nil
}

// UpdateExpense modifies an existing expense by ID.
func UpdateExpense(expenses []storage.Expense, id string, amount *float64, category *string, description *string, date *time.Time) ([]storage.Expense, storage.Expense, error) {
	index := -1
	for i, exp := range expenses {
		if exp.ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		return nil, storage.Expense{}, ErrNotFound
	}

	exp := &expenses[index]

	if amount != nil {
		if err := validateAmount(*amount); err != nil {
			return nil, storage.Expense{}, err
		}
	}
	var trimmedCategory string
	if category != nil {
		trimmedCategory = strings.TrimSpace(*category)
		if trimmedCategory == "" {
			return nil, storage.Expense{}, errors.New("category cannot be empty")
		}
	}

	if amount != nil {
		exp.Amount = *amount
	}
	if category != nil {
		exp.Category = trimmedCategory
	}
	if description != nil {
		exp.Description = strings.TrimSpace(*description)
	}
	if date != nil {
		exp.Date = *date
	}

	return expenses, *exp, nil
}

// DeleteExpense removes an expense by ID.
func DeleteExpense(expenses []storage.Expense, id string) ([]storage.Expense, error) {
	index := -1
	for i, exp := range expenses {
		if exp.ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		return nil, ErrNotFound
	}

	// Remove index element
	expenses = append(expenses[:index], expenses[index+1:]...)
	return expenses, nil
}

// FilterExpenses filters expenses by category and/or month (YYYY-MM).
func FilterExpenses(expenses []storage.Expense, category string, month string) []storage.Expense {
	var result []storage.Expense
	category = strings.ToLower(strings.TrimSpace(category))
	month = strings.TrimSpace(month) // Expected format: YYYY-MM

	for _, exp := range expenses {
		matchCategory := true
		matchMonth := true

		if category != "" && strings.ToLower(exp.Category) != category {
			matchCategory = false
		}

		if month != "" {
			expMonth := exp.Date.Format("2006-01")
			if expMonth != month {
				matchMonth = false
			}
		}

		if matchCategory && matchMonth {
			result = append(result, exp)
		}
	}

	return result
}

// MonthlySummary calculates statistics for a set of expenses.
type Summary struct {
	Total             float64
	CategoryBreakdown map[string]float64
}

// CalculateSummary calculates the sum and breakdowns for the given list of expenses.
func CalculateSummary(expenses []storage.Expense) Summary {
	total := 0.0
	breakdown := make(map[string]float64)

	for _, exp := range expenses {
		total += exp.Amount
		breakdown[exp.Category] += exp.Amount
	}

	return Summary{
		Total:             total,
		CategoryBreakdown: breakdown,
	}
}
