# PortWarden

[![CI](https://github.com/saBIT-0/PortWarden/actions/workflows/ci.yml/badge.svg)](https://github.com/saBIT-0/PortWarden/actions/workflows/ci.yml)

Interactive terminal UI for inspecting and managing local listening ports and processes. Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) and [Lip Gloss](https://github.com/charmbracelet/lipgloss).

![Demo](./demo.gif)

## Features

- Lists listening TCP and UDP ports, sorted by port, with PID, process name, RSS memory (MB), full command line and working directory
- Auto-refresh every 2 seconds; the cursor stays on the same row
- Live filter by port, process name or command
- Detail panel with the full command and working directory of the selected row
- Terminate (`SIGTERM`) or kill (`SIGKILL`) the selected process, always with a confirmation prompt
- Runs on Linux, macOS and Windows

## Installation

Requires Go 1.23 or newer.

```sh
go install github.com/saBIT-0/PortWarden@latest
```

Or build from source:

```sh
git clone https://github.com/saBIT-0/PortWarden.git
cd PortWarden
go build -o PortWarden .
./PortWarden
```

On Windows use `go build -o PortWarden.exe .` and run `PortWarden.exe`.

## Usage

Run `PortWarden` in a terminal. Information about processes owned by other users (PID, command line, working directory) may be unreadable without elevated privileges; such values are shown as `N/A`. Run with `sudo` (or as Administrator) to see everything and to signal processes you do not own.

On Windows both `x` and `X` terminate the process immediately, as POSIX signals are not available.

## Key bindings

| Key | Action |
| --- | --- |
| `↑` / `↓`, `k` / `j` | Move selection |
| `PgUp` / `PgDn` | Move by page |
| `Home` / `g`, `End` / `G` | Jump to first / last row |
| `/` | Start live filtering (port, name or command) |
| `Enter` | Accept the filter and return to the table |
| `Esc` | Clear the filter (also cancels a confirmation prompt) |
| `x` | Terminate selected process (`SIGTERM`), asks for confirmation |
| `X` | Kill selected process (`SIGKILL`), asks for confirmation |
| `y` / `n` | Confirm / cancel the prompt |
| `q`, `Ctrl+C` | Quit |

## Development

```sh
go vet ./...
go test -race ./...
go build -o PortWarden .
```

Project layout:

| Path | Responsibility |
| --- | --- |
| `main.go` | Wires the scanner into the UI and starts the alt-screen program |
| `internal/scanner` | All system access: listening sockets, process details, sending signals (via [gopsutil](https://github.com/shirou/gopsutil)) |
| `internal/ui` | Bubble Tea model: table, filter, detail panel, confirmations, help |

Development rules are described in [CLAUDE.md](./CLAUDE.md). CI runs `go vet` and `go test -race` and builds on Linux, macOS and Windows.

To re-record the demo GIF install [VHS](https://github.com/charmbracelet/vhs) and run:

```sh
vhs demo.tape
```
