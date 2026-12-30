package services

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"expenditure-app/db"
)

func TestFormatCurrency(t *testing.T) {
	tests := []struct {
		amount   int64
		expected string
	}{
		{0, "0"},
		{500, "500"},
		{1500, "1.500"},
		{150000, "150.000"},
		{1234567, "1.234.567"},
		{-150000, "-150.000"},
	}

	for _, tc := range tests {
		t.Run(tc.expected, func(t *testing.T) {
			got := FormatCurrency(tc.amount)
			if got != tc.expected {
				t.Errorf("FormatCurrency(%d) = %q, expected %q", tc.amount, got, tc.expected)
			}
		})
	}
}

func TestValidateExpense(t *testing.T) {
	tests := []struct {
		name    string
		expense db.Expense
		wantErr bool
	}{
		{
			name: "Valid Expense",
			expense: db.Expense{
				SpentDate:   "2026-07-01",
				Category:    "Food",
				Description: "Dinner",
				Amount:      2500,
			},
			wantErr: false,
		},
		{
			name: "Invalid Date Format",
			expense: db.Expense{
				SpentDate:   "01-07-2026",
				Category:    "Food",
				Description: "Dinner",
				Amount:      2500,
			},
			wantErr: true,
		},
		{
			name: "Empty Category",
			expense: db.Expense{
				SpentDate:   "2026-07-01",
				Category:    "   ",
				Description: "Dinner",
				Amount:      2500,
			},
			wantErr: true,
		},
		{
			name: "Empty Description",
			expense: db.Expense{
				SpentDate:   "2026-07-01",
				Category:    "Food",
				Description: "",
				Amount:      2500,
			},
			wantErr: true,
		},
		{
			name: "Zero Amount",
			expense: db.Expense{
				SpentDate:   "2026-07-01",
				Category:    "Food",
				Description: "Dinner",
				Amount:      0,
			},
			wantErr: true,
		},
		{
			name: "Negative Amount",
			expense: db.Expense{
				SpentDate:   "2026-07-01",
				Category:    "Food",
				Description: "Dinner",
				Amount:      -100,
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateExpense(tc.expense)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateExpense() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestLedgerService_CSV_RoundTrip(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	sqlDB, err := db.InitDB(filepath.Join(tmpDir, "ledger_test.db"))
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer sqlDB.Close()

	repo := db.NewRepository(sqlDB)
	svc := NewLedgerService(repo)

	// Create test expenses
	_, err = svc.CreateExpense(ctx, db.Expense{
		SpentDate:   "2026-08-01",
		Category:    "Utilities",
		Description: "Electricity",
		Amount:      7500,
	})
	if err != nil {
		t.Fatalf("CreateExpense failed: %v", err)
	}

	_, err = svc.CreateExpense(ctx, db.Expense{
		SpentDate:   "2026-08-05",
		Category:    "Food",
		Description: "Coffee",
		Amount:      450,
	})
	if err != nil {
		t.Fatalf("CreateExpense failed: %v", err)
	}

	// Export CSV for August 2026
	var buf bytes.Buffer
	err = svc.ExportCSV(ctx, "2026-08", &buf)
	if err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}

	csvData := buf.Bytes()
	// Verify UTF-8 BOM
	if len(csvData) < 3 || csvData[0] != 0xEF || csvData[1] != 0xBB || csvData[2] != 0xBF {
		t.Errorf("expected UTF-8 BOM at start of CSV export")
	}

	// Create a new database for import testing
	sqlDB2, err := db.InitDB(filepath.Join(tmpDir, "ledger_import.db"))
	if err != nil {
		t.Fatalf("InitDB import failed: %v", err)
	}
	defer sqlDB2.Close()

	repo2 := db.NewRepository(sqlDB2)
	svc2 := NewLedgerService(repo2)

	// Import CSV data
	imported, err := svc2.ImportCSV(ctx, bytes.NewReader(csvData))
	if err != nil {
		t.Fatalf("ImportCSV failed: %v", err)
	}

	if imported != 2 {
		t.Errorf("expected 2 imported expenses, got %d", imported)
	}

	// Verify imported data
	importedList, err := svc2.ListExpensesByMonth(ctx, "2026-08")
	if err != nil {
		t.Fatalf("ListExpensesByMonth failed: %v", err)
	}

	if len(importedList) != 2 {
		t.Errorf("expected 2 expenses in imported DB, got %d", len(importedList))
	}
}
