package checks

import (
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/state"
)

// Handovers are the handover files that a commit would add (HND1, the person's decision of 20 Dec: a handover is
// private, in version control it is a leak): docs/handover.md, HANDOVER.md or handover.md in any folder
// (state.IsHandoverFile). ref "" is the working tree: the files changed since HEAD that are there now; any other
// ref is that commit's tree. A handover file that base already holds is no addition.
func Handovers(x sio.IO, ref, base string) ([]string, error) {
	var ps []string
	var err error
	if ref == "" {
		ps, err = x.VCS.Changed(base)
		ps = slices.DeleteFunc(ps, func(p string) bool { return !exists(x.Files, p) })
	} else {
		ps, err = x.VCS.Files(ref)
	}
	if err != nil {
		return nil, err
	}
	ps = slices.DeleteFunc(ps, func(p string) bool { return !state.IsHandoverFile(p) })
	if len(ps) == 0 { // the usual case: what base holds does not count
		return nil, nil
	}
	old, err := x.VCS.Files(base)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(ps, func(p string) bool { return slices.Contains(old, p) }), nil
}

// HandoverRefusal gives the cause and the remedy of a commit or a push that adds the handover files ps.
func HandoverRefusal(ps []string) (cause, remedy string) {
	return "the commit adds a handover (" + strings.Join(ps, ", ") + "): a handover is private and never committed (HND1)",
		"take it out of the commit (git rm --cached <file>); SE keeps its handover in .se/handover.md, which Git ignores"
}
