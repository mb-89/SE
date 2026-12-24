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
// Tags each tag.
type Push struct {
	To        []string
	All, Tags bool
}

// Pushed reads the command as a git push; false: it is none, or it sends nothing (--delete, --dry-run).
func (r Ran) Pushed() (Push, bool) {
	if shell.Program(r.Args[0]) != "git" {
		return Push{}, false
	}
	sub, rest, _ := gitSub(r.Args[1:])
	if sub != "push" {
		return Push{}, false
	}
	c := grammar{short: "o", long: "push-option repo receive-pack exec"}.read(rest)
	if c.has("d", "delete", "n", "dry-run") {
		return Push{}, false
	}
	p := Push{All: c.has("all", "branches", "mirror"), Tags: c.has("tags", "mirror", "follow-tags")}
	plain := c.plain
	if !c.has("repo") && len(plain) > 0 { // the remote
		plain = plain[1:]
	}
	for i := 0; i < len(plain); i++ {
		src, dst, refspec := strings.Cut(strings.TrimPrefix(plain[i], "+"), ":")
		switch {
		case src == "tag" && !refspec && i+1 < len(plain): // git push origin tag v1
			i++
			p.To = append(p.To, "refs/tags/"+plain[i])
		case src == "" && dst != "": // it deletes the branch there
			if len(plain) == 1 {
				return Push{}, false
			}
		case src == "" || strings.Contains(src, "*"): // the matching branches, or a pattern
			p.All = true
		default:
			p.To = append(p.To, cmp.Or(dst, src))
		}
	}
	if len(plain) == 0 && !p.All && !c.has("tags") {
		p.To = []string{"HEAD"}
	}
	return p, true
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
