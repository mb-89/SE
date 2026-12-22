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

// fewReads is how many changed files Views reads before it asks Git which of them it tracks.
const fewReads = 20

// Views gives the refusal of a git commit now that takes a file which SE derived (PS2.4), or nil. changed are the files
// that differ from HEAD, adds what the command adds first (line.Reading.Adds). A file that Git does not track and that
// the command does not add is no part of the commit.
func Views(x sio.IO, changed, adds []string) (*msg.Refusal, error) {
	changed = slices.DeleteFunc(slices.Clone(changed), func(p string) bool { return !templates.Viewable(p) })
	loose := func(p string) bool { return !line.Takes(adds, p) }
	if n := len(slices.DeleteFunc(slices.Clone(changed), func(p string) bool { return !loose(p) })); n > 0 {
		if n <= fewReads && templates.Home(x.Files, changed) == nil { // no start of Git for a commit with no view
			return nil, nil
		}
		untracked, err := x.VCS.Untracked()
		if err != nil {
			return nil, err
		}
		changed = slices.DeleteFunc(changed, func(p string) bool { return loose(p) && slices.Contains(untracked, p) })
	}
	return templates.Home(x.Files, changed), nil
}
