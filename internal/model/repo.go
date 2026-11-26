package model

import "time"

// File is a single changed or untracked entry from git status.
type File struct {
	XY   string // two-letter porcelain status code, e.g. "M.", "??"
	Path string
}

// Repo is the status of one git repository as shown in the list.
type Repo struct {
	Path       string
	Name       string
	Branch     string
	Detached   bool
	Upstream   string
	NoUpstream bool
	Ahead      int // commits not pushed to the upstream
	Behind     int // commits the upstream is ahead
	Dirty      int // uncommitted files, including untracked
	Files      []File
	LastCommit time.Time
	CommitHash string
	Subject    string
	Err        error // status retrieval failed
	Busy       bool  // push/pull in progress
	Loading    bool  // status not fetched yet
}

// Synced reports whether the repo is clean and has nothing to push or pull.
func (r Repo) Synced() bool {
	return r.Err == nil && !r.Loading && r.Dirty == 0 && r.Ahead == 0 && r.Behind == 0
}
