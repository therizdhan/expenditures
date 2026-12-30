package db

import (
        "context"
        "database/sql"
        _ "embed"
        "fmt"
        "os"
        "path/filepath"
        "time"

        _ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

// InitDB initializes the SQLite database at dbPath, creates parent directories if needed,
// applies pragmas (WAL mode, busy timeout), executes schema.sql, and verifies connection with Ping.
func InitDB(dbPath string) (*sql.DB, error) {
        var dsn string
        if dbPath == ":memory:" {
                dsn = "file::memory:?mode=memory&cache=shared&_pragma=busy_timeout(5000)"
        } else {
                dir := filepath.Dir(dbPath)
                if dir != "" && dir != "." {
                        if err := os.MkdirAll(dir, 0755); err != nil {
                                return nil, fmt.Errorf("failed to create database directory: %w", err)
                        }
                }
                dsn = fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", dbPath)
        }

        db, err := sql.Open("sqlite", dsn)
        if err != nil {
                return nil, fmt.Errorf("failed to open database: %w", err)
        }

        if dbPath == ":memory:" {
                db.SetMaxOpenConns(1)
        }

        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()

        // Verify connection with Ping
        if err := db.PingContext(ctx); err != nil {
                db.Close()
                return nil, fmt.Errorf("failed to ping database: %w", err)
        }

        // Execute schema.sql to create tables and indexes
        if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
                db.Close()
                return nil, fmt.Errorf("failed to execute database schema: %w", err)
        }

        return db, nil
}
