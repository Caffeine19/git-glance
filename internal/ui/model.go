package ui

import (
	"path/filepath"
	"sort"
	"strings"
	"time"

	"git-glance/internal/git"
	"git-glance/internal/model"
	"git-glance/internal/scan"
	"git-glance/internal/state"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// statusSem limits concurrent git status processes so that large repository
// trees do not open too many file descriptors at once.
var statusSem = make(chan struct{}, 8)

type scanMsg struct {
	paths   []string
	err     error
	refresh bool // user-triggered refresh, gets a result message
}

type repoMsg struct {
	path string
	repo model.Repo
}

type execDoneMsg struct {
	path   string
	action string
	err    error
}

// row is one visible line of the main view: a directory group in tree view,
// or a repository.
type row struct {
	dir    bool
	name   string
	path   string
	repo   int // index into repos for repository rows, -1 for directories
	depth  int
	dirty  int // directory rows: aggregated counts of the subtree
	ahead  int
	behind int
	count  int
	errs   int
}

// Model is the Bubble Tea model for the repository list.
type Model struct {
	root     string
	repos    []model.Repo
	order    []int // indices into repos, after filtering
	cursor   int
	selected map[string]bool

	tree      bool            // tree view grouped by directory instead of a flat list
	collapsed map[string]bool // collapsed directories in tree view, by path
	st        state.State     // persisted preferences; save writes them back
	save      func(state.State)

	nerd bool // render icons with Nerd Font glyphs (opt-in via config)

	filter  string
	input   textinput.Model
	editing bool

	detail   bool
	detailAt int // scroll offset inside the detail view

	spin    spinner.Model
	busy    string // running operation shown in the status bar, "" when idle
	opStart time.Time
	ticking bool // spinner tick loop is running

	status string
	width  int
	height int
}

// NewModel creates the UI model rooted at the given scan directory.
func NewModel(root string) Model {
	in := textinput.New()
	in.Prompt = "filter> "
	in.Placeholder = "name, path or branch · enter apply · esc clear"
	in.CharLimit = 64
	sp := spinner.New(
		spinner.WithSpinner(spinner.Dot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(busyFG)),
	)
	return Model{
		root:      root,
		selected:  map[string]bool{},
		collapsed: map[string]bool{},
		st:        state.State{Collapsed: map[string][]string{}},
		save:      func(s state.State) { s.Save() },
		input:     in,
		spin:      sp,
		busy:      "scanning…",
		ticking:   true,
		width:     80,
		height:    24,
	}
}

// Restore applies previously persisted UI preferences (view mode and
// collapsed directories) for the model's scan root.
func (m *Model) Restore(st state.State) {
	m.st = st
	m.tree = st.View == "tree"
	m.collapsed = map[string]bool{}
	for _, p := range st.Collapsed[m.root] {
		m.collapsed[p] = true
	}
	m.clampCursor()
}

// SetNerdFont toggles Nerd Font glyphs for UI icons. Off by default:
// without a patched font the private-use glyphs render as missing
// characters.
func (m *Model) SetNerdFont(on bool) {
	m.nerd = on
}

// persist saves the current view preferences for the model's scan root.
func (m Model) persist() {
	if m.save == nil {
		return
	}
	m.st.View = "list"
	if m.tree {
		m.st.View = "tree"
	}
	paths := make([]string, 0, len(m.collapsed))
	for p, on := range m.collapsed {
		if on {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	if m.st.Collapsed == nil {
		m.st.Collapsed = map[string][]string{}
	}
	if len(paths) == 0 {
		delete(m.st.Collapsed, m.root)
	} else {
		m.st.Collapsed[m.root] = paths
	}
	m.save(m.st)
}

// withSpinner starts the status bar spinner if it is not running yet.
func (m *Model) withSpinner(cmd tea.Cmd) tea.Cmd {
	if !m.ticking {
		m.ticking = true
		return tea.Batch(m.spin.Tick, cmd)
	}
	return cmd
}

// scanCmd discovers repositories below root.
func scanCmd(root string, refresh bool) tea.Cmd {
	return func() tea.Msg {
		paths, err := scan.Repos(root)
		return scanMsg{paths: paths, err: err, refresh: refresh}
	}
}

// statusCmd fetches the status of one repository. Commands run with bounded
// concurrency via statusSem and stream their results back one by one.
func statusCmd(path string) tea.Cmd {
	return func() tea.Msg {
		statusSem <- struct{}{}
		defer func() { <-statusSem }()
		return repoMsg{path: path, repo: git.LoadRepo(path)}
	}
}

// mergeRepos keeps already known statuses across a rescan so the list does
// not flicker, and marks new entries as loading.
func mergeRepos(old []model.Repo, paths []string) []model.Repo {
	prev := make(map[string]model.Repo, len(old))
	for _, r := range old {
		prev[r.Path] = r
	}
	merged := make([]model.Repo, 0, len(paths))
	for _, p := range paths {
		if r, ok := prev[p]; ok {
			merged = append(merged, r)
		} else {
			merged = append(merged, model.Repo{Path: p, Name: filepath.Base(p), Loading: true})
		}
	}
	return merged
}

// applyFilter recomputes the visible rows from the current filter. It
// matches the repository name, path and branch, case-insensitively.
func (m *Model) applyFilter() {
	q := strings.ToLower(m.filter)
	m.order = m.order[:0]
	for i, r := range m.repos {
		if q == "" ||
			strings.Contains(strings.ToLower(r.Name), q) ||
			strings.Contains(strings.ToLower(r.Path), q) ||
			strings.Contains(strings.ToLower(r.Branch), q) {
			m.order = append(m.order, i)
		}
	}
	m.clampCursor()
}

// clampCursor keeps the cursor inside the visible rows.
func (m *Model) clampCursor() {
	if m.cursor >= len(m.rows()) {
		m.cursor = len(m.rows()) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

// toggleDir expands or collapses a directory in tree view.
func (m *Model) toggleDir(path string) {
	m.collapsed[path] = !m.collapsed[path]
	m.clampCursor()
	m.persist()
}

// rows returns the visible rows: repository rows in list view, or
// directory and repository rows in tree view.
func (m Model) rows() []row {
	if !m.tree {
		rows := make([]row, 0, len(m.order))
		for _, i := range m.order {
			r := m.repos[i]
			rows = append(rows, row{name: r.Name, path: r.Path, repo: i})
		}
		return rows
	}
	return m.treeRows()
}

// tnode is a directory node used to build the tree view.
type tnode struct {
	children map[string]*tnode
	repos    []int // repository indices directly in this directory
}

// treeRows flattens the filtered repositories into directory groups.
// Directories come before repositories at each level and can be collapsed
// via m.collapsed (keyed by directory path); directory rows carry the
// aggregated counts of everything below them.
func (m Model) treeRows() []row {
	root := &tnode{children: map[string]*tnode{}}
	for _, i := range m.order {
		node := root
		if rel, err := filepath.Rel(m.root, m.repos[i].Path); err == nil && rel != "." && rel != "" {
			parts := strings.Split(rel, string(filepath.Separator))
			for _, d := range parts[:len(parts)-1] {
				child, ok := node.children[d]
				if !ok {
					child = &tnode{children: map[string]*tnode{}}
					node.children[d] = child
				}
				node = child
			}
		}
		node.repos = append(node.repos, i)
	}

	var out []row
	var walk func(n *tnode, key string, depth int, visible bool) (count, dirty, ahead, behind, errs int)
	walk = func(n *tnode, key string, depth int, visible bool) (int, int, int, int, int) {
		var count, dirty, ahead, behind, errs int
		names := make([]string, 0, len(n.children))
		for name := range n.children {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			childKey := name
			if key != "" {
				childKey = key + "/" + name
			}
			dirPath := filepath.Join(m.root, filepath.FromSlash(childKey))
			idx := -1
			if visible {
				idx = len(out)
				out = append(out, row{
					dir:   true,
					name:  name,
					path:  dirPath,
					repo:  -1,
					depth: depth,
				})
			}
			c, d, a, b, e := walk(n.children[name], childKey, depth+1, visible && !m.collapsed[dirPath])
			if idx >= 0 {
				out[idx].count, out[idx].dirty, out[idx].ahead, out[idx].behind, out[idx].errs = c, d, a, b, e
			}
			count += c
			dirty += d
			ahead += a
			behind += b
			errs += e
		}
		ids := append([]int(nil), n.repos...)
		sort.Slice(ids, func(x, y int) bool {
			return m.repos[ids[x]].Name < m.repos[ids[y]].Name
		})
		for _, i := range ids {
			if visible {
				r := m.repos[i]
				out = append(out, row{name: r.Name, path: r.Path, repo: i, depth: depth})
			}
			count++
			dirty += m.repos[i].Dirty
			ahead += m.repos[i].Ahead
			behind += m.repos[i].Behind
			if m.repos[i].Err != nil {
				errs++
			}
		}
		return count, dirty, ahead, behind, errs
	}
	walk(root, "", 0, true)
	return out
}

// cursorRow returns the row under the cursor.
func (m Model) cursorRow() (row, bool) {
	rows := m.rows()
	if m.cursor < 0 || m.cursor >= len(rows) {
		return row{}, false
	}
	return rows[m.cursor], true
}

// current returns the repository under the cursor, if the cursor is on one.
func (m Model) current() (model.Repo, bool) {
	if r, ok := m.cursorRow(); ok && r.repo >= 0 {
		return m.repos[r.repo], true
	}
	return model.Repo{}, false
}

// targets returns the repos indices an action applies to: all selected
// repositories, or the cursor's scope when nothing is selected — the cursor
// repository, or every repository under the cursor directory in tree view.
func (m Model) targets() []int {
	var out []int
	for _, i := range m.order {
		if m.selected[m.repos[i].Path] {
			out = append(out, i)
		}
	}
	if len(out) > 0 {
		return out
	}
	r, ok := m.cursorRow()
	if !ok {
		return nil
	}
	if r.repo >= 0 {
		return []int{r.repo}
	}
	prefix := r.path + string(filepath.Separator)
	for _, i := range m.order {
		if strings.HasPrefix(m.repos[i].Path, prefix) {
			out = append(out, i)
		}
	}
	return out
}
