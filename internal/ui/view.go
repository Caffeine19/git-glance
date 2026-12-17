package ui

import (
	"fmt"
	"strings"
	"time"

	"git-glance/internal/model"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// gap is the number of spaces between table columns.
const gap = 2

// Colors use the terminal's ANSI palette so they follow the active theme.
var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	dimStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	headStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("8"))
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))

	cursorBG = lipgloss.AdaptiveColor{Light: "7", Dark: "8"}
	nameFG   = lipgloss.AdaptiveColor{Light: "0", Dark: "7"}
	branchFG = lipgloss.Color("6")
	lastFG   = lipgloss.Color("8")
	markFG   = lipgloss.Color("5")
	pathFG   = lipgloss.Color("8")
	busyFG   = lipgloss.Color("6")
)

func (m Model) View() string {
	if m.detail {
		return m.detailView()
	}
	return m.listView()
}

func (m Model) listView() string {
	rows := m.rows()
	cw := m.colWidths(rows)

	lines := []string{m.titleView(), m.headerView(cw)}

	// Fill the whole terminal: title and header on top, a single status
	// bar pinned to the bottom, repository rows in between.
	footerAt := m.height - 1
	if footerAt < 3 {
		footerAt = 3
	}
	listH := footerAt - len(lines)
	if listH < 1 {
		listH = 1
	}

	if len(rows) == 0 {
		msg := "  no repositories found under " + m.root
		if len(m.repos) > 0 {
			msg = fmt.Sprintf("  no repositories match filter %q", m.filter)
		}
		lines = append(lines, dimStyle.Render(msg))
	} else {
		start := 0
		if m.cursor >= listH {
			start = m.cursor - listH + 1
		}
		for i := start; i < min(start+listH, len(rows)); i++ {
			lines = append(lines, m.renderRow(rows[i], cw, i == m.cursor))
		}
	}

	for len(lines) < footerAt {
		lines = append(lines, "")
	}

	lines = append(lines, m.footerView())
	return strings.Join(lines, "\n")
}

func (m Model) detailView() string {
	r, ok := m.current()
	if !ok {
		return dimStyle.Render("  no repository selected")
	}

	branch := r.Branch
	if r.Detached {
		branch += " (detached)"
	}
	sync := "local only, no upstream"
	if !r.NoUpstream {
		sync = fmt.Sprintf("%s  ↑%d unpushed  ↓%d behind", r.Upstream, r.Ahead, r.Behind)
	}
	commit := "no commits yet"
	if !r.LastCommit.IsZero() {
		commit = fmt.Sprintf("%s · %s %s", relTime(r.LastCommit), r.CommitHash, r.Subject)
	}
	state := m.statusLabel(r)

	lines := []string{
		titleStyle.Render(" "+r.Name+" ") + "  " + dimStyle.Render(r.Path),
		"",
		"  branch   " + branch,
		"  sync     " + sync,
		"  commit   " + commit,
		"  status   " + state,
	}
	if r.Err != nil {
		lines = append(lines, "", errStyle.Render("  error: "+r.Err.Error()))
	}

	lines = append(lines, "")
	if r.Dirty == 0 {
		lines = append(lines, okStyle.Render("  working tree clean"))
	} else {
		lines = append(lines, fmt.Sprintf("  uncommitted changes (%d):", r.Dirty))
		viewH := m.height - len(lines) - 2
		if viewH < 1 {
			viewH = 1
		}
		at := min(m.detailAt, max(len(r.Files)-viewH, 0))
		for _, f := range r.Files[at:min(at+viewH, len(r.Files))] {
			lines = append(lines, fmt.Sprintf("    %s  %s", f.XY, f.Path))
		}
	}

	for len(lines) < m.height-1 {
		lines = append(lines, "")
	}
	lines = append(lines, dimStyle.Render(" j/k scroll · esc back · q quit"))
	return strings.Join(lines, "\n")
}

