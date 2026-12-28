package checks

import (
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/process/guards/line"
	"se/internal/state"
	"se/internal/templates"
)

// Handovers are the handover files that a commit would add (HND1, the person's decision of 20 Dec: a handover is
// private, in version control it is a leak): docs/handover.md, HANDOVER.md or handover.md in any folder
// (state.IsHandoverFile). changed are the files that differ from the commit base. One that is gone, or that base
// already holds, is no addition; base "" holds none.
func Handovers(x sio.IO, changed []string, base string) ([]string, error) {
	var out []string
	for _, p := range changed {
		if state.IsHandoverFile(p) && exists(x.Files, p) {
			out = append(out, p)
		}
	}
	if len(out) == 0 || base == "" { // the usual case, or no commit to compare with: what base holds does not count
		return out, nil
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

// fewReads is how many changed files Views reads before it asks Git which of them are staged.
const fewReads = 20

// Views gives the cause and the remedy of the git commit of the shell line rd that takes a file which SE derived (PS2.4), or "".
// untracked and changed are the files that are not committed, as VersionControl.Uncommitted gives them. A commit takes
// what is staged and what the line names; any other file, also a derived one that Git holds, does not stop it.
func Views(x sio.IO, untracked, changed []string, rd line.Reading) (cause, remedy string, err error) {
	var takes, rest []string
	for _, p := range untracked {
		if templates.Viewable(p) && line.Takes(rd.Adds, p) {
			takes = append(takes, p)
		}
	}
	for _, p := range changed {
		switch {
		case !templates.Viewable(p):
		case line.Takes(rd.Adds, p) || line.Takes(rd.Updates, p):
			takes = append(takes, p)
		default:
			rest = append(rest, p)
		}
	}
	among, _ := templates.Home(x.Files, rest)
	if len(rest) > fewReads || among != "" { // else no start of Git: none of them is a view
		staged, err := x.VCS.Staged()
		if err != nil {
			return "", "", err
		}
		takes = append(takes, slices.DeleteFunc(rest, func(p string) bool { return !slices.Contains(staged, p) })...)
	}
	cause, remedy = templates.Home(x.Files, takes)
	return cause, remedy, nil
}
