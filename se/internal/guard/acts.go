package guard

import (
	"path"
	"slices"
	"strings"

	"se/internal/msg"
	"se/internal/process/guards/line"
	"se/internal/vc"
)

// Git runs a hook at the moment of an act, with the branch, the target and the message as facts. A shell line only says what may
// come of it. So the acts of Git are judged there, by the same rules at the same levels, and the reader of lines knows only the
// words that switch the hooks off.

// acts gives the entries that the act of Git in a meets, at the place at.
func (e *Element) acts(a *msg.Action, at Place) []line.Entry {
	if len(a.Args) < 2 || at.VCS == nil {
		return nil
	}
	act, ref := a.Args[0], a.Args[1]
	branch, isBranch := strings.CutPrefix(ref, "refs/heads/")
	dev, _, err := at.VCS.DefaultBranch()
	onDev := isBranch && (branch == dev || err != nil && at.flow() && slices.Contains([]string{"main", "master"}, branch))
	var out []line.Entry
	add := func(rule, cause, remedy string) {
		out = append(out, line.Entry{Rule: rule, Cause: cause, Remedy: remedy})
	}
	switch act {
	case "record":
		switch name, _, _ := strings.Cut(ref, ":"); name {
		case "SE-Decision": // who builds a decision of a retro writes it

		case vc.TrailerBlessed:
			add(flowActs, "the message of the commit has "+name+", the yes of the person", "")
		default:
			add(record, "the message of the commit has a record of SE: "+ref, "")
		}
	case "commit":
		if onDev {
			add(devRule, "a commit on "+branch+", the default branch, by hand", "commit on a work branch (se <step> commits the output of a step); then se push")
		}
	case "merge":
		if onDev {
			add(devRule, "a merge moved "+branch+", the default branch, by hand", "git reset --keep ORIG_HEAD takes it back; then se push on the work branch")
		}
	case "force":
		add("git.force-push", "the push overwrites "+path.Base(ref)+" on the remote", "")
	case "push":
		switch tag, isTag := strings.CutPrefix(ref, "refs/tags/"); {
		case onDev:
			add("git.push-dev", "a push writes "+branch+", the default branch, by hand", "")
			add("git.flow-merge", "a push into "+branch+", the default branch, past the flow", "")
		case isTag:
			add(relRule, "a push of the tag "+tag+" by hand", "")
		case isBranch && at.Release != nil && branch == at.Release():
			add(relRule, "a push writes "+branch+", the release branch, by hand", "")
		}
	}
	return out
}

const (
	devRule = "git.dev-branch"
	relRule = "git.push-release"
)