func (m Model) titleView() string {
	dirty, errs := 0, 0
	for _, r := range m.repos {
		if r.Err != nil {
			errs++
		} else if r.Dirty > 0 {
			dirty++
		}
	}
	stats := fmt.Sprintf("%d repos · %d dirty", len(m.repos), dirty)
	if errs > 0 {
		stats += fmt.Sprintf(" · %d errors", errs)
	}
	if n := len(m.selected); n > 0 {
		stats += fmt.Sprintf(" · %d selected", n)
	}
	if m.filter != "" {
		stats += fmt.Sprintf(" · filter %q", m.filter)
	}

	left := titleStyle.Render(" git-glance ") + " " + dimStyle.Render(m.root)
	right := dimStyle.Render(stats + " ")
	pad := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if pad < 1 {
		pad = 1
	}
	return left + strings.Repeat(" ", pad) + right
}

func (m Model) headerView(cw colWidths) string {
	cells := []struct {
		text string
		w    int
	}{
		{"", 2},
		{"REPO", cw.name},
		{"BRANCH", cw.branch},
		{"DIRTY", cw.dirty},
		{"SYNC", cw.sync},
		{"LAST", cw.last},
		{"STATUS", cw.status},
		{"PATH", cw.path},
	}
	parts := make([]string, len(cells))
	for i, c := range cells {
		parts[i] = cell(c.text, c.w, rowGap(i, len(cells)), headStyle)
	}
	return strings.Join(parts, "")
}

func (m Model) renderRow(r row, cw colWidths, isCursor bool) string {
	st := lipgloss.NewStyle()
	if isCursor {
		st = st.Background(cursorBG).Bold(true)
	}

	c0, c1 := ' ', ' '
	if isCursor {
		c0 = '>'
	}
	if r.repo >= 0 && m.selected[r.path] {
		c1 = '•'
	}

	t := m.rowTexts(r)
	var nameFg, dirtyFg, syncFg, statFg lipgloss.TerminalColor
	if r.dir {
		nameFg = branchFG
		dirtyFg = lipgloss.Color("8")
		syncFg = lipgloss.Color("8")
		statFg = lipgloss.Color("8")
	} else {
		repo := m.repos[r.repo]
		nameFg = nameFG
		dirtyFg = dirtyFG(repo)
		syncFg = syncFG(repo)
		statFg = statusFG(repo)
	}

	cells := []struct {
		text string
		w    int
		fg   lipgloss.TerminalColor
	}{
		{string([]rune{c0, c1}), 2, markFG},
		{t[0], cw.name, nameFg},
		{t[1], cw.branch, branchFG},
		{t[2], cw.dirty, dirtyFg},
		{t[3], cw.sync, syncFg},
		{t[4], cw.last, lastFG},
		{t[5], cw.status, statFg},
		{t[6], cw.path, pathFG},
	}
	parts := make([]string, len(cells))
	for i, c := range cells {
		parts[i] = cell(c.text, c.w, rowGap(i, len(cells)), st.Foreground(c.fg))
	}
	return strings.Join(parts, "")
}

// rowTexts returns the display text of every table cell for a row:
// name, branch, dirty, sync, last, status, path.
func (m Model) rowTexts(r row) [7]string {
	indent := strings.Repeat("    ", r.depth)
	if r.dir {
		arrow := m.icon("▸", iconChevRight)
		prefix := m.icon("", iconFolder+" ")
		if !m.collapsed[r.path] {
			arrow = m.icon("▾", iconChevDown)
		}
		// Directory rows are pure folders: only the name and the number
		// of repositories below them.
		return [7]string{
			fmt.Sprintf("%s%s %s (%d)", indent, arrow, prefix+r.name, r.count),
			"", "", "", "", "", "",
		}
	}
	repo := m.repos[r.repo]
	return [7]string{
		indent + repo.Name,
		branchLabel(repo),
		fmt.Sprint(repo.Dirty),
		syncLabel(repo),
		relTime(repo.LastCommit),
		m.statusLabel(repo),
		repo.Path,
	}
}

