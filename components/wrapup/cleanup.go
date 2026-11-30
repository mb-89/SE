package wrapup

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
)

// Base is the checkout's integration branch, se.toml `[project] integration_branch`, main where
// it names none.
func Base(root string) string {
	var config struct {
		Project struct {
			Branch string `toml:"integration_branch"`
		} `toml:"project"`
	}
	if data, err := os.ReadFile(filepath.Join(root, "se.toml")); err == nil {
		_ = toml.Unmarshal(data, &config)
	}
	if config.Project.Branch == "" {
		return "main"
	}
	return config.Project.Branch
}

// Cleaned is what a cleanup did: its report's line (or why none was posted), the worktrees and
// branches it removed, the sessions left for the host to archive, and whether the notes went.
type Cleaned struct {
	Report    string   `json:"report"`
	Worktrees []string `json:"worktrees,omitempty"`
	Branches  []string `json:"branches,omitempty"`
	Sessions  []string `json:"sessions,omitempty"`
	Notes     bool     `json:"notes_removed"`
}

// Lines is the cleanup said line by line, each child session as the step that archives it.
func (c Cleaned) Lines() []string {
	lines := []string{c.Report}
	for _, w := range c.Worktrees {
		lines = append(lines, "Removed worktree "+w)
	}
	for _, b := range c.Branches {
		lines = append(lines, "Removed branch "+b)
	}
	for _, s := range c.Sessions {
		step, _ := json.Marshal(map[string]any{"tool": "archive_session", "input": map[string]any{"session_id": s}})
		lines = append(lines, "Archive the session it created: "+string(step))
	}
	if c.Notes {
		lines = append(lines, "Removed the session's notes")
	} else {
		lines = append(lines, "Kept the session's notes: its report was not posted")
	}
	return lines
}

// Cleanup is the session's destructor: its field report (Report; a worker's hook leaves it to
// deliver, whose pull request already carries it), then what the session left removed: each
// clean linked worktree on a branch the integration branch holds, each local branch it holds but
// the current one and those a worktree has out, and the session's notes once the report went.
// The sessions it created are named for the host to archive. From the hook a report that cannot
// go keeps the notes and the cleanup goes on; by hand it stops, removing nothing.
func (e Env) Cleanup(ctx context.Context, given int, repo string, hook bool) (Cleaned, error) {
	var done Cleaned
	kind, err := e.KindOf()
	if err != nil {
		return done, err
	}
	posted := true
	switch {
	case kind == "worker" && hook:
		done.Report = "Field report: the pull request's description, which deliver wrote"
	default:
		done.Report, err = e.Report(ctx, given, repo)
		if err != nil && !hook {
			return done, err
		}
		if err != nil {
			done.Report, posted = "Field report not posted: "+err.Error(), false
		}
	}
	record, err := e.Load()
	if err != nil {
		return done, err
	}
	done.Sessions = record.Sessions
	base := "origin/" + Base(e.Root)
	if _, err := e.Git(ctx, e.Root, "rev-parse", "--verify", "--quiet", base); err != nil {
		return done, fmt.Errorf("cleanup: %s is not known here, so nothing is judged merged: %w", base, err)
	}
	held := func(branch string) bool {
		_, err := e.Git(ctx, e.Root, "merge-base", "--is-ancestor", "refs/heads/"+branch, base)
		return err == nil
	}
	out, err := e.Git(ctx, e.Root, "worktree", "list", "--porcelain")
	if err != nil {
		return done, err
	}
	checkedOut := map[string]bool{}
	for i, entry := range strings.Split(strings.TrimSpace(out), "\n\n") {
		path, branch := "", ""
		for _, line := range strings.Split(entry, "\n") {
			if p, ok := strings.CutPrefix(line, "worktree "); ok {
				path = p
			}
			if b, ok := strings.CutPrefix(line, "branch refs/heads/"); ok {
				branch = b
			}
		}
		if i == 0 || samePath(path, e.Root) || branch == "" || !held(branch) {
			checkedOut[branch] = true
			continue
		}
		if status, err := e.Git(ctx, path, "status", "--porcelain"); err != nil || strings.TrimSpace(status) != "" {
			checkedOut[branch] = true
			continue
		}
		if _, err := e.Git(ctx, e.Root, "worktree", "remove", path); err != nil {
			checkedOut[branch] = true
			continue
		}
		done.Worktrees = append(done.Worktrees, path)
	}
	current, _ := e.Git(ctx, e.Root, "branch", "--show-current")
	checkedOut[strings.TrimSpace(current)] = true
	checkedOut[Base(e.Root)] = true
	merged, err := e.Git(ctx, e.Root, "for-each-ref", "--format=%(refname:short)", "--merged", base, "refs/heads/")
	if err != nil {
		return done, err
	}
	for _, branch := range strings.Fields(merged) {
		if checkedOut[branch] {
			continue
		}
		if _, err := e.Git(ctx, e.Root, "branch", "-d", branch); err == nil {
			done.Branches = append(done.Branches, branch)
		}
	}
	if posted {
		if err := os.RemoveAll(e.Dir()); err != nil {
			return done, err
		}
		done.Notes = true
	}
	return done, nil
}

func samePath(a, b string) bool {
	ea, _ := filepath.EvalSymlinks(a)
	eb, _ := filepath.EvalSymlinks(b)
	return filepath.Clean(a) == filepath.Clean(b) || ea != "" && ea == eb
}
