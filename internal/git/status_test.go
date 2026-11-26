package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"git-glance/internal/model"
)

func TestParseStatusBranchInfo(t *testing.T) {
	out := "# branch.oid 6ccb2867a679456b24ba3acb5ffa4080f6c3d0d2\n" +
		"# branch.head main\n" +
		"# branch.upstream origin/main\n" +
		"# branch.ab +3 -2\n"
	r := ParseStatus([]byte(out))
	if r.Branch != "main" {
		t.Errorf("Branch = %q, want main", r.Branch)
	}
	if r.NoUpstream {
		t.Error("NoUpstream = true, want false")
	}
	if r.Upstream != "origin/main" {
		t.Errorf("Upstream = %q, want origin/main", r.Upstream)
	}
	if r.Ahead != 3 || r.Behind != 2 {
		t.Errorf("Ahead/Behind = %d/%d, want 3/2", r.Ahead, r.Behind)
	}
}

func TestParseStatusDetached(t *testing.T) {
	out := "# branch.oid 6ccb2867a679456b24ba3acb5ffa4080f6c3d0d2\n" +
		"# branch.head (detached)\n"
	r := ParseStatus([]byte(out))
	if !r.Detached {
		t.Error("Detached = false, want true")
	}
	if r.Branch != "HEAD" {
		t.Errorf("Branch = %q, want HEAD", r.Branch)
	}
	if !r.NoUpstream {
		t.Error("NoUpstream = false, want true")
	}
}

func TestParseStatusInitialCommit(t *testing.T) {
	out := "# branch.oid (initial)\n" +
		"# branch.head main\n" +
		"? hello.txt\n"
	r := ParseStatus([]byte(out))
	if r.Branch != "main" {
		t.Errorf("Branch = %q, want main", r.Branch)
	}
	if !r.NoUpstream {
		t.Error("NoUpstream = false, want true")
	}
	if r.Dirty != 1 {
		t.Errorf("Dirty = %d, want 1", r.Dirty)
	}
}

func TestParseStatusFiles(t *testing.T) {
	out := strings.Join([]string{
		"# branch.head main",
		"# branch.upstream origin/main",
		"# branch.ab +0 -0",
		"1 M. N... 100644 100644 100644 111 222 staged.go",
		"1 .M N... 100644 100644 100644 333 444 unstaged.go",
		"2 R. N... 100644 100644 100644 555 666 R100 renamed.go\toriginal.go",
		"u UU N... 100644 100644 100644 100644 777 888 999 conflict.go",
		"? untracked.txt",
		"! ignored.log",
	}, "\n")
	r := ParseStatus([]byte(out))
	want := []model.File{
		{XY: "M.", Path: "staged.go"},
		{XY: ".M", Path: "unstaged.go"},
		{XY: "R.", Path: "renamed.go"},
		{XY: "UU", Path: "conflict.go"},
		{XY: "??", Path: "untracked.txt"},
	}
	if !slices.Equal(r.Files, want) {
		t.Errorf("Files = %+v, want %+v", r.Files, want)
	}
	if r.Dirty != 5 {
		t.Errorf("Dirty = %d, want 5 (ignored entries excluded)", r.Dirty)
	}
}

func TestParseStatusPathWithSpaces(t *testing.T) {
	out := strings.Join([]string{
		"# branch.head main",
		"1 .M N... 100644 100644 100644 111 222 my dir/file name.txt",
		"? my notes.txt",
	}, "\n")
	r := ParseStatus([]byte(out))
	want := []model.File{
		{XY: ".M", Path: "my dir/file name.txt"},
		{XY: "??", Path: "my notes.txt"},
	}
	if !slices.Equal(r.Files, want) {
		t.Errorf("Files = %+v, want %+v", r.Files, want)
	}
}

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

// gitRun runs a git command in dir with an isolated config and a fixed
// identity so tests do not depend on the machine's git configuration.
func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_SYSTEM="+os.DevNull,
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s in %s: %v\n%s", strings.Join(args, " "), dir, err, out)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// initRepo creates a repository with one commit on branch main.
func initRepo(t *testing.T, dir string) {
	t.Helper()
	gitRun(t, dir, "init", "-b", "main")
	write(t, filepath.Join(dir, "tracked.txt"), "one\n")
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-m", "init commit")
}

