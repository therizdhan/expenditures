# Expenditure Tracker App

A modular, lightweight Go expenditure tracker built with the standard library (`net/http` for Go 1.22+ routing), `modernc.org/sqlite` (pure Go SQLite driver with WAL mode), and `database/sql`.

---

## What is this App For?
The Expenditure Tracker app allows users to record, categorize, update, delete, and analyze daily and monthly expenditures. Key capabilities include:
- **Exact Integer Currency Storage**: Avoids floating-point precision issues by storing amounts in exact integer currency units (no decimals).
- **SQLite WAL Mode**: High-performance concurrent reads and writes with SQLite Write-Ahead Logging.
- **Business Logic & Validation**: Strict input validation for dates (`YYYY-MM-DD`), non-empty categories and descriptions, and positive amounts.
- **CSV Export & Import**: Clean CSV export (with UTF-8 BOM for Microsoft Excel compatibility) and robust import validation.
- **Currency Formatting**: Formats currency amounts with dot thousands separators (e.g., `150000` -> `"150.000"`).

---

## System Requirements
- **Go 1.22+** (tested with Go 1.23)
- **Docker & Docker Compose** (optional, for containerized execution)

---

## Project Structure
```text
├── Dockerfile              # Multi-stage Docker build (golang:1.23-alpine -> alpine:latest)
├── docker-compose.yml      # Docker Compose configuration (port 8080, volume mount ./data)
├── go.mod                  # Go module definition
├── db/
│   ├── schema.sql          # SQLite schema & indexes
│   ├── db.go               # Database initialization & WAL pragmas
│   ├── db_test.go          # Database unit tests
│   ├── repository.go       # Data access layer (CRUD, summaries)
│   └── repository_test.go  # Repository unit tests
├── services/
│   ├── ledger.go           # Business logic, validation, currency formatting, CSV import/export
│   └── ledger_test.go      # Service & CSV round-trip unit tests
└── README.md
```

---

## Setup Instructions

1. **Clone the Repository**:
   ```bash
   git clone <repository-url>
   cd expenditure-app
   ```

2. **Download Dependencies**:
   ```bash
   go mod download
   ```

---

## How to Run the App

### Option A: Run Locally with Go
1. Set the database path environment variable (optional; defaults to `./data/expenses.db`):
   ```bash
   export DB_PATH="./data/expenses.db"
   export PORT="8080"
   ```
2. Run tests to verify setup:
   ```bash
   go test -v -race ./...
   ```

### Option B: Run with Docker & Docker Compose
1. Build and start containers in the background:
   ```bash
   docker compose up --build -d
   ```
2. The application will be accessible at `http://localhost:8080`.
3. SQLite database files are persistently stored in the host `./data` directory.
4. Stop containers:
   ```bash
   docker compose down
   ```
