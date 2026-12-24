// Package gitwords holds what SE reads of an answer of Git, with no Git in it: who only reads an error needs no more of the
// door vcs.
package gitwords

import (
	"errors"
	"slices"
	"strings"
)

// ErrNoRepo: the folder is not a git repository (C13 decides what that means).
var ErrNoRepo = errors.New("no git repository here")

// ErrNoGit: the machine has no git. The door vcs gives it with the words of the system.
var ErrNoGit = errors.New("no git on this machine")

// None says that there is no repository to ask, or no git on the machine: such an error is an answer, and any other is none.
func None(err error) bool { return errors.Is(err, ErrNoRepo) || errors.Is(err, ErrNoGit) }

// Line is the line of git's message that says what happened, as SE answers in one line (C43): for a refused push
// the remote's reason (C37), its first "remote:" line or else its "! [rejected]" line; for anything else the first
// line that is not blank, a hint, a warning or the "To <url>" line of a push, with the first name of a list below it.
// The module's errors keep git's text.
func Line(err error) string {
	ls := strings.Split(err.Error(), "\n")
	for i, l := range ls {
		ls[i] = strings.TrimSpace(l)
	}
	ls = slices.DeleteFunc(ls, func(l string) bool { return l == "" })
	for _, prefix := range []string{"remote: ", "! ["} {
		for _, l := range ls {
			if strings.HasPrefix(l, prefix) {
				return l
			}
		}
	}
	for i, l := range ls {
		if !strings.HasPrefix(l, "hint:") && !strings.HasPrefix(l, "warning:") && !strings.HasPrefix(l, "To ") {
			if strings.HasSuffix(l, ":") && i+1 < len(ls) { // the names stand below it
				l += " " + ls[i+1]
			}
			return l
		}
	}
	if len(ls) > 0 {
		return ls[0]
	}
	return ""
}

// Bound are the variables that bind git to one repository, or to the call that set them (git rev-parse
// --local-env-vars). git gives them to its hooks. A program that serves many repositories must not keep them.
func Bound() []string {
	return []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY",
		"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_PREFIX", "GIT_GRAFT_FILE", "GIT_SHALLOW_FILE", "GIT_CONFIG_PARAMETERS"}
}
