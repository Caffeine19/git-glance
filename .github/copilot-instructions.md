# Project Guidelines

## TUI conventions

- Default to a full-screen layout: the list fills the terminal's full height, and the table stretches to the full terminal width.
- The bottom keybindings bar doubles as the status bar: the left side is the status area (search input while filtering, spinner + terse action name while an action runs, result message when done — exactly one of the three at a time); the right side holds the keybinding hints. Keep action text terse (e.g. `refresh`, not `refresh <repo>`).
- Directory rows in tree view are pure folders: show only the folder name (with item count) and leave BRANCH / DIRTY / SYNC / LAST / STATUS / PATH empty.
- Spinner actions (refresh / pull / push) must stay visible for a minimum duration (~0.8s) so fast operations don't flash by unnoticed.

## Colors

- Use standard ANSI colors so the TUI follows the terminal's theme. Never hardcode color values.

## Build and Test

- Build: `go build -o git-glance ./cmd/git-glance`
- Validate changes with `go test ./...` and `go vet ./...`.
- Do not manually exercise keybindings or run the TUI for verification — interactive testing is the user's job. A clean build and passing tests are sufficient.

## Documentation

- Keep [README.md](../README.md) in sync whenever keybindings or behavior change (keybindings table, columns, behavior notes).
