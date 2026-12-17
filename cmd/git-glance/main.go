// Command git-glance shows the status of many git repositories in one
// terminal UI.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"git-glance/internal/config"
	"git-glance/internal/state"
	"git-glance/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(),
			"usage: git-glance [root]\n\n"+
				"Scans root (default \".\") for git repositories and shows their status.\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	root := "."
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "git-glance:", err)
		os.Exit(1)
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		fmt.Fprintln(os.Stderr, "git-glance: not a directory:", abs)
		os.Exit(1)
	}

	m := ui.NewModel(abs)
	m.SetNerdFont(config.Load().NerdFont)
	m.Restore(state.Load())
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "git-glance:", err)
		os.Exit(1)
	}
}
