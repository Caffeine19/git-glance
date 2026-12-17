// Package config reads the user's hand-written configuration.
//
// Config is global and user-owned, unlike machine-local UI state: it lives
// in the platform's config directory so dotfiles managers can sync it,
// while state stays in the state directory.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
)

// Config holds the user's preferences.
type Config struct {
	// NerdFont switches UI icons to Nerd Font glyphs. Off by default:
	// without a patched font the private-use glyphs render as missing
	// characters.
	NerdFont bool `json:"nerdFont"`
}

// Load reads the config file. A missing or broken file yields defaults:
// configuration must never prevent startup.
func Load() Config {
	var c Config
	data, err := os.ReadFile(path())
	if err != nil {
		return c
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}
	}
	return c
}

func path() string {
	return filepath.Join(dir(), "git-glance", "config.json")
}

// dir is the platform's config directory: $XDG_CONFIG_HOME when set,
// otherwise ~/.config on Unix — including macOS, where terminal tools like
// bat and yazi use XDG rather than ~/Library/Application Support — and
// %APPDATA% on Windows.
func dir() string {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return d
	}
	if runtime.GOOS != "windows" {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, ".config")
		}
	}
	if base, err := os.UserConfigDir(); err == nil {
		return base
	}
	return "."
}
