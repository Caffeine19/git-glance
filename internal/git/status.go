// Package git wraps the system git command to collect repository status.
// The system binary is used instead of a pure-Go implementation so that SSH
// keys, credential helpers and proxy settings behave exactly as in a shell.
package git

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"git-glance/internal/model"
)

// LoadRepo collects the current status of the repository at path.
// Failures are recorded in the returned Repo's Err field, never returned,
// so one broken repository cannot break the whole scan.
func LoadRepo(path string) model.Repo {
	name := filepath.Base(path)

	out, err := run(path, "status", "--porcelain=v2", "--branch")
	if err != nil {
		return model.Repo{Path: path, Name: name, Err: err}
	}
	r := ParseStatus(out)
	r.Path = path
	r.Name = name

	out, err = run(path, "log", "-1", "--format=%ct%x00%h%x00%s")
	if err != nil {
		// Most likely a repository without any commit yet.
		return r
	}
	if fields := strings.SplitN(strings.TrimRight(string(out), "\n"), "\x00", 3); len(fields) == 3 {
		if ts, err := strconv.ParseInt(fields[0], 10, 64); err == nil {
			r.LastCommit = time.Unix(ts, 0)
		}
		r.CommitHash = fields[1]
		r.Subject = fields[2]
	}
	return r
}

// ParseStatus parses the output of `git status --porcelain=v2 --branch`.
// It fills the branch, upstream and file fields of the returned Repo.
// Path, Name and LastCommit are left unset.
func ParseStatus(out []byte) model.Repo {
	r := model.Repo{NoUpstream: true}
	for _, line := range strings.Split(string(out), "\n") {
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "# ") {
			parseHeader(line, &r)
			continue
		}
		if f, ok := parseEntry(line); ok {
			r.Files = append(r.Files, f)
		}
	}
	r.Dirty = len(r.Files)
	return r
}

func parseHeader(line string, r *model.Repo) {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return
	}
	switch fields[1] {
	case "branch.head":
		if len(fields) >= 3 && fields[2] != "(detached)" {
			r.Branch = fields[2]
		} else {
			r.Detached = true
			r.Branch = "HEAD"
		}
	case "branch.upstream":
		if len(fields) >= 3 {
			r.Upstream = fields[2]
			r.NoUpstream = false
		}
	case "branch.ab":
		for _, f := range fields[2:] {
			n, err := strconv.Atoi(strings.TrimLeft(f, "+-"))
			if err != nil {
				continue
			}
			switch {
			case strings.HasPrefix(f, "+"):
				r.Ahead = n
			case strings.HasPrefix(f, "-"):
				r.Behind = n
			}
		}
	}
}

// parseEntry parses one porcelain v2 entry line into a File.
// Ignored entries ("! ...") are skipped.
func parseEntry(line string) (model.File, bool) {
	switch line[0] {
	case '1': // 1 <XY> <sub> <mH> <mI> <mW> <hH> <hI> <path>
		if parts := strings.SplitN(line, " ", 9); len(parts) == 9 {
			return model.File{XY: parts[1], Path: parts[8]}, true
		}
	case '2': // 2 <XY> <sub> ... <X><score> <path>\t<origPath>
		if parts := strings.SplitN(line, " ", 10); len(parts) == 10 {
			path := parts[9]
			if i := strings.IndexByte(path, '\t'); i >= 0 {
				path = path[:i]
			}
			return model.File{XY: parts[1], Path: path}, true
		}
	case 'u': // u <XY> <sub> <m1> <m2> <m3> <mW> <h1> <h2> <h3> <path>
		if parts := strings.SplitN(line, " ", 11); len(parts) == 11 {
			return model.File{XY: parts[1], Path: parts[10]}, true
		}
	case '?': // ? <path>
		return model.File{XY: "??", Path: line[2:]}, true
	}
	return model.File{}, false
}

func run(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		msg = strings.TrimPrefix(msg, "fatal: ")
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	return out, nil
}
