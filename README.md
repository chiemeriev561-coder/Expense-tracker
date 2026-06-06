# Expense Tracker CLI

An elegant, premium Command Line Interface (CLI) for managing your expenses, written in Go. It uses a lightweight, zero-dependency JSON database structure to save your logs locally.

## Features
- **Add Expenses**: Easily log expenses with an amount, category, date, and description.
- **List Expenses**: View structured grids of expenses with optional category and month-based filtering.
- **Update Expenses**: Edit specific fields of an logged expense by ID.
- **Delete Expenses**: Delete logs by ID.
- **Analytics Summary**: Get overall statistics and a dynamic visual category breakdown directly in your terminal.

---

## Installation & Build

Ensure you have [Go](https://go.dev/doc/install) installed (version 1.22+ recommended).

1. Clone the repository and navigate to the directory:
   ```bash
   cd "Expense tracker"
   ```
2. Build the application:
   ```bash
   go build -o expense-tracker
   ```
3. Run or install the binary. To make it globally accessible, move it to your `/usr/local/bin` (or equivalent `PATH` directory).

---

## Usage

By default, the database is stored at `~/.config/expense-tracker/expenses.json`. You can override this using the `--db-path` global flag, or by setting the `EXPENSE_DB_PATH` environment variable.

### 1. Add a New Expense
```bash
./expense-tracker add -a 12.50 -c Food -d "Lunch at cafe"
```
*Optional `--date` / `-t` flag specifies a custom date in `YYYY-MM-DD` format (defaults to today).*

### 2. List Expenses
```bash
./expense-tracker list
```
Filter by category or month:
```bash
./expense-tracker list -c Food
./expense-tracker list -m 2026-06
```

### 3. Update an Expense
```bash
./expense-tracker update <id> -a 15.00 -d "Updated lunch price"
```

### 4. Delete an Expense
```bash
./expense-tracker delete <id>
```

### 5. Get Spending Summary
```bash
./expense-tracker summary
```
Or view a monthly category breakdown:
```bash
./expense-tracker summary -m 2026-06
```
This produces a terminal-styled visual progress bar breakdown:
```
=== EXPENSE SUMMARY FOR 2026-06 ===
Total Spending: $210.00

Category Breakdown:
  Food       [████████████░░░░░░░░]  $120.00  (57.1%)
  Utilities  [██████░░░░░░░░░░░░░░]  $60.00   (28.6%)
  Travel     [███░░░░░░░░░░░░░░░░░]  $30.00   (14.3%)
```
