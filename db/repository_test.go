package db

import (
	"context"
        "path/filepath"
	"testing"
)

func TestRepositoryOperations(t *testing.T) {
	ctx := context.Background()

	// Initialize in-memory SQLite database using shared cache for connection persistence
	sqlDB, err := InitDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer sqlDB.Close()

	repo := NewRepository(sqlDB)

	t.Run("Create and List Expenses", func(t *testing.T) {
		tests := []struct {
			name        string
			expense     Expense
			wantCategory string
			wantAmount  int64
		}{
			{
				name: "June Food Expense",
				expense: Expense{
					SpentDate:   "2026-06-15",
					Category:    "Food",
					Description: "Lunch",
					Amount:      1500,
				},
				wantCategory: "Food",
				wantAmount:  1500,
			},
			{
				name: "June Transport Expense",
				expense: Expense{
					SpentDate:   "2026-06-20",
					Category:    "Transport",
					Description: "Subway pass",
					Amount:      3200,
				},
				wantCategory: "Transport",
				wantAmount:  3200,
			},
			{
				name: "May Food Expense",
				expense: Expense{
					SpentDate:   "2026-05-10",
					Category:    "Food",
					Description: "Groceries",
					Amount:      5000,
				},
				wantCategory: "Food",
				wantAmount:  5000,
			},
		}

		var createdIDs []int64
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				created, err := repo.CreateExpense(ctx, tc.expense)
				if err != nil {
					t.Fatalf("CreateExpense failed: %v", err)
				}
				if created.ID == 0 {
					t.Errorf("expected non-zero expense ID")
				}
				if created.CreatedAt == "" {
					t.Errorf("expected populated CreatedAt timestamp")
				}
				createdIDs = append(createdIDs, created.ID)
			})
		}

		// Test ListExpensesByMonth with filtering ("2026-06")
		t.Run("List By Month 2026-06", func(t *testing.T) {
			expenses, err := repo.ListExpensesByMonth(ctx, "2026-06")
			if err != nil {
				t.Fatalf("ListExpensesByMonth failed: %v", err)
			}
			if len(expenses) != 2 {
				t.Errorf("expected 2 expenses for 2026-06, got %d", len(expenses))
			}
			// Ordered by spent_date DESC, id DESC: June 20 (Transport) should be before June 15 (Food)
			if expenses[0].Category != "Transport" {
				t.Errorf("expected Transport first (spent_date DESC), got %s", expenses[0].Category)
			}
		})

		// Test ListExpensesByMonth with empty string (all expenses)
		t.Run("List All Expenses", func(t *testing.T) {
			expenses, err := repo.ListExpensesByMonth(ctx, "")
			if err != nil {
				t.Fatalf("ListExpensesByMonth all failed: %v", err)
			}
			if len(expenses) != 3 {
				t.Errorf("expected 3 total expenses, got %d", len(expenses))
			}
		})

		// Test UpdateExpense
		t.Run("Update Expense", func(t *testing.T) {
			expToUpdate := Expense{
				ID:          createdIDs[0],
				SpentDate:   "2026-06-16",
				Category:    "Food & Drink",
				Description: "Business Lunch",
				Amount:      1800,
			}
			err := repo.UpdateExpense(ctx, expToUpdate)
			if err != nil {
				t.Fatalf("UpdateExpense failed: %v", err)
			}

			expenses, err := repo.ListExpensesByMonth(ctx, "2026-06")
			if err != nil {
				t.Fatalf("ListExpensesByMonth failed: %v", err)
			}

			var found bool
			for _, e := range expenses {
				if e.ID == expToUpdate.ID {
					found = true
					if e.Category != "Food & Drink" || e.Amount != 1800 || e.SpentDate != "2026-06-16" {
						t.Errorf("expense not updated correctly: %+v", e)
					}
				}
			}
			if !found {
				t.Errorf("updated expense not found in list")
			}
		})

		// Test MonthlySummary
		t.Run("Monthly Summary 2026-06", func(t *testing.T) {
			total, byCategory, err := repo.MonthlySummary(ctx, "2026-06")
			if err != nil {
				t.Fatalf("MonthlySummary failed: %v", err)
			}
			// Food & Drink: 1800, Transport: 3200 -> Total: 5000
			if total != 5000 {
				t.Errorf("expected total 5000, got %d", total)
			}
			if byCategory["Food & Drink"] != 1800 {
				t.Errorf("expected Food & Drink summary 1800, got %d", byCategory["Food & Drink"])
			}
			if byCategory["Transport"] != 3200 {
				t.Errorf("expected Transport summary 3200, got %d", byCategory["Transport"])
			}
		})

		// Test DeleteExpense
		t.Run("Delete Expense", func(t *testing.T) {
			err := repo.DeleteExpense(ctx, createdIDs[2]) // Delete May expense
			if err != nil {
				t.Fatalf("DeleteExpense failed: %v", err)
			}

			all, err := repo.ListExpensesByMonth(ctx, "")
			if err != nil {
				t.Fatalf("ListExpensesByMonth failed: %v", err)
			}
			if len(all) != 2 {
				t.Errorf("expected 2 expenses remaining, got %d", len(all))
			}
		})
	})
}