type colWidths struct {
	name   int
	branch int
	dirty  int
	sync   int
	last   int
	status int
	path   int
}

func (m Model) colWidths(rows []row) colWidths {
	cw := colWidths{name: 4, branch: 6, dirty: 5, sync: 4, last: 4, status: 6, path: 4}
	for _, r := range rows {
		t := m.rowTexts(r)
		cw.name = max(cw.name, runewidth.StringWidth(t[0]))
		cw.branch = max(cw.branch, runewidth.StringWidth(t[1]))
		cw.dirty = max(cw.dirty, runewidth.StringWidth(t[2]))
		cw.sync = max(cw.sync, runewidth.StringWidth(t[3]))
		cw.last = max(cw.last, runewidth.StringWidth(t[4]))
		cw.status = max(cw.status, runewidth.StringWidth(t[5]))
	}
	cw.name = min(cw.name, 40)
	cw.branch = min(cw.branch, 20)
	cw.sync = min(cw.sync, 12)
	cw.last = min(cw.last, 10)
	cw.status = min(cw.status, 12)

	// The PATH column takes whatever width is left, so the table always
	// spans the full terminal width.
	const minPath = 10
	used := 2 + cw.name + cw.branch + cw.dirty + cw.sync + cw.last + cw.status + gap*7
	for used+minPath > m.width && cw.name > 8 {
		cw.name--
		used--
	}
	for used+minPath > m.width && cw.branch > 6 {
		cw.branch--
		used--
	}
	cw.path = max(m.width-used, minPath)
	return cw
}

const (
	keyHints    = " j/k move · g/G first/last · space select · enter detail · t tree · p pull · P push · o open · r refresh · / filter · q quit"
	treeHints   = " j/k move · g/G first/last · h/l fold/open · space sel/fold · enter detail/fold · t list · p pull · P push · o open · r refresh · / filter · q quit"
	searchHints = " enter apply · esc clear"
)

// footerView renders the bottom bar: the status zone on the left (search
// input, running operation or result message — one at a time) and the key
// hints on the right.
func (m Model) footerView() string {
	hints := keyHints
	if m.tree {
		hints = treeHints
	}
	if m.editing {
		hints = searchHints
	}
	left := m.statusZone()
	right := dimStyle.Render(hints)
	pad := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if pad < 1 {
		hints = truncate(hints, max(m.width-lipgloss.Width(left)-1, 1))
		right = dimStyle.Render(hints)
		pad = max(m.width-lipgloss.Width(left)-lipgloss.Width(right), 1)
	}
	return left + strings.Repeat(" ", pad) + right
}

// statusZone renders the left part of the bottom bar: the filter input
// while searching, the running operation with its spinner, or the last
// result message — one at a time.
func (m Model) statusZone() string {
	switch {
	case m.editing:
		return " " + m.input.View()
	case m.busy != "":
		return " " + lipgloss.NewStyle().Foreground(busyFG).Render(m.spin.View()+" "+m.busy)
	case m.status != "":
		st := dimStyle
		switch {
		case strings.Contains(m.status, "failed"), strings.Contains(m.status, "error"):
			st = errStyle
		case strings.Contains(m.status, "ok"):
			st = okStyle
		}
		return " " + st.Render(m.status)
	}
	return ""
}

func branchLabel(r model.Repo) string {
	if r.Detached {
		return "HEAD (detached)"
	}
	if r.Branch == "" {
		return "—"
	}
	return r.Branch
}

func syncLabel(r model.Repo) string {
	if r.Loading {
		return "…"
	}
	if r.NoUpstream {
		return "—"
	}
	return fmt.Sprintf("↑%d ↓%d", r.Ahead, r.Behind)
}

