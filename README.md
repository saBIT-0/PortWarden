# PortWarden

A small terminal app that shows what is listening on your machine's network ports and lets you stop it.

[![CI](https://github.com/saBIT-0/PortWarden/actions/workflows/ci.yml/badge.svg)](https://github.com/saBIT-0/PortWarden/actions/workflows/ci.yml)

![PortWarden listing listening ports on Windows](docs/screenshot.png)

## What is this?

You start a dev server and it dies with `address already in use`. Something is holding the port, but what? The usual routine is `netstat -ano | findstr :3000` on Windows or `lsof -i :3000` on macOS and Linux, then copying a PID, then `taskkill` or `kill`.

PortWarden puts that whole routine on one screen: a live list of every listening port with the process behind it, a search box, and a key that stops the process. No flags to remember.

It is written in Go, built on [Bubble Tea](https://github.com/charmbracelet/bubbletea), and runs on Linux, macOS and Windows.

## What you get

- Every listening TCP port and every bound UDP port, sorted by port number
- PID, process name, memory (RSS in MB), full command line and working directory for each one
- A refresh every 2 seconds that leaves your selection where it is
- Live filtering: press `/` and type a port, a process name or part of a command
- A detail panel under the table with the complete command and working directory of the selected row
- `x` to terminate a process, `X` to kill it. Both ask for confirmation first

## Install

You need Go 1.23 or newer.

```sh
go install github.com/saBIT-0/PortWarden@latest
```

This puts a `PortWarden` binary into your Go bin directory (`~/go/bin`, or `%USERPROFILE%\go\bin` on Windows). Make sure that directory is on your `PATH`.

To build it yourself:

```sh
git clone https://github.com/saBIT-0/PortWarden.git
cd PortWarden
go build -o PortWarden .
```

On Windows use `go build -o PortWarden.exe .` instead.

## Run

```sh
PortWarden
```

Or, from the project folder, without building: `go run .`

On Windows, use Windows Terminal or PowerShell. Some other terminals, such as the default Git Bash window, may not draw full-screen apps like this one properly.

## Keys

| Key | What it does |
| --- | --- |
| `↑` `↓` or `k` `j` | Move the selection |
| `PgUp` `PgDn` | Move a page at a time |
| `Home` `g` / `End` `G` | Jump to the first / last row |
| `/` | Start filtering by port, name or command |
| `Enter` | Keep the filter and go back to the table |
| `Esc` | Clear the filter, or cancel a confirmation |
| `x` | Terminate the selected process (SIGTERM), asks `y/n` first |
| `X` | Kill the selected process (SIGKILL), asks `y/n` first |
| `q`, `Ctrl+C` | Quit |

## Why do I see so many N/A?

Reading another process's name, memory, command line or working directory needs permission. Without it PortWarden shows `N/A` instead of failing, as in the screenshot where most system processes are masked.

Start the terminal as Administrator (Windows) or run with `sudo` (Linux, macOS) to see more. A few protected system processes stay hidden even then. The same goes for stopping a process: you can only stop your own unless you have elevated rights.

## Good to know

- UDP has no real "listening" state. PortWarden lists UDP sockets that are bound to a local port and not connected to a remote address.
- If the same port is open on both IPv4 and IPv6, it shows up once.
- On Windows there are no POSIX signals, so `x` and `X` both end the process right away.
- PortWarden refuses to signal its own process.

## Development

```sh
go vet ./...
go test -race ./...
go build -o PortWarden .
```

| Path | Responsibility |
| --- | --- |
| `main.go` | Connects the scanner to the UI and starts the full-screen program |
| `internal/scanner` | All system access: listing sockets, reading process details, sending signals (via [gopsutil](https://github.com/shirou/gopsutil)) |
| `internal/ui` | The Bubble Tea model: table, filter, detail panel, confirmations, help line |

The scanner functions are handed to the UI as arguments, so the UI tests run against fake data and never touch your real processes.

Coding rules for this repo live in [CLAUDE.md](./CLAUDE.md). CI runs `go vet` and `go test -race` and builds on Linux, macOS and Windows.

`demo.tape` is a [VHS](https://github.com/charmbracelet/vhs) script for recording a demo GIF: `vhs demo.tape`.
