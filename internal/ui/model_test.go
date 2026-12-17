package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"git-glance/internal/model"
	"git-glance/internal/state"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func testModel(names ...string) Model {
	m := NewModel("/repos")
	m.busy = ""
	m.save = nil // never touch the real state file in tests
	for _, n := range names {
		m.repos = append(m.repos, model.Repo{Path: "/repos/" + n, Name: n, Branch: "main"})
	}
	m.applyFilter()
	return m
}

func runeKey(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func press(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	next, _ := m.Update(msg)
	return next.(Model)
}

func TestCursorMovement(t *testing.T) {
	m := testModel("alpha", "beta", "gamma")

	m = press(t, m, runeKey('j'))
	if m.cursor != 1 {
		t.Errorf("cursor = %d after j, want 1", m.cursor)
	}
	m = press(t, m, runeKey('G'))
	if m.cursor != 2 {
		t.Errorf("cursor = %d after G, want 2", m.cursor)
	}
	m = press(t, m, runeKey('g'))
	if m.cursor != 0 {
		t.Errorf("cursor = %d after g, want 0", m.cursor)
	}
	m = press(t, m, runeKey('k'))
	if m.cursor != 0 {
		t.Errorf("cursor = %d after k at top, want 0", m.cursor)
	}
}

func TestFilterNarrowsRows(t *testing.T) {
	m := testModel("alpha", "beta")
	m.filter = "bet"
	m.applyFilter()

	view := m.View()
	if !strings.Contains(view, "beta") {
		t.Error("filtered view should contain beta")
	}
	if strings.Contains(view, "alpha") {
		t.Error("filtered view should not contain alpha")
	}
}

func TestSelectionTargets(t *testing.T) {
	m := testModel("alpha", "beta")

	m = press(t, m, runeKey(' '))
	m = press(t, m, runeKey('j'))
	m = press(t, m, runeKey(' '))

	targets := m.targets()
	if len(targets) != 2 {
		t.Errorf("targets() = %v, want both rows", targets)
	}

	// Without selection, actions fall back to the cursor row.
	m = testModel("alpha", "beta")
	if got := m.targets(); len(got) != 1 || got[0] != 0 {
		t.Errorf("targets() = %v, want [0]", got)
	}
}

func TestDetailView(t *testing.T) {
	m := testModel("alpha")
	m.repos[0].Dirty = 1
	m.repos[0].Files = []model.File{{XY: "??", Path: "new.txt"}}

	m = press(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.detail {
		t.Fatal("enter should open the detail view")
	}
	view := m.View()
	if !strings.Contains(view, "new.txt") {
		t.Error("detail view should list changed files")
	}

	m = press(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.detail {
		t.Error("esc should leave the detail view")
	}
}

func TestEmptyState(t *testing.T) {
	view := NewModel("/repos").View()
	if !strings.Contains(view, "no repositories found") {
		t.Errorf("empty view should show a hint, got %q", view)
	}
}

func TestViewFillsTerminalHeight(t *testing.T) {
	m := testModel("alpha", "beta")
	m.height = 20
	m.width = 160
	m.status = ""

	lines := strings.Split(m.View(), "\n")
	if len(lines) != 20 {
		t.Fatalf("View() = %d lines, want 20 (full height)", len(lines))
	}
	if !strings.Contains(lines[len(lines)-1], "q quit") {
		t.Errorf("status bar should show key hints by default, got %q", lines[len(lines)-1])
	}
}

func TestFooterZones(t *testing.T) {
	m := testModel("alpha")
	m.height = 10
	m.width = 160

	// Default: key hints on the right, status zone empty.
	got := lastLine(m.View())
	if !strings.Contains(got, "q quit") {
		t.Errorf("default bar = %q, want key hints", got)
	}

	// A running operation shows on the left, key hints stay on the right.
	m.busy = "pull alpha…"
	got = lastLine(m.View())
	if !strings.Contains(got, "pull alpha") || !strings.Contains(got, "q quit") {
		t.Errorf("busy bar = %q, want busy text left and key hints right", got)
	}

	// A result message shows on the left, key hints stay on the right.
	m.busy = ""
	m.status = "pull alpha ok"
	got = lastLine(m.View())
	if !strings.Contains(got, "pull alpha ok") || !strings.Contains(got, "q quit") {
		t.Errorf("status bar = %q, want result left and key hints right", got)
	}

	// Search input takes the left zone, search hints take the right.
	m.editing = true
	got = lastLine(m.View())
	if !strings.Contains(got, "filter>") || !strings.Contains(got, "enter apply") {
		t.Errorf("search bar = %q, want filter input left and search hints right", got)
	}
}

func TestMinBusyDelay(t *testing.T) {
	m := testModel("alpha")
	m.busy = "refreshing…"
	m.opStart = time.Now()

	next, cmd := m.Update(scanMsg{paths: []string{"/repos/alpha"}, refresh: true})
	if cmd == nil {
		t.Fatal("expected a deferred tick before the minimum busy time elapses")
	}
	if got := next.(Model).busy; got == "" {
		t.Error("busy should stay visible until the minimum duration passes")
	}
}

func lastLine(view string) string {
	lines := strings.Split(view, "\n")
	return lines[len(lines)-1]
}

func TestNerdFontIcons(t *testing.T) {
	m := NewModel("/repos")
	m.busy = ""
	m.repos = []model.Repo{{Path: "/repos/work/a", Name: "a", Branch: "main", Dirty: 1}}
	m.applyFilter()

	if got := m.statusLabel(m.repos[0]); got != "● dirty" {
		t.Errorf("default status = %q, want plain glyphs", got)
	}

	m.SetNerdFont(true)
	if want := string(rune(0xF069)) + " dirty"; m.statusLabel(m.repos[0]) != want {
		t.Errorf("nerd status = %q, want %q", m.statusLabel(m.repos[0]), want)
	}

	m.tree = true
	rows := m.rows()
	if len(rows) != 2 || !rows[0].dir {
		t.Fatalf("tree rows = %+v, want directory and repo", rows)
	}
	if want := string(rune(0xF078)) + " " + string(rune(0xF07B)) + " work (1)"; m.rowTexts(rows[0])[0] != want {
		t.Errorf("expanded dir row = %q, want %q", m.rowTexts(rows[0])[0], want)
	}
	m.toggleDir(rows[0].path)
	if want := string(rune(0xF054)) + " " + string(rune(0xF07B)) + " work (1)"; m.rowTexts(m.rows()[0])[0] != want {
		t.Errorf("collapsed dir row = %q, want %q", m.rowTexts(m.rows()[0])[0], want)
	}
}

func TestTreeView(t *testing.T) {
	m := NewModel("/repos")
	m.busy = ""
	m.repos = []model.Repo{
		{Path: "/repos/work/a", Name: "a", Branch: "main", Dirty: 2},
		{Path: "/repos/work/b", Name: "b", Branch: "main", Ahead: 1},
		{Path: "/repos/c", Name: "c", Branch: "main"},
	}
	m.applyFilter()
	m.tree = true

	rows := m.rows()
	if len(rows) != 4 {
		t.Fatalf("tree rows = %+v, want dir work, a, b, dir-less c", rows)
	}
	if !rows[0].dir || rows[0].name != "work" || rows[0].count != 2 {
		t.Errorf("first row = %+v, want directory work with 2 repos", rows[0])
	}
	if rows[0].dirty != 2 || rows[0].ahead != 1 {
		t.Errorf("dir aggregates = dirty %d ahead %d, want 2/1", rows[0].dirty, rows[0].ahead)
	}

	// Collapsing hides the repositories below the directory.
	m.toggleDir(rows[0].path)
	rows = m.rows()
	if len(rows) != 2 || !rows[0].dir || rows[0].count != 2 {
		t.Errorf("collapsed rows = %+v, want dir work and c", rows)
	}

	// Cursor on a directory: actions cover every repository below it.
	m.cursor = 0
	if got := m.targets(); len(got) != 2 {
		t.Errorf("targets() = %v, want both repos under work", got)
	}
}

func TestToggleTreeView(t *testing.T) {
	m := testModel("alpha")
	if m.tree {
		t.Fatal("list view should be the default")
	}
	m = press(t, m, runeKey('t'))
	if !m.tree {
		t.Error("t should switch to tree view")
	}
	m = press(t, m, runeKey('t'))
	if m.tree {
		t.Error("t should switch back to list view")
	}
}

func TestRowsSpanFullWidth(t *testing.T) {
	m := testModel("alpha", "beta")
	m.width = 100

	lines := strings.Split(m.View(), "\n")
	for i, want := range map[int]string{1: "header", 2: "row"} {
		if w := lipgloss.Width(lines[i]); w != 100 {
			t.Errorf("%s width = %d, want 100 (full width)", want, w)
		}
	}
}

func TestTreeHLKeys(t *testing.T) {
	m := NewModel("/repos")
	m.busy = ""
	m.save = nil
	m.repos = []model.Repo{
		{Path: "/repos/work/a", Name: "a", Branch: "main"},
		{Path: "/repos/work/b", Name: "b", Branch: "main"},
	}
	m.applyFilter()
	m.tree = true

	if rows := m.rows(); len(rows) != 3 || !rows[0].dir {
		t.Fatalf("rows = %+v, want dir work + 2 repos", rows)
	}

	// h on an open folder folds it; the cursor stays on the folder.
	m = press(t, m, runeKey('h'))
	rows := m.rows()
	if len(rows) != 1 || !m.collapsed["/repos/work"] {
		t.Errorf("after h: rows = %+v, want folded dir work", rows)
	}
	if r, ok := m.cursorRow(); !ok || !r.dir {
		t.Errorf("cursor row = %+v, want the folder", r)
	}

	// l unfolds it again.
	m = press(t, m, runeKey('l'))
	if rows := m.rows(); len(rows) != 3 || m.collapsed["/repos/work"] {
		t.Errorf("after l: rows = %+v, want unfolded tree", rows)
	}

	// h/l on a repository row do nothing.
	m.cursor = 1
	m = press(t, m, runeKey('h'))
	if rows := m.rows(); len(rows) != 3 {
		t.Errorf("h on repo row should be a no-op, got %+v", rows)
	}
}

func TestPersistViewAndCollapse(t *testing.T) {
	var saved state.State
	m := testModel("alpha", "beta")
	m.save = func(s state.State) { saved = s }

	// Switch to tree view and fold a directory: both changes are saved.
	m = press(t, m, runeKey('t'))
	m.tree = true
	m.toggleDir("/repos/work")

	if saved.View != "tree" {
		t.Errorf("saved view = %q, want tree", saved.View)
	}
	if !slices.Contains(saved.Collapsed["/repos"], "/repos/work") {
		t.Errorf("saved collapsed = %v, want /repos/work", saved.Collapsed)
	}

	// A fresh model restores the persisted preferences.
	m2 := testModel("alpha", "beta")
	m2.Restore(saved)
	if !m2.tree {
		t.Error("restore should bring back tree view")
	}
	if !m2.collapsed["/repos/work"] {
		t.Error("restore should bring back collapsed directories")
	}
}