// Nerd Font icon code points, kept as numeric runes so this source stays
// ASCII and renders identically in any editor; the glyphs themselves only
// exist in Nerd Font patched fonts.
const (
	iconWarn      = string(rune(0xF071)) // exclamation triangle
	iconClock     = string(rune(0xF017)) // clock (busy)
	iconAsterisk  = string(rune(0xF069)) // asterisk (dirty)
	iconFork      = string(rune(0xF126)) // code fork (diverged)
	iconArrowUp   = string(rune(0xF062)) // arrow up
	iconArrowDown = string(rune(0xF063)) // arrow down
	iconCheck     = string(rune(0xF00C)) // check (clean)
	iconChevRight = string(rune(0xF054)) // chevron right (collapsed)
	iconChevDown  = string(rune(0xF078)) // chevron down (expanded)
	iconFolder    = string(rune(0xF07B)) // folder
)

// icon renders a UI glyph: the Nerd Font variant when enabled, the plain
// Unicode one otherwise.
func (m Model) icon(plain, nerd string) string {
	if m.nerd {
		return nerd
	}
	return plain
}

func (m Model) statusLabel(r model.Repo) string {
	switch {
	case r.Err != nil:
		return m.icon("!", iconWarn) + " error"
	case r.Loading:
		return "… loading"
	case r.Busy:
		return m.icon("»", iconClock) + " busy"
	case r.Dirty > 0:
		return m.icon("●", iconAsterisk) + " dirty"
	case r.Ahead > 0 && r.Behind > 0:
		return m.icon("↕", iconFork) + " diverged"
	case r.Ahead > 0:
		return m.icon("↑", iconArrowUp) + " unpushed"
	case r.Behind > 0:
		return m.icon("↓", iconArrowDown) + " behind"
	default:
		return m.icon("○", iconCheck) + " clean"
	}
}

func dirtyFG(r model.Repo) lipgloss.TerminalColor {
	if r.Dirty > 0 {
		return lipgloss.Color("3")
	}
	return lipgloss.Color("8")
}

func syncFG(r model.Repo) lipgloss.TerminalColor {
	switch {
	case r.Loading:
		return lipgloss.Color("8")
	case r.NoUpstream:
		return lipgloss.Color("8")
	case r.Ahead > 0 && r.Behind > 0:
		return lipgloss.Color("1")
	case r.Ahead > 0:
		return lipgloss.Color("4")
	case r.Behind > 0:
		return lipgloss.Color("5")
	default:
		return lipgloss.Color("8")
	}
}

func statusFG(r model.Repo) lipgloss.TerminalColor {
	switch {
	case r.Err != nil:
		return lipgloss.Color("1")
	case r.Loading:
		return lipgloss.Color("8")
	case r.Busy:
		return lipgloss.Color("6")
	case r.Dirty > 0:
		return lipgloss.Color("3")
	case r.Ahead > 0 && r.Behind > 0:
		return lipgloss.Color("1")
	case r.Ahead > 0:
		return lipgloss.Color("4")
	case r.Behind > 0:
		return lipgloss.Color("5")
	default:
		return lipgloss.Color("2")
	}
}

// relTime renders a commit time as a short, human-readable age.
func relTime(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	d := max(time.Since(t), 0)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return t.Format("2006-01-02")
	}
}

// cell renders text padded to w cells (plus a trailing gap inside the same
// style, so cursor highlighting stays continuous) with the given style.
func cell(s string, w, g int, st lipgloss.Style) string {
	if runewidth.StringWidth(s) > w {
		s = truncate(s, w)
	}
	s += strings.Repeat(" ", w-runewidth.StringWidth(s)+g)
	return st.Render(s)
}

func truncate(s string, w int) string {
	if w <= 1 {
		return "…"
	}
	var b strings.Builder
	tw := 0
	for _, r := range s {
		rw := runewidth.RuneWidth(r)
		if tw+rw > w-1 {
			break
		}
		b.WriteRune(r)
		tw += rw
	}
	b.WriteRune('…')
	return b.String()
}

func rowGap(i, n int) int {
	if i == n-1 {
		return 0
	}
	return gap
}
