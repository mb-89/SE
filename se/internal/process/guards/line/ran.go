package line

import (
	"cmp"
	"strings"

	"se/internal/process/guards/shell"
)

// This file reads what the git commands of a line write, for a repository where no hook of SE stands to judge it.

// Ran is a git command of the line. Dir is the folder that it works in, as targets are given; Astray says that the guard cannot follow
// the line there.
type Ran struct {
	Args   []string
	Dir    string
	Astray bool
}

// Push is what a git push writes: the names that the refs get there, HEAD for the branch that is checked out. All is each branch, and
// Tags each tag. Gone are the names that it deletes there, and Like the patterns of the names that it writes.
type Push struct {
	To, Gone  []string
	Like      []string
	All, Tags bool
}

// Pushed reads the command as a git push; false: it is none, or it changes nothing there (--dry-run).
func (r Ran) Pushed() (Push, bool) {
	if shell.Program(r.Args[0]) != "git" {
		return Push{}, false
	}
	sub, rest, _ := gitSub(r.Args[1:])
	if sub != "push" {
		return Push{}, false
	}
	c := grammar{short: "o", long: "push-option repo receive-pack exec"}.read(rest)
	for i, o := range c.opts {
		c.opts[i].name = pushOption(o.name)
	}
	if c.has("n", "dry-run") {
		return Push{}, false
	}
	p := Push{All: c.has("all", "branches", "mirror"), Tags: c.has("tags", "mirror", "follow-tags")}
	plain := c.plain
	if !c.has("repo") && len(plain) > 0 { // the remote
		plain = plain[1:]
	}
	if c.has("d", "delete") {
		return Push{Gone: plain}, true
	}
	for i := 0; i < len(plain); i++ {
		src, dst, refspec := strings.Cut(strings.TrimPrefix(plain[i], "+"), ":")
		switch {
		case src == "tag" && !refspec && i+1 < len(plain): // git push origin tag v1
			i++
			p.To = append(p.To, "refs/tags/"+plain[i])
		case src == "" && dst != "":
			p.Gone = append(p.Gone, dst)
		case src == "": // the branches that both sides have
			p.All = true
		case strings.Contains(src, "*"):
			p.Like = append(p.Like, cmp.Or(dst, src))
		default:
			to := cmp.Or(dst, src)
			if to == "@" {
				to = "HEAD"
			}
			p.To = append(p.To, to)
		}
	}
	if len(plain) == 0 && !p.All && (!p.Tags || c.has("follow-tags")) {
		p.To = []string{"HEAD"}
	}
	return p, true
}

// pushOption gives the whole name of an option of git push that says what is pushed: Git takes the start of a long option, as far as
// no other one begins so.
func pushOption(o string) string {
	for _, l := range [][2]string{{"tags", "ta"}, {"follow-tags", "fol"}, {"mirror", "m"}, {"all", "al"}, {"branches", "b"}, {"delete", "de"}, {"dry-run", "dr"}} {
		if strings.HasPrefix(l[0], o) && strings.HasPrefix(o, l[1]) {
			return l[0]
		}
	}
	return o
}

// Like says whether the pattern of a refspec, with one * for any text, names ref.
func Like(pattern, ref string) bool {
	if !strings.HasPrefix(pattern, "refs/") {
		pattern = "refs/heads/" + pattern
	}
	before, after, star := strings.Cut(pattern, "*")
	return star && len(ref) >= len(before)+len(after) && strings.HasPrefix(ref, before) && strings.HasSuffix(ref, after)
}

// Tags gives the tag that the command makes, "" for none.
func (r Ran) Tags() string {
	sub, rest, _ := gitSub(r.Args[1:])
	if shell.Program(r.Args[0]) != "git" || sub != "tag" || !gitWritesIn(r.Args) {
		return ""
	}
	c := grammar{short: "mFu", long: "message file local-user cleanup trailer"}.read(rest)
	if len(c.plain) == 0 || c.has("d", "delete") {
		return ""
	}
	return c.plain[0]
}

// Commits says whether the command writes a commit on the branch that is checked out, as git commit and git merge do.
func (r Ran) Commits() bool {
	sub, rest, _ := gitSub(r.Args[1:])
	return shell.Program(r.Args[0]) == "git" && oneOf("commit merge cherry-pick revert am", sub) &&
		!(grammar{}).read(rest).has("abort", "quit", "squash", "no-commit", "dry-run")
}

// Branch gives the branch that is checked out after the command, where on was before it. is says whether a branch is there. A
// branch that the guard cannot read is dev, the default branch.
func (r Ran) Branch(on, dev string, is func(string) bool) string {
	if shell.Program(r.Args[0]) != "git" {
		return on
	}
	sub, rest, _ := gitSub(r.Args[1:])
	c := grammar{short: "bBcC", long: "orphan create force-create conflict pathspec-from-file"}.read(rest)
	switch {
	case sub == "symbolic-ref" && len(c.plain) > 1:
		return strings.TrimPrefix(c.plain[1], "refs/heads/")
	case sub != "checkout" && sub != "switch":
		return on
	}
	to := cmp.Or(c.last("b", "c", "orphan", "create"), c.last("B", "C", "force-create"))
	switch {
	case to != "" && isKnown(to):
		if !c.has("B", "C", "force-create") && is(to) { // it is there, so Git refuses to make it
			return on
		}
		return to
	case to == "" && (len(c.plain) != 1 || c.dashed): // the files of a branch, or nothing
		return on
	case to != "" || c.plain[0] == "-" || !isKnown(c.plain[0]):
		return dev
	case c.plain[0] == dev || is(c.plain[0]):
		return c.plain[0]
	}
	return on // a file, or a commit
}