func TestLoadRepoClean(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	initRepo(t, dir)

	r := LoadRepo(dir)
	if r.Err != nil {
		t.Fatalf("Err = %v, want nil", r.Err)
	}
	if r.Name != filepath.Base(dir) {
		t.Errorf("Name = %q, want %q", r.Name, filepath.Base(dir))
	}
	if r.Branch != "main" {
		t.Errorf("Branch = %q, want main", r.Branch)
	}
	if r.Dirty != 0 {
		t.Errorf("Dirty = %d, want 0", r.Dirty)
	}
	if !r.NoUpstream {
		t.Error("NoUpstream = false, want true")
	}
	if r.CommitHash == "" {
		t.Error("CommitHash is empty")
	}
	if r.Subject != "init commit" {
		t.Errorf("Subject = %q, want %q", r.Subject, "init commit")
	}
	if d := time.Since(r.LastCommit); d > 5*time.Minute || d < 0 {
		t.Errorf("LastCommit = %v, want ~now", r.LastCommit)
	}
}

func TestLoadRepoDirty(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	initRepo(t, dir)
	write(t, filepath.Join(dir, "tracked.txt"), "changed\n")
	write(t, filepath.Join(dir, "new.txt"), "new\n")

	r := LoadRepo(dir)
	if r.Err != nil {
		t.Fatalf("Err = %v, want nil", r.Err)
	}
	if r.Dirty != 2 {
		t.Errorf("Dirty = %d, want 2", r.Dirty)
	}
	paths := map[string]string{}
	for _, f := range r.Files {
		paths[f.Path] = f.XY
	}
	if xy := paths["tracked.txt"]; xy != ".M" {
		t.Errorf("tracked.txt XY = %q, want .M", xy)
	}
	if xy := paths["new.txt"]; xy != "??" {
		t.Errorf("new.txt XY = %q, want ??", xy)
	}
}

func TestLoadRepoWithoutCommits(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	gitRun(t, dir, "init", "-b", "main")

	r := LoadRepo(dir)
	if r.Err != nil {
		t.Fatalf("Err = %v, want nil", r.Err)
	}
	if r.Branch != "main" {
		t.Errorf("Branch = %q, want main", r.Branch)
	}
	if !r.LastCommit.IsZero() {
		t.Errorf("LastCommit = %v, want zero", r.LastCommit)
	}
	if r.Dirty != 0 {
		t.Errorf("Dirty = %d, want 0", r.Dirty)
	}
}

func TestLoadRepoAheadBehind(t *testing.T) {
	requireGit(t)
	base := t.TempDir()
	remote := filepath.Join(base, "remote.git")
	gitRun(t, base, "init", "--bare", "-b", "main", remote)

	a := filepath.Join(base, "a")
	gitRun(t, base, "clone", remote, a)
	write(t, filepath.Join(a, "one.txt"), "1\n")
	gitRun(t, a, "add", ".")
	gitRun(t, a, "commit", "-m", "one")
	gitRun(t, a, "push", "-u", "origin", "main")

	b := filepath.Join(base, "b")
	gitRun(t, base, "clone", remote, b)
	write(t, filepath.Join(b, "two.txt"), "2\n")
	gitRun(t, b, "add", ".")
	gitRun(t, b, "commit", "-m", "two")
	gitRun(t, b, "push")

	// Local commit in a, then fetch so behind is known.
	write(t, filepath.Join(a, "three.txt"), "3\n")
	gitRun(t, a, "add", ".")
	gitRun(t, a, "commit", "-m", "three")
	gitRun(t, a, "fetch")

	r := LoadRepo(a)
	if r.Err != nil {
		t.Fatalf("Err = %v, want nil", r.Err)
	}
	if r.NoUpstream {
		t.Error("NoUpstream = true, want false")
	}
	if r.Ahead != 1 || r.Behind != 1 {
		t.Errorf("Ahead/Behind = %d/%d, want 1/1", r.Ahead, r.Behind)
	}
}

func TestLoadRepoNotARepo(t *testing.T) {
	requireGit(t)
	r := LoadRepo(t.TempDir())
	if r.Err == nil {
		t.Error("Err = nil, want error outside a repository")
	}
}
