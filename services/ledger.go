package services

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"expenditures/db"
)

// LedgerService wraps db.Repository to provide business logic, validation, currency formatting, and CSV import/export.
type LedgerService struct {
	repo *db.Repository
}

// NewLedgerService creates a new LedgerService with the given db.Repository.
func NewLedgerService(repo *db.Repository) *LedgerService {
	return &LedgerService{repo: repo}
}

// ValidateExpense validates an expense record.
// Rejects empty description/category, invalid date format (YYYY-MM-DD), or amount <= 0.
func ValidateExpense(exp db.Expense) error {
	// Validate SpentDate (YYYY-MM-DD)
	parsedDate, err := time.Parse("2006-01-02", strings.TrimSpace(exp.SpentDate))
	if err != nil {
		return fmt.Errorf("invalid spent_date format (expected YYYY-MM-DD): %w", err)
	}
	// Basic sanity check: prevent zero/epoch or far future dates if desired, but YYYY-MM-DD parse is primary
	_ = parsedDate

	// Validate Category
	if strings.TrimSpace(exp.Category) == "" {
		return fmt.Errorf("category cannot be empty")
	}

	// Validate Description
	if strings.TrimSpace(exp.Description) == "" {
		return fmt.Errorf("description cannot be empty")
	}

	// Validate Amount
	if exp.Amount <= 0 {
		return fmt.Errorf("amount must be greater than 0, got %d", exp.Amount)
	}

	return nil
}

// CreateExpense validates and creates a new expense record.
func (s *LedgerService) CreateExpense(ctx context.Context, exp db.Expense) (db.Expense, error) {
	if err := ValidateExpense(exp); err != nil {
		return db.Expense{}, fmt.Errorf("validation failed: %w", err)
	}
	return s.repo.CreateExpense(ctx, exp)
}

// UpdateExpense validates and updates an existing expense record.
func (s *LedgerService) UpdateExpense(ctx context.Context, exp db.Expense) error {
	if exp.ID <= 0 {
		return fmt.Errorf("invalid expense ID for update: %d", exp.ID)
	}
	if err := ValidateExpense(exp); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	return s.repo.UpdateExpense(ctx, exp)
}

// ListExpensesByMonth retrieves expenses for a given month ("YYYY-MM") or all if empty.
func (s *LedgerService) ListExpensesByMonth(ctx context.Context, yearMonth string) ([]db.Expense, error) {
	if yearMonth != "" {
		if _, err := time.Parse("2006-01", yearMonth); err != nil {
			return nil, fmt.Errorf("invalid yearMonth format (expected YYYY-MM): %w", err)
		}
	}
	return s.repo.ListExpensesByMonth(ctx, yearMonth)
}

// DeleteExpense deletes an expense by ID.
func (s *LedgerService) DeleteExpense(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid expense ID for deletion: %d", id)
	}
	return s.repo.DeleteExpense(ctx, id)
}

// MonthlySummary calculates total and category breakdown for a given month or all time.
func (s *LedgerService) MonthlySummary(ctx context.Context, yearMonth string) (total int64, byCategory map[string]int64, err error) {
	if yearMonth != "" {
		if _, err := time.Parse("2006-01", yearMonth); err != nil {
			return 0, nil, fmt.Errorf("invalid yearMonth format (expected YYYY-MM): %w", err)
		}
	}
	return s.repo.MonthlySummary(ctx, yearMonth)
}

// FormatCurrency formats integers with dot thousands separators (e.g. 150000 -> "150.000").
func FormatCurrency(amount int64) string {
	neg := false
	if amount < 0 {
		neg = true
		amount = -amount
	}

	s := strconv.FormatInt(amount, 10)
	n := len(s)
	if n <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}

	var buf []byte
	for i, c := range s {
		if i > 0 && (n-i)%3 == 0 {
			buf = append(buf, '.')
		}
		buf = append(buf, byte(c))
	}

	res := string(buf)
	if neg {
		return "-" + res
	}
	return res
}

// ExportCSV writes UTF-8 BOM, headers (Date,Category,Description,Amount), and matching rows to w.
func (s *LedgerService) ExportCSV(ctx context.Context, yearMonth string, w io.Writer) error {
	expenses, err := s.ListExpensesByMonth(ctx, yearMonth)
	if err != nil {
		return fmt.Errorf("failed to list expenses for CSV export: %w", err)
	}

	// Write UTF-8 BOM so Excel opens UTF-8 cleanly
	if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return fmt.Errorf("failed to write UTF-8 BOM: %w", err)
	}

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write header
	header := []string{"Date", "Category", "Description", "Amount"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	// Write rows
	for _, e := range expenses {
		record := []string{
			e.SpentDate,
			e.Category,
			e.Description,
			strconv.FormatInt(e.Amount, 10),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write CSV record: %w", err)
		}
	}

	if err := writer.Error(); err != nil {
		return fmt.Errorf("csv writer error: %w", err)
	}

	return nil
}

// ImportCSV parses Date,Category,Description,Amount rows from r and inserts valid records.
func (s *LedgerService) ImportCSV(ctx context.Context, r io.Reader) (imported int, err error) {
	reader := csv.NewReader(r)
	records, err := reader.ReadAll()
	if err != nil {
		return 0, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) == 0 {
		return 0, nil
	}

	// Check if first row is header
	startIdx := 0
	if len(records) > 0 {
		first := records[0]
		if len(first) >= 4 && strings.EqualFold(strings.TrimSpace(first[0]), "date") {
			startIdx = 1
		}
	}

	for i := startIdx; i < len(records); i++ {
		row := records[i]
		if len(row) < 4 {
			continue // Skip malformed rows
		}

		spentDate := strings.TrimSpace(row[0])
		category := strings.TrimSpace(row[1])
		description := strings.TrimSpace(row[2])
		amountStr := strings.TrimSpace(row[3])

		amount, err := strconv.ParseInt(amountStr, 10, 64)
		if err != nil {
			continue // Skip rows with invalid amount
		}

		exp := db.Expense{
			SpentDate:   spentDate,
			Category:    category,
			Description: description,
			Amount:      amount,
		}

		if _, err := s.CreateExpense(ctx, exp); err != nil {
			continue // Skip validation-failing rows
		}

		imported++
	}

	return imported, nil
}

// GetExpense retrieves a single expense by ID.
func (s *LedgerService) GetExpense(ctx context.Context, id int64) (db.Expense, error) {
	if id <= 0 {
		return db.Expense{}, fmt.Errorf("invalid expense ID: %d", id)
	}
	return s.repo.GetExpenseByID(ctx, id)
}