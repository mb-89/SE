package sentinel

import (
	"path"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/msg"
	"se/internal/sentinel/line"
	"se/internal/vc/trail"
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
	onDev := isBranch && (branch == dev || err != nil && slices.Contains([]string{"main", "master"}, branch))
	var out []line.Entry
	add := func(rule, cause, remedy string) {
		out = append(out, line.Entry{Rule: rule, Cause: cause, Remedy: remedy})
	}
	switch act {
	case "record":
		switch name, _, _ := strings.Cut(ref, ":"); strings.TrimSpace(name) {
		case "SE-Decision": // who builds a decision of a retro writes it

		case trail.TrailerBlessed:
			add(flowActs, "the message of the commit has "+name+", the yes of the person",
				"tell the person: they bless in the cockpit; in a project without se-flow they type se <gate> in a terminal of their own")
		default:
			add(record, "the message of the commit has a record of SE: "+ref, "")
		}
	case "files": // the hook has looked at the files that the commit takes (takes.CommitTakes)
		if len(a.Args) == 4 {
			add(ref, a.Args[2], a.Args[3])
		}
	case "commit":
		if onDev {
			add(devRule, "a commit on "+branch+", the default branch, by hand", "commit on a work branch (se <step> commits the output of a step); then se push")
		}
	case "merge":
		if onDev {
			add(devRule, "a merge moved "+branch+", the default branch, by hand", "git reset --keep ORIG_HEAD takes it back; then se push on the work branch")
		}
	case "blessed": // the second net: a hook that did not run at the commit cannot stop it there
		add(flowActs, "the push sends a commit whose message has the yes of the person: "+ref, "se push, which knows the yes that it took from the person here; any other one the person pushes themselves")
	case "force":
		if len(a.Args) > 2 { // an agent deleted the branch with a reason, and the new one lacks what it had
			add("git.force-push", "the push gives "+branch+" another history: an agent of this clone deleted it at "+a.Args[2]+", and the push lacks that commit", "push it under another name")
			break
		}
		add("git.force-push", "the push overwrites "+path.Base(ref)+" on the remote", "")
	case "push":
		switch tag, isTag := strings.CutPrefix(ref, "refs/tags/"); {
		case onDev:
			add("git.push-dev", "a push writes "+branch+", the default branch, by hand", "")
			if len(a.Args) > 2 { // the remote: se push goes to one, and the act by hand is the way to another (Unless)
				out[len(out)-1].Line = "git push " + a.Args[2] + " HEAD:" + branch
			}
			add("git.flow-merge", "a push into "+branch+", the default branch, past the flow", "")
		case isTag:
			add(relRule, "a push of the tag "+tag+" by hand", "")
		case isBranch && at.Release != nil && branch == at.Release():
			add(relRule, "a push writes "+branch+", the release branch, by hand", "")
		}
	}
	return out
}

// unhooked gives the entries of the pushes and the commits that the line names, where no hook of SE judges them: the repository has
// hooks of its own. The branch is that of the moment: a checkout in the line sets it for what follows.
func (e *Element) unhooked(rd line.Reading, rel func(string) (string, bool), at Place) []line.Entry {
	if at.VCS == nil {
		return nil
	}
	var out []line.Entry
	seen := map[string]bool{} // a line can push one branch many times
	act := func(what, ref string) {
		if key := what + " " + ref; !seen[key] {
			seen[key] = true
			out = append(out, e.acts(&msg.Action{Args: []string{what, ref}}, at)...)
		}
	}
	tagged := sync.OnceValue(func() []sio.Tag { ts, _ := at.VCS.Tags(); return ts })
	dev, _, err := at.VCS.DefaultBranch()
	if err != nil {
		dev = "main"
	}
	on, err := at.VCS.Branch()
	switch {
	case gitwords.None(err): // git sends nothing
		return nil
	case err != nil: // it can be the default branch
		on = dev
	}
	is := func(b string) bool { _, err := at.VCS.Head("refs/heads/" + b); return err == nil }
	for _, r := range rd.Ran {
		if _, in := rel(cmpDot(r.Dir)); !in || r.Astray {
			continue
		}
		if on = r.Branch(on, dev, is); r.Commits() {
			act("commit", "refs/heads/"+on)
		}
		out = append(out, e.unhookedDeletes(r, dev, at)...)
		p, ok := r.Pushed()
		if !ok {
			continue
		}
		tags := tagged()
		if p.Tags && len(tags) > 0 {
			act("push", "refs/tags/"+tags[0].Name)
		}
		if p.All {
			act("push", "refs/heads/"+dev)
		}
		for _, to := range p.To {
			switch {
			case to == "HEAD":
				to = "refs/heads/" + on
			case strings.HasPrefix(to, "refs/"):
			case slices.ContainsFunc(tags, func(t sio.Tag) bool { return t.Name == to }):
				to = "refs/tags/" + to
			default:
				to = "refs/heads/" + to
			}
			act("push", to)
		}
	}
	return out
}

const (
	devRule = "git.dev-branch"
	relRule = "git.push-release"
)
