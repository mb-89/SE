package checks

import (
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process/guards/line"
	"se/internal/state"
	"se/internal/templates"
)

// Handovers are the handover files that a commit would add (HND1, the person's decision of 20 Dec: a handover is
// private, in version control it is a leak): docs/handover.md, HANDOVER.md or handover.md in any folder
// (state.IsHandoverFile). changed are the files that differ from the commit base. One that is gone, or that base
// already holds, is no addition.
func Handovers(x sio.IO, changed []string, base string) ([]string, error) {
	var out []string
	for _, p := range changed {
		if state.IsHandoverFile(p) && exists(x.Files, p) {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	old, err := x.VCS.Files(base)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(out, func(p string) bool { return slices.Contains(old, p) }), nil
}

// HandoverRefusal gives the cause and the remedy of a commit or a push that adds the handover files ps.
func HandoverRefusal(ps []string) (cause, remedy string) {
	return "the commit adds a handover (" + strings.Join(ps, ", ") + "): a handover is private and never committed (HND1)",
		"take it out of the commit (git rm --cached <file>); SE keeps its handover in .se/handover.md, which Git ignores"
}

// fewReads is how many changed files Views reads before it asks Git which of them the commit takes.
const fewReads = 20

// Views gives the refusal of the git commit of the shell line rd that takes a file which SE derived (PS2.4), or nil.
// changed are the files that differ from HEAD. A commit takes what is staged and what the line names; any other file,
// also a derived one that Git holds, does not stop it.
func Views(x sio.IO, changed []string, rd line.Reading) (*msg.Refusal, error) {
	var takes, updates, rest []string
	for _, p := range changed {
		switch {
		case !templates.Viewable(p):
		case line.Takes(rd.Adds, p):
			takes = append(takes, p)
		case line.Takes(rd.Updates, p):
			updates = append(updates, p)
		default:
			rest = append(rest, p)
		}
	}
	open := slices.Concat(updates, rest)
	if len(open) == 0 || len(open) <= fewReads && templates.Home(x.Files, open) == nil { // no start of Git for a commit with no view
		return templates.Home(x.Files, takes), nil
	}
	if len(updates) > 0 {
		untracked, err := x.VCS.Untracked()
		if err != nil {
			return nil, err
		}
		for _, p := range updates {
			if slices.Contains(untracked, p) {
				rest = append(rest, p)
			} else {
				takes = append(takes, p)
			}
		}
	}
	if len(rest) > 0 {
		staged, err := x.VCS.Staged()
		if err != nil {
			return nil, err
		}
		takes = append(takes, slices.DeleteFunc(rest, func(p string) bool { return !slices.Contains(staged, p) })...)
	}
	return templates.Home(x.Files, takes), nil
}
