// Package state persists UI preferences between runs.
//
// State is machine local (which view was active, which directories were
// folded) and lives in the platform's state directory, deliberately apart
// from the user config directory: dotfiles managers should be able to sync
// config without dragging per-machine UI state along.
package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
)

// State holds the UI preferences remembered across runs.
type State struct {
	// View is the last active view mode: "tree" or "list".
	View string `json:"view,omitempty"`
	// Collapsed holds the collapsed tree directories per scan root.
	Collapsed map[string][]string `json:"collapsed,omitempty"`
}

// Load reads the state file. A missing or broken file yields an empty
// state: the cache must never prevent startup.
func Load() State {
	s := State{Collapsed: map[string][]string{}}
	data, err := os.ReadFile(path())
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil || s.Collapsed == nil {
		return State{Collapsed: map[string][]string{}}
	}
	return s
}

// Save writes the state file atomically (temp file + rename). Failures are
// ignored: losing a preference is harmless.
func (s State) Save() {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	p := path()
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, "state-*.json")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}
	_ = os.Rename(tmp.Name(), p)
}

func path() string {
	return filepath.Join(dir(), "git-glance", "state.json")
}

// dir is the platform's state directory: $XDG_STATE_HOME when set,
// ~/.local/state on Linux, Application Support on macOS and
// %LOCALAPPDATA% on Windows.
func dir() string {
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return d
	}
	switch runtime.GOOS {
	case "darwin", "windows":
		if base, err := os.UserConfigDir(); err == nil {
			return base
		}
	default:
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, ".local", "state")
		}
	}
	return "."
}
