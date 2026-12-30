package db

import (
	"path/filepath"
	"testing"
)

func TestInitDB(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer db.Close()

	t.Run("Verify WAL mode", func(t *testing.T) {
		var journalMode string
		err := db.QueryRow("PRAGMA journal_mode;").Scan(&journalMode)
		if err != nil {
			t.Fatalf("failed to query journal_mode: %v", err)
		}
		if journalMode != "wal" {
			t.Errorf("expected journal mode 'wal', got '%s'", journalMode)
		}
	})

	t.Run("Verify expenses table exists", func(t *testing.T) {
		var name string
		err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='expenses';").Scan(&name)
		if err != nil {
			t.Fatalf("failed to query sqlite_master for expenses table: %v", err)
		}
		if name != "expenses" {
			t.Errorf("expected table 'expenses', got '%s'", name)
		}
	})

	t.Run("Verify spent_date index exists", func(t *testing.T) {
		var name string
		err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='index' AND name='idx_expenses_spent_date';").Scan(&name)
		if err != nil {
			t.Fatalf("failed to query sqlite_master for index: %v", err)
		}
		if name != "idx_expenses_spent_date" {
			t.Errorf("expected index 'idx_expenses_spent_date', got '%s'", name)
		}
	})

	t.Run("Verify insert and select expense", func(t *testing.T) {
		_, err := db.Exec(
			"INSERT INTO expenses (spent_date, category, description, amount) VALUES (?, ?, ?, ?)",
			"2026-03-30", "Food", "Groceries", 4550,
		)
		if err != nil {
			t.Fatalf("failed to insert expense: %v", err)
		}

		var category string
		var amount int
		err = db.QueryRow("SELECT category, amount FROM expenses WHERE spent_date = ?", "2026-03-30").Scan(&category, &amount)
		if err != nil {
			t.Fatalf("failed to query expense: %v", err)
		}
		if category != "Food" || amount != 4550 {
			t.Errorf("expected ('Food', 4550), got ('%s', %d)", category, amount)
		}
	})
}
