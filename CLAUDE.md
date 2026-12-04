# CLAUDE.md – Development rules for portwarden

portwarden is an interactive TUI manager of local listening ports and processes.

## Language and architecture
- Write idiomatic Go 1.23+.
- Use the Model-Update-View architecture from the Bubble Tea library.
- Reading data from the system belongs exclusively in `internal/scanner`.
- UI logic belongs in `internal/ui`.

## Error handling
- Never ignore errors (`_ = err`); always handle them properly (return, wrap with `%w`, or display them in the UI).

## Style
- Do not add unnecessary comments that explain obvious code.

## Before every commit
- Always run `go test ./...` and `go vet ./...`; commit only when both pass.

## Project layout
- `main.go` only wires `scanner.Scan` and `scanner.Terminate` into `ui.New`.
- `internal/scanner` owns every system call: listing listeners, reading process details, sending signals.
- `internal/ui` owns the Bubble Tea model and receives scanner functions as arguments (`ScanFunc`, `KillFunc`), which keeps it testable.
- The Go module path is `github.com/saBIT-0/PortWarden` (case-sensitive, must match the GitHub repository name).

## Commands
- `go vet ./...`
- `go test -race ./...`
- `go build -o PortWarden .`
- `vhs demo.tape` regenerates `demo.gif`.
