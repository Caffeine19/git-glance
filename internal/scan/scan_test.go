package scan

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestRepos(t *testing.T) {
	root := t.TempDir()
	mkdir(t, filepath.Join(root, "alpha", ".git"))
	mkdir(t, filepath.Join(root, "beta"))
	write := filepath.Join(root, "beta", ".git")
	if err := os.WriteFile(write, []byte("gitdir: ../elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mkdir(t, filepath.Join(root, "plain"))
	mkdir(t, filepath.Join(root, "node_modules", "pkg", ".git"))
	mkdir(t, filepath.Join(root, "vendor", "pkg", ".git"))
	// Nested repo inside a repo: must not be listed a second time.
	mkdir(t, filepath.Join(root, "alpha", "nested", ".git"))

	got, err := Repos(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(root, "alpha"), filepath.Join(root, "beta")}
	if !slices.Equal(got, want) {
		t.Errorf("Repos() = %v, want %v", got, want)
	}
}

func TestReposRootItself(t *testing.T) {
	root := t.TempDir()
	mkdir(t, filepath.Join(root, ".git"))
	mkdir(t, filepath.Join(root, "child", ".git"))

	got, err := Repos(root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{root}) {
		t.Errorf("Repos() = %v, want [%s]", got, root)
	}
}

func TestReposEmpty(t *testing.T) {
	got, err := Repos(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("Repos() = %v, want empty", got)
	}
}

func TestReposFollowsSymlinkedRoot(t *testing.T) {
	real := t.TempDir()
	mkdir(t, filepath.Join(real, "repo", ".git"))
	root := filepath.Join(t.TempDir(), "code")
	if err := os.Symlink(real, root); err != nil {
		t.Fatal(err)
	}

	got, err := Repos(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(root, "repo")}
	if !slices.Equal(got, want) {
		t.Errorf("Repos() = %v, want %v", got, want)
	}
}

func TestReposFollowsLinkedFolders(t *testing.T) {
	other := t.TempDir()
	mkdir(t, filepath.Join(other, "repo", ".git"))
	root := t.TempDir()
	if err := os.Symlink(other, filepath.Join(root, "work")); err != nil {
		t.Fatal(err)
	}

	got, err := Repos(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(root, "work", "repo")}
	if !slices.Equal(got, want) {
		t.Errorf("Repos() = %v, want %v", got, want)
	}
}

func TestReposSymlinkCycle(t *testing.T) {
	root := t.TempDir()
	mkdir(t, filepath.Join(root, "repo", ".git"))
	mkdir(t, filepath.Join(root, "loop"))
	if err := os.Symlink(root, filepath.Join(root, "loop", "up")); err != nil {
		t.Fatal(err)
	}

	got, err := Repos(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(root, "repo")}
	if !slices.Equal(got, want) {
		t.Errorf("Repos() = %v, want %v", got, want)
	}
}
