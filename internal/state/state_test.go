package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	want := State{
		View:      "tree",
		Collapsed: map[string][]string{"/repos": {"custom/forked", "work"}},
	}
	want.Save()

	got := Load()
	if got.View != want.View {
		t.Errorf("View = %q, want %q", got.View, want.View)
	}
	if len(got.Collapsed["/repos"]) != 2 {
		t.Errorf("Collapsed = %v, want 2 entries", got.Collapsed)
	}
}

func TestLoadMissingFile(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	got := Load()
	if got.View != "" || len(got.Collapsed) != 0 {
		t.Errorf("Load() = %+v, want empty state", got)
	}
}

func TestLoadBrokenFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	p := filepath.Join(dir, "git-glance", "state.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := Load()
	if got.View != "" || len(got.Collapsed) != 0 {
		t.Errorf("Load() = %+v, want empty state", got)
	}
}
