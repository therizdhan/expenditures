# Project Rules
- Propose a concise file-by-file plan before modifying multiple files.
- Keep edits minimal, atomic, and strictly scoped to the request.
- Never modify `.env`, secrets, or production deployment configs without asking.
- Write clean, readable code: favor small single-purpose functions, clear naming, and early returns over deep nesting.
- Match existing project patterns, folder structure, and conventions before introducing new abstractions.

## Go Conventions & Verification
- Prefer the Go standard library (`net/http`, `database/sql`, `encoding/csv`, `html/template`); justify any new third-party dependency before adding it.
- Pass `context.Context` as the first parameter on all database and I/O functions.
- Return wrapped errors (`fmt.Errorf("...: %w", err)`) instead of panicking; never ignore returned errors.
- Write table-driven tests (`t.Run`) in `*_test.go` covering happy paths, invalid inputs, and edge cases.
- After every change, run `gofmt -w .`, `go vet ./...`, and `go test -race ./...` (plus `golangci-lint run` if installed) and fix all failures before finishing.
