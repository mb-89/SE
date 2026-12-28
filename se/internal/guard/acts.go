package guard

import (
	"cmp"
	_ "embed"
	"errors"
	"path"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/process/guards/line"
	"se/internal/process/guards/shell"
)

// Git runs a hook at the moment of an act, with the branch, the target and the message as facts. A shell line only says what may
// come of it. So the acts of Git are judged there, by the same rules at the same levels, and the reader of lines knows only the
// words that switch the hooks off.

// GitTool is the tool of an action that a hook of Git asks about. Its arguments are the act and what it writes: push and force
// with the ref of the remote, commit and merge with the branch here, record with the line of the message.
const GitTool = "git hook"

// Line says whether the action a is a line that a shell is about to run.
func Line(a *msg.Action) bool { return a.Tool != GitTool && a.Act != After && shell.Shell(a.Tool) }

// hookText is the one script for all hooks of Git that SE needs: Git gives it the name of the hook.
//
//go:embed hook.sh
var hookText string

// GitHooks are the hooks of Git that SE needs, each with what nobody judges where it is missing.
func GitHooks() map[string]string {
	return map[string]string{
		"commit-msg": "a commit on the default branch, a record of SE in a message",
		"post-merge": "a merge on the default branch",
		"pre-push":   "a push to the default branch, the release branch or a tag, a forced push",
	}
}

// SetHooks makes the hooks of Git in the repository of x, with release as its release branch and into as the branch that work lands
// in ("": the default one), and says what is missing: "" when all are there. A hook that the repository has itself stays, and
// nothing runs in its place.
func SetHooks(x sio.IO, release, into string) string {
	if x.VCS == nil || x.Install == "" {
		return ""
	}
	dev, _, err := x.VCS.DefaultBranch()
	if err != nil {
		dev = "main"
	}
	text := strings.NewReplacer("@se@", shell.Quote(x.Install+"/bin/se"), "@dev@", shell.Quote(dev), "@into@", shell.Quote(cmp.Or(into, dev)),
		"@release@", shell.Quote(cmp.Or(release, "release"))).Replace(hookText)
	var missing []string
	at := ""
	hooks := GitHooks()
	for _, n := range []string{"commit-msg", "post-merge", "pre-push"} {
		other, err := x.VCS.SetHook(n, text)
		switch {
		case err != nil:
			missing, at = append(missing, hooks[n]), "SE cannot write its hooks of Git ("+err.Error()+")"
		case other != "":
			missing, at = append(missing, hooks[n]), "the repository has its own hooks of Git ("+other+"), and SE leaves them"
		}
	}
	if missing == nil {
		return ""
	}
	return at + ": no hook of SE judges " + strings.Join(missing, "; ") +
		"; remedy: do these acts through se push and se release"
}

// acts gives the entries that the act of Git in a meets, at the place at.
func (e *Element) acts(a *msg.Action, at Place) []line.Entry {
	if len(a.Args) < 2 || at.VCS == nil {
		return nil
	}
	act, ref := a.Args[0], a.Args[1]
	branch, isBranch := strings.CutPrefix(ref, "refs/heads/")
	onDev, what := into(at.IO, at.landing(), at.flow, ref)
	var out []line.Entry
	add := func(rule, cause, remedy string) {
		out = append(out, line.Entry{Rule: rule, Cause: cause, Remedy: remedy})
	}
	switch act {
	case "record":
		name, _, _ := strings.Cut(strings.TrimSpace(ref), ":")
		by, ours := records()[strings.TrimSpace(name)]
		if last, err := at.VCS.Head("HEAD"); !ours || err == nil && slices.Contains(strings.Split(last.Message, "\n"), ref) {
			break // a text of its own, or the line that the commit has already: git commit --amend
		}
		add(record, "the message of the commit has a record of SE: "+ref, "leave the line out; "+by)
	case "commit":
		if onDev {
			add(devRule, "a commit on "+branch+", "+what+", by hand", "commit on a work branch (se <step> commits the output of a step); then se push")
		}
	case "merge":
		if onDev {
			add(devRule, "a merge moved "+branch+", "+what+", by hand", "git reset --keep ORIG_HEAD takes it back; then se push on the work branch")
		}
	case "force":
		add("git.force-push", "the push overwrites "+path.Base(ref)+" on the remote", "")
	case "push":
		switch tag, isTag := strings.CutPrefix(ref, "refs/tags/"); {
		case onDev:
			add(pushRule, "a push writes "+branch+", "+what+", by hand", "")
			add(mergeRule, "a push into "+branch+", "+what+", past the flow", "")
		case isTag:
			add(relRule, "a push of the tag "+tag+" by hand", "")
		case isBranch && at.Release != nil && branch == at.Release():
			add(relRule, "a push writes "+branch+", the release branch, by hand", "")
		}
	}
	return out
}

