package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadMissingFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if got := Load(); got.NerdFont {
		t.Errorf("Load() = %+v, want defaults", got)
	}
}

func TestLoadNerdFont(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	p := filepath.Join(dir, "git-glance", "config.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(`{"nerdFont": true}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := Load(); !got.NerdFont {
		t.Errorf("Load() = %+v, want NerdFont true", got)
	}
}

func TestLoadBrokenFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	p := filepath.Join(dir, "git-glance", "config.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := Load(); got.NerdFont {
		t.Errorf("Load() = %+v, want defaults", got)
	}
}

func TestDefaultPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("windows defaults to %APPDATA%")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	want := filepath.Join(home, ".config", "git-glance", "config.json")
	if got := path(); got != want {
		t.Errorf("path() = %q, want %q", got, want)
	}
}
