package ui

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"git-glance/internal/actions"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// minBusy is the minimum time a refresh/pull/push keeps showing its
// spinner, so the animation doesn't flash by on fast operations.
const minBusy = 800 * time.Millisecond

// busyRemaining is how long the current operation must still stay visible
// before its result may replace it.
func (m Model) busyRemaining() time.Duration {
	if m.opStart.IsZero() {
		return 0
	}
	return max(minBusy-time.Since(m.opStart), 0)
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spin.Tick, scanCmd(m.root, false))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		if m.busy == "" {
			m.ticking = false
			return m, nil
		}
		return m, cmd

	case scanMsg:
		if d := m.busyRemaining(); d > 0 {
			return m, tea.Tick(d, func(time.Time) tea.Msg { return msg })
		}
		m.busy = ""
		m.opStart = time.Time{}
		m.repos = mergeRepos(m.repos, msg.paths)
		m.applyFilter()
		if msg.err != nil {
			m.status = "scan failed: " + msg.err.Error()
			return m, nil
		}
		// The title bar already shows the repository counts.
		m.status = ""
		if msg.refresh {
			m.status = "refresh ok"
		}
		if len(m.repos) == 0 {
			return m, nil
		}
		cmds := make([]tea.Cmd, 0, len(m.repos))
		for _, r := range m.repos {
			cmds = append(cmds, statusCmd(r.Path))
		}
		return m, tea.Batch(cmds...)

	case repoMsg:
		for i := range m.repos {
			if m.repos[i].Path == msg.path {
				msg.repo.Busy = m.repos[i].Busy
				m.repos[i] = msg.repo
				break
			}
		}
		m.applyFilter()
		return m, nil

	case execDoneMsg:
		if d := m.busyRemaining(); d > 0 {
			return m, tea.Tick(d, func(time.Time) tea.Msg { return msg })
		}
		m.busy = ""
		m.opStart = time.Time{}
		for i := range m.repos {
			if m.repos[i].Path == msg.path {
				m.repos[i].Busy = false
				break
			}
		}
		name := filepath.Base(msg.path)
		if msg.err != nil {
			m.status = fmt.Sprintf("%s %s failed: %v", msg.action, name, msg.err)
		} else {
			m.status = fmt.Sprintf("%s %s ok", msg.action, name)
		}
		return m, statusCmd(msg.path)

	case tea.KeyMsg:
		switch {
		case msg.String() == "ctrl+c":
			return m, tea.Quit
		case m.editing:
			return m.updateFilter(msg)
		case m.detail:
			return m.updateDetail(msg)
		default:
			return m.updateList(msg)
		}
	}
	return m, nil
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Any keypress dismisses a transient status message so the key hints
	// return to the status bar.
	m.status = ""
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "j", "down":
		if m.cursor < len(m.rows())-1 {
			m.cursor++
		}
	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.rows()) - 1
		if m.cursor < 0 {
			m.cursor = 0
		}
	case " ":
		if r, ok := m.cursorRow(); ok {
			if r.dir {
				m.toggleDir(r.path)
			} else if m.selected[r.path] {
				delete(m.selected, r.path)
			} else {
				m.selected[r.path] = true
			}
		}
	case "enter":
		if r, ok := m.cursorRow(); ok {
			if r.dir {
				m.toggleDir(r.path)
			} else {
				m.detail = true
				m.detailAt = 0
			}
		}
	case "t":
		m.tree = !m.tree
		m.clampCursor()
		m.persist()
	case "l", "right":
		// Expand the folder under the cursor in tree view.
		if r, ok := m.cursorRow(); ok && r.dir && m.collapsed[r.path] {
			m.toggleDir(r.path)
		}
	case "h", "left":
		// Collapse the folder under the cursor in tree view.
		if r, ok := m.cursorRow(); ok && r.dir && !m.collapsed[r.path] {
			m.toggleDir(r.path)
		}
	case "p", "P":
		action := "pull"
		if msg.String() == "P" {
			action = "push"
		}
		return m.startExec(action)
	case "o":
		return m.openTargets()
	case "r":
		m.busy = "refresh…"
		m.opStart = time.Now()
		return m, m.withSpinner(scanCmd(m.root, true))
	case "/":
		m.editing = true
		m.input.SetValue(m.filter)
		m.input.Focus()
		return m, textinput.Blink
	case "esc":
		if m.filter != "" {
			m.filter = ""
			m.input.SetValue("")
			m.applyFilter()
			m.status = "filter cleared"
		}
	}
	return m, nil
}

func (m Model) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.editing = false
		m.input.Blur()
		m.filter = ""
		m.input.SetValue("")
		m.applyFilter()
		return m, nil
	case "enter":
		m.editing = false
		m.input.Blur()
		m.filter = m.input.Value()
		m.applyFilter()
		m.status = fmt.Sprintf("filter %q shows %d of %d repositories", m.filter, len(m.order), len(m.repos))
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.filter = m.input.Value()
	m.applyFilter()
	return m, cmd
}

func (m Model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "enter":
		m.detail = false
		m.detailAt = 0
	case "j", "down":
		m.detailAt++
	case "k", "up":
		if m.detailAt > 0 {
			m.detailAt--
		}
	case "g", "home":
		m.detailAt = 0
	}
	return m, nil
}

// startExec runs a git action (push/pull) on every target repository. The
// terminal is handed to git via tea.ExecProcess so credential prompts work,
// then the repository's status is refreshed when the command returns.
func (m Model) startExec(action string) (tea.Model, tea.Cmd) {
	targets := m.targets()
	if len(targets) == 0 {
		m.status = "no repository to " + action
		return m, nil
	}
	cmds := make([]tea.Cmd, 0, len(targets))
	names := make([]string, 0, len(targets))
	for _, i := range targets {
		r := &m.repos[i]
		if r.Busy || r.Loading {
			continue
		}
		r.Busy = true
		names = append(names, r.Name)
		path := r.Path
		var cmd *exec.Cmd
		if action == "push" {
			cmd = actions.Push(path)
		} else {
			cmd = actions.Pull(path)
		}
		cmds = append(cmds, tea.ExecProcess(cmd, func(err error) tea.Msg {
			return execDoneMsg{path: path, action: action, err: err}
		}))
	}
	if len(cmds) == 0 {
		m.status = "all targets are busy"
		return m, nil
	}
	m.busy = action + " " + strings.Join(names, ", ") + "…"
	m.opStart = time.Now()
	m.status = ""
	return m, m.withSpinner(tea.Sequence(cmds...))
}

func (m Model) openTargets() (tea.Model, tea.Cmd) {
	targets := m.targets()
	if len(targets) == 0 {
		m.status = "no repository to open"
		return m, nil
	}
	names := make([]string, 0, len(targets))
	var firstErr error
	for _, i := range targets {
		r := m.repos[i]
		if err := actions.Open(r.Path); err != nil && firstErr == nil {
			firstErr = err
		}
		names = append(names, r.Name)
	}
	if firstErr != nil {
		m.status = firstErr.Error()
	} else {
		m.status = "opened " + strings.Join(names, ", ")
	}
	return m, nil
}