// into says whether ref is a branch that work lands in, the default one or landing, and how to call it.
func into(x sio.IO, landing string, flow func() bool, ref string) (bool, string) {
	branch, ok := strings.CutPrefix(ref, "refs/heads/")
	if !ok {
		return false, ""
	}
	dev, _, err := x.VCS.DefaultBranch()
	switch {
	case branch == dev, err != nil && flow() && slices.Contains([]string{"main", "master"}, branch):
		return true, "the default branch"
	case branch == landing:
		return true, "the branch that work lands in"
	}
	return false, ""
}

// Lands says whether a push of ref writes the branch that work lands in: the default one of x, or landing. Where Git does not know the default one,
// its usual names count.
func Lands(x sio.IO, landing, ref string) bool {
	is, _ := into(x, landing, func() bool { return true }, ref)
	return is
}

// unhooked gives the entries of the pushes and the commits that the line names, where no hook of SE judges them: the repository has
// hooks of its own. The branch is that of the moment: a checkout in the line sets it for what follows.
func (e *Element) unhooked(rd line.Reading, rel func(string) (string, bool), at Place) []line.Entry {
	if at.VCS == nil {
		return nil
	}
	var out []line.Entry
	act := func(what, ref string) { out = append(out, e.acts(&msg.Action{Args: []string{what, ref}}, at)...) }
	dev, _, err := at.VCS.DefaultBranch()
	if err != nil {
		dev = "main"
	}
	on, err := at.VCS.Branch()
	switch {
	case errors.Is(err, vcs.ErrNoRepo): // git sends nothing
		return nil
	case err != nil: // it can be the default branch
		on = dev
	}
	is := func(b string) bool { _, err := at.VCS.Head("refs/heads/" + b); return err == nil }
	var made []sio.Tag // the tags that the line made before the push
	for _, r := range rd.Ran {
		if _, in := rel(cmp.Or(r.Dir, ".")); !in || r.Astray {
			continue
		}
		if on = r.Branch(on, dev, is); r.Commits() {
			act("commit", "refs/heads/"+on)
		}
		if n := r.Tags(); n != "" {
			made = append(made, sio.Tag{Name: n})
		}
		p, ok := r.Pushed()
		if !ok {
			continue
		}
		tags, _ := at.VCS.Tags()
		tags = append(slices.Clone(tags), made...)
		if p.Tags && len(tags) > 0 {
			act("push", "refs/tags/"+tags[0].Name)
		}
		shared := []string{"refs/heads/" + dev}
		if into := at.landing(); into != "" && into != dev && is(into) {
			shared = append(shared, "refs/heads/"+into)
		}
		if at.Release != nil && is(at.Release()) {
			shared = append(shared, "refs/heads/"+at.Release())
		}
		for _, t := range tags {
			shared = append(shared, "refs/tags/"+t.Name)
		}
		for _, ref := range shared {
			if p.All && !strings.HasPrefix(ref, "refs/tags/") || slices.ContainsFunc(p.Like, func(l string) bool { return line.Like(l, ref) }) {
				act("push", ref)
			}
		}
		for _, n := range p.Gone { // a delete changes the tag of the remote too
			if n = tagOf(n, tags); n != "" {
				act("push", n)
			}
		}
		for _, to := range p.To {
			switch {
			case to == "HEAD":
				to = "refs/heads/" + on
			case strings.HasPrefix(to, "refs/"):
			case tagOf(to, tags) != "":
				to = tagOf(to, tags)
			default:
				to = "refs/heads/" + to
			}
			act("push", to)
		}
	}
	return out
}

// tagOf gives the ref of the tag that Git takes the name n for, "" when it is none of tags.
func tagOf(n string, tags []sio.Tag) string {
	n = strings.TrimPrefix(strings.TrimPrefix(n, "refs/"), "tags/")
	if slices.ContainsFunc(tags, func(t sio.Tag) bool { return t.Name == n }) {
		return "refs/tags/" + n
	}
	return ""
}

// records gives the lines that SE writes into a commit and reads there, each with who writes it. Any other SE-word: is a text, such as
// SE-Decision, which names the decision of a retro that a commit builds.
func records() map[string]string {
	const step, fits, set, person = "se <step> writes it when it ends the step", `se fits <id> --why "<reason>" writes it`, "se cfg set writes it",
		"it is the yes of the person: SE writes it after their act"
	const some = "the command of SE that does the act writes it"
	return map[string]string{"SE-Step": step, "SE-Output": step, "SE-Inputs": step, "SE-Tests": step, "SE-Version": step, "SE-Review": step,
		"SE-Fits": fits, "SE-Fits-By": fits, "SE-Fits-Issue": fits, "SE-Looks-From": some, "SE-Setting": set, "SE-Chat-Setting": set, "SE-Reason": some,
		"SE-Blessed": person, "SE-Push-Dev": "se push writes it", "SE-Record": some, "SE-Issue": some}
}

const (
	devRule   = "git.dev-branch"
	pushRule  = "git.push-dev"
	relRule   = "git.push-release"
	mergeRule = "git.flow-merge"
)
