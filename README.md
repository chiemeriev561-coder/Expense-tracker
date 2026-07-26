# Expense Tracker CLI

An elegant, premium Command Line Interface (CLI) for managing your expenses, written in Go.

It uses a lightweight local JSON database structure to store your expense logs on disk.

## Features

- **Add Expenses**
  - Log expenses with amount, category, date, and description.
  - Interactive amount prompt when `--amount` is not provided.
  - Supports multiple date formats.

- **List Expenses**
  - View expenses in a clean terminal table.
  - Filter by category and month.
  - Expenses are sorted by date, newest first.
  - Deterministic ordering using expense ID when dates are equal.

- **Update Expenses**
  - Update an expense by ID or by list number.
  - Modify amount, category, description, and/or date.
  - Supports filtered list selection using `--list-category` and `--list-month`.
  - Aliases:
    - `update`
    - `edit`
    - `modify`

- **Delete Expenses**
  - Delete an expense by ID or by list number.
  - Supports filtered list selection using `--category` and `--month`.
  - Optional `--yes` flag to skip confirmation.

- **Analytics Summary**
  - View total spending.
  - View category breakdown.
  - Filter summary by category and month.
  - Visual terminal progress bars for spending distribution.

## Installation & Build

Ensure you have [Go](https://go.dev/doc/install) installed. Go 1.22+ is recommended.

Clone the repository and navigate into the project directory:

```bash
cd "Expense tracker"