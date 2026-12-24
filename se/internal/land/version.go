package land

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
)

// VersionKey is the setting that names the file with the project's version number, "" for none (F15.e).
const VersionKey = "release.version-file"

// bumps are the words of se push --bump, by the part of the number that each raises.
func bumps() []string { return []string{"major", "minor", "patch"} }

// versionAt reads the number that the file p holds at the commit ref, or halts where there is none.
func versionAt(g sio.VersionControl, ref, p, again string) [3]int {
	b, err := g.Show(ref, p)
	v, ok := semver(string(b))
	if err == nil && ok {
		return v
	}
	why := fmt.Sprintf("it holds %.20q, no number such as 1.2.3", strings.TrimSpace(string(b)))
	switch {
	case errors.Is(err, sio.ErrNotFound):
		why = "it is not there"
	case err != nil:
		why = err.Error()
	}
	halt(cli.Refuse(errid.LandVersionUnreadable, fmt.Sprintf("cannot read the version in %s at the commit %.9s: %s", p, ref, why),
		"write the number, such as 0.1.0, into "+p+", commit and se push, then "+again))
	return v
}

// raised gives v with its part raised by one, and the parts after it at 0.
func raised(v [3]int, part int) [3]int {
	v[part]++
	for i := part + 1; i < len(v); i++ {
		v[i] = 0
	}
	return v
}

// raise raises the version by the word of se push --bump and commits its file on the branch work, which is checked out. ""
// raises nothing. It counts from the commit where work left the default branch at base, not from the newest number: two
// branches from one commit get the same number, which Git merges with no conflict, and a second push of a branch raises
// nothing. It never lowers a number. p is the file with the number. It gives the number, for the answer.
func raise(x sio.IO, p, work, base, word string) string {
	if word == "" {
		return ""
	}
	part, again := slices.Index(bumps(), word), "se push --bump "+word
	when(part < 0, cli.Refuse(errid.CliUsage, "no raise is called "+word, "se push --bump patch, minor or major"))
	when(p == "", cli.Refuse(errid.LandVersionNone, "no setting names the file with the version of the project",
		"the person sends /se:cfg set "+VersionKey+" <file> --project --why <reason> in the chat; or leave --bump out"))
	from, err := versionStart(x.VCS, work, base, p)
	git(err, "read "+work, again)
	next, now := raised(versionAt(x.VCS, from, p, again), part), versionAt(x.VCS, work, p, again)
	if !less(now, next) {
		return format(now)
	}
	_, dirty, err := local(x.VCS)
	git(err, "list the local changes", again)
	b, _ := x.Files.Read(p) // the raise would write over a change of it; its own number is of a push that was ended
	when(slices.Contains(dirty, p) && string(b) != format(next)+"\n",
		cli.Refuse(errid.LandUncommitted, p+" has a change that is not committed", "commit it, or take it back, then "+again))
	// by "": it is a file of the project, and the door refuses one that belongs to a module of SE
	wrote(x.Files.Write(p, []byte(format(next)+"\n"), ""), p, again)
	_, err = x.VCS.Commit("raise the version to "+format(next), nil, []string{p})
	git(err, "commit "+p, again)
	return format(next)
}

// versionStart gives the commit whose number a raise on work starts from: the one before the first change that work made to
// the file p, also when the default branch was merged into work since; else the one where work left base.
func versionStart(g sio.VersionControl, work, base, p string) (string, error) {
	own, err := g.Log(base + ".." + work)
	if err != nil {
		return "", err
	}
	for _, c := range slices.Backward(own) {
		if slices.Contains(c.Files, p) {
			_, err := g.Show(c.ID+"~1", p)
			if errors.Is(err, sio.ErrNotFound) { // the commit made the file
				return c.ID, nil
			}
			return c.ID + "~1", err
		}
	}
	at, err := g.Meet(base, work)
	if errors.Is(err, sio.ErrNotFound) { // a clone that holds only the newest commits
		return base, nil
	}
	return at, err
}

// joinVersion is the remedy for two raises that differ, "" when the file is not in conflict: the higher number holds both.
func joinVersion(conflicts []string, p string) string {
	if p == "" || !slices.Contains(conflicts, p) {
		return ""
	}
	return ", keep the higher number in " + p
}

// untagged halts a release whose number has a tag already.
func untagged(tags []sio.Tag, version string) {
	for _, t := range tags {
		when(t.Name == "v"+version || t.Name == version, cli.Refuse(errid.LandVersionTagged,
			"the tag "+t.Name+" is there already: this version was released", "se push --bump patch, then se release"))
	}
}
