# Expenditure Tracker PWA

A robust, modular, and lightweight Progressive Web Application (PWA) expenditure tracker built in Go using the standard library (`net/http` for Go 1.22+ routing), `modernc.org/sqlite` (pure Go SQLite driver with WAL mode), HTMX for reactive UI interactions, Pico.css for clean styling, and full offline-capable PWA support.

---

## Application Purpose & Capabilities
The Expenditure Tracker application empowers users to seamlessly record, categorize, update, delete, and analyze daily and monthly expenditures both online and offline. Key capabilities include:
- **Progressive Web App (PWA) Support**: Fully installable as a standalone app with offline support, service worker caching (Network-First for data routes, Cache-First for static assets), and manifest integration.
- **Exact Integer Currency Storage**: Eliminates floating-point precision errors by storing amounts in exact integer currency units.
- **High-Performance SQLite WAL Mode**: Enables concurrent, low-latency reads and writes using SQLite Write-Ahead Logging.
- **Strict Validation & Business Logic**: Validates dates (`YYYY-MM-DD`), non-empty categories and descriptions, and positive amounts.
- **CSV Export & Import**: Robust CSV export with UTF-8 BOM compatibility for spreadsheet applications like Microsoft Excel.
- **Reactive UI via HTMX**: Instant table updates, inline row editing, and dynamic monthly summaries without full-page reloads.

---

## System Requirements
- **Go 1.22+** (tested with Go 1.23)
- **Docker & Docker Compose** (optional, for containerized deployment)
- **Modern Web Browser** with Service Worker and PWA support (Chrome, Firefox, Safari, Edge)

---

## Project Structure
```text
├── Dockerfile              # Multi-stage Docker build with built-in test runner
├── docker-compose.yml      # Docker Compose configuration (port 8080, volume mount ./data)
├── go.mod                  # Go module definition
├── cmd/
│   └── server/
│       └── main.go         # Application entrypoint & HTTP server lifecycle
├── db/
│   ├── schema.sql          # SQLite schema & indexes
│   ├── db.go               # Database initialization & WAL pragmas
│   ├── db_test.go          # Database unit tests
│   ├── repository.go       # Data access layer (CRUD, summaries)
│   └── repository_test.go  # Repository unit tests
├── services/
│   ├── ledger.go           # Business logic, validation, currency formatting, CSV import/export
│   └── ledger_test.go      # Service unit tests
└── web/
    ├── handlers.go         # HTTP handlers, routing, embedded template/static filesystem, SW handler
    ├── static/
    │   ├── manifest.json   # PWA web app manifest
    │   ├── sw.js           # Service worker (caching & offline fallback)
    │   ├── icon-192.svg    # PWA 192x192 icon
    │   └── icon-512.svg    # PWA 512x512 icon
    └── templates/
        ├── index.html      # Main dashboard template, responsive CSS, PWA setup & SW registration
        └── row.html        # Expense row & inline editing templates
```

---

## Setup Instructions

1. **Clone the Repository**:
   ```bash
   git clone <repository-url>
   cd expenditures
   ```

2. **Download Dependencies**:
   ```bash
   go mod download
   ```

---

## How to Run the App

### Option A: Run Locally with Go
1. Set environment variables (optional; defaults to `./data/expenses.db` and port `8080`):
   ```bash
   export DB_PATH="./data/expenses.db"
   export PORT="8080"
   ```
2. Run tests to verify setup:
   ```bash
   go test -v -race ./...
   ```
3. Start the application server:
   ```bash
   go run cmd/server/main.go
   ```
4. Open `http://localhost:8080` in your browser.

### Option B: Run with Docker & Docker Compose
1. Build and start containers in the background (tests run automatically during image build):
   ```bash
   docker compose up --build -d
   ```
2. Access the application at `http://localhost:8080`.
3. SQLite database files are persistently stored in the host `./data` directory.
4. Stop containers:
   ```bash
   docker compose down
   ```
