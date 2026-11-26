package ui

import (
	"strings"
	"testing"
	"time"

	"git-glance/internal/model"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func testModel(names ...string) Model {
	m := NewModel("/repos")
	m.busy = ""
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
