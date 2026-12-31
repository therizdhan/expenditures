package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"expenditures/db"
	"expenditures/services"
)

//go:embed templates/* static/*
var contentFS embed.FS

// Handler encapsulates HTTP handlers and dependencies for the web UI.
type Handler struct {
	service *services.LedgerService
	tmpl    *template.Template
}

// NewHandler initializes a Handler with parsed templates and ledger service.
func NewHandler(service *services.LedgerService) (*Handler, error) {
	tmpl, err := template.New("").Funcs(template.FuncMap{
		"FormatCurrency": services.FormatCurrency,
	}).ParseFS(contentFS, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML templates: %w", err)
	}
	return &Handler{
		service: service,
		tmpl:    tmpl,
	}, nil
}

// RegisterRoutes registers all web and API routes on the provided ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.HandleIndex)
	mux.HandleFunc("POST /expenses", h.HandleCreateExpense)
	mux.HandleFunc("GET /expenses/{id}/edit", h.HandleEditExpenseForm)
	mux.HandleFunc("GET /expenses/{id}", h.HandleGetExpenseRow)
	mux.HandleFunc("PUT /expenses/{id}", h.HandleUpdateExpense)
	mux.HandleFunc("DELETE /expenses/{id}", h.HandleDeleteExpense)
	mux.HandleFunc("GET /export.csv", h.HandleExportCSV)
	mux.HandleFunc("GET /sw.js", h.HandleServiceWorker)

	staticSub, err := fs.Sub(contentFS, "static")
	if err != nil {
		panic(fmt.Sprintf("failed to create static sub filesystem: %v", err))
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))
}

// HandleServiceWorker serves sw.js with the required Service-Worker-Allowed header.
func (h *Handler) HandleServiceWorker(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Service-Worker-Allowed", "/")
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	swBytes, err := fs.ReadFile(contentFS, "static/sw.js")
	if err != nil {
		http.Error(w, "Service worker not found", http.StatusNotFound)
		return
	}
	w.Write(swBytes)
}

// PageData holds data passed to index.html
type PageData struct {
	Expenses  []db.Expense
	YearMonth string
	Total     int64
	Today     string
}

// HandleIndex renders the main spreadsheet UI.
func (h *Handler) HandleIndex(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	yearMonth := strings.TrimSpace(r.URL.Query().Get("month"))

	expenses, err := h.service.ListExpensesByMonth(ctx, yearMonth)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	total, _, err := h.service.MonthlySummary(ctx, yearMonth)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := PageData{
		Expenses:  expenses,
		YearMonth: yearMonth,
		Total:     total,
		Today:     time.Now().Format("2006-01-02"),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// HandleCreateExpense handles quick-add of a new expense.
func (h *Handler) HandleCreateExpense(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	yearMonth := strings.TrimSpace(r.URL.Query().Get("month"))

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	amountStr := strings.TrimSpace(r.FormValue("amount"))
	amount, err := strconv.ParseInt(amountStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid amount", http.StatusBadRequest)
		return
	}

	exp := db.Expense{
		SpentDate:   strings.TrimSpace(r.FormValue("spent_date")),
		Category:    strings.TrimSpace(r.FormValue("category")),
		Description: strings.TrimSpace(r.FormValue("description")),
		Amount:      amount,
	}

	created, err := h.service.CreateExpense(ctx, exp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	total, _, err := h.service.MonthlySummary(ctx, yearMonth)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "row", created); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, `<span id="total-badge" class="badge" hx-swap-oob="true">%s</span>`, services.FormatCurrency(total))
}

// HandleEditExpenseForm renders the editable form row for an expense.
func (h *Handler) HandleEditExpenseForm(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid expense ID", http.StatusBadRequest)
		return
	}

	exp, err := h.service.GetExpense(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "row-edit", exp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// HandleGetExpenseRow renders the view-mode row for an expense (used when canceling edit).
func (h *Handler) HandleGetExpenseRow(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid expense ID", http.StatusBadRequest)
		return
	}

	exp, err := h.service.GetExpense(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "row", exp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// HandleUpdateExpense handles updating an existing expense.
func (h *Handler) HandleUpdateExpense(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid expense ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	amountStr := strings.TrimSpace(r.FormValue("amount"))
	amount, err := strconv.ParseInt(amountStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid amount", http.StatusBadRequest)
		return
	}

	exp := db.Expense{
		ID:          id,
		SpentDate:   strings.TrimSpace(r.FormValue("spent_date")),
		Category:    strings.TrimSpace(r.FormValue("category")),
		Description: strings.TrimSpace(r.FormValue("description")),
		Amount:      amount,
	}

	if err := h.service.UpdateExpense(ctx, exp); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updated, err := h.service.GetExpense(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	yearMonth := strings.TrimSpace(r.URL.Query().Get("month"))
	total, _, err := h.service.MonthlySummary(ctx, yearMonth)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "row", updated); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, `<span id="total-badge" class="badge" hx-swap-oob="true">%s</span>`, services.FormatCurrency(total))
}

// HandleDeleteExpense handles deleting an expense.
func (h *Handler) HandleDeleteExpense(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid expense ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteExpense(ctx, id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	yearMonth := strings.TrimSpace(r.URL.Query().Get("month"))
	total, _, err := h.service.MonthlySummary(ctx, yearMonth)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<span id="total-badge" class="badge" hx-swap-oob="true">%s</span>`, services.FormatCurrency(total))
}

// HandleExportCSV streams the CSV export of expenses.
func (h *Handler) HandleExportCSV(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	yearMonth := strings.TrimSpace(r.URL.Query().Get("month"))

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="expenses.csv"`)

	if err := h.service.ExportCSV(ctx, yearMonth, w); err != nil {
		fmt.Printf("ExportCSV error: %v\n", err)
	}
}
