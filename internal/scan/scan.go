// Package scan discovers git repositories below a root directory.
package scan

import (
	"io/fs"
	"os"
	"path/filepath"
)

// defaultIgnores are directory names skipped while scanning: package and
// build trees that are large, slow to walk, or vendored repos that would
// show up as false positives.
var defaultIgnores = map[string]bool{
	"node_modules": true,
	"vendor":       true,
	".cache":       true,
	"dist":         true,
	"build":        true,
	"target":       true,
	"__pycache__":  true,
	".venv":        true,
	"venv":         true,
	".git":         true,
}

// Repos returns the paths of git repositories found under root, in
// directory order. A directory containing a .git entry (a directory for
// normal repos, a file for worktrees/submodules) is a repository. Its
// contents are not descended into, so nested repositories and submodules
// are not listed a second time.
//
// Symbolic links that resolve to directories are followed — both the root
// itself (a "link folder" like ~/Code) and linked folders below it.
func Repos(root string) ([]string, error) {
	var repos []string
	err := walk(root, root, map[string]bool{}, &repos)
	return repos, err
}

// walk scans dir for repositories. visited holds the real path of every
// directory already scanned, which protects against symlink cycles and
// against listing the same repository twice through two different links.
func walk(root, dir string, visited map[string]bool, repos *[]string) error {
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		if dir == root {
			return err
		}
		return nil // broken symlink: skip, keep scanning
	}
	if visited[real] {
		return nil
	}
	visited[real] = true

	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		*repos = append(*repos, dir)
		return nil // a repository: don't descend into its working tree
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if dir == root {
			return err
		}
		return nil // unreadable directory: skip, keep scanning
	}
	for _, e := range entries {
		name := e.Name()
		if defaultIgnores[name] {
			continue
		}
		path := filepath.Join(dir, name)
		if !e.IsDir() {
			if e.Type()&fs.ModeSymlink == 0 {
				continue // plain file
			}
			info, err := os.Stat(path)
			if err != nil || !info.IsDir() {
				continue // symlink to a file, or broken
			}
		}
		if err := walk(root, path, visited, repos); err != nil {
			return err
		}
	}
	return nil
}
