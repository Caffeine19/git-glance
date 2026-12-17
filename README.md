# git-glance

A terminal tool for glancing at the git status of many repositories at once: it scans every git repository in a directory tree in one pass, shows each repository's branch, uncommitted changes, ahead/behind counts, and last commit time in a single list, and lets you push / pull / open the file manager on them directly.

Written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea). It shells out to the system `git` command (rather than the go-git library), so SSH keys, credential helpers, and proxy configuration behave exactly as they do in your terminal.

![git-glance showing the status of many repositories at once](docs/screenshot.png)

## Build

```sh
go build -o git-glance ./cmd/git-glance
```

## Usage

```sh
git-glance            # scan the current directory
git-glance ~/Code     # scan a specific directory
```

## Keybindings

| Key | Action |
| --- | --- |
| `j` / `k` (`↑`/`↓`) | Move the cursor up / down |
| `g` / `G` | Jump to the first / last item |
| `t` | Toggle tree / list view (tree view groups by directory, directory rows are collapsible, and shows aggregated subtree status) |
| `h` / `l` | Tree view: collapse / expand the directory under the cursor (arrow keys `←`/`→` are equivalent) |
| `space` | List view: multi-select repositories; tree view: multi-select repositories / collapse directories |
| `enter` | Open repository details (file list, branch, sync status), `esc` to go back; in tree view, collapse/expand a directory row |
| `p` | Pull (`--ff-only`, so no accidental merge commits); applies to all selected repositories, or the one under the cursor when nothing is selected |
| `P` | Push, with the same scope as above |
| `o` | Open with the system file manager (macOS `open` / Linux `xdg-open` / Windows `explorer`) |
| `r` | Rescan and refresh the status of all repositories |
| `/` | Filter search (matches repository name, path, branch), `enter` to apply, `esc` to clear |
| `q` | Quit |

## Columns

`REPO` repository name · `BRANCH` branch · `DIRTY` number of uncommitted files (including untracked) · `SYNC` `↑unpushed ↓behind` (`—` means no upstream) · `LAST` last commit time · `STATUS` status icon: `○ clean` / `● dirty` / `↑ unpushed` / `↓ behind` / `↕ diverged` / `! error` (Nerd Font variants with `nerdFont` enabled, see [Configuration](#configuration)) · `PATH` full repository path (fills the remaining width; the table spans the whole terminal)

## Configuration

An optional JSON config file (a missing file simply means defaults):

- Linux and macOS: `$XDG_CONFIG_HOME/git-glance/config.json`, defaulting to `~/.config/git-glance/config.json` — XDG on macOS too, following bat and yazi
- Windows: `%APPDATA%\git-glance\config.json`

```json
{
  "nerdFont": true
}
```

- **`nerdFont`** (default `false`): render UI icons as [Nerd Font](https://www.nerdfonts.com/) glyphs — status icons become check / asterisk / fork / arrow / warning icons, and the tree chevrons and folder markers are upgraded too. Only enable this when the terminal font is a Nerd Font patched font, otherwise the glyphs render as missing-character boxes. The `↑`/`↓` sync counts and `—` placeholders stay standard Unicode either way.

## Behavior notes

- **Full-screen layout**: the list fills the entire terminal window, with a status bar at the bottom: on the left is the status area (an input box while searching with `/`, a spinner with the action name while a push/pull/refresh is running, and a result message when done — only one of the three is shown at a time), and on the right are keybinding hints.
- **Tree view**: `t` switches between the list and tree views. The tree view groups by directory, directory rows are collapsible, and each shows aggregated subtree status (total uncommitted count, ↑↓ totals, worst status); running `p`/`P`/`o` on a directory row applies to every repository under it.
- **Action feedback**: refresh / pull / push show spinner animations and stay visible for at least ~0.8 seconds, so fast operations don't flash by unnoticed.
- **Remembered view state**: the tree / list view and the directory collapse state in tree view are persisted automatically (recorded separately per scan root) and restored on the next launch. State is stored in the platform's state directory (Linux `~/.local/state/git-glance/state.json`, macOS `~/Library/Application Support/git-glance/`, Windows `%LOCALAPPDATA%\git-glance\`, overridable via `XDG_STATE_HOME`), separate from the user config directory so it won't be swept away by dotfiles syncing.
- **Colors**: uses standard ANSI colors instead of hardcoded values, automatically following the terminal's color theme.
- **push / pull suspend the UI and hand the terminal back to git**: credential prompts and SSH password entry work normally, and the repository's status is refreshed automatically when the command finishes. (This is `tea.ExecProcess` behavior: the TUI temporarily exits, git takes over the terminal directly, and the UI is restored afterwards.)
- **Concurrent scanning**: status fetching runs with 8 concurrent workers; the UI renders first and data refreshes as it arrives; an error in a single repository only affects that row.
- **Scan rules**: skips directories such as `node_modules`, `vendor`, `dist`, `build`, `target`, `.venv`, etc.; once a `.git` directory is found it does not descend further, so submodules and nested repositories never show up twice.
- **Symbolic links**: follows links that point to directories (e.g. `~/Code` linking to a link folder on another disk), with automatic cycle detection, so it never loops forever or scans the same directory twice.
- **Busy protection**: a repository with an ongoing push/pull is marked busy, and no new operations are started on it meanwhile.

## Development

```sh
go test ./...     # parsing, scanning, and UI unit tests (including real git repository scenarios)
go vet ./...
```
